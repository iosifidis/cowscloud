package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cowscloud/backend/internal/auth"
	"cowscloud/backend/internal/db"
)

func TestHealthEndpoint(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "health.db"))
	if err != nil {
		t.Fatalf("db.Open() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	if err := db.Migrate(context.Background(), conn); err != nil {
		t.Fatalf("db.Migrate() error = %v", err)
	}

	router := newRouter(conn, auth.NewTokenManager("test-secret-for-health"), "")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" || body.DB != "ok" {
		t.Fatalf("unexpected health response: %+v", body)
	}

	// Closing DB should cause /health to return 503.
	_ = conn.Close()
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 503 when DB closed, got %d", rec2.Code)
	}
}

func TestStaticSPAServing(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "spa.db"))
	if err != nil {
		t.Fatalf("db.Open() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	staticDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(staticDir, "assets"), 0o755); err != nil {
		t.Fatalf("mkdir assets: %v", err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<html>SPA_INDEX</html>"), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "assets", "app.js"), []byte("console.log('ok');"), 0o644); err != nil {
		t.Fatalf("write app.js: %v", err)
	}

	router := newRouter(conn, auth.NewTokenManager("test-secret-spa"), staticDir)

	// 1. /health still returns JSON 200
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("expected /health JSON, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Unknown /api/v1/* returns 404, NOT index.html
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/nonexistent", nil))
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "SPA_INDEX") {
		t.Fatalf("expected 404 for unknown /api/v1/ route, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Static asset is served directly
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "console.log('ok');") {
		t.Fatalf("expected app.js asset, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. Client-side route falls back to index.html
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/cows/123", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "SPA_INDEX") {
		t.Fatalf("expected SPA fallback index.html, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Security headers are present
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing X-Content-Type-Options: nosniff")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options: DENY")
	}
	if rec.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatalf("missing Referrer-Policy")
	}
}

func TestLoginRateLimit(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "ratelimit.db"))
	if err != nil {
		t.Fatalf("db.Open() error = %v", err)
	}
	defer func() { _ = conn.Close() }()
	_ = db.Migrate(context.Background(), conn)

	router := newRouter(conn, auth.NewTokenManager("test-secret-rl"), "")
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"x","password":"y"}`))
		req.RemoteAddr = "10.0.0.5:12345"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i+1, rec.Code)
		}
	}

	// 11th attempt within 1 minute must be rate-limited (429)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"x","password":"y"}`))
	req.RemoteAddr = "10.0.0.5:12345"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("11th attempt expected 429, got %d", rec.Code)
	}
}

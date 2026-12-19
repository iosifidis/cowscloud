package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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

	router := newRouter(conn, auth.NewTokenManager("test-secret-for-health"))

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

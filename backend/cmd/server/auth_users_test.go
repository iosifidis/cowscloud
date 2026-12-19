package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"cowscloud/backend/internal/auth"
	"cowscloud/backend/internal/db"
)

func setupTestServer(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_PASSWORD", "adminpass123")

	conn, err := db.Open(filepath.Join(t.TempDir(), "auth_users.db"))
	if err != nil {
		t.Fatalf("db.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	ctx := context.Background()
	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("db.Migrate() error = %v", err)
	}
	if err := db.Seed(ctx, conn); err != nil {
		t.Fatalf("db.Seed() error = %v", err)
	}

	tm := auth.NewTokenManager("test-jwt-secret-32-bytes-minimum!")
	return newRouter(conn, tm, ""), conn
}

func doReq(t *testing.T, router http.Handler, method, path string, body any, token string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Fatalf("response leaked password_hash: %s", rec.Body.String())
	}
	return rec
}

func TestAuthAndRBACFlow(t *testing.T) {
	router, conn := setupTestServer(t)

	// 1. Login with wrong password -> 401
	rec := doReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"username": "admin",
		"password": "wrongpassword",
	}, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", rec.Code)
	}

	// 2. Login as admin -> 200 + token + HttpOnly cookie
	rec = doReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"username": "admin",
		"password": "adminpass123",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin login, got %d: %s", rec.Code, rec.Body.String())
	}
	var loginRes struct {
		User struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Role     string `json:"role"`
		} `json:"user"`
		Token string `json:"token"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&loginRes); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginRes.Token == "" || loginRes.User.Role != "admin" {
		t.Fatalf("unexpected login response: %+v", loginRes)
	}

	var sessionCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly {
		t.Fatalf("expected HttpOnly session cookie, got %+v", sessionCookie)
	}

	// 3. GET /api/v1/auth/me with Bearer token, cookie, and without token
	if r := doReq(t, router, http.MethodGet, "/api/v1/auth/me", nil, loginRes.Token); r.Code != http.StatusOK {
		t.Fatalf("expected 200 for /me with bearer token, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodGet, "/api/v1/auth/me", nil, "", sessionCookie); r.Code != http.StatusOK {
		t.Fatalf("expected 200 for /me with cookie, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodGet, "/api/v1/auth/me", nil, ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for /me without token, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodGet, "/api/v1/auth/me", nil, "invalid.token.value"); r.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for /me with invalid token, got %d", r.Code)
	}

	// 4. Create worker user via POST /api/v1/users -> 201
	rec = doReq(t, router, http.MethodPost, "/api/v1/users", map[string]string{
		"username":  "nikos",
		"password":  "workerpass123",
		"full_name": "Νίκος Εργάτης",
		"role":      "worker",
	}, loginRes.Token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating worker, got %d: %s", rec.Code, rec.Body.String())
	}
	var createdWorker struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Role     string `json:"role"`
		IsActive bool   `json:"is_active"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&createdWorker); err != nil {
		t.Fatalf("decode created worker: %v", err)
	}

	// 5. Duplicate username -> 409 Conflict
	rec = doReq(t, router, http.MethodPost, "/api/v1/users", map[string]string{
		"username":  "nikos",
		"password":  "workerpass123",
		"full_name": "Νίκος 2",
		"role":      "worker",
	}, loginRes.Token)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate username, got %d", rec.Code)
	}

	// 6. Login as worker and verify RBAC on /api/v1/users -> 403
	rec = doReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"username": "nikos",
		"password": "workerpass123",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for worker login, got %d", rec.Code)
	}
	var workerLogin struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&workerLogin)

	if r := doReq(t, router, http.MethodGet, "/api/v1/users", nil, workerLogin.Token); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for worker calling GET /api/v1/users, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodGet, "/api/v1/users", nil, loginRes.Token); r.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin calling GET /api/v1/users, got %d", r.Code)
	}

	// 7. Admin cannot deactivate self -> 400
	inactive := false
	rec = doReq(t, router, http.MethodPut, "/api/v1/users/1", map[string]any{
		"full_name": "Admin",
		"role":      "admin",
		"is_active": inactive,
	}, loginRes.Token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when admin tries to deactivate self, got %d", rec.Code)
	}

	// 8. Update worker role to vet and deactivate -> 200, then inactive login -> 401
	rec = doReq(t, router, http.MethodPut, "/api/v1/users/2", map[string]any{
		"full_name": "Νίκος Κτηνίατρος",
		"role":      "vet",
		"is_active": false,
	}, loginRes.Token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating worker, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = doReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"username": "nikos",
		"password": "workerpass123",
	}, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for inactive user login, got %d", rec.Code)
	}

	// 9. Logout clears cookie
	rec = doReq(t, router, http.MethodPost, "/api/v1/auth/logout", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for logout, got %d", rec.Code)
	}
	var cleared bool
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatalf("expected logout to clear session cookie")
	}

	// Suppress unused conn warning if any
	_ = conn
}

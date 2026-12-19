package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestExportsAndSettings(t *testing.T) {
	router, _ := setupTestServer(t)
	adminToken := loginAs(t, router, "admin", "adminpass123")

	for _, u := range []map[string]string{
		{"username": "farmer_es", "password": "password123", "full_name": "Γιώργος", "role": "farmer"},
		{"username": "worker_es", "password": "password123", "full_name": "Κώστας", "role": "worker"},
	} {
		if r := doReq(t, router, http.MethodPost, "/api/v1/users", u, adminToken); r.Code != http.StatusCreated {
			t.Fatalf("create user %s failed: %d", u["username"], r.Code)
		}
	}
	farmerToken := loginAs(t, router, "farmer_es", "password123")
	workerToken := loginAs(t, router, "worker_es", "password123")

	// Create a heifer with Greek name and a cow with CSV-injection payload in name.
	if r := doReq(t, router, http.MethodPost, "/api/v1/cows", map[string]any{
		"ear_tag":    "EL-5001",
		"name":       "Αστέρω",
		"birth_date": "2025-10-01",
	}, farmerToken); r.Code != http.StatusCreated {
		t.Fatalf("create cow 1 failed: %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPost, "/api/v1/cows", map[string]any{
		"ear_tag":    "EL-5002",
		"name":       "=CMD|'/C calc'!A0",
		"birth_date": "2024-05-01",
	}, farmerToken); r.Code != http.StatusCreated {
		t.Fatalf("create cow 2 failed: %d", r.Code)
	}

	// 1. GET /api/v1/exports/cows.csv
	rec := doReq(t, router, http.MethodGet, "/api/v1/exports/cows.csv?status=active", nil, workerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /exports/cows.csv expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("expected text/csv Content-Type, got %q", ct)
	}
	bodyBytes := rec.Body.Bytes()
	if !bytes.HasPrefix(bodyBytes, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected UTF-8 BOM prefix on cows.csv")
	}
	csvText := string(bodyBytes[3:])
	if !strings.Contains(csvText, "Ενώτιο,Όνομα") || !strings.Contains(csvText, "Αστέρω") {
		t.Fatalf("expected Greek headers and cow name in cows.csv, got:\n%s", csvText)
	}
	if !strings.Contains(csvText, "'=CMD|'/C calc'!A0") {
		t.Fatalf("expected sanitized CSV injection cell in cows.csv, got:\n%s", csvText)
	}

	// 2. GET /api/v1/exports/alerts.csv
	rec = doReq(t, router, http.MethodGet, "/api/v1/exports/alerts.csv?as_of=2026-12-19", nil, workerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /exports/alerts.csv expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("expected text/csv Content-Type, got %q", ct)
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected UTF-8 BOM prefix on alerts.csv")
	}
	alertsCSV := string(rec.Body.Bytes()[3:])
	if !strings.Contains(alertsCSV, "Κατηγορία,Σοβαρότητα") || !strings.Contains(alertsCSV, "Μοσχίδες για οίστρο") {
		t.Fatalf("expected Greek alert headers and rows in alerts.csv, got:\n%s", alertsCSV)
	}

	// 3. GET /api/v1/settings RBAC
	if r := doReq(t, router, http.MethodGet, "/api/v1/settings", nil, workerToken); r.Code != http.StatusForbidden {
		t.Fatalf("worker GET /settings expected 403, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodGet, "/api/v1/settings", nil, farmerToken); r.Code != http.StatusOK {
		t.Fatalf("farmer GET /settings expected 200, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodGet, "/api/v1/settings", nil, adminToken); r.Code != http.StatusOK {
		t.Fatalf("admin GET /settings expected 200, got %d", r.Code)
	}

	// 4. PUT /api/v1/settings RBAC & validation
	if r := doReq(t, router, http.MethodPut, "/api/v1/settings", map[string]string{"gestation_days": "280"}, farmerToken); r.Code != http.StatusForbidden {
		t.Fatalf("farmer PUT /settings expected 403, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPut, "/api/v1/settings", map[string]string{"gestation_days": "-5"}, adminToken); r.Code != http.StatusBadRequest {
		t.Fatalf("negative setting expected 400, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPut, "/api/v1/settings", map[string]string{"unknown_key": "10"}, adminToken); r.Code != http.StatusBadRequest {
		t.Fatalf("unknown setting key expected 400, got %d", r.Code)
	}

	rec = doReq(t, router, http.MethodPut, "/api/v1/settings", map[string]string{"gestation_days": "280"}, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin PUT /settings expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var updated map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated settings: %v", err)
	}
	if updated["gestation_days"] != "280" {
		t.Fatalf("expected gestation_days=280, got %q", updated["gestation_days"])
	}
}

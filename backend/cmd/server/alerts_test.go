package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAlertsEndpoint(t *testing.T) {
	router, _ := setupTestServer(t)
	adminToken := loginAs(t, router, "admin", "adminpass123")

	// Create a heifer born 2025-10-01 (>= 420 days before 2026-12-19).
	if r := doReq(t, router, http.MethodPost, "/api/v1/cows", map[string]any{
		"ear_tag":    "EL-9001",
		"name":       "Νεαρή",
		"birth_date": "2025-10-01",
	}, adminToken); r.Code != http.StatusCreated {
		t.Fatalf("create heifer failed: %d", r.Code)
	}

	// Unauthenticated -> 401.
	if r := doReq(t, router, http.MethodGet, "/api/v1/alerts", nil, ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /alerts expected 401, got %d", r.Code)
	}

	// Invalid as_of -> 400.
	if r := doReq(t, router, http.MethodGet, "/api/v1/alerts?as_of=19-12-2026", nil, adminToken); r.Code != http.StatusBadRequest {
		t.Fatalf("invalid as_of expected 400, got %d", r.Code)
	}

	// Invalid category -> 400.
	if r := doReq(t, router, http.MethodGet, "/api/v1/alerts?as_of=2026-12-19&category=unknown", nil, adminToken); r.Code != http.StatusBadRequest {
		t.Fatalf("invalid category expected 400, got %d", r.Code)
	}

	// Valid request with as_of and category filter -> 200.
	rec := doReq(t, router, http.MethodGet, "/api/v1/alerts?as_of=2026-12-19&category=heifer_heat", nil, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /alerts expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res struct {
		AsOf        string `json:"as_of"`
		TotalAlerts int    `json:"total_alerts"`
		Categories  []struct {
			Key   string `json:"key"`
			Count int    `json:"count"`
		} `json:"categories"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode alerts: %v", err)
	}
	if res.AsOf != "2026-12-19" || res.TotalAlerts != 1 || len(res.Categories) != 1 || res.Categories[0].Key != "heifer_heat" {
		t.Fatalf("unexpected alerts response: %+v", res)
	}
}

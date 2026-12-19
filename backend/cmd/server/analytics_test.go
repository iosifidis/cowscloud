package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAnalyticsEndpoints(t *testing.T) {
	router, _ := setupTestServer(t)
	adminToken := loginAs(t, router, "admin", "adminpass123")

	// Unauthenticated -> 401
	if r := doReq(t, router, http.MethodGet, "/api/v1/analytics/historical", nil, ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /historical expected 401, got %d", r.Code)
	}

	// Invalid as_of -> 400
	if r := doReq(t, router, http.MethodGet, "/api/v1/analytics/projected?as_of=bad-date", nil, adminToken); r.Code != http.StatusBadRequest {
		t.Fatalf("invalid as_of expected 400, got %d", r.Code)
	}

	// Empty DB historical -> 200 with null KPIs
	rec := doReq(t, router, http.MethodGet, "/api/v1/analytics/historical", nil, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /historical expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var histRes struct {
		EligibleCows int      `json:"eligible_cows"`
		MDTSP        *float64 `json:"mdtsp"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&histRes); err != nil {
		t.Fatalf("decode historical: %v", err)
	}
	if histRes.EligibleCows != 0 || histRes.MDTSP != nil {
		t.Fatalf("unexpected historical on empty DB: %+v", histRes)
	}

	// Empty DB projected -> 200
	rec = doReq(t, router, http.MethodGet, "/api/v1/analytics/projected?as_of=2026-12-19", nil, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /projected expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

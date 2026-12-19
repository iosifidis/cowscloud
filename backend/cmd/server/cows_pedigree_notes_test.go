package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func loginAs(t *testing.T, router http.Handler, username, password string) string {
	t.Helper()
	rec := doReq(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"username": username,
		"password": password,
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login(%s) expected 200, got %d: %s", username, rec.Code, rec.Body.String())
	}
	var res struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	return res.Token
}

func TestCowsPedigreeNotesFlow(t *testing.T) {
	router, _ := setupTestServer(t)
	adminToken := loginAs(t, router, "admin", "adminpass123")

	// Create farmer, worker, and vet users.
	for _, u := range []map[string]string{
		{"username": "farmer1", "password": "password123", "full_name": "Γιώργος Κτηνοτρόφος", "role": "farmer"},
		{"username": "worker1", "password": "password123", "full_name": "Κώστας Εργάτης", "role": "worker"},
		{"username": "vet1", "password": "password123", "full_name": "Ελένη Κτηνίατρος", "role": "vet"},
	} {
		rec := doReq(t, router, http.MethodPost, "/api/v1/users", u, adminToken)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create user %s expected 201, got %d: %s", u["username"], rec.Code, rec.Body.String())
		}
	}

	farmerToken := loginAs(t, router, "farmer1", "password123")
	workerToken := loginAs(t, router, "worker1", "password123")
	vetToken := loginAs(t, router, "vet1", "password123")

	// 1. RBAC: worker & vet cannot create cows (403).
	cowBody := map[string]any{
		"ear_tag":    "GR-1001",
		"name":       "Αστέρω",
		"breed_code": 1,
		"birth_date": "2022-03-15",
		"sire_code":  "BULL-1",
		"sire_name":  "Δίας",
	}
	if r := doReq(t, router, http.MethodPost, "/api/v1/cows", cowBody, workerToken); r.Code != http.StatusForbidden {
		t.Fatalf("worker POST /cows expected 403, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPost, "/api/v1/cows", cowBody, vetToken); r.Code != http.StatusForbidden {
		t.Fatalf("vet POST /cows expected 403, got %d", r.Code)
	}

	// 2. Farmer creates cow -> 201.
	rec := doReq(t, router, http.MethodPost, "/api/v1/cows", cowBody, farmerToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("farmer POST /cows expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var cow1 struct {
		ID     int64  `json:"id"`
		EarTag string `json:"ear_tag"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&cow1); err != nil {
		t.Fatalf("decode cow1: %v", err)
	}
	if cow1.EarTag != "GR-1001" || cow1.Status != "active" {
		t.Fatalf("unexpected cow1: %+v", cow1)
	}

	// 3. Duplicate ear_tag -> 409 Conflict.
	if r := doReq(t, router, http.MethodPost, "/api/v1/cows", cowBody, farmerToken); r.Code != http.StatusConflict {
		t.Fatalf("duplicate ear_tag expected 409, got %d", r.Code)
	}

	// Create 2 more cows for search & pagination.
	for _, c := range []map[string]any{
		{"ear_tag": "GR-1002", "name": "Μπέλλα", "birth_date": "2021-05-10", "status": "dry"},
		{"ear_tag": "GR-2001", "name": "Λευκή", "birth_date": "2023-01-20", "status": "active"},
	} {
		if r := doReq(t, router, http.MethodPost, "/api/v1/cows", c, farmerToken); r.Code != http.StatusCreated {
			t.Fatalf("create extra cow expected 201, got %d", r.Code)
		}
	}

	// 4. Search & pagination.
	rec = doReq(t, router, http.MethodGet, "/api/v1/cows?search=αστέ&status=active&page=1&limit=10", nil, workerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("search cows expected 200, got %d", rec.Code)
	}
	var listRes struct {
		Items []struct {
			EarTag string `json:"ear_tag"`
		} `json:"items"`
		Total int `json:"total"`
		Page  int `json:"page"`
		Limit int `json:"limit"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&listRes); err != nil {
		t.Fatalf("decode listRes: %v", err)
	}
	if listRes.Total != 1 || len(listRes.Items) != 1 || listRes.Items[0].EarTag != "GR-1001" {
		t.Fatalf("unexpected search result: %+v", listRes)
	}

	// Pagination across status=all (3 cows, limit=2, page=2 -> 1 item).
	rec = doReq(t, router, http.MethodGet, "/api/v1/cows?status=all&page=2&limit=2", nil, vetToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("paginated cows expected 200, got %d", rec.Code)
	}
	if err := json.NewDecoder(rec.Body).Decode(&listRes); err != nil {
		t.Fatalf("decode page 2: %v", err)
	}
	if listRes.Total != 3 || len(listRes.Items) != 1 {
		t.Fatalf("unexpected page 2 result: %+v", listRes)
	}

	// 5. Update cow -> 200.
	rec = doReq(t, router, http.MethodPut, fmt.Sprintf("/api/v1/cows/%d", cow1.ID), map[string]any{
		"ear_tag":    "GR-1001",
		"name":       "Αστέρω Β",
		"breed_code": 2,
		"birth_date": "2022-03-15",
		"status":     "dry",
	}, farmerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /cows/{id} expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Upsert 2-generation pedigree -> 200 (worker gets 403).
	pedigreeBody := map[string]any{
		"items": []map[string]any{
			{"relation": "sire", "code": "BULL-1", "name": "Δίας", "breed_code": 1, "birth_date": "2018-01-10", "genetic_index": 125.5},
			{"relation": "paternal_grandsire", "code": "BULL-0", "name": "Κρόνος", "genetic_index": 110.0},
			{"relation": "dam", "code": "GR-0500", "name": "Ρόζα", "birth_date": "2019-06-20", "genetic_index": 98.2},
		},
	}
	if r := doReq(t, router, http.MethodPut, fmt.Sprintf("/api/v1/cows/%d/pedigree", cow1.ID), pedigreeBody, workerToken); r.Code != http.StatusForbidden {
		t.Fatalf("worker PUT /pedigree expected 403, got %d", r.Code)
	}
	rec = doReq(t, router, http.MethodPut, fmt.Sprintf("/api/v1/cows/%d/pedigree", cow1.ID), pedigreeBody, farmerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("farmer PUT /pedigree expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 7. Worker & vet can add notes -> 201.
	rec = doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/notes", cow1.ID), map[string]any{
		"content":   "Έλεγχος οπλών",
		"note_date": "2026-12-10",
	}, workerToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("worker POST /notes expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/notes", cow1.ID), map[string]any{
		"content":   "Καλή γενική κατάσταση",
		"note_date": "2026-12-19",
	}, vetToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("vet POST /notes expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	// 8. GET /api/v1/cows/{id} returns cow, pedigree (3), notes (2, newest first with author_name).
	rec = doReq(t, router, http.MethodGet, fmt.Sprintf("/api/v1/cows/%d", cow1.ID), nil, workerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /cows/{id} expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var detail struct {
		Cow struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"cow"`
		Pedigree []struct {
			Relation string `json:"relation"`
		} `json:"pedigree"`
		Notes []struct {
			Content    string `json:"content"`
			AuthorName string `json:"author_name"`
		} `json:"notes"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("decode cow detail: %v", err)
	}
	if detail.Cow.Name != "Αστέρω Β" || detail.Cow.Status != "dry" {
		t.Fatalf("unexpected cow detail: %+v", detail.Cow)
	}
	if len(detail.Pedigree) != 3 {
		t.Fatalf("expected 3 pedigree entries, got %d", len(detail.Pedigree))
	}
	if len(detail.Notes) != 2 || detail.Notes[0].AuthorName != "Ελένη Κτηνίατρος" || detail.Notes[1].AuthorName != "Κώστας Εργάτης" {
		t.Fatalf("unexpected notes order or author_name: %+v", detail.Notes)
	}

	// 9. Archive RBAC & idempotency.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/archive", cow1.ID), nil, workerToken); r.Code != http.StatusForbidden {
		t.Fatalf("worker archive expected 403, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/archive", cow1.ID), nil, vetToken); r.Code != http.StatusForbidden {
		t.Fatalf("vet archive expected 403, got %d", r.Code)
	}
	rec = doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/archive", cow1.ID), nil, farmerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("farmer archive expected 200, got %d", rec.Code)
	}
	var archived struct {
		Status     string  `json:"status"`
		ArchivedAt *string `json:"archived_at"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&archived)
	if archived.Status != "archived" || archived.ArchivedAt == nil {
		t.Fatalf("expected archived status and archived_at, got %+v", archived)
	}
}

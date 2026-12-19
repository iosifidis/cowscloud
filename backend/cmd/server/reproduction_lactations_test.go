package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestReproductionAndLactationsFlow(t *testing.T) {
	router, _ := setupTestServer(t)
	adminToken := loginAs(t, router, "admin", "adminpass123")

	// Create farmer, worker, and vet users.
	for _, u := range []map[string]string{
		{"username": "farmer_r", "password": "password123", "full_name": "Γιώργος", "role": "farmer"},
		{"username": "worker_r", "password": "password123", "full_name": "Κώστας", "role": "worker"},
		{"username": "vet_r", "password": "password123", "full_name": "Ελένη", "role": "vet"},
	} {
		if r := doReq(t, router, http.MethodPost, "/api/v1/users", u, adminToken); r.Code != http.StatusCreated {
			t.Fatalf("create user %s failed: %d", u["username"], r.Code)
		}
	}

	farmerToken := loginAs(t, router, "farmer_r", "password123")
	workerToken := loginAs(t, router, "worker_r", "password123")
	vetToken := loginAs(t, router, "vet_r", "password123")

	// Create cow born 2021-01-10.
	rec := doReq(t, router, http.MethodPost, "/api/v1/cows", map[string]any{
		"ear_tag":    "GR-3001",
		"name":       "Μαργαρίτα",
		"birth_date": "2021-01-10",
	}, farmerToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create cow expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var cow struct {
		ID int64 `json:"id"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&cow)

	// 1. Calvings: vet gets 403, calving_date < birth_date gets 400.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/calvings", cow.ID), map[string]any{
		"cycle_number": 1,
		"calving_date": "2023-02-01",
	}, vetToken); r.Code != http.StatusForbidden {
		t.Fatalf("vet POST /calvings expected 403, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/calvings", cow.ID), map[string]any{
		"cycle_number": 1,
		"calving_date": "2020-12-31",
	}, workerToken); r.Code != http.StatusBadRequest {
		t.Fatalf("calving_date < birth_date expected 400, got %d", r.Code)
	}

	// Valid calving cycle 1 -> 201.
	rec = doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/calvings", cow.ID), map[string]any{
		"cycle_number":       1,
		"calving_date":       "2023-02-15",
		"multiplicity":       1,
		"female_calf_1_code": "GR-3001-F1",
	}, workerToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /calvings expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	// Duplicate cycle_number -> 409 Conflict.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/calvings", cow.ID), map[string]any{
		"cycle_number": 1,
		"calving_date": "2023-02-16",
	}, workerToken); r.Code != http.StatusConflict {
		t.Fatalf("duplicate calving cycle expected 409, got %d", r.Code)
	}

	// Calving cycle 2 before cycle 1 -> 400.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/calvings", cow.ID), map[string]any{
		"cycle_number": 2,
		"calving_date": "2023-02-01",
	}, workerToken); r.Code != http.StatusBadRequest {
		t.Fatalf("calving cycle 2 before cycle 1 expected 400, got %d", r.Code)
	}

	// 2. Inseminations: cycle 2 AI before cycle 1 calving -> 400.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/inseminations", cow.ID), map[string]any{
		"cycle_number": 2,
		"ai_date":      "2023-02-10",
		"bull_code":    "BULL-9",
	}, workerToken); r.Code != http.StatusBadRequest {
		t.Fatalf("AI before previous calving expected 400, got %d", r.Code)
	}

	// Valid AI for cycle 2 (and one earlier AI for cycle 1 to test sorting).
	rec = doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/inseminations", cow.ID), map[string]any{
		"cycle_number": 2,
		"ai_date":      "2023-04-20",
		"bull_code":    "BULL-9",
		"bull_name":    "Ερμής",
	}, workerToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /inseminations expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var ai2 struct {
		ID              int64  `json:"id"`
		PregnancyResult string `json:"pregnancy_result"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&ai2)
	if ai2.PregnancyResult != "pending" {
		t.Fatalf("expected default pregnancy_result=pending, got %q", ai2.PregnancyResult)
	}

	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/inseminations", cow.ID), map[string]any{
		"cycle_number":     1,
		"ai_date":          "2022-05-20",
		"pregnancy_result": "confirmed",
	}, workerToken); r.Code != http.StatusCreated {
		t.Fatalf("POST /inseminations cycle 1 expected 201, got %d", r.Code)
	}

	// Vet updates pregnancy_result on ai2 -> 200.
	rec = doReq(t, router, http.MethodPut, fmt.Sprintf("/api/v1/inseminations/%d", ai2.ID), map[string]any{
		"pregnancy_result": "confirmed",
	}, vetToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("vet PUT /inseminations/{id} expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Lactations: validation & upsert.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/lactations", cow.ID), map[string]any{
		"lactation_number": 1,
		"milk_305_kg":      -10,
	}, workerToken); r.Code != http.StatusBadRequest {
		t.Fatalf("negative milk expected 400, got %d", r.Code)
	}
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/lactations", cow.ID), map[string]any{
		"lactation_number": 1,
		"fat_305_pct":      105,
	}, workerToken); r.Code != http.StatusBadRequest {
		t.Fatalf("fat_305_pct > 100 expected 400, got %d", r.Code)
	}

	// Insert lactation 1 (305d), then upsert with actuals.
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/lactations", cow.ID), map[string]any{
		"lactation_number": 1,
		"milk_305_kg":      8500.5,
		"fat_305_pct":      3.8,
	}, workerToken); r.Code != http.StatusOK {
		t.Fatalf("POST /lactations expected 200, got %d: %s", r.Code, r.Body.String())
	}
	if r := doReq(t, router, http.MethodPost, fmt.Sprintf("/api/v1/cows/%d/lactations", cow.ID), map[string]any{
		"lactation_number": 1,
		"milk_305_kg":      8500.5,
		"fat_305_pct":      3.8,
		"actual_days":      318,
		"actual_milk_kg":   8920.0,
	}, farmerToken); r.Code != http.StatusOK {
		t.Fatalf("upsert /lactations expected 200, got %d", r.Code)
	}

	// 4. Verify GET /api/v1/cows/{id} returns sorted calvings, inseminations, and lactations.
	rec = doReq(t, router, http.MethodGet, fmt.Sprintf("/api/v1/cows/%d", cow.ID), nil, vetToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /cows/{id} expected 200, got %d", rec.Code)
	}
	var detail struct {
		Calvings []struct {
			CycleNumber int `json:"cycle_number"`
		} `json:"calvings"`
		Inseminations []struct {
			CycleNumber     int    `json:"cycle_number"`
			PregnancyResult string `json:"pregnancy_result"`
		} `json:"inseminations"`
		Lactations []struct {
			LactationNumber int      `json:"lactation_number"`
			ActualDays      *int     `json:"actual_days"`
			ActualMilkKg    *float64 `json:"actual_milk_kg"`
		} `json:"lactations"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("decode cow detail: %v", err)
	}
	if len(detail.Calvings) != 1 || detail.Calvings[0].CycleNumber != 1 {
		t.Fatalf("unexpected calvings: %+v", detail.Calvings)
	}
	if len(detail.Inseminations) != 2 || detail.Inseminations[0].CycleNumber != 1 || detail.Inseminations[1].CycleNumber != 2 || detail.Inseminations[1].PregnancyResult != "confirmed" {
		t.Fatalf("unexpected inseminations: %+v", detail.Inseminations)
	}
	if len(detail.Lactations) != 1 || detail.Lactations[0].ActualDays == nil || *detail.Lactations[0].ActualDays != 318 {
		t.Fatalf("unexpected lactations: %+v", detail.Lactations)
	}
}

package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

// LactationsHandler manages cow lactation production records.
type LactationsHandler struct {
	DB *sql.DB
}

// Lactation represents a row in the lactations table.
type Lactation struct {
	ID               int64    `json:"id"`
	CowID            int64    `json:"cow_id"`
	LactationNumber  int      `json:"lactation_number"`
	Milk305Kg        *float64 `json:"milk_305_kg"`
	Fat305Kg         *float64 `json:"fat_305_kg"`
	Fat305Pct        *float64 `json:"fat_305_pct"`
	Protein305Kg     *float64 `json:"protein_305_kg"`
	Protein305Pct    *float64 `json:"protein_305_pct"`
	ActualDays       *int     `json:"actual_days"`
	ActualMilkKg     *float64 `json:"actual_milk_kg"`
	ActualFatKg      *float64 `json:"actual_fat_kg"`
	ActualFatPct     *float64 `json:"actual_fat_pct"`
	ActualProteinKg  *float64 `json:"actual_protein_kg"`
	ActualProteinPct *float64 `json:"actual_protein_pct"`
}

type upsertLactationRequest struct {
	LactationNumber  int      `json:"lactation_number"`
	Milk305Kg        *float64 `json:"milk_305_kg"`
	Fat305Kg         *float64 `json:"fat_305_kg"`
	Fat305Pct        *float64 `json:"fat_305_pct"`
	Protein305Kg     *float64 `json:"protein_305_kg"`
	Protein305Pct    *float64 `json:"protein_305_pct"`
	ActualDays       *int     `json:"actual_days"`
	ActualMilkKg     *float64 `json:"actual_milk_kg"`
	ActualFatKg      *float64 `json:"actual_fat_kg"`
	ActualFatPct     *float64 `json:"actual_fat_pct"`
	ActualProteinKg  *float64 `json:"actual_protein_kg"`
	ActualProteinPct *float64 `json:"actual_protein_pct"`
}

// Upsert creates or updates a lactation period for a cow.
func (h *LactationsHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	cowID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό ζώου")
		return
	}

	var exists int64
	if err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM cows WHERE id = ?`, cowID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "το ζώο δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης ζώου")
		return
	}

	var req upsertLactationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	if req.LactationNumber < 1 {
		writeError(w, http.StatusBadRequest, "ο αριθμός γαλακτικής περιόδου πρέπει να είναι >= 1")
		return
	}

	if err := validateLactationNumbers(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	stmt := `INSERT INTO lactations (
			cow_id, lactation_number,
			milk_305_kg, fat_305_kg, fat_305_pct, protein_305_kg, protein_305_pct,
			actual_days, actual_milk_kg, actual_fat_kg, actual_fat_pct, actual_protein_kg, actual_protein_pct
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(cow_id, lactation_number) DO UPDATE SET
			milk_305_kg = excluded.milk_305_kg,
			fat_305_kg = excluded.fat_305_kg,
			fat_305_pct = excluded.fat_305_pct,
			protein_305_kg = excluded.protein_305_kg,
			protein_305_pct = excluded.protein_305_pct,
			actual_days = excluded.actual_days,
			actual_milk_kg = excluded.actual_milk_kg,
			actual_fat_kg = excluded.actual_fat_kg,
			actual_fat_pct = excluded.actual_fat_pct,
			actual_protein_kg = excluded.actual_protein_kg,
			actual_protein_pct = excluded.actual_protein_pct`

	if _, err := h.DB.ExecContext(
		r.Context(),
		stmt,
		cowID, req.LactationNumber,
		req.Milk305Kg, req.Fat305Kg, req.Fat305Pct, req.Protein305Kg, req.Protein305Pct,
		req.ActualDays, req.ActualMilkKg, req.ActualFatKg, req.ActualFatPct, req.ActualProteinKg, req.ActualProteinPct,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα αποθήκευσης γαλακτικής περιόδου")
		return
	}

	var item Lactation
	err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT id, cow_id, lactation_number, milk_305_kg, fat_305_kg, fat_305_pct, protein_305_kg, protein_305_pct,
		        actual_days, actual_milk_kg, actual_fat_kg, actual_fat_pct, actual_protein_kg, actual_protein_pct
		 FROM lactations WHERE cow_id = ? AND lactation_number = ?`,
		cowID, req.LactationNumber,
	).Scan(
		&item.ID, &item.CowID, &item.LactationNumber,
		&item.Milk305Kg, &item.Fat305Kg, &item.Fat305Pct, &item.Protein305Kg, &item.Protein305Pct,
		&item.ActualDays, &item.ActualMilkKg, &item.ActualFatKg, &item.ActualFatPct, &item.ActualProteinKg, &item.ActualProteinPct,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης γαλακτικής περιόδου")
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func validateLactationNumbers(req upsertLactationRequest) error {
	if req.ActualDays != nil && *req.ActualDays < 0 {
		return errors.New("οι πραγματικές ημέρες δεν μπορούν να είναι αρνητικές")
	}
	nonNeg := []*float64{
		req.Milk305Kg, req.Fat305Kg, req.Protein305Kg,
		req.ActualMilkKg, req.ActualFatKg, req.ActualProteinKg,
	}
	for _, v := range nonNeg {
		if v != nil && *v < 0 {
			return errors.New("οι ποσότητες γάλακτος, λίπους και πρωτεΐνης πρέπει να είναι >= 0")
		}
	}
	pcts := []*float64{
		req.Fat305Pct, req.Protein305Pct,
		req.ActualFatPct, req.ActualProteinPct,
	}
	for _, p := range pcts {
		if p != nil && (*p < 0 || *p > 100) {
			return errors.New("τα ποσοστά (%) πρέπει να είναι μεταξύ 0 και 100")
		}
	}
	return nil
}

func fetchLactationsForCow(ctx context.Context, conn *sql.DB, cowID int64) ([]Lactation, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT id, cow_id, lactation_number, milk_305_kg, fat_305_kg, fat_305_pct, protein_305_kg, protein_305_pct,
		        actual_days, actual_milk_kg, actual_fat_kg, actual_fat_pct, actual_protein_kg, actual_protein_pct
		 FROM lactations WHERE cow_id = ? ORDER BY lactation_number ASC`,
		cowID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Lactation, 0)
	for rows.Next() {
		var item Lactation
		if err := rows.Scan(
			&item.ID, &item.CowID, &item.LactationNumber,
			&item.Milk305Kg, &item.Fat305Kg, &item.Fat305Pct, &item.Protein305Kg, &item.Protein305Pct,
			&item.ActualDays, &item.ActualMilkKg, &item.ActualFatKg, &item.ActualFatPct, &item.ActualProteinKg, &item.ActualProteinPct,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

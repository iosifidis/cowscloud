package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

// CalvingsHandler manages cow calving events.
type CalvingsHandler struct {
	DB *sql.DB
}

// Calving represents a row in the calvings table.
type Calving struct {
	ID              int64   `json:"id"`
	CowID           int64   `json:"cow_id"`
	CycleNumber     int     `json:"cycle_number"`
	CalvingDate     string  `json:"calving_date"`
	Multiplicity    int     `json:"multiplicity"`
	MaleCalf1Code   *string `json:"male_calf_1_code"`
	MaleCalf2Code   *string `json:"male_calf_2_code"`
	FemaleCalf1Code *string `json:"female_calf_1_code"`
	FemaleCalf2Code *string `json:"female_calf_2_code"`
	CreatedAt       string  `json:"created_at"`
}

type createCalvingRequest struct {
	CycleNumber     int     `json:"cycle_number"`
	CalvingDate     string  `json:"calving_date"`
	Multiplicity    *int    `json:"multiplicity"`
	MaleCalf1Code   *string `json:"male_calf_1_code"`
	MaleCalf2Code   *string `json:"male_calf_2_code"`
	FemaleCalf1Code *string `json:"female_calf_1_code"`
	FemaleCalf2Code *string `json:"female_calf_2_code"`
}

// Create inserts a new calving event for a cow with chronological validation.
func (h *CalvingsHandler) Create(w http.ResponseWriter, r *http.Request) {
	cowID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό ζώου")
		return
	}

	var birthDate string
	if err := h.DB.QueryRowContext(r.Context(), `SELECT birth_date FROM cows WHERE id = ?`, cowID).Scan(&birthDate); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "το ζώο δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης ζώου")
		return
	}

	var req createCalvingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.CalvingDate = strings.TrimSpace(req.CalvingDate)
	if req.CycleNumber < 1 {
		writeError(w, http.StatusBadRequest, "ο αριθμός τοκετού (cycle_number) πρέπει να είναι >= 1")
		return
	}
	if !isValidISODate(req.CalvingDate) {
		writeError(w, http.StatusBadRequest, "η ημερομηνία τοκετού πρέπει να είναι σε μορφή YYYY-MM-DD")
		return
	}
	if req.CalvingDate < birthDate {
		writeError(w, http.StatusBadRequest, "η ημερομηνία τοκετού δεν μπορεί να είναι πριν από την ημερομηνία γέννησης του ζώου")
		return
	}

	multiplicity := 1
	if req.Multiplicity != nil {
		if *req.Multiplicity < 1 {
			writeError(w, http.StatusBadRequest, "η πολυδυμία πρέπει να είναι >= 1")
			return
		}
		multiplicity = *req.Multiplicity
	}

	var prevDate sql.NullString
	if err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT MAX(calving_date) FROM calvings WHERE cow_id = ? AND cycle_number < ?`,
		cowID, req.CycleNumber,
	).Scan(&prevDate); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου προηγούμενων τοκετών")
		return
	}
	if prevDate.Valid && req.CalvingDate < prevDate.String {
		writeError(w, http.StatusBadRequest, "η ημερομηνία τοκετού δεν μπορεί να είναι πριν από προηγούμενο τοκετό")
		return
	}

	var nextDate sql.NullString
	if err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT MIN(calving_date) FROM calvings WHERE cow_id = ? AND cycle_number > ?`,
		cowID, req.CycleNumber,
	).Scan(&nextDate); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου επόμενων τοκετών")
		return
	}
	if nextDate.Valid && req.CalvingDate > nextDate.String {
		writeError(w, http.StatusBadRequest, "η ημερομηνία τοκετού δεν μπορεί να είναι μετά από επόμενο τοκετό")
		return
	}

	var existingID int64
	err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT id FROM calvings WHERE cow_id = ? AND cycle_number = ?`,
		cowID, req.CycleNumber,
	).Scan(&existingID)
	if err == nil {
		writeError(w, http.StatusConflict, "υπάρχει ήδη καταχωρημένος τοκετός για αυτόν τον κύκλο")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου τοκετού")
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		`INSERT INTO calvings (cow_id, cycle_number, calving_date, multiplicity, male_calf_1_code, male_calf_2_code, female_calf_1_code, female_calf_2_code)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		cowID, req.CycleNumber, req.CalvingDate, multiplicity,
		req.MaleCalf1Code, req.MaleCalf2Code, req.FemaleCalf1Code, req.FemaleCalf2Code,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "υπάρχει ήδη καταχωρημένος τοκετός για αυτόν τον κύκλο")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα καταχώρησης τοκετού")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης τοκετού")
		return
	}

	var c Calving
	err = h.DB.QueryRowContext(
		r.Context(),
		`SELECT id, cow_id, cycle_number, calving_date, multiplicity, male_calf_1_code, male_calf_2_code, female_calf_1_code, female_calf_2_code, created_at
		 FROM calvings WHERE id = ?`,
		id,
	).Scan(&c.ID, &c.CowID, &c.CycleNumber, &c.CalvingDate, &c.Multiplicity, &c.MaleCalf1Code, &c.MaleCalf2Code, &c.FemaleCalf1Code, &c.FemaleCalf2Code, &c.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης τοκετού")
		return
	}

	writeJSON(w, http.StatusCreated, c)
}

func fetchCalvingsForCow(ctx context.Context, conn *sql.DB, cowID int64) ([]Calving, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT id, cow_id, cycle_number, calving_date, multiplicity, male_calf_1_code, male_calf_2_code, female_calf_1_code, female_calf_2_code, created_at
		 FROM calvings WHERE cow_id = ? ORDER BY cycle_number ASC`,
		cowID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Calving, 0)
	for rows.Next() {
		var c Calving
		if err := rows.Scan(&c.ID, &c.CowID, &c.CycleNumber, &c.CalvingDate, &c.Multiplicity, &c.MaleCalf1Code, &c.MaleCalf2Code, &c.FemaleCalf1Code, &c.FemaleCalf2Code, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

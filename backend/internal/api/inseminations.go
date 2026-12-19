package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"cowscloud/backend/internal/auth"
)

// InseminationsHandler manages artificial insemination (AI) events.
type InseminationsHandler struct {
	DB *sql.DB
}

// Insemination represents a row in the inseminations table.
type Insemination struct {
	ID              int64   `json:"id"`
	CowID           int64   `json:"cow_id"`
	CycleNumber     int     `json:"cycle_number"`
	AIDate          string  `json:"ai_date"`
	BullCode        *string `json:"bull_code"`
	BullName        *string `json:"bull_name"`
	PregnancyResult string  `json:"pregnancy_result"`
	RecordedBy      *int64  `json:"recorded_by"`
	CreatedAt       string  `json:"created_at"`
}

type createInseminationRequest struct {
	CycleNumber     int     `json:"cycle_number"`
	AIDate          string  `json:"ai_date"`
	BullCode        *string `json:"bull_code"`
	BullName        *string `json:"bull_name"`
	PregnancyResult string  `json:"pregnancy_result"`
}

type updateInseminationRequest struct {
	AIDate          *string `json:"ai_date"`
	BullCode        *string `json:"bull_code"`
	BullName        *string `json:"bull_name"`
	PregnancyResult *string `json:"pregnancy_result"`
}

var validPregnancyResults = map[string]bool{
	"pending":   true,
	"confirmed": true,
	"negative":  true,
}

// Create records a new insemination for a cow with chronological validation.
func (h *InseminationsHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req createInseminationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.AIDate = strings.TrimSpace(req.AIDate)
	req.PregnancyResult = strings.TrimSpace(req.PregnancyResult)
	if req.PregnancyResult == "" {
		req.PregnancyResult = "pending"
	}

	if req.CycleNumber < 1 {
		writeError(w, http.StatusBadRequest, "ο αριθμός κύκλου (cycle_number) πρέπει να είναι >= 1")
		return
	}
	if !isValidISODate(req.AIDate) {
		writeError(w, http.StatusBadRequest, "η ημερομηνία Τ.Σ. πρέπει να είναι σε μορφή YYYY-MM-DD")
		return
	}
	if !validPregnancyResults[req.PregnancyResult] {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αποτέλεσμα εγκυμοσύνης")
		return
	}

	if err := h.validateAIChronology(r.Context(), cowID, req.CycleNumber, req.AIDate, birthDate); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "μη εξουσιοδοτημένη πρόσβαση")
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		`INSERT INTO inseminations (cow_id, cycle_number, ai_date, bull_code, bull_name, pregnancy_result, recorded_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		cowID, req.CycleNumber, req.AIDate, req.BullCode, req.BullName, req.PregnancyResult, user.ID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα καταχώρησης Τ.Σ.")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης Τ.Σ.")
		return
	}

	item, err := h.getByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης Τ.Σ.")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// Update modifies an existing insemination (e.g. pregnancy result or date).
func (h *InseminationsHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό Τ.Σ.")
		return
	}

	existing, err := h.getByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "η Τ.Σ. δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης Τ.Σ.")
		return
	}

	var req updateInseminationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	aiDate := existing.AIDate
	if req.AIDate != nil && strings.TrimSpace(*req.AIDate) != "" {
		aiDate = strings.TrimSpace(*req.AIDate)
		if !isValidISODate(aiDate) {
			writeError(w, http.StatusBadRequest, "η ημερομηνία Τ.Σ. πρέπει να είναι σε μορφή YYYY-MM-DD")
			return
		}
		var birthDate string
		if err := h.DB.QueryRowContext(r.Context(), `SELECT birth_date FROM cows WHERE id = ?`, existing.CowID).Scan(&birthDate); err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου ζώου")
			return
		}
		if err := h.validateAIChronology(r.Context(), existing.CowID, existing.CycleNumber, aiDate, birthDate); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	bullCode := existing.BullCode
	if req.BullCode != nil {
		bullCode = req.BullCode
	}
	bullName := existing.BullName
	if req.BullName != nil {
		bullName = req.BullName
	}

	pregResult := existing.PregnancyResult
	if req.PregnancyResult != nil && strings.TrimSpace(*req.PregnancyResult) != "" {
		pregResult = strings.TrimSpace(*req.PregnancyResult)
		if !validPregnancyResults[pregResult] {
			writeError(w, http.StatusBadRequest, "μη έγκυρο αποτέλεσμα εγκυμοσύνης")
			return
		}
	}

	if _, err := h.DB.ExecContext(
		r.Context(),
		`UPDATE inseminations SET ai_date = ?, bull_code = ?, bull_name = ?, pregnancy_result = ? WHERE id = ?`,
		aiDate, bullCode, bullName, pregResult, id,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ενημέρωσης Τ.Σ.")
		return
	}

	updated, err := h.getByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης Τ.Σ.")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *InseminationsHandler) validateAIChronology(ctx context.Context, cowID int64, cycleNumber int, aiDate, birthDate string) error {
	if aiDate < birthDate {
		return errors.New("η ημερομηνία Τ.Σ. δεν μπορεί να είναι πριν από την ημερομηνία γέννησης του ζώου")
	}
	if cycleNumber > 1 {
		var prevCalvingDate string
		err := h.DB.QueryRowContext(
			ctx,
			`SELECT calving_date FROM calvings WHERE cow_id = ? AND cycle_number = ?`,
			cowID, cycleNumber-1,
		).Scan(&prevCalvingDate)
		if err == nil && aiDate < prevCalvingDate {
			return errors.New("η ημερομηνία Τ.Σ. δεν μπορεί να είναι πριν από τον προηγούμενο τοκετό")
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return errors.New("σφάλμα ελέγχου προηγούμενου τοκετού")
		}
	}
	return nil
}

func (h *InseminationsHandler) getByID(ctx context.Context, id int64) (Insemination, error) {
	var item Insemination
	err := h.DB.QueryRowContext(
		ctx,
		`SELECT id, cow_id, cycle_number, ai_date, bull_code, bull_name, pregnancy_result, recorded_by, created_at
		 FROM inseminations WHERE id = ?`,
		id,
	).Scan(&item.ID, &item.CowID, &item.CycleNumber, &item.AIDate, &item.BullCode, &item.BullName, &item.PregnancyResult, &item.RecordedBy, &item.CreatedAt)
	return item, err
}

func fetchInseminationsForCow(ctx context.Context, conn *sql.DB, cowID int64) ([]Insemination, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT id, cow_id, cycle_number, ai_date, bull_code, bull_name, pregnancy_result, recorded_by, created_at
		 FROM inseminations WHERE cow_id = ? ORDER BY cycle_number ASC, ai_date ASC, id ASC`,
		cowID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Insemination, 0)
	for rows.Next() {
		var item Insemination
		if err := rows.Scan(&item.ID, &item.CowID, &item.CycleNumber, &item.AIDate, &item.BullCode, &item.BullName, &item.PregnancyResult, &item.RecordedBy, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

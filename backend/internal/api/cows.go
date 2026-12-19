package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// CowsHandler manages cow CRUD, search, and archiving endpoints.
type CowsHandler struct {
	DB *sql.DB
}

// Cow represents a row in the cows table.
type Cow struct {
	ID         int64   `json:"id"`
	EarTag     string  `json:"ear_tag"`
	Name       *string `json:"name"`
	BreedCode  *int    `json:"breed_code"`
	BirthDate  string  `json:"birth_date"`
	Status     string  `json:"status"`
	SireCode   *string `json:"sire_code"`
	SireName   *string `json:"sire_name"`
	DamCode    *string `json:"dam_code"`
	DamName    *string `json:"dam_name"`
	ArchivedAt *string `json:"archived_at"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

type cowPayload struct {
	EarTag    string  `json:"ear_tag"`
	Name      *string `json:"name"`
	BreedCode *int    `json:"breed_code"`
	BirthDate string  `json:"birth_date"`
	Status    string  `json:"status"`
	SireCode  *string `json:"sire_code"`
	SireName  *string `json:"sire_name"`
	DamCode   *string `json:"dam_code"`
	DamName   *string `json:"dam_name"`
}

// List returns paginated cows filtered by search query and status.
func (h *CowsHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("search"))
	status := strings.TrimSpace(q.Get("status"))
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "dry" && status != "archived" && status != "all" {
		writeError(w, http.StatusBadRequest, "μη έγκυρο φίλτρο κατάστασης")
		return
	}

	page := 1
	if pStr := q.Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			page = p
		}
	}

	limit := 25
	if lStr := q.Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limit = l
		}
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)

	if status != "all" {
		conditions = append(conditions, "status = ?")
		args = append(args, status)
	}
	if search != "" {
		conditions = append(conditions, "(ulower(ear_tag) LIKE ulower(?) OR ulower(COALESCE(name, '')) LIKE ulower(?))")
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM cows" + whereClause
	if err := h.DB.QueryRowContext(r.Context(), countQuery, args...).Scan(&total); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα καταμέτρησης ζώων")
		return
	}

	listQuery := `SELECT id, ear_tag, name, breed_code, birth_date, status, sire_code, sire_name, dam_code, dam_name, archived_at, created_at, updated_at
		FROM cows` + whereClause + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), limit, offset)

	rows, err := h.DB.QueryContext(r.Context(), listQuery, listArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης ζώων")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]Cow, 0)
	for rows.Next() {
		c, err := scanCow(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα επεξεργασίας ζώων")
			return
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης ζώων")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// Create inserts a new cow record.
func (h *CowsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req cowPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.EarTag = strings.TrimSpace(req.EarTag)
	req.BirthDate = strings.TrimSpace(req.BirthDate)
	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		req.Status = "active"
	}

	if req.EarTag == "" {
		writeError(w, http.StatusBadRequest, "το ενώτιο (ear_tag) είναι υποχρεωτικό")
		return
	}
	if !isValidISODate(req.BirthDate) {
		writeError(w, http.StatusBadRequest, "η ημερομηνία γέννησης πρέπει να είναι σε μορφή YYYY-MM-DD")
		return
	}
	if req.Status != "active" && req.Status != "dry" {
		writeError(w, http.StatusBadRequest, "η κατάσταση κατά την καταχώρηση πρέπει να είναι active ή dry")
		return
	}

	var existingID int64
	err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM cows WHERE ear_tag = ?`, req.EarTag).Scan(&existingID)
	if err == nil {
		writeError(w, http.StatusConflict, "υπάρχει ήδη ζώο με αυτό το ενώτιο")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου ενωτίου")
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		`INSERT INTO cows (ear_tag, name, breed_code, birth_date, status, sire_code, sire_name, dam_code, dam_name)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.EarTag, req.Name, req.BreedCode, req.BirthDate, req.Status, req.SireCode, req.SireName, req.DamCode, req.DamName,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "υπάρχει ήδη ζώο με αυτό το ενώτιο")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα καταχώρησης ζώου")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης ζώου")
		return
	}

	cow, err := h.getCowByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης ζώου")
		return
	}
	writeJSON(w, http.StatusCreated, cow)
}

// Get returns the full cow detail including pedigree and notes.
func (h *CowsHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό ζώου")
		return
	}

	cow, err := h.getCowByID(r, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "το ζώο δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης ζώου")
		return
	}

	pedigree, err := fetchPedigreeForCow(r.Context(), h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης γενεαλογίας")
		return
	}

	calvings, err := fetchCalvingsForCow(r.Context(), h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης τοκετών")
		return
	}

	inseminations, err := fetchInseminationsForCow(r.Context(), h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης Τ.Σ.")
		return
	}

	lactations, err := fetchLactationsForCow(r.Context(), h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης γαλακτικών περιόδων")
		return
	}

	notes, err := fetchNotesForCow(r.Context(), h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης παρατηρήσεων")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"cow":           cow,
		"pedigree":      pedigree,
		"calvings":      calvings,
		"inseminations": inseminations,
		"lactations":    lactations,
		"notes":         notes,
	})
}

// Update modifies an existing cow's details.
func (h *CowsHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό ζώου")
		return
	}

	existing, err := h.getCowByID(r, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "το ζώο δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης ζώου")
		return
	}

	var req cowPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.EarTag = strings.TrimSpace(req.EarTag)
	req.BirthDate = strings.TrimSpace(req.BirthDate)
	req.Status = strings.TrimSpace(req.Status)
	if req.Status == "" {
		req.Status = existing.Status
	}

	if req.EarTag == "" {
		writeError(w, http.StatusBadRequest, "το ενώτιο (ear_tag) είναι υποχρεωτικό")
		return
	}
	if !isValidISODate(req.BirthDate) {
		writeError(w, http.StatusBadRequest, "η ημερομηνία γέννησης πρέπει να είναι σε μορφή YYYY-MM-DD")
		return
	}
	if req.Status != "active" && req.Status != "dry" && req.Status != "archived" {
		writeError(w, http.StatusBadRequest, "μη έγκυρη κατάσταση ζώου")
		return
	}

	var conflictID int64
	err = h.DB.QueryRowContext(
		r.Context(),
		`SELECT id FROM cows WHERE ear_tag = ? AND id != ?`,
		req.EarTag, id,
	).Scan(&conflictID)
	if err == nil {
		writeError(w, http.StatusConflict, "υπάρχει ήδη άλλο ζώο με αυτό το ενώτιο")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου ενωτίου")
		return
	}

	_, err = h.DB.ExecContext(
		r.Context(),
		`UPDATE cows
		 SET ear_tag = ?, name = ?, breed_code = ?, birth_date = ?, status = ?,
		     sire_code = ?, sire_name = ?, dam_code = ?, dam_name = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		req.EarTag, req.Name, req.BreedCode, req.BirthDate, req.Status,
		req.SireCode, req.SireName, req.DamCode, req.DamName, id,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "υπάρχει ήδη άλλο ζώο με αυτό το ενώτιο")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα ενημέρωσης ζώου")
		return
	}

	updated, err := h.getCowByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης ζώου")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Archive soft-archives a cow idempotently.
func (h *CowsHandler) Archive(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό ζώου")
		return
	}

	if _, err := h.getCowByID(r, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "το ζώο δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης ζώου")
		return
	}

	_, err := h.DB.ExecContext(
		r.Context(),
		`UPDATE cows
		 SET status = 'archived',
		     archived_at = COALESCE(archived_at, CURRENT_TIMESTAMP),
		     updated_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα αρχειοθέτησης ζώου")
		return
	}

	updated, err := h.getCowByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης ζώου")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCow(s rowScanner) (Cow, error) {
	var c Cow
	err := s.Scan(
		&c.ID, &c.EarTag, &c.Name, &c.BreedCode, &c.BirthDate, &c.Status,
		&c.SireCode, &c.SireName, &c.DamCode, &c.DamName,
		&c.ArchivedAt, &c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

func (h *CowsHandler) getCowByID(r *http.Request, id int64) (Cow, error) {
	row := h.DB.QueryRowContext(
		r.Context(),
		`SELECT id, ear_tag, name, breed_code, birth_date, status, sire_code, sire_name, dam_code, dam_name, archived_at, created_at, updated_at
		 FROM cows WHERE id = ?`,
		id,
	)
	return scanCow(row)
}

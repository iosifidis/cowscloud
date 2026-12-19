package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

// PedigreeHandler manages 2-generation pedigree endpoints.
type PedigreeHandler struct {
	DB *sql.DB
}

// PedigreeEntry represents a single ancestor record for a cow.
type PedigreeEntry struct {
	ID           int64    `json:"id"`
	CowID        int64    `json:"cow_id"`
	Relation     string   `json:"relation"`
	Code         *string  `json:"code"`
	Name         *string  `json:"name"`
	BreedCode    *int     `json:"breed_code"`
	BirthDate    *string  `json:"birth_date"`
	GeneticIndex *float64 `json:"genetic_index"`
}

type pedigreeItemInput struct {
	Relation     string   `json:"relation"`
	Code         *string  `json:"code"`
	Name         *string  `json:"name"`
	BreedCode    *int     `json:"breed_code"`
	BirthDate    *string  `json:"birth_date"`
	GeneticIndex *float64 `json:"genetic_index"`
}

type upsertPedigreeRequest struct {
	Items []pedigreeItemInput `json:"items"`
}

var validPedigreeRelations = map[string]bool{
	"sire":               true,
	"paternal_grandsire": true,
	"paternal_granddam":  true,
	"dam":                true,
	"maternal_grandsire": true,
	"maternal_granddam":  true,
}

// Upsert replaces/updates pedigree entries for a cow inside a transaction.
func (h *PedigreeHandler) Upsert(w http.ResponseWriter, r *http.Request) {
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

	var req upsertPedigreeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	for i := range req.Items {
		rel := strings.TrimSpace(req.Items[i].Relation)
		req.Items[i].Relation = rel
		if !validPedigreeRelations[rel] {
			writeError(w, http.StatusBadRequest, "μη έγκυρη συγγενική σχέση γενεαλογίας")
			return
		}
		if req.Items[i].BirthDate != nil {
			trimmed := strings.TrimSpace(*req.Items[i].BirthDate)
			if trimmed == "" {
				req.Items[i].BirthDate = nil
			} else if !isValidISODate(trimmed) {
				writeError(w, http.StatusBadRequest, "η ημερομηνία γέννησης προγόνου πρέπει να είναι σε μορφή YYYY-MM-DD")
				return
			} else {
				req.Items[i].BirthDate = &trimmed
			}
		}
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα εκκίνησης συναλλαγής")
		return
	}
	defer func() { _ = tx.Rollback() }()

	stmt := `INSERT INTO pedigree (cow_id, relation, code, name, breed_code, birth_date, genetic_index)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(cow_id, relation) DO UPDATE SET
			code = excluded.code,
			name = excluded.name,
			breed_code = excluded.breed_code,
			birth_date = excluded.birth_date,
			genetic_index = excluded.genetic_index`

	for _, item := range req.Items {
		if _, err := tx.ExecContext(
			r.Context(),
			stmt,
			cowID, item.Relation, item.Code, item.Name, item.BreedCode, item.BirthDate, item.GeneticIndex,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα αποθήκευσης γενεαλογίας")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ολοκλήρωσης συναλλαγής")
		return
	}

	items, err := fetchPedigreeForCow(r.Context(), h.DB, cowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης γενεαλογίας")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func fetchPedigreeForCow(ctx context.Context, conn *sql.DB, cowID int64) ([]PedigreeEntry, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT id, cow_id, relation, code, name, breed_code, birth_date, genetic_index
		 FROM pedigree WHERE cow_id = ? ORDER BY id ASC`,
		cowID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]PedigreeEntry, 0)
	for rows.Next() {
		var e PedigreeEntry
		if err := rows.Scan(&e.ID, &e.CowID, &e.Relation, &e.Code, &e.Name, &e.BreedCode, &e.BirthDate, &e.GeneticIndex); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}

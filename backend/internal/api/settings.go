package api

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

// SettingsHandler manages farm_settings thresholds.
type SettingsHandler struct {
	DB *sql.DB
}

// Get returns all farm_settings as a key-value JSON map.
func (h *SettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	settings, err := h.loadAll(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης ρυθμίσεων")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// Update validates and updates existing farm_settings keys inside a transaction.
func (h *SettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req map[string]string
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}
	if len(req) == 0 {
		writeError(w, http.StatusBadRequest, "δεν δόθηκαν ρυθμίσεις προς ενημέρωση")
		return
	}

	existing, err := h.loadAll(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης ρυθμίσεων")
		return
	}

	for k, v := range req {
		if _, ok := existing[k]; !ok {
			writeError(w, http.StatusBadRequest, "άγνωστο κλειδί ρύθμισης: "+k)
			return
		}
		trimmed := strings.TrimSpace(v)
		n, err := strconv.Atoi(trimmed)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "η τιμή για το "+k+" πρέπει να είναι θετικός ακέραιος")
			return
		}
		req[k] = strconv.Itoa(n)
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα εκκίνησης συναλλαγής")
		return
	}
	defer func() { _ = tx.Rollback() }()

	for k, v := range req {
		if _, err := tx.ExecContext(r.Context(), `UPDATE farm_settings SET value = ? WHERE key = ?`, v, k); err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα ενημέρωσης ρυθμίσεων")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ολοκλήρωσης συναλλαγής")
		return
	}

	updated, err := h.loadAll(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης ρυθμίσεων")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *SettingsHandler) loadAll(ctx context.Context) (map[string]string, error) {
	rows, err := h.DB.QueryContext(ctx, `SELECT key, value FROM farm_settings ORDER BY key ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	settings := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		settings[k] = v
	}
	return settings, rows.Err()
}

package api

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"cowscloud/backend/internal/alerts"
)

// AlertsHandler serves daily reproductive and management alerts.
type AlertsHandler struct {
	DB *sql.DB
}

// List evaluates the 9 daily alert rules as of the requested date (default today).
func (h *AlertsHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	asOfStr := strings.TrimSpace(q.Get("as_of"))
	var asOf time.Time
	if asOfStr == "" {
		now := time.Now()
		asOf = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	} else {
		if !isValidISODate(asOfStr) {
			writeError(w, http.StatusBadRequest, "η παράμετρος as_of πρέπει να είναι σε μορφή YYYY-MM-DD")
			return
		}
		var err error
		asOf, err = time.Parse("2006-01-02", asOfStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "μη έγκυρη ημερομηνία as_of")
			return
		}
	}

	category := strings.TrimSpace(q.Get("category"))
	if category != "" && !alerts.ValidCategories[category] {
		writeError(w, http.StatusBadRequest, "μη έγκυρη κατηγορία ειδοποίησης")
		return
	}

	report, err := alerts.Generate(r.Context(), h.DB, asOf, category)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα υπολογισμού ημερήσιων ειδοποιήσεων")
		return
	}

	writeJSON(w, http.StatusOK, report)
}

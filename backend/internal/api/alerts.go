package api

import (
	"database/sql"
	"net/http"
	"strings"

	"cowscloud/backend/internal/alerts"
)

// AlertsHandler serves daily reproductive and management alerts.
type AlertsHandler struct {
	DB *sql.DB
}

// List evaluates the 9 daily alert rules as of the requested date (default today).
func (h *AlertsHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	asOf, err := parseAsOfDate(q.Get("as_of"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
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

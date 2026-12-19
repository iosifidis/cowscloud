package api

import (
	"database/sql"
	"net/http"

	"cowscloud/backend/internal/analytics"
)

// AnalyticsHandler serves historical and projected reproductive KPI endpoints.
type AnalyticsHandler struct {
	DB *sql.DB
}

// Historical returns historical reproductive KPIs from completed lactation cycles.
func (h *AnalyticsHandler) Historical(w http.ResponseWriter, r *http.Request) {
	report, err := analytics.ComputeHistorical(r.Context(), h.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα υπολογισμού ιστορικών δεικτών")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// Projected returns projected reproductive KPIs for the current lactation cycle.
func (h *AnalyticsHandler) Projected(w http.ResponseWriter, r *http.Request) {
	asOf, err := parseAsOfDate(r.URL.Query().Get("as_of"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	report, err := analytics.ComputeProjected(r.Context(), h.DB, asOf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα υπολογισμού προβλεπόμενων δεικτών")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

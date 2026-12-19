package api

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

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
	asOfStr := strings.TrimSpace(r.URL.Query().Get("as_of"))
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

	report, err := analytics.ComputeProjected(r.Context(), h.DB, asOf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα υπολογισμού προβλεπόμενων δεικτών")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

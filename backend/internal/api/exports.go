package api

import (
	"database/sql"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cowscloud/backend/internal/alerts"
)

// ExportsHandler serves CSV export endpoints.
type ExportsHandler struct {
	DB *sql.DB
}

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func sanitizeCSVCell(s string) string {
	if s == "" {
		return ""
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	default:
		return s
	}
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func derefInt(p *int) string {
	if p == nil {
		return ""
	}
	return strconv.Itoa(*p)
}

// CowsCSV exports cows as a UTF-8 BOM CSV file, filtered by status.
func (h *ExportsHandler) CowsCSV(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "dry" && status != "archived" && status != "all" {
		writeError(w, http.StatusBadRequest, "μη έγκυρο φίλτρο κατάστασης")
		return
	}

	query := `SELECT ear_tag, name, breed_code, birth_date, status, sire_code, sire_name, dam_code, dam_name FROM cows`
	var args []any
	if status != "all" {
		query += ` WHERE status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY ear_tag ASC`

	rows, err := h.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα εξαγωγής ζώων")
		return
	}
	defer func() { _ = rows.Close() }()

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="cows.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(utf8BOM)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"Ενώτιο", "Όνομα", "Φυλή", "Ημ. Γέννησης", "Κατάσταση",
		"Κωδ. Πατέρα", "Όνομα Πατέρα", "Κωδ. Μητέρας", "Όνομα Μητέρας",
	})

	for rows.Next() {
		var earTag, birthDate, cowStatus string
		var name, sireCode, sireName, damCode, damName *string
		var breedCode *int
		if err := rows.Scan(&earTag, &name, &breedCode, &birthDate, &cowStatus, &sireCode, &sireName, &damCode, &damName); err != nil {
			break
		}
		_ = cw.Write([]string{
			sanitizeCSVCell(earTag),
			sanitizeCSVCell(derefStr(name)),
			sanitizeCSVCell(derefInt(breedCode)),
			sanitizeCSVCell(birthDate),
			sanitizeCSVCell(cowStatus),
			sanitizeCSVCell(derefStr(sireCode)),
			sanitizeCSVCell(derefStr(sireName)),
			sanitizeCSVCell(derefStr(damCode)),
			sanitizeCSVCell(derefStr(damName)),
		})
	}
	cw.Flush()
}

// AlertsCSV exports daily alerts as a UTF-8 BOM CSV file.
func (h *ExportsHandler) AlertsCSV(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusInternalServerError, "σφάλμα εξαγωγής ειδοποιήσεων")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="alerts.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(utf8BOM)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"Κατηγορία", "Σοβαρότητα", "Ενώτιο", "Όνομα", "Ημέρες", "Ημ. Αναφοράς", "Λεπτομέρεια",
	})

	for _, cat := range report.Categories {
		for _, item := range cat.Items {
			_ = cw.Write([]string{
				sanitizeCSVCell(cat.Title),
				sanitizeCSVCell(cat.Severity),
				sanitizeCSVCell(item.EarTag),
				sanitizeCSVCell(derefStr(item.Name)),
				strconv.Itoa(item.Days),
				sanitizeCSVCell(item.ReferenceDate),
				sanitizeCSVCell(item.Detail),
			})
		}
	}
	cw.Flush()
}

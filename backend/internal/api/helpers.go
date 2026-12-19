package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxJSONBodyBytes = 1 << 20 // 1 MiB

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	limited := http.MaxBytesReader(nil, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func isValidISODate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func parsePositiveID(s string) (int64, bool) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func parseAsOfDate(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	if !isValidISODate(s) {
		return time.Time{}, errors.New("η παράμετρος as_of πρέπει να είναι σε μορφή YYYY-MM-DD")
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, errors.New("μη έγκυρη ημερομηνία as_of")
	}
	return t, nil
}

func ensureCowExists(ctx context.Context, conn *sql.DB, cowID int64) (int, string) {
	var exists int64
	err := conn.QueryRowContext(ctx, `SELECT id FROM cows WHERE id = ?`, cowID).Scan(&exists)
	if err == nil {
		return 0, ""
	}
	if errors.Is(err, sql.ErrNoRows) {
		return http.StatusNotFound, "το ζώο δεν βρέθηκε"
	}
	return http.StatusInternalServerError, "σφάλμα αναζήτησης ζώου"
}

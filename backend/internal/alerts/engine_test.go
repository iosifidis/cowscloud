package alerts

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"cowscloud/backend/internal/db"
)

func TestDaysBetweenLeapYear(t *testing.T) {
	leapFrom, _ := time.Parse("2006-01-02", "2024-02-28")
	leapTo, _ := time.Parse("2006-01-02", "2024-03-01")
	if got := DaysBetween(leapFrom, leapTo); got != 2 {
		t.Fatalf("expected 2 days across leap Feb 29, got %d", got)
	}

	nonLeapFrom, _ := time.Parse("2006-01-02", "2023-02-28")
	nonLeapTo, _ := time.Parse("2006-01-02", "2023-03-01")
	if got := DaysBetween(nonLeapFrom, nonLeapTo); got != 1 {
		t.Fatalf("expected 1 day across non-leap Feb, got %d", got)
	}
}

func TestAllNineAlertRules(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "alerts.db"))
	if err != nil {
		t.Fatalf("db.Open() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	ctx := context.Background()
	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("db.Migrate() error = %v", err)
	}
	if err := db.Seed(ctx, conn); err != nil {
		t.Fatalf("db.Seed() error = %v", err)
	}

	asOf, _ := time.Parse("2006-01-02", "2026-12-19")

	insertCow := func(earTag, name, birthDate, status string) int64 {
		res, err := conn.ExecContext(ctx,
			`INSERT INTO cows (ear_tag, name, birth_date, status) VALUES (?, ?, ?, ?)`,
			earTag, name, birthDate, status,
		)
		if err != nil {
			t.Fatalf("insert cow %s: %v", earTag, err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	insertCalving := func(cowID int64, cycle int, date string) {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO calvings (cow_id, cycle_number, calving_date, multiplicity) VALUES (?, ?, ?, 1)`,
			cowID, cycle, date,
		); err != nil {
			t.Fatalf("insert calving: %v", err)
		}
	}
	insertAI := func(cowID int64, cycle int, date, result string) {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO inseminations (cow_id, cycle_number, ai_date, pregnancy_result) VALUES (?, ?, ?, ?)`,
			cowID, cycle, date, result,
		); err != nil {
			t.Fatalf("insert ai: %v", err)
		}
	}

	// 1. heifer_heat: born 430 days before 2026-12-19 -> 2025-10-15
	c1 := insertCow("EL-01", "Μοσχίδα", "2025-10-15", "active")

	// 2. post_calving_heat: calving 30 days before -> 2026-11-19
	c2 := insertCow("EL-02", "Μετά-Τοκ", "2022-01-01", "active")
	insertCalving(c2, 1, "2026-11-19")

	// 3. post_ai_heat: AI 20 days before -> 2026-11-29 (pending)
	c3 := insertCow("EL-03", "Μετά-ΤΣ", "2022-01-01", "active")
	insertCalving(c3, 1, "2026-09-01")
	insertAI(c3, 2, "2026-11-29", "pending")

	// 4. first_ai_due: calving 55 days before -> 2026-10-25
	c4 := insertCow("EL-04", "Για-1η-ΤΣ", "2022-01-01", "active")
	insertCalving(c4, 1, "2026-10-25")

	// 5. first_ai_overdue: calving 85 days before -> 2026-09-25
	c5 := insertCow("EL-05", "Καθυστ-ΤΣ", "2022-01-01", "active")
	insertCalving(c5, 1, "2026-09-25")

	// 6. pregnancy_check: AI 65 days before -> 2026-10-15 (pending)
	c6 := insertCow("EL-06", "Εγκυμοσύνη", "2022-01-01", "active")
	insertCalving(c6, 1, "2026-08-01")
	insertAI(c6, 2, "2026-10-15", "pending")

	// 7. abnormal_cycle: two AIs 12 days apart (<18)
	c7 := insertCow("EL-07", "Ανώμαλος", "2022-01-01", "active")
	insertCalving(c7, 1, "2026-09-01")
	insertAI(c7, 2, "2026-10-20", "negative")
	insertAI(c7, 2, "2026-11-01", "pending") // 48 days before asOf (won't hit other rules)

	// 8. dry_off: active cow, AI 220 days before -> 2026-05-13 (confirmed)
	c8 := insertCow("EL-08", "Ξηρά", "2022-01-01", "active")
	insertCalving(c8, 1, "2026-03-01")
	insertAI(c8, 2, "2026-05-13", "confirmed")

	// 9. calving_due: dry cow, AI 265 days before -> 2026-03-29 (confirmed) -> only calving_due, not dry_off since status='dry'
	c9 := insertCow("EL-09", "Τοκετός", "2022-01-01", "dry")
	insertCalving(c9, 1, "2026-01-15")
	insertAI(c9, 2, "2026-03-29", "confirmed")

	// Archived cow should be ignored completely.
	_ = insertCow("EL-ARCH", "Αρχειοθετημένη", "2020-01-01", "archived")

	report, err := Generate(ctx, conn, asOf, "")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if len(report.Categories) != 9 {
		t.Fatalf("expected 9 categories, got %d", len(report.Categories))
	}

	expected := map[string]int64{
		"heifer_heat":       c1,
		"post_calving_heat": c2,
		"post_ai_heat":      c3,
		"first_ai_due":      c4,
		"first_ai_overdue":  c5,
		"pregnancy_check":   c6,
		"abnormal_cycle":    c7,
		"dry_off":           c8,
		"calving_due":       c9,
	}

	for _, cat := range report.Categories {
		wantID, ok := expected[cat.Key]
		if !ok {
			t.Fatalf("unexpected category %q", cat.Key)
		}
		if cat.Count != 1 || len(cat.Items) != 1 || cat.Items[0].CowID != wantID {
			t.Fatalf("category %q: expected 1 item with cow_id=%d, got count=%d items=%+v", cat.Key, wantID, cat.Count, cat.Items)
		}
	}

	// Verify category filter & custom farm_settings threshold.
	if _, err := conn.ExecContext(ctx, `UPDATE farm_settings SET value = '500' WHERE key = 'heifer_estrus_min_days'`); err != nil {
		t.Fatalf("update setting: %v", err)
	}
	filtered, err := Generate(ctx, conn, asOf, "heifer_heat")
	if err != nil {
		t.Fatalf("Generate(filtered) error = %v", err)
	}
	if len(filtered.Categories) != 1 || filtered.TotalAlerts != 0 {
		t.Fatalf("expected 0 heifer_heat alerts after raising threshold to 500, got %+v", filtered)
	}
}

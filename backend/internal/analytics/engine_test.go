package analytics

import (
	"context"
	"math"
	"path/filepath"
	"testing"
	"time"

	"cowscloud/backend/internal/db"
)

func TestEmptyDatabaseReturnsNilKPIs(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "empty_analytics.db"))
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

	hist, err := ComputeHistorical(ctx, conn)
	if err != nil {
		t.Fatalf("ComputeHistorical() error = %v", err)
	}
	if hist.EligibleCows != 0 || hist.MDTSP != nil || hist.SPS != nil || hist.MDTS != nil || hist.CI != nil || hist.LostDays.Total != nil {
		t.Fatalf("expected all nil historical KPIs on empty DB, got %+v", hist)
	}

	asOf, _ := time.Parse("2006-01-02", "2026-12-19")
	proj, err := ComputeProjected(ctx, conn, asOf)
	if err != nil {
		t.Fatalf("ComputeProjected() error = %v", err)
	}
	if proj.EligibleCows != 0 || proj.MDTSP != nil || proj.ConceptionRatePct != nil || proj.FirstCalvingAgeMonths != nil {
		t.Fatalf("expected all nil projected KPIs on empty DB, got %+v", proj)
	}
	for _, b := range proj.SIDistribution.Buckets {
		if b.Pct != nil || b.Count != 0 {
			t.Fatalf("expected nil pct and 0 count on empty DB, got %+v", b)
		}
	}
}

func TestHistoricalKPIsAndSingleAIConception(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "hist_analytics.db"))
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

	// Cow 1: Single AI conception (must be included in CI!).
	// prev_calving = 2025-01-01, ai[1] = 2025-03-02 (60 days), last_calving = 2025-11-27 (270 days after ai[1], CI = 330 days).
	res, err := conn.ExecContext(ctx, `INSERT INTO cows (ear_tag, birth_date, status) VALUES ('H-1', '2022-01-01', 'active')`)
	if err != nil {
		t.Fatalf("insert cow: %v", err)
	}
	cow1, _ := res.LastInsertId()
	_, _ = conn.ExecContext(ctx, `INSERT INTO calvings (cow_id, cycle_number, calving_date) VALUES (?, 1, '2025-01-01'), (?, 2, '2025-11-27')`, cow1, cow1)
	_, _ = conn.ExecContext(ctx, `INSERT INTO inseminations (cow_id, cycle_number, ai_date) VALUES (?, 2, '2025-03-02')`, cow1)

	hist, err := ComputeHistorical(ctx, conn)
	if err != nil {
		t.Fatalf("ComputeHistorical() error = %v", err)
	}
	if hist.EligibleCows != 1 {
		t.Fatalf("expected 1 eligible cow, got %d", hist.EligibleCows)
	}
	if hist.MDTSP == nil || *hist.MDTSP != 60 {
		t.Fatalf("expected MDTSP=60, got %v", hist.MDTSP)
	}
	if hist.SPS == nil || *hist.SPS != 1 {
		t.Fatalf("expected SPS=1, got %v", hist.SPS)
	}
	if hist.MDTS == nil || *hist.MDTS != 60 {
		t.Fatalf("expected MDTS=60, got %v", hist.MDTS)
	}
	if hist.CI == nil || *hist.CI != 330 {
		t.Fatalf("expected CI=330, got %v", hist.CI)
	}
	if hist.LostDays.Total == nil {
		t.Fatalf("expected non-nil LostDays.Total")
	}
}

func TestProjectedKPIsAndClosedSIBuckets(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "proj_analytics.db"))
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

	// Cow with 1st calving at 2026-01-01 (born 2024-01-01 -> ~24.0 months)
	// Current cycle (cycle 2) AIs:
	// ai1: 2026-03-01 (59 days after calving)
	// ai2: 2026-03-24 (+23 days -> 19-23 bucket!)
	// ai3: 2026-05-02 (+39 days -> 24-39 bucket!)
	// ai4: 2026-06-15 (+44 days -> 40-44 bucket!)
	res, err := conn.ExecContext(ctx, `INSERT INTO cows (ear_tag, birth_date, status) VALUES ('P-1', '2024-01-01', 'active')`)
	if err != nil {
		t.Fatalf("insert cow: %v", err)
	}
	cow1, _ := res.LastInsertId()
	_, _ = conn.ExecContext(ctx, `INSERT INTO calvings (cow_id, cycle_number, calving_date) VALUES (?, 1, '2026-01-01')`, cow1)
	_, _ = conn.ExecContext(ctx, `INSERT INTO inseminations (cow_id, cycle_number, ai_date, pregnancy_result) VALUES
		(?, 2, '2026-03-01', 'negative'),
		(?, 2, '2026-03-24', 'negative'),
		(?, 2, '2026-05-02', 'negative'),
		(?, 2, '2026-06-15', 'pending')`, cow1, cow1, cow1, cow1)

	asOf, _ := time.Parse("2006-01-02", "2026-12-19")
	proj, err := ComputeProjected(ctx, conn, asOf)
	if err != nil {
		t.Fatalf("ComputeProjected() error = %v", err)
	}

	if proj.FirstCalvingAgeMonths == nil || math.Abs(*proj.FirstCalvingAgeMonths-24.0) > 0.2 {
		t.Fatalf("expected FirstCalvingAgeMonths ~24.0, got %v", proj.FirstCalvingAgeMonths)
	}
	if proj.SIDistribution.TotalIntervals != 3 {
		t.Fatalf("expected 3 SI intervals (23, 39, 44), got %d", proj.SIDistribution.TotalIntervals)
	}
	// Buckets: 0="<=18", 1="19-23", 2="24-39", 3="40-44", 4=">=45"
	if proj.SIDistribution.Buckets[1].Count != 1 || proj.SIDistribution.Buckets[2].Count != 1 || proj.SIDistribution.Buckets[3].Count != 1 {
		t.Fatalf("expected closed boundary counts (23, 39, 44) = 1 each, got %+v", proj.SIDistribution.Buckets)
	}
	if proj.EligibleCows != 1 || proj.SPS == nil || *proj.SPS != 4 {
		t.Fatalf("expected 1 projected pregnant cow with SPS=4, got eligible=%d sps=%v", proj.EligibleCows, proj.SPS)
	}
}

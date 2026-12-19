package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strconv"
	"time"

	"cowscloud/backend/internal/alerts"
)

// LostDays holds lost (+) or gained (-) reproductive days against herd targets.
// Note: Following legacy SPEC/ANALYSIS convention:
// lost_mdtsp = 71 - mdtsp (positive = gained days, negative = lost days)
// lost_sps   = (1.7 - sps) * 21
// lost_mdts  = 86 - lost_mdtsp - lost_sps - mdts
// lost_total = round(lost_mdtsp) + round(lost_sps) + round(lost_mdts)
type LostDays struct {
	MDTSP *float64 `json:"lost_mdtsp"`
	SPS   *float64 `json:"lost_sps"`
	MDTS  *float64 `json:"lost_mdts"`
	Total *float64 `json:"lost_total"`
}

// HistoricalReport contains reproductive KPIs from the previous completed lactation cycle.
type HistoricalReport struct {
	EligibleCows int      `json:"eligible_cows"`
	MDTSP        *float64 `json:"mdtsp"`
	SPS          *float64 `json:"sps"`
	MDTS         *float64 `json:"mdts"`
	CI           *float64 `json:"ci"`
	LostDays     LostDays `json:"lost_days"`
}

// SIBucket represents one closed interval bucket of consecutive AI intervals.
type SIBucket struct {
	Label        string   `json:"label"`
	Count        int      `json:"count"`
	Pct          *float64 `json:"pct"`
	BenchmarkPct float64  `json:"benchmark_pct"`
}

// SIDistribution holds the distribution of consecutive AI intervals.
type SIDistribution struct {
	TotalIntervals int        `json:"total_intervals"`
	Buckets        []SIBucket `json:"buckets"`
}

// ProjectedReport contains reproductive KPIs for the current lactation cycle as of a given date.
type ProjectedReport struct {
	AsOf                  string         `json:"as_of"`
	EligibleCows          int            `json:"eligible_cows"`
	MDTSP                 *float64       `json:"mdtsp"`
	SPS                   *float64       `json:"sps"`
	MDTS                  *float64       `json:"mdts"`
	CI                    *float64       `json:"ci"`
	LostDays              LostDays       `json:"lost_days"`
	FirstCalvingAgeMonths *float64       `json:"first_calving_age_months"`
	ConceptionRatePct     *float64       `json:"conception_rate_pct"`
	SIDistribution        SIDistribution `json:"si_distribution"`
}

type cowInfo struct {
	ID        int64
	BirthDate string
}

type calvingRow struct {
	CycleNumber int
	CalvingDate string
}

type aiRow struct {
	CycleNumber     int
	AIDate          string
	PregnancyResult string
}

func loadGestationDays(ctx context.Context, conn *sql.DB) int {
	var val string
	err := conn.QueryRowContext(ctx, `SELECT value FROM farm_settings WHERE key = 'gestation_days'`).Scan(&val)
	if err == nil {
		if n, err := strconv.Atoi(val); err == nil && n > 0 {
			return n
		}
	}
	return 270
}

func parseDate(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func avgPtr(sum float64, count int, decimals int) *float64 {
	if count <= 0 {
		return nil
	}
	val := sum / float64(count)
	pow := math.Pow(10, float64(decimals))
	rounded := math.Round(val*pow) / pow
	return &rounded
}

func computeLostDays(mdtsp, sps, mdts *float64) LostDays {
	if mdtsp == nil || sps == nil || mdts == nil {
		return LostDays{}
	}
	lMdtsp := math.Round((71.0-*mdtsp)*100) / 100
	lSps := math.Round(((1.7-*sps)*21.0)*100) / 100
	lMdts := math.Round((86.0-lMdtsp-lSps-*mdts)*100) / 100
	lTotal := math.Round(lMdtsp) + math.Round(lSps) + math.Round(lMdts)
	return LostDays{
		MDTSP: &lMdtsp,
		SPS:   &lSps,
		MDTS:  &lMdts,
		Total: &lTotal,
	}
}

func loadDataset(ctx context.Context, conn *sql.DB) ([]cowInfo, map[int64][]calvingRow, map[int64][]aiRow, error) {
	cowRows, err := conn.QueryContext(ctx, `SELECT id, birth_date FROM cows WHERE status != 'archived' ORDER BY id ASC`)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = cowRows.Close() }()

	var cows []cowInfo
	for cowRows.Next() {
		var c cowInfo
		if err := cowRows.Scan(&c.ID, &c.BirthDate); err != nil {
			return nil, nil, nil, err
		}
		cows = append(cows, c)
	}
	if err := cowRows.Err(); err != nil {
		return nil, nil, nil, err
	}

	calvingRows, err := conn.QueryContext(ctx, `SELECT cow_id, cycle_number, calving_date FROM calvings ORDER BY cow_id ASC, cycle_number ASC`)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = calvingRows.Close() }()

	calvings := make(map[int64][]calvingRow)
	for calvingRows.Next() {
		var cowID int64
		var r calvingRow
		if err := calvingRows.Scan(&cowID, &r.CycleNumber, &r.CalvingDate); err != nil {
			return nil, nil, nil, err
		}
		calvings[cowID] = append(calvings[cowID], r)
	}
	if err := calvingRows.Err(); err != nil {
		return nil, nil, nil, err
	}

	aiRows, err := conn.QueryContext(ctx, `SELECT cow_id, cycle_number, ai_date, pregnancy_result FROM inseminations ORDER BY cow_id ASC, cycle_number ASC, ai_date ASC, id ASC`)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = aiRows.Close() }()

	ais := make(map[int64][]aiRow)
	for aiRows.Next() {
		var cowID int64
		var r aiRow
		if err := aiRows.Scan(&cowID, &r.CycleNumber, &r.AIDate, &r.PregnancyResult); err != nil {
			return nil, nil, nil, err
		}
		ais[cowID] = append(ais[cowID], r)
	}
	if err := aiRows.Err(); err != nil {
		return nil, nil, nil, err
	}

	return cows, calvings, ais, nil
}

// ComputeHistorical computes historical KPIs for cows with >= 2 calvings and AIs between them.
func ComputeHistorical(ctx context.Context, conn *sql.DB) (HistoricalReport, error) {
	gestationDays := loadGestationDays(ctx, conn)
	cows, calvingsByCow, aisByCow, err := loadDataset(ctx, conn)
	if err != nil {
		return HistoricalReport{}, fmt.Errorf("load analytics dataset: %w", err)
	}

	var sumMDTSP, sumSPS, sumMDTS, sumCI float64
	var count int

	for _, cow := range cows {
		calvs := calvingsByCow[cow.ID]
		if len(calvs) < 2 {
			continue
		}
		prevCalv := calvs[len(calvs)-2]
		lastCalv := calvs[len(calvs)-1]

		prevDate, ok1 := parseDate(prevCalv.CalvingDate)
		lastDate, ok2 := parseDate(lastCalv.CalvingDate)
		if !ok1 || !ok2 {
			continue
		}

		// AIs belonging to the cycle between prevCalv and lastCalv (cycle_number == lastCalv.CycleNumber)
		var cycleAIs []time.Time
		for _, ai := range aisByCow[cow.ID] {
			if ai.CycleNumber == lastCalv.CycleNumber {
				if d, ok := parseDate(ai.AIDate); ok {
					cycleAIs = append(cycleAIs, d)
				}
			}
		}
		if len(cycleAIs) == 0 {
			continue
		}

		mdtsp := float64(alerts.DaysBetween(prevDate, cycleAIs[0]))
		ci := float64(alerts.DaysBetween(prevDate, lastDate))

		// Find fertilizing AI closest to last_calving_date - gestation_days
		estConception := lastDate.AddDate(0, 0, -gestationDays)
		bestIdx := 0
		bestDiff := math.Abs(float64(alerts.DaysBetween(estConception, cycleAIs[0])))
		for idx := 1; idx < len(cycleAIs); idx++ {
			diff := math.Abs(float64(alerts.DaysBetween(estConception, cycleAIs[idx])))
			if diff < bestDiff {
				bestDiff = diff
				bestIdx = idx
			}
		}

		sps := float64(bestIdx + 1)
		mdts := float64(alerts.DaysBetween(prevDate, cycleAIs[bestIdx]))

		sumMDTSP += mdtsp
		sumSPS += sps
		sumMDTS += mdts
		sumCI += ci
		count++
	}

	mdtspPtr := avgPtr(sumMDTSP, count, 1)
	spsPtr := avgPtr(sumSPS, count, 2)
	mdtsPtr := avgPtr(sumMDTS, count, 1)
	ciPtr := avgPtr(sumCI, count, 1)

	return HistoricalReport{
		EligibleCows: count,
		MDTSP:        mdtspPtr,
		SPS:          spsPtr,
		MDTS:         mdtsPtr,
		CI:           ciPtr,
		LostDays:     computeLostDays(mdtspPtr, spsPtr, mdtsPtr),
	}, nil
}

// ComputeProjected computes projected KPIs for the current lactation cycle as of asOf.
func ComputeProjected(ctx context.Context, conn *sql.DB, asOf time.Time) (ProjectedReport, error) {
	gestationDays := loadGestationDays(ctx, conn)
	cows, calvingsByCow, aisByCow, err := loadDataset(ctx, conn)
	if err != nil {
		return ProjectedReport{}, fmt.Errorf("load analytics dataset: %w", err)
	}

	var sumMDTSP float64
	var cntMDTSP int

	var sumSPS, sumMDTS, sumCI float64
	var cntPreg int

	var sumFirstCalvAgeMonths float64
	var cntFirstCalv int

	var conc1, conc2, conc3 int

	var siCounts [5]int
	totalSI := 0

	for _, cow := range cows {
		calvs := calvingsByCow[cow.ID]
		ais := aisByCow[cow.ID]

		// First calving age in months
		if len(calvs) > 0 && calvs[0].CycleNumber == 1 {
			if bDate, ok1 := parseDate(cow.BirthDate); ok1 {
				if cDate, ok2 := parseDate(calvs[0].CalvingDate); ok2 {
					days := alerts.DaysBetween(bDate, cDate)
					if days >= 0 {
						sumFirstCalvAgeMonths += float64(days) / 30.4375
						cntFirstCalv++
					}
				}
			}
		}

		currentCycle := 1
		var lastCalvDate time.Time
		hasCalving := false
		if len(calvs) > 0 {
			lastCalv := calvs[len(calvs)-1]
			currentCycle = lastCalv.CycleNumber + 1
			if d, ok := parseDate(lastCalv.CalvingDate); ok {
				lastCalvDate = d
				hasCalving = true
			}
		}

		var cycleAIs []aiRow
		for _, ai := range ais {
			if ai.CycleNumber == currentCycle {
				cycleAIs = append(cycleAIs, ai)
			}
		}
		if len(cycleAIs) == 0 {
			continue
		}

		// SI distribution for consecutive AIs in current cycle (closed intervals, diff >= 0)
		for k := 1; k < len(cycleAIs); k++ {
			d1, ok1 := parseDate(cycleAIs[k-1].AIDate)
			d2, ok2 := parseDate(cycleAIs[k].AIDate)
			if !ok1 || !ok2 {
				continue
			}
			diff := alerts.DaysBetween(d1, d2)
			if diff < 0 {
				continue
			}
			totalSI++
			switch {
			case diff <= 18:
				siCounts[0]++
			case diff <= 23:
				siCounts[1]++
			case diff <= 39:
				siCounts[2]++
			case diff <= 44:
				siCounts[3]++
			default:
				siCounts[4]++
			}
		}

		if hasCalving {
			if firstAIDate, ok := parseDate(cycleAIs[0].AIDate); ok {
				sumMDTSP += float64(alerts.DaysBetween(lastCalvDate, firstAIDate))
				cntMDTSP++
			}
		}

		// Projected conception: last AI in current cycle that is confirmed OR (not negative and >= 60 days before asOf)
		lastIdx := len(cycleAIs) - 1
		lastAI := cycleAIs[lastIdx]
		if lastAI.PregnancyResult != "negative" {
			if lastAIDate, ok := parseDate(lastAI.AIDate); ok {
				daysSinceLastAI := alerts.DaysBetween(lastAIDate, asOf)
				if lastAI.PregnancyResult == "confirmed" || daysSinceLastAI >= 60 {
					j := lastIdx + 1
					if hasCalving {
						sumSPS += float64(j)
						sumMDTS += float64(alerts.DaysBetween(lastCalvDate, lastAIDate))
						estCalving := lastAIDate.AddDate(0, 0, gestationDays)
						sumCI += float64(alerts.DaysBetween(lastCalvDate, estCalving))
						cntPreg++
					}
					// Conception rate for j in 1..3 where >= 60 days since AI
					if daysSinceLastAI >= 60 {
						switch j {
						case 1:
							conc1++
						case 2:
							conc2++
						case 3:
							conc3++
						}
					}
				}
			}
		}
	}

	mdtspPtr := avgPtr(sumMDTSP, cntMDTSP, 1)
	spsPtr := avgPtr(sumSPS, cntPreg, 2)
	mdtsPtr := avgPtr(sumMDTS, cntPreg, 1)
	ciPtr := avgPtr(sumCI, cntPreg, 1)

	var concRatePtr *float64
	syn := 3*conc3 + 2*conc2 + 1*conc1
	if syn > 0 {
		s := conc1 + conc2 + conc3
		val := math.Round((float64(s)*100.0/float64(syn))*100) / 100
		concRatePtr = &val
	}

	labels := [5]string{"<=18", "19-23", "24-39", "40-44", ">=45"}
	benchmarks := [5]float64{5.2, 52.6, 21.0, 5.2, 16.0}
	buckets := make([]SIBucket, 5)
	for i := 0; i < 5; i++ {
		var pct *float64
		if totalSI > 0 {
			val := math.Round((float64(siCounts[i])*100.0/float64(totalSI))*10) / 10
			pct = &val
		}
		buckets[i] = SIBucket{
			Label:        labels[i],
			Count:        siCounts[i],
			Pct:          pct,
			BenchmarkPct: benchmarks[i],
		}
	}

	return ProjectedReport{
		AsOf:                  asOf.Format("2006-01-02"),
		EligibleCows:          cntPreg,
		MDTSP:                 mdtspPtr,
		SPS:                   spsPtr,
		MDTS:                  mdtsPtr,
		CI:                    ciPtr,
		LostDays:              computeLostDays(mdtspPtr, spsPtr, mdtsPtr),
		FirstCalvingAgeMonths: avgPtr(sumFirstCalvAgeMonths, cntFirstCalv, 1),
		ConceptionRatePct:     concRatePtr,
		SIDistribution: SIDistribution{
			TotalIntervals: totalSI,
			Buckets:        buckets,
		},
	}, nil
}

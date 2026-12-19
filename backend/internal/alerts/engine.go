package alerts

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

// Thresholds holds configurable day limits for the 9 daily alert rules.
type Thresholds struct {
	HeiferEstrusMinDays     int
	PostpartumEstrusMinDays int
	PostpartumEstrusMaxDays int
	PostAIEstrusMinDays     int
	PostAIEstrusMaxDays     int
	FirstAIMinDays          int
	FirstAIMaxDays          int
	DelayedAIMinDays        int
	DelayedAIMaxDays        int
	PregCheckMinDays        int
	PregCheckMaxDays        int
	AbnormalCycleMinDays    int
	AbnormalCycleMaxDays    int
	DryOffMinDays           int
	DryOffMaxDays           int
	CalvingDueMinDays       int
	CalvingDueMaxDays       int
}

// DefaultThresholds returns the default alert thresholds from SPEC.md.
func DefaultThresholds() Thresholds {
	return Thresholds{
		HeiferEstrusMinDays:     420,
		PostpartumEstrusMinDays: 25,
		PostpartumEstrusMaxDays: 35,
		PostAIEstrusMinDays:     18,
		PostAIEstrusMaxDays:     24,
		FirstAIMinDays:          45,
		FirstAIMaxDays:          71,
		DelayedAIMinDays:        72,
		DelayedAIMaxDays:        110,
		PregCheckMinDays:        60,
		PregCheckMaxDays:        75,
		AbnormalCycleMinDays:    18,
		AbnormalCycleMaxDays:    24,
		DryOffMinDays:           210,
		DryOffMaxDays:           270,
		CalvingDueMinDays:       250,
		CalvingDueMaxDays:       290,
	}
}

// AlertItem represents a single cow alert entry.
type AlertItem struct {
	CowID         int64   `json:"cow_id"`
	EarTag        string  `json:"ear_tag"`
	Name          *string `json:"name,omitempty"`
	Days          int     `json:"days"`
	ReferenceDate string  `json:"reference_date"`
	Detail        string  `json:"detail"`
}

// AlertCategory groups alerts for one of the 9 rules.
type AlertCategory struct {
	Key      string      `json:"key"`
	Title    string      `json:"title"`
	Severity string      `json:"severity"`
	Count    int         `json:"count"`
	Items    []AlertItem `json:"items"`
}

// Report is the full daily alerts output.
type Report struct {
	AsOf        string          `json:"as_of"`
	TotalAlerts int             `json:"total_alerts"`
	Categories  []AlertCategory `json:"categories"`
}

// ValidCategories lists all 9 supported alert category keys.
var ValidCategories = map[string]bool{
	"heifer_heat":       true,
	"post_calving_heat": true,
	"post_ai_heat":      true,
	"first_ai_due":      true,
	"first_ai_overdue":  true,
	"pregnancy_check":   true,
	"abnormal_cycle":    true,
	"dry_off":           true,
	"calving_due":       true,
}

type cowRow struct {
	ID        int64
	EarTag    string
	Name      *string
	BirthDate string
	Status    string
}

type calvingInfo struct {
	CycleNumber int
	CalvingDate string
}

type aiInfo struct {
	AIDate          string
	PregnancyResult string
}

// DaysBetween computes exact calendar days from -> to in UTC (including leap years).
func DaysBetween(from, to time.Time) int {
	f := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	t := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(t.Sub(f).Hours() / 24)
}

func parseDate(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// LoadThresholds reads farm_settings from SQLite, falling back to DefaultThresholds.
func LoadThresholds(ctx context.Context, conn *sql.DB) (Thresholds, error) {
	th := DefaultThresholds()
	rows, err := conn.QueryContext(ctx, `SELECT key, value FROM farm_settings`)
	if err != nil {
		return th, err
	}
	defer func() { _ = rows.Close() }()

	vals := make(map[string]int)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return th, err
		}
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			vals[k] = n
		}
	}
	if err := rows.Err(); err != nil {
		return th, err
	}

	apply := func(key string, dst *int) {
		if v, ok := vals[key]; ok {
			*dst = v
		}
	}
	apply("heifer_estrus_min_days", &th.HeiferEstrusMinDays)
	apply("postpartum_estrus_min_days", &th.PostpartumEstrusMinDays)
	apply("postpartum_estrus_max_days", &th.PostpartumEstrusMaxDays)
	apply("post_ai_estrus_min_days", &th.PostAIEstrusMinDays)
	apply("post_ai_estrus_max_days", &th.PostAIEstrusMaxDays)
	apply("first_ai_min_days", &th.FirstAIMinDays)
	apply("first_ai_max_days", &th.FirstAIMaxDays)
	apply("delayed_ai_min_days", &th.DelayedAIMinDays)
	apply("delayed_ai_max_days", &th.DelayedAIMaxDays)
	apply("preg_check_min_days", &th.PregCheckMinDays)
	apply("preg_check_max_days", &th.PregCheckMaxDays)
	apply("abnormal_cycle_min_days", &th.AbnormalCycleMinDays)
	apply("abnormal_cycle_max_days", &th.AbnormalCycleMaxDays)
	apply("dry_off_min_days", &th.DryOffMinDays)
	apply("dry_off_max_days", &th.DryOffMaxDays)
	apply("calving_due_min_days", &th.CalvingDueMinDays)
	apply("calving_due_max_days", &th.CalvingDueMaxDays)

	return th, nil
}

// Generate evaluates all 9 daily alert rules as of asOf for non-archived cows.
func Generate(ctx context.Context, conn *sql.DB, asOf time.Time, categoryFilter string) (Report, error) {
	th, err := LoadThresholds(ctx, conn)
	if err != nil {
		return Report{}, fmt.Errorf("load thresholds: %w", err)
	}

	cows, err := loadActiveCows(ctx, conn)
	if err != nil {
		return Report{}, fmt.Errorf("load cows: %w", err)
	}

	lastCalvings, err := loadLastCalvings(ctx, conn)
	if err != nil {
		return Report{}, fmt.Errorf("load calvings: %w", err)
	}

	aisByCowCycle, err := loadInseminations(ctx, conn)
	if err != nil {
		return Report{}, fmt.Errorf("load inseminations: %w", err)
	}

	cats := []AlertCategory{
		{Key: "heifer_heat", Title: "Μοσχίδες για οίστρο", Severity: "info", Items: []AlertItem{}},
		{Key: "post_calving_heat", Title: "Οίστρος μετά τοκετό", Severity: "info", Items: []AlertItem{}},
		{Key: "post_ai_heat", Title: "Οίστρος μετά Τ.Σ.", Severity: "info", Items: []AlertItem{}},
		{Key: "first_ai_due", Title: "Για 1η Τ.Σ.", Severity: "warning", Items: []AlertItem{}},
		{Key: "first_ai_overdue", Title: "Καθυστέρηση 1ης Τ.Σ.", Severity: "danger", Items: []AlertItem{}},
		{Key: "pregnancy_check", Title: "Έλεγχος εγκυμοσύνης", Severity: "info", Items: []AlertItem{}},
		{Key: "abnormal_cycle", Title: "Ανώμαλος οιστρικός κύκλος", Severity: "warning", Items: []AlertItem{}},
		{Key: "dry_off", Title: "Ξηρά περίοδος", Severity: "warning", Items: []AlertItem{}},
		{Key: "calving_due", Title: "Οφειλόμενος τοκετός", Severity: "danger", Items: []AlertItem{}},
	}
	catIdx := make(map[string]int, len(cats))
	for i, c := range cats {
		catIdx[c.Key] = i
	}
	addItem := func(key string, item AlertItem) {
		idx := catIdx[key]
		cats[idx].Items = append(cats[idx].Items, item)
		cats[idx].Count++
	}

	for _, cow := range cows {
		calving, hasCalving := lastCalvings[cow.ID]
		currentCycle := 1
		if hasCalving {
			currentCycle = calving.CycleNumber + 1
		}
		cycleAIs := aisByCowCycle[cowCycleKey{cowID: cow.ID, cycle: currentCycle}]

		// Rule 1: heifer_heat (no calvings, no AIs, age >= 420 days)
		if !hasCalving && len(cycleAIs) == 0 {
			if bDate, ok := parseDate(cow.BirthDate); ok {
				ageDays := DaysBetween(bDate, asOf)
				if ageDays >= th.HeiferEstrusMinDays {
					addItem("heifer_heat", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          ageDays,
						ReferenceDate: cow.BirthDate,
						Detail:        fmt.Sprintf("%d ημέρες ηλικία (χωρίς 1η Τ.Σ.)", ageDays),
					})
				}
			}
		}

		// Rules 2, 4, 5: Post-calving without AI in current cycle
		if hasCalving && len(cycleAIs) == 0 {
			if cDate, ok := parseDate(calving.CalvingDate); ok {
				daysSinceCalving := DaysBetween(cDate, asOf)
				if daysSinceCalving >= th.PostpartumEstrusMinDays && daysSinceCalving <= th.PostpartumEstrusMaxDays {
					addItem("post_calving_heat", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceCalving,
						ReferenceDate: calving.CalvingDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά τον τοκετό", daysSinceCalving),
					})
				}
				if daysSinceCalving >= th.FirstAIMinDays && daysSinceCalving <= th.FirstAIMaxDays {
					addItem("first_ai_due", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceCalving,
						ReferenceDate: calving.CalvingDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά τον τοκετό (έτοιμη για 1η Τ.Σ.)", daysSinceCalving),
					})
				}
				if daysSinceCalving >= th.DelayedAIMinDays && daysSinceCalving <= th.DelayedAIMaxDays {
					addItem("first_ai_overdue", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceCalving,
						ReferenceDate: calving.CalvingDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά τον τοκετό χωρίς Τ.Σ.", daysSinceCalving),
					})
				}
			}
		}

		// Rules 3, 6, 7, 8, 9: Cow has AIs in current cycle
		if len(cycleAIs) > 0 {
			// Rule 7: abnormal_cycle between consecutive AIs in current cycle
			for k := 1; k < len(cycleAIs); k++ {
				prevDate, ok1 := parseDate(cycleAIs[k-1].AIDate)
				currDate, ok2 := parseDate(cycleAIs[k].AIDate)
				if ok1 && ok2 {
					diff := DaysBetween(prevDate, currDate)
					if diff < th.AbnormalCycleMinDays || diff > th.AbnormalCycleMaxDays {
						addItem("abnormal_cycle", AlertItem{
							CowID:         cow.ID,
							EarTag:        cow.EarTag,
							Name:          cow.Name,
							Days:          diff,
							ReferenceDate: cycleAIs[k].AIDate,
							Detail:        fmt.Sprintf("Διάστημα %d ημερών μεταξύ διαδοχικών Τ.Σ.", diff),
						})
					}
				}
			}

			lastAI := cycleAIs[len(cycleAIs)-1]
			if aiDate, ok := parseDate(lastAI.AIDate); ok {
				daysSinceAI := DaysBetween(aiDate, asOf)

				// Rule 3: post_ai_heat (not confirmed)
				if lastAI.PregnancyResult != "confirmed" &&
					daysSinceAI >= th.PostAIEstrusMinDays && daysSinceAI <= th.PostAIEstrusMaxDays {
					addItem("post_ai_heat", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceAI,
						ReferenceDate: lastAI.AIDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά την τελευταία Τ.Σ.", daysSinceAI),
					})
				}

				// Rule 6: pregnancy_check (pending only)
				if lastAI.PregnancyResult == "pending" &&
					daysSinceAI >= th.PregCheckMinDays && daysSinceAI <= th.PregCheckMaxDays {
					addItem("pregnancy_check", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceAI,
						ReferenceDate: lastAI.AIDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά την τελευταία Τ.Σ.", daysSinceAI),
					})
				}

				// Rule 8: dry_off (active status, not negative)
				if cow.Status == "active" && lastAI.PregnancyResult != "negative" &&
					daysSinceAI >= th.DryOffMinDays && daysSinceAI <= th.DryOffMaxDays {
					addItem("dry_off", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceAI,
						ReferenceDate: lastAI.AIDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά την τελευταία Τ.Σ. (για ξηρά περίοδο)", daysSinceAI),
					})
				}

				// Rule 9: calving_due (not negative)
				if lastAI.PregnancyResult != "negative" &&
					daysSinceAI >= th.CalvingDueMinDays && daysSinceAI <= th.CalvingDueMaxDays {
					addItem("calving_due", AlertItem{
						CowID:         cow.ID,
						EarTag:        cow.EarTag,
						Name:          cow.Name,
						Days:          daysSinceAI,
						ReferenceDate: lastAI.AIDate,
						Detail:        fmt.Sprintf("%d ημέρες μετά την τελευταία Τ.Σ. (αναμενόμενος τοκετός)", daysSinceAI),
					})
				}
			}
		}
	}

	if categoryFilter != "" {
		filtered := make([]AlertCategory, 0, 1)
		total := 0
		for _, c := range cats {
			if c.Key == categoryFilter {
				filtered = append(filtered, c)
				total += c.Count
			}
		}
		return Report{
			AsOf:        asOf.Format("2006-01-02"),
			TotalAlerts: total,
			Categories:  filtered,
		}, nil
	}

	total := 0
	for _, c := range cats {
		total += c.Count
	}
	return Report{
		AsOf:        asOf.Format("2006-01-02"),
		TotalAlerts: total,
		Categories:  cats,
	}, nil
}

func loadActiveCows(ctx context.Context, conn *sql.DB) ([]cowRow, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT id, ear_tag, name, birth_date, status FROM cows WHERE status != 'archived' ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []cowRow
	for rows.Next() {
		var c cowRow
		if err := rows.Scan(&c.ID, &c.EarTag, &c.Name, &c.BirthDate, &c.Status); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func loadLastCalvings(ctx context.Context, conn *sql.DB) (map[int64]calvingInfo, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT cow_id, cycle_number, calving_date
		 FROM calvings
		 ORDER BY cow_id ASC, cycle_number ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make(map[int64]calvingInfo)
	for rows.Next() {
		var cowID int64
		var info calvingInfo
		if err := rows.Scan(&cowID, &info.CycleNumber, &info.CalvingDate); err != nil {
			return nil, err
		}
		// Since ordered by cycle_number ASC, last assignment is the highest cycle.
		out[cowID] = info
	}
	return out, rows.Err()
}

type cowCycleKey struct {
	cowID int64
	cycle int
}

func loadInseminations(ctx context.Context, conn *sql.DB) (map[cowCycleKey][]aiInfo, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT cow_id, cycle_number, ai_date, pregnancy_result
		 FROM inseminations
		 ORDER BY cow_id ASC, cycle_number ASC, ai_date ASC, id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make(map[cowCycleKey][]aiInfo)
	for rows.Next() {
		var cowID int64
		var cycle int
		var info aiInfo
		if err := rows.Scan(&cowID, &cycle, &info.AIDate, &info.PregnancyResult); err != nil {
			return nil, err
		}
		k := cowCycleKey{cowID: cowID, cycle: cycle}
		out[k] = append(out[k], info)
	}
	return out, rows.Err()
}

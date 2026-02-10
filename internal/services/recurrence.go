package services

import (
	"errors"
	"fmt"
	"time"

	rrule "github.com/teambition/rrule-go"
	"github.com/pocketbase/pocketbase/core"
)

// RecurrenceInput holds the form fields for building an RRULE.
type RecurrenceInput struct {
	Frequency string // "daily", "weekly", "monthly", "yearly"
	Interval  int    // Every N periods (default 1)
	// End condition (only one should be set)
	EndNever  bool
	EndCount  int    // After N occurrences
	EndDate   string // Until this date "2006-01-02"
	// For weekly: comma-separated days "MO,WE,FR"
	ByDay string
	// For monthly: day of month (1-31)
	ByMonthDay int
}

// BuildRRule converts a RecurrenceInput into an RRULE string.
func BuildRRule(input RecurrenceInput, dtstart time.Time) (string, error) {
	var freq rrule.Frequency
	switch input.Frequency {
	case "daily":
		freq = rrule.DAILY
	case "weekly":
		freq = rrule.WEEKLY
	case "monthly":
		freq = rrule.MONTHLY
	case "yearly":
		freq = rrule.YEARLY
	default:
		return "", errors.New("invalid frequency")
	}

	interval := input.Interval
	if interval <= 0 {
		interval = 1
	}

	ro := rrule.ROption{
		Freq:    freq,
		Dtstart: dtstart,
		Interval: interval,
	}

	if !input.EndNever {
		if input.EndCount > 0 {
			ro.Count = input.EndCount
		} else if input.EndDate != "" {
			t, err := time.Parse("2006-01-02", input.EndDate)
			if err != nil {
				return "", errors.New("invalid end date")
			}
			ro.Until = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		}
	}

	if input.ByMonthDay > 0 {
		ro.Bymonthday = []int{input.ByMonthDay}
	}

	r, err := rrule.NewRRule(ro)
	if err != nil {
		return "", fmt.Errorf("invalid recurrence rule: %w", err)
	}

	return r.String(), nil
}

// GenerateOccurrences returns occurrence dates for an RRULE between start and end.
func GenerateOccurrences(ruleStr string, start, end time.Time) ([]time.Time, error) {
	r, err := rrule.StrToRRule(ruleStr)
	if err != nil {
		return nil, err
	}
	r.DTStart(start)
	return r.Between(start, end, true), nil
}

// CreateRecurringSeries creates individual expectation records for each occurrence.
// template is the base record with all fields already set (but not saved).
// Returns the series_id used.
func CreateRecurringSeries(app core.App, teamID, userID string, template *core.Record, ruleStr string, endDate *time.Time) (string, error) {
	start := template.GetDateTime("date").Time()

	// Determine generation horizon: 2 years or endDate, whichever is earlier
	horizon := time.Now().AddDate(2, 0, 0)
	if endDate != nil && endDate.Before(horizon) {
		horizon = *endDate
	}

	occurrences, err := GenerateOccurrences(ruleStr, start, horizon)
	if err != nil {
		return "", err
	}
	if len(occurrences) == 0 {
		return "", errors.New("recurrence rule produces no occurrences")
	}

	seriesID := generateSeriesID()

	collection, err := app.FindCollectionByNameOrId("entries")
	if err != nil {
		return "", err
	}

	for _, date := range occurrences {
		rec := core.NewRecord(collection)
		// Copy fields from template
		rec.Set("team", teamID)
		rec.Set("created_by", userID)
		rec.Set("is_expectation", true)
		rec.Set("kind", template.GetString("kind"))
		rec.Set("date", date)
		rec.Set("account", template.GetString("account"))
		rec.Set("amount", template.GetFloat("amount"))
		rec.Set("commodity", template.GetString("commodity"))
		rec.Set("from_commodity", template.GetString("from_commodity"))
		rec.Set("to_commodity", template.GetString("to_commodity"))
		rec.Set("rate", template.GetFloat("rate"))
		rec.Set("payee", template.GetString("payee"))
		rec.Set("description", template.GetString("description"))
		rec.Set("tags", template.GetStringSlice("tags"))
		rec.Set("status", "pending")
		rec.Set("series_id", seriesID)
		rec.Set("recurrence_rule", ruleStr)
		if endDate != nil {
			rec.Set("recurrence_end", *endDate)
		}

		if err := app.Save(rec); err != nil {
			return seriesID, err
		}
	}

	return seriesID, nil
}

// CancelFutureOccurrences deletes pending expectations in a series after a given date.
func CancelFutureOccurrences(app core.App, teamID, seriesID string, afterDate time.Time) error {
	records, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && series_id = {:series} && is_expectation = true && status = 'pending' && date > {:after}",
		"",
		0, 0,
		map[string]any{
			"team":   teamID,
			"series": seriesID,
			"after":  afterDate.Format(time.RFC3339),
		},
	)
	if err != nil {
		return err
	}
	for _, r := range records {
		if err := app.Delete(r); err != nil {
			return err
		}
	}
	return nil
}

// generateSeriesID creates a unique series ID using current time + random suffix.
func generateSeriesID() string {
	return fmt.Sprintf("series_%d", time.Now().UnixNano())
}

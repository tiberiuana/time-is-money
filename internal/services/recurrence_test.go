package services

import (
	"strings"
	"testing"
	"time"

	"time-is-money/internal/testhelpers"

	"github.com/pocketbase/pocketbase/core"
)

// ---- BuildRRule tests ----

func TestBuildRRule_Monthly(t *testing.T) {
	start := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "monthly",
		Interval:  1,
		EndNever:  true,
	}
	rule, err := BuildRRule(input, start)
	if err != nil {
		t.Fatalf("BuildRRule() error = %v", err)
	}
	if rule == "" {
		t.Fatal("expected non-empty rule string")
	}
	if !strings.Contains(rule, "FREQ=MONTHLY") {
		t.Errorf("expected FREQ=MONTHLY in rule, got %q", rule)
	}
}

func TestBuildRRule_Weekly(t *testing.T) {
	start := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "weekly",
		Interval:  2,
		EndNever:  true,
	}
	rule, err := BuildRRule(input, start)
	if err != nil {
		t.Fatalf("BuildRRule() error = %v", err)
	}
	if !strings.Contains(rule, "FREQ=WEEKLY") {
		t.Errorf("expected FREQ=WEEKLY, got %q", rule)
	}
	if !strings.Contains(rule, "INTERVAL=2") {
		t.Errorf("expected INTERVAL=2, got %q", rule)
	}
}

func TestBuildRRule_Yearly(t *testing.T) {
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "yearly",
		Interval:  1,
		EndNever:  true,
	}
	rule, err := BuildRRule(input, start)
	if err != nil {
		t.Fatalf("BuildRRule() error = %v", err)
	}
	if !strings.Contains(rule, "FREQ=YEARLY") {
		t.Errorf("expected FREQ=YEARLY, got %q", rule)
	}
}

func TestBuildRRule_Daily(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "daily",
		Interval:  1,
		EndCount:  5,
	}
	rule, err := BuildRRule(input, start)
	if err != nil {
		t.Fatalf("BuildRRule() error = %v", err)
	}
	if !strings.Contains(rule, "FREQ=DAILY") {
		t.Errorf("expected FREQ=DAILY, got %q", rule)
	}
	if !strings.Contains(rule, "COUNT=5") {
		t.Errorf("expected COUNT=5, got %q", rule)
	}
}

func TestBuildRRule_WithEndDate(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "monthly",
		Interval:  1,
		EndDate:   "2026-06-30",
	}
	rule, err := BuildRRule(input, start)
	if err != nil {
		t.Fatalf("BuildRRule() error = %v", err)
	}
	if !strings.Contains(rule, "UNTIL=") {
		t.Errorf("expected UNTIL= in rule, got %q", rule)
	}
}

func TestBuildRRule_InvalidFrequency(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "biweekly", // not a valid frequency
		Interval:  1,
		EndNever:  true,
	}
	_, err := BuildRRule(input, start)
	if err == nil {
		t.Fatal("expected error for invalid frequency, got nil")
	}
}

func TestBuildRRule_InvalidEndDate(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := RecurrenceInput{
		Frequency: "monthly",
		Interval:  1,
		EndDate:   "not-a-date",
	}
	_, err := BuildRRule(input, start)
	if err == nil {
		t.Fatal("expected error for invalid end date, got nil")
	}
}

func TestBuildRRule_DefaultInterval(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Interval=0 should default to 1
	input := RecurrenceInput{
		Frequency: "monthly",
		Interval:  0,
		EndNever:  true,
	}
	rule, err := BuildRRule(input, start)
	if err != nil {
		t.Fatalf("BuildRRule() error = %v", err)
	}
	if rule == "" {
		t.Fatal("expected non-empty rule")
	}
}

// ---- GenerateOccurrences tests ----

func TestGenerateOccurrences_Monthly(t *testing.T) {
	start := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)

	rule, err := BuildRRule(RecurrenceInput{Frequency: "monthly", Interval: 1, EndNever: true}, start)
	if err != nil {
		t.Fatal(err)
	}

	occurrences, err := GenerateOccurrences(rule, start, end)
	if err != nil {
		t.Fatalf("GenerateOccurrences() error = %v", err)
	}

	// Jan, Feb, Mar, Apr, May, Jun = 6 occurrences
	if len(occurrences) != 6 {
		t.Errorf("expected 6 monthly occurrences, got %d", len(occurrences))
	}

	// Check they are in chronological order
	for i := 1; i < len(occurrences); i++ {
		if !occurrences[i].After(occurrences[i-1]) {
			t.Errorf("occurrences not in order: %v >= %v", occurrences[i-1], occurrences[i])
		}
	}
}

func TestGenerateOccurrences_Weekly(t *testing.T) {
	start := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC) // Monday
	end := time.Date(2026, 1, 26, 0, 0, 0, 0, time.UTC)   // 3 more Mondays

	rule, err := BuildRRule(RecurrenceInput{Frequency: "weekly", Interval: 1, EndNever: true}, start)
	if err != nil {
		t.Fatal(err)
	}

	occurrences, err := GenerateOccurrences(rule, start, end)
	if err != nil {
		t.Fatalf("GenerateOccurrences() error = %v", err)
	}

	// Jan 5, 12, 19, 26 = 4 occurrences
	if len(occurrences) != 4 {
		t.Errorf("expected 4 weekly occurrences, got %d", len(occurrences))
	}
}

func TestGenerateOccurrences_Yearly(t *testing.T) {
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC)

	rule, err := BuildRRule(RecurrenceInput{Frequency: "yearly", Interval: 1, EndNever: true}, start)
	if err != nil {
		t.Fatal(err)
	}

	occurrences, err := GenerateOccurrences(rule, start, end)
	if err != nil {
		t.Fatalf("GenerateOccurrences() error = %v", err)
	}

	// 2024, 2025, 2026, 2027 = 4 occurrences
	if len(occurrences) != 4 {
		t.Errorf("expected 4 yearly occurrences, got %d", len(occurrences))
	}
}

func TestGenerateOccurrences_EmptyRange(t *testing.T) {
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	// End is before start
	end := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	rule, err := BuildRRule(RecurrenceInput{Frequency: "monthly", Interval: 1, EndNever: true}, start)
	if err != nil {
		t.Fatal(err)
	}

	occurrences, err := GenerateOccurrences(rule, start, end)
	if err != nil {
		t.Fatalf("GenerateOccurrences() error = %v", err)
	}

	if len(occurrences) != 0 {
		t.Errorf("expected 0 occurrences for empty range, got %d", len(occurrences))
	}
}

func TestGenerateOccurrences_InvalidRule(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	_, err := GenerateOccurrences("FREQ=INVALID;INTERVAL=1", start, end)
	if err == nil {
		t.Fatal("expected error for invalid RRULE, got nil")
	}
}

// ---- CreateRecurringSeries / CancelFutureOccurrences tests ----

func TestCreateRecurringSeries_GeneratesRecords(t *testing.T) {
	env, userID, teamID := testhelpers.MustSetup(t)
	defer env.Cleanup()

	account, err := testhelpers.CreateAccount(env.App, teamID, "Checking", "checking", "EUR", true)
	if err != nil {
		t.Fatal(err)
	}

	// Build a template record (not yet saved, just used as data source)
	collection, err := env.App.FindCollectionByNameOrId("entries")
	if err != nil {
		t.Fatal(err)
	}
	template := newTestTemplateRecord(collection, teamID, account.Id)

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	template.Set("date", start)

	endDate := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	rule, err := BuildRRule(RecurrenceInput{Frequency: "monthly", Interval: 1, EndNever: true}, start)
	if err != nil {
		t.Fatal(err)
	}

	seriesID, err := CreateRecurringSeries(env.App, teamID, userID, template, rule, &endDate)
	if err != nil {
		t.Fatalf("CreateRecurringSeries() error = %v", err)
	}
	if seriesID == "" {
		t.Fatal("expected non-empty series ID")
	}

	// Verify the records were created in the database
	records, err := env.App.FindRecordsByFilter(
		"entries",
		"team = {:team} && series_id = {:series} && is_expectation = true",
		"date", 0, 0,
		map[string]any{"team": teamID, "series": seriesID},
	)
	if err != nil {
		t.Fatal(err)
	}

	// Jan, Feb, Mar, Apr = 4 occurrences
	if len(records) != 4 {
		t.Errorf("expected 4 recurring records, got %d", len(records))
	}

	// All should have status=pending
	for _, r := range records {
		if r.GetString("status") != "pending" {
			t.Errorf("expected status=pending, got %q", r.GetString("status"))
		}
		if r.GetString("series_id") != seriesID {
			t.Errorf("expected series_id=%q, got %q", seriesID, r.GetString("series_id"))
		}
	}
}

func TestCancelFutureOccurrences(t *testing.T) {
	env, userID, teamID := testhelpers.MustSetup(t)
	defer env.Cleanup()

	account, err := testhelpers.CreateAccount(env.App, teamID, "Checking", "checking", "EUR", true)
	if err != nil {
		t.Fatal(err)
	}

	collection, err := env.App.FindCollectionByNameOrId("entries")
	if err != nil {
		t.Fatal(err)
	}
	template := newTestTemplateRecord(collection, teamID, account.Id)

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	template.Set("date", start)

	endDate := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	rule, err := BuildRRule(RecurrenceInput{Frequency: "monthly", Interval: 1, EndNever: true}, start)
	if err != nil {
		t.Fatal(err)
	}

	seriesID, err := CreateRecurringSeries(env.App, teamID, userID, template, rule, &endDate)
	if err != nil {
		t.Fatal(err)
	}

	// Cancel occurrences after March 1
	cancelAfter := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if err := CancelFutureOccurrences(env.App, teamID, seriesID, cancelAfter); err != nil {
		t.Fatalf("CancelFutureOccurrences() error = %v", err)
	}

	// Count remaining records
	remaining, err := env.App.FindRecordsByFilter(
		"entries",
		"team = {:team} && series_id = {:series} && is_expectation = true",
		"date", 0, 0,
		map[string]any{"team": teamID, "series": seriesID},
	)
	if err != nil {
		t.Fatal(err)
	}

	// Jan, Feb, Mar should remain (Apr, May, Jun cancelled)
	if len(remaining) != 3 {
		t.Errorf("expected 3 remaining records after cancel, got %d", len(remaining))
	}
}

// newTestTemplateRecord creates an unsaved entry record for use as a template.
func newTestTemplateRecord(collection *core.Collection, teamID, accountID string) *core.Record {
	rec := core.NewRecord(collection)
	rec.Set("team", teamID)
	rec.Set("kind", "transaction")
	rec.Set("account", accountID)
	rec.Set("commodity", "EUR")
	rec.Set("amount", int64(50000))
	rec.Set("payee", "Test Payee")
	rec.Set("description", "Test recurring")
	rec.Set("is_expectation", true)
	return rec
}

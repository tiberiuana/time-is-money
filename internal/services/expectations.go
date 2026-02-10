package services

import (
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// MarkOverdueExpectations updates pending expectations whose date has passed to "overdue".
func MarkOverdueExpectations(app core.App, teamID string) error {
	now := time.Now()

	records, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && is_expectation = true && status = 'pending' && date < {:now}",
		"",
		0, 0,
		map[string]any{
			"team": teamID,
			"now":  now.Format(time.RFC3339),
		},
	)
	if err != nil {
		return err
	}

	for _, r := range records {
		r.Set("status", "overdue")
		if err := app.Save(r); err != nil {
			return err
		}
	}
	return nil
}

// TryAutoMatch checks if a newly created entry exactly matches a pending/overdue expectation
// (same date, payee, amount, account, commodity) and links them if found.
func TryAutoMatch(app core.App, teamID string, entry *core.Record) {
	if entry.GetBool("is_expectation") {
		return // Don't try to match expectations against each other
	}

	entryDate := entry.GetDateTime("date").Time()
	windowStart := entryDate.AddDate(0, -1, 0)
	windowEnd := entryDate.AddDate(0, 1, 0)
	accountID := entry.GetString("account")
	commodity := entry.GetString("commodity")
	amount := int64(entry.GetFloat("amount"))
	payee := entry.GetString("payee")

	filter := "team = {:team} && is_expectation = true && (status = 'pending' || status = 'overdue') && matched_entry = '' && date >= {:start} && date <= {:end}"
	params := map[string]any{
		"team":  teamID,
		"start": windowStart.Format(time.RFC3339),
		"end":   windowEnd.Format(time.RFC3339),
	}
	if accountID != "" {
		filter += " && account = {:account}"
		params["account"] = accountID
	}
	if commodity != "" {
		filter += " && commodity = {:commodity}"
		params["commodity"] = commodity
	}

	candidates, err := app.FindRecordsByFilter("entries", filter, "date", 50, 0, params)
	if err != nil {
		return
	}

	for _, exp := range candidates {
		expDate := exp.GetDateTime("date").Time()
		expAmount := int64(exp.GetFloat("amount"))
		expPayee := exp.GetString("payee")

		// Exact match: same date, payee, and amount
		if expDate.Equal(entryDate) && expPayee == payee && expAmount == amount {
			exp.Set("status", "matched")
			exp.Set("matched_entry", entry.Id)
			if err := app.Save(exp); err != nil {
				continue
			}
			entry.Set("matched_entry", exp.Id)
			_ = app.Save(entry)
			return // Only match to one expectation
		}
	}
}

// GetMatchCandidates returns unmatched entries near an expectation's date for manual matching.
func GetMatchCandidates(app core.App, teamID string, exp *core.Record) ([]*core.Record, error) {
	expDate := exp.GetDateTime("date").Time()
	windowStart := expDate.AddDate(0, -1, 0)
	windowEnd := expDate.AddDate(0, 1, 0)
	accountID := exp.GetString("account")
	commodity := exp.GetString("commodity")

	filter := "team = {:team} && is_expectation = false && matched_entry = '' && date >= {:start} && date <= {:end}"
	params := map[string]any{
		"team":  teamID,
		"start": windowStart.Format(time.RFC3339),
		"end":   windowEnd.Format(time.RFC3339),
	}
	if accountID != "" {
		filter += " && account = {:account}"
		params["account"] = accountID
	}
	if commodity != "" {
		filter += " && commodity = {:commodity}"
		params["commodity"] = commodity
	}

	return app.FindRecordsByFilter("entries", filter, "date", 50, 0, params)
}

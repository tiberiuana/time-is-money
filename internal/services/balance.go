package services

import (
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// Discrepancy represents a mismatch between computed and asserted balance.
type Discrepancy struct {
	Computed   int64 // What the balance should be based on prior data
	Asserted   int64 // What the balance assertion declares
	Difference int64 // Asserted - Computed
}

// CalculateBalance computes the balance of an account in a given commodity as of asOfDate.
// It finds the most recent balance assertion before asOfDate and sums all transactions since.
func CalculateBalance(app core.App, teamID, accountID, commodity string, asOfDate time.Time) (int64, error) {
	// Find the most recent balance assertion at or before asOfDate
	assertions, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && account = {:account} && commodity = {:commodity} && kind = 'balance_assertion' && is_expectation = false && date <= {:date}",
		"-date",
		1,
		0,
		map[string]any{
			"team":      teamID,
			"account":   accountID,
			"commodity": commodity,
			"date":      asOfDate.UTC().Format("2006-01-02 15:04:05.000Z"),
		},
	)
	if err != nil {
		return 0, err
	}

	var balance int64
	var startDate time.Time

	if len(assertions) > 0 {
		balance = int64(assertions[0].GetFloat("amount"))
		startDate = assertions[0].GetDateTime("date").Time()
	}
	// If no assertion found, balance starts at 0 from the beginning of time (zero value).

	// Sum all transactions between startDate (exclusive) and asOfDate (inclusive)
	transactions, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && account = {:account} && commodity = {:commodity} && kind = 'transaction' && is_expectation = false && date > {:start} && date <= {:end}",
		"date",
		0,
		0,
		map[string]any{
			"team":      teamID,
			"account":   accountID,
			"commodity": commodity,
			"start":     startDate.UTC().Format("2006-01-02 15:04:05.000Z"),
			"end":       asOfDate.UTC().Format("2006-01-02 15:04:05.000Z"),
		},
	)
	if err != nil {
		return 0, err
	}

	for _, tx := range transactions {
		balance += int64(tx.GetFloat("amount"))
	}

	return balance, nil
}

// CheckDiscrepancy checks whether a balance assertion matches the computed balance.
// Returns nil if there is no discrepancy, or a *Discrepancy if they differ.
func CheckDiscrepancy(app core.App, teamID string, assertionRecord *core.Record) (*Discrepancy, error) {
	accountID := assertionRecord.GetString("account")
	commodity := assertionRecord.GetString("commodity")
	assertionDate := assertionRecord.GetDateTime("date").Time()
	asserted := int64(assertionRecord.GetFloat("amount"))

	// Compute balance just before this assertion's date to avoid including the assertion itself
	justBefore := assertionDate.Add(-time.Second)
	computed, err := CalculateBalance(app, teamID, accountID, commodity, justBefore)
	if err != nil {
		return nil, err
	}

	if computed == asserted {
		return nil, nil
	}

	return &Discrepancy{
		Computed:   computed,
		Asserted:   asserted,
		Difference: asserted - computed,
	}, nil
}

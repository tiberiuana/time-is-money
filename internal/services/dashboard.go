package services

import (
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// AccountSummary holds a single account's current balance for dashboard display.
type AccountSummary struct {
	ID               string
	Name             string
	Type             string
	Institution      string
	PrimaryCurrency  string
	CurrencyDecimals int
	CurrencySymbol   string
	Balance          int64
	FormattedBalance string
	IsAsset          bool
	IsArchived       bool
}

// DashboardSummary holds all computed data for the dashboard.
type DashboardSummary struct {
	NetWorth          int64
	NetWorthFormatted string
	BaseCurrency      string
	AccountSummaries  []AccountSummary
	PendingCount      int
	OverdueCount      int
}

// GetDashboardSummary computes the full dashboard data for a team.
func GetDashboardSummary(app core.App, teamID string) (*DashboardSummary, error) {
	team, err := app.FindRecordById("teams", teamID)
	if err != nil {
		return nil, err
	}
	baseCurrency := team.GetString("base_currency")

	// Get all active accounts
	accounts, err := GetTeamAccounts(app, teamID, false)
	if err != nil {
		return nil, err
	}

	// Load commodity map for decimal/symbol lookup
	commodityMap, err := buildCommodityMap(app, teamID)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	// Build account summaries and accumulate net worth
	var netWorth int64
	summaries := make([]AccountSummary, 0, len(accounts))

	for _, acct := range accounts {
		primaryCurrency := acct.GetString("primary_currency")
		isAsset := acct.GetBool("is_asset")

		dec, sym := getCommodityDisplayInfo(commodityMap, primaryCurrency)

		balance, err := CalculateBalance(app, teamID, acct.Id, primaryCurrency, now)
		if err != nil {
			balance = 0
		}

		// Convert to base currency for net worth
		balanceInBase := convertToBaseCurrency(app, teamID, balance, primaryCurrency, baseCurrency, commodityMap, now)

		if isAsset {
			netWorth += balanceInBase
		} else {
			netWorth -= balanceInBase
		}

		formattedBalance := FormatAmountWithSymbol(balance, dec, primaryCurrency, sym)

		summaries = append(summaries, AccountSummary{
			ID:               acct.Id,
			Name:             acct.GetString("name"),
			Type:             acct.GetString("type"),
			Institution:      acct.GetString("institution"),
			PrimaryCurrency:  primaryCurrency,
			CurrencyDecimals: dec,
			CurrencySymbol:   sym,
			Balance:          balance,
			FormattedBalance: formattedBalance,
			IsAsset:          isAsset,
			IsArchived:       acct.GetBool("is_archived"),
		})
	}

	// Count expectations by status
	pendingCount, err := countExpectationsByStatus(app, teamID, "pending")
	if err != nil {
		pendingCount = 0
	}
	overdueCount, err := countExpectationsByStatus(app, teamID, "overdue")
	if err != nil {
		overdueCount = 0
	}

	// Format net worth
	baseDec, baseSym := getCommodityDisplayInfo(commodityMap, baseCurrency)
	netWorthFormatted := FormatAmountWithSymbol(netWorth, baseDec, baseCurrency, baseSym)

	return &DashboardSummary{
		NetWorth:          netWorth,
		NetWorthFormatted: netWorthFormatted,
		BaseCurrency:      baseCurrency,
		AccountSummaries:  summaries,
		PendingCount:      pendingCount,
		OverdueCount:      overdueCount,
	}, nil
}

// commodityMapEntry holds display info for a commodity.
type commodityMapEntry struct {
	Decimals int
	Symbol   string
}

// buildCommodityMap returns a map of commodity code → display info.
func buildCommodityMap(app core.App, teamID string) (map[string]commodityMapEntry, error) {
	result := make(map[string]commodityMapEntry)

	// System commodities (team = '')
	systemCommodities, err := app.FindRecordsByFilter(
		"commodities",
		"team = ''",
		"code",
		0, 0,
		nil,
	)
	if err == nil {
		for _, c := range systemCommodities {
			result[c.GetString("code")] = commodityMapEntry{
				Decimals: c.GetInt("decimals"),
				Symbol:   c.GetString("symbol"),
			}
		}
	}

	// Team commodities override system ones
	teamCommodities, err := app.FindRecordsByFilter(
		"commodities",
		"team = {:team}",
		"code",
		0, 0,
		map[string]any{"team": teamID},
	)
	if err == nil {
		for _, c := range teamCommodities {
			result[c.GetString("code")] = commodityMapEntry{
				Decimals: c.GetInt("decimals"),
				Symbol:   c.GetString("symbol"),
			}
		}
	}

	return result, nil
}

// getCommodityDisplayInfo returns decimals and symbol for a commodity code.
// Falls back to 2 decimals and the code as symbol if not found.
func getCommodityDisplayInfo(commodityMap map[string]commodityMapEntry, code string) (int, string) {
	if entry, ok := commodityMap[code]; ok {
		sym := entry.Symbol
		if sym == "" {
			sym = code
		}
		return entry.Decimals, sym
	}
	return 2, code
}

// convertToBaseCurrency converts an amount from one commodity to the base currency.
// Uses the most recent exchange rate entry. Returns the original amount if currencies match
// or if no exchange rate is available.
func convertToBaseCurrency(app core.App, teamID string, amount int64, fromCurrency, toCurrency string, commodityMap map[string]commodityMapEntry, asOf time.Time) int64 {
	if fromCurrency == toCurrency {
		return amount
	}

	// Look for the most recent exchange_rate entry: from_commodity → to_commodity
	rates, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && kind = 'exchange_rate' && is_expectation = false && from_commodity = {:from} && to_commodity = {:to} && date <= {:date}",
		"-date",
		1,
		0,
		map[string]any{
			"team": teamID,
			"from": fromCurrency,
			"to":   toCurrency,
			"date": asOf,
		},
	)

	if err == nil && len(rates) > 0 {
		rateRecord := rates[0]
		rate := int64(rateRecord.GetFloat("rate"))
		fromDec, _ := getCommodityDisplayInfo(commodityMap, fromCurrency)
		// rate is stored as: N units of toCurrency per 1 unit of fromCurrency,
		// scaled to fromCurrency's smallest unit.
		// Calculation: converted = amount * rate / 10^fromDec
		divisor := int64(1)
		for i := 0; i < fromDec; i++ {
			divisor *= 10
		}
		if divisor > 0 {
			return amount * rate / divisor
		}
		return amount * rate
	}

	// Try reverse rate: to_commodity → from_commodity
	reverseRates, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && kind = 'exchange_rate' && is_expectation = false && from_commodity = {:from} && to_commodity = {:to} && date <= {:date}",
		"-date",
		1,
		0,
		map[string]any{
			"team": teamID,
			"from": toCurrency,
			"to":   fromCurrency,
			"date": asOf,
		},
	)

	if err == nil && len(reverseRates) > 0 {
		rateRecord := reverseRates[0]
		rate := int64(rateRecord.GetFloat("rate"))
		toDec, _ := getCommodityDisplayInfo(commodityMap, toCurrency)
		if rate > 0 {
			// Invert: amount / rate * 10^toDec
			divisor := int64(1)
			for i := 0; i < toDec; i++ {
				divisor *= 10
			}
			return amount * divisor / rate
		}
	}

	// No exchange rate found - cannot convert; return amount as-is
	// (will be treated as base currency units, which is a best-effort approximation)
	return amount
}

// countExpectationsByStatus returns the number of expectations with the given status.
func countExpectationsByStatus(app core.App, teamID, status string) (int, error) {
	records, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && is_expectation = true && status = {:status}",
		"",
		0, 0,
		map[string]any{
			"team":   teamID,
			"status": status,
		},
	)
	if err != nil {
		return 0, err
	}
	return len(records), nil
}

package services

import (
	"sort"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// TimelineItem represents a single item in the timeline (entry or expectation).
type TimelineItem struct {
	Record        *core.Record
	IsExpectation bool
	Kind          string
	Date          time.Time
	Account       *core.Record
	AccountName   string
	Commodity     CommodityDisplay
	Amount        int64
	Payee         string
	Description   string
	Status        string // For expectations: pending, overdue, matched, ignored
	Tags          []*core.Record
	Discrepancy   *Discrepancy // Non-nil for balance assertions with a discrepancy
	// Transfer fields
	IsTransfer      bool
	LinkedEntryID   string
	PeerAccount     *core.Record
	PeerAccountName string
}

// CommodityDisplay holds display info for a commodity.
type CommodityDisplay struct {
	Code     string
	Symbol   string
	Decimals int
}

// TimelineFilter specifies what to include in the timeline.
type TimelineFilter struct {
	TeamID        string
	AccountID     string // Optional: filter to specific account
	ShowEntries   bool   // Include actual entries
	ShowExpected  bool   // Include expectations
	StartDate     *time.Time
	EndDate       *time.Time
	Limit         int  // 0 = no limit
	IncludeFuture bool // Include future-dated items
}

// DefaultTimelineFilter returns a filter that shows everything.
func DefaultTimelineFilter(teamID string) TimelineFilter {
	return TimelineFilter{
		TeamID:        teamID,
		ShowEntries:   true,
		ShowExpected:  true,
		IncludeFuture: true,
		Limit:         500, // Reasonable default limit
	}
}

// GetTimelineItems fetches entries and expectations based on the filter.
func GetTimelineItems(app core.App, filter TimelineFilter) ([]TimelineItem, error) {
	var items []TimelineItem

	// Build base filter expression
	baseFilter := "team = {:team}"
	params := map[string]any{"team": filter.TeamID}

	if filter.AccountID != "" {
		baseFilter += " && account = {:account}"
		params["account"] = filter.AccountID
	}

	// Fetch actual entries (is_expectation = false)
	if filter.ShowEntries {
		entryFilter := baseFilter + " && is_expectation = false"
		entries, err := app.FindRecordsByFilter(
			"entries",
			entryFilter,
			"-date", // Sort newest first
			filter.Limit,
			0,
			params,
		)
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			item, err := buildTimelineItem(app, entry, filter.TeamID)
			if err != nil {
				continue // Skip items that fail to build
			}
			items = append(items, item)
		}
	}

	// Fetch expectations (is_expectation = true)
	if filter.ShowExpected {
		expFilter := baseFilter + " && is_expectation = true"
		expectations, err := app.FindRecordsByFilter(
			"entries",
			expFilter,
			"-date", // Sort newest first
			filter.Limit,
			0,
			params,
		)
		if err != nil {
			return nil, err
		}

		for _, exp := range expectations {
			item, err := buildTimelineItem(app, exp, filter.TeamID)
			if err != nil {
				continue // Skip items that fail to build
			}
			items = append(items, item)
		}
	}

	// Sort all items by date (newest first)
	sort.Slice(items, func(i, j int) bool {
		return items[i].Date.After(items[j].Date)
	})

	// Apply limit after combining
	if filter.Limit > 0 && len(items) > filter.Limit {
		items = items[:filter.Limit]
	}

	return items, nil
}

// BuildTimelineItemFromRecord is the exported wrapper around buildTimelineItem,
// used by HTTP handlers that need to build a single item (e.g. the partial endpoint).
func BuildTimelineItemFromRecord(app core.App, record *core.Record, teamID string) (TimelineItem, error) {
	return buildTimelineItem(app, record, teamID)
}

// buildTimelineItem creates a TimelineItem from a record.
func buildTimelineItem(app core.App, record *core.Record, teamID string) (TimelineItem, error) {
	item := TimelineItem{
		Record:        record,
		IsExpectation: record.GetBool("is_expectation"),
		Kind:          record.GetString("kind"),
		Date:          record.GetDateTime("date").Time(),
		Amount:        int64(record.GetFloat("amount")),
		Payee:         record.GetString("payee"),
		Description:   record.GetString("description"),
		Status:        record.GetString("status"),
	}

	// Load account if present
	accountID := record.GetString("account")
	if accountID != "" {
		account, err := app.FindRecordById("accounts", accountID)
		if err == nil {
			item.Account = account
			item.AccountName = account.GetString("name")
		}
	}

	// Load commodity info
	commodityCode := record.GetString("commodity")
	if commodityCode != "" {
		item.Commodity = resolveCommodity(app, teamID, commodityCode)
	} else if item.Kind == "exchange_rate" {
		// For exchange rates, use from_commodity
		fromCode := record.GetString("from_commodity")
		if fromCode != "" {
			item.Commodity = resolveCommodity(app, teamID, fromCode)
		}
	}

	// Load tags
	tagIDs := record.GetStringSlice("tags")
	for _, tagID := range tagIDs {
		tag, err := app.FindRecordById("tags", tagID)
		if err == nil {
			item.Tags = append(item.Tags, tag)
		}
	}

	// Compute discrepancy for balance assertions
	if item.Kind == "balance_assertion" && !item.IsExpectation {
		discrepancy, err := CheckDiscrepancy(app, teamID, record)
		if err == nil {
			item.Discrepancy = discrepancy
		}
	}

	// Load transfer peer info
	linkedID := record.GetString("linked_entry")
	if linkedID != "" && item.Kind == "transaction" {
		item.IsTransfer = true
		item.LinkedEntryID = linkedID
		peer, err := app.FindRecordById("entries", linkedID)
		if err == nil {
			peerAccountID := peer.GetString("account")
			if peerAccountID != "" {
				peerAccount, err := app.FindRecordById("accounts", peerAccountID)
				if err == nil {
					item.PeerAccount = peerAccount
					item.PeerAccountName = peerAccount.GetString("name")
				}
			}
		}
	}

	return item, nil
}

// resolveCommodity looks up commodity info or returns defaults.
func resolveCommodity(app core.App, teamID, code string) CommodityDisplay {
	// Try to find commodity record
	commodity, err := findCommodity(app, teamID, code)
	if err != nil || commodity == nil {
		// Default to 2 decimals, code as symbol
		return CommodityDisplay{
			Code:     code,
			Symbol:   code,
			Decimals: 2,
		}
	}

	symbol := commodity.GetString("symbol")
	if symbol == "" {
		symbol = code
	}

	return CommodityDisplay{
		Code:     code,
		Symbol:   symbol,
		Decimals: commodity.GetInt("decimals"),
	}
}

// findCommodity looks for a commodity by code (system first, then team).
func findCommodity(app core.App, teamID, code string) (*core.Record, error) {
	// First check for system commodity (team = null)
	systemCommodities, err := app.FindRecordsByFilter(
		"commodities",
		"team = '' && code = {:code}",
		"",
		1, 0,
		map[string]any{"code": code},
	)
	if err == nil && len(systemCommodities) > 0 {
		return systemCommodities[0], nil
	}

	// Then check for team commodity
	teamCommodities, err := app.FindRecordsByFilter(
		"commodities",
		"team = {:team} && code = {:code}",
		"",
		1, 0,
		map[string]any{"team": teamID, "code": code},
	)
	if err == nil && len(teamCommodities) > 0 {
		return teamCommodities[0], nil
	}

	return nil, nil
}

// GroupTimelineByDate groups timeline items by date.
func GroupTimelineByDate(items []TimelineItem, loc *time.Location) []TimelineGroup {
	if loc == nil {
		loc = time.UTC
	}

	groups := make(map[string]*TimelineGroup)
	var order []string

	for _, item := range items {
		dateKey := item.Date.In(loc).Format("2006-01-02")
		if _, exists := groups[dateKey]; !exists {
			groups[dateKey] = &TimelineGroup{
				Date:      item.Date.In(loc).Truncate(24 * time.Hour),
				DateLabel: formatDateLabel(item.Date.In(loc)),
				Items:     []TimelineItem{},
			}
			order = append(order, dateKey)
		}
		groups[dateKey].Items = append(groups[dateKey].Items, item)
	}

	// Build result in order
	result := make([]TimelineGroup, 0, len(order))
	for _, key := range order {
		result = append(result, *groups[key])
	}

	return result
}

// TimelineGroup holds items for a single date.
type TimelineGroup struct {
	Date      time.Time
	DateLabel string
	Items     []TimelineItem
}

// formatDateLabel creates a user-friendly date label.
func formatDateLabel(t time.Time) string {
	now := time.Now()
	today := now.Truncate(24 * time.Hour)
	date := t.Truncate(24 * time.Hour)

	switch {
	case date.Equal(today):
		return "Today"
	case date.Equal(today.AddDate(0, 0, -1)):
		return "Yesterday"
	case date.Equal(today.AddDate(0, 0, 1)):
		return "Tomorrow"
	case date.After(today) && date.Before(today.AddDate(0, 0, 7)):
		return t.Format("Monday") // Show day name for upcoming week
	case date.Year() == now.Year():
		return t.Format("Jan 2") // Show "Jan 2" for current year
	default:
		return t.Format("Jan 2, 2006") // Full date for other years
	}
}

// GetKindIcon returns the Tabler icon class for an entry kind.
func GetKindIcon(kind string) string {
	switch kind {
	case "transaction":
		return "ti-arrows-exchange"
	case "balance_assertion":
		return "ti-check"
	case "exchange_rate":
		return "ti-currency-exchange"
	case "event":
		return "ti-calendar-event"
	default:
		return "ti-circle"
	}
}

// GetKindLabel returns a human-readable label for an entry kind.
func GetKindLabel(kind string) string {
	switch kind {
	case "transaction":
		return "Transaction"
	case "balance_assertion":
		return "Balance"
	case "exchange_rate":
		return "Exchange Rate"
	case "event":
		return "Event"
	default:
		return kind
	}
}

// GetStatusColor returns the color class for an expectation status.
// For pending expectations, it checks if the date has passed (overdue).
func GetStatusColor(status string, date time.Time) string {
	if status == "pending" && date.Before(time.Now()) {
		return "red" // overdue
	}
	switch status {
	case "pending":
		return "blue"
	case "matched":
		return "green"
	case "ignored":
		return "secondary"
	default:
		return "secondary"
	}
}

// GetStatusLabel returns a human-readable label for an expectation status.
// For pending expectations, it checks if the date has passed (overdue).
func GetStatusLabel(status string, date time.Time) string {
	if status == "pending" && date.Before(time.Now()) {
		return "Overdue"
	}
	switch status {
	case "pending":
		return "Pending"
	case "matched":
		return "Matched"
	case "ignored":
		return "Ignored"
	default:
		return status
	}
}

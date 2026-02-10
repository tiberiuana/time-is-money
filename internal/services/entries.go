package services

import (
	"errors"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// EntryKinds lists valid entry kinds.
var EntryKinds = []string{"transaction", "balance_assertion", "exchange_rate", "event"}

// EntryInput holds validated input for creating/updating an entry.
type EntryInput struct {
	Kind          string
	Date          string // "2006-01-02" or "2006-01-02T15:04"
	AccountID     string
	Amount        string // Raw user input
	Commodity     string
	FromCommodity string
	ToCommodity   string
	Rate          string // Raw user input for exchange rate
	Payee         string
	Description   string
	TagIDs        []string
	IsExpectation bool
}

// ValidateEntry validates entry input.
// accountRecord may be nil if account lookup already happened elsewhere.
func ValidateEntry(app core.App, teamID string, input EntryInput) error {
	// Validate kind
	validKind := false
	for _, k := range EntryKinds {
		if input.Kind == k {
			validKind = true
			break
		}
	}
	if !validKind {
		return errors.New("invalid entry kind")
	}

	// Validate date
	if strings.TrimSpace(input.Date) == "" {
		return errors.New("date is required")
	}
	if _, err := parseEntryDate(input.Date); err != nil {
		return errors.New("invalid date format")
	}

	switch input.Kind {
	case "transaction", "balance_assertion":
		if input.AccountID == "" {
			return errors.New("account is required for " + input.Kind)
		}
		// Verify account belongs to team
		account, err := app.FindRecordById("accounts", input.AccountID)
		if err != nil {
			return errors.New("account not found")
		}
		if account.GetString("team") != teamID {
			return errors.New("account does not belong to this team")
		}
		if strings.TrimSpace(input.Commodity) == "" {
			return errors.New("commodity is required for " + input.Kind)
		}
		if strings.TrimSpace(input.Amount) == "" {
			return errors.New("amount is required for " + input.Kind)
		}
		// Validate amount is parseable
		decimals := getCommodityDecimals(app, teamID, input.Commodity)
		_, err = ParseAmount(input.Amount, decimals)
		if err != nil {
			return errors.New("invalid amount: " + err.Error())
		}

	case "exchange_rate":
		if strings.TrimSpace(input.FromCommodity) == "" {
			return errors.New("from_commodity is required for exchange rate")
		}
		if strings.TrimSpace(input.ToCommodity) == "" {
			return errors.New("to_commodity is required for exchange rate")
		}
		if strings.TrimSpace(input.Rate) == "" {
			return errors.New("rate is required for exchange rate")
		}
		_, err := ParseAmount(input.Rate, 8) // Use 8 decimals for rate precision
		if err != nil {
			return errors.New("invalid rate: " + err.Error())
		}

	case "event":
		if strings.TrimSpace(input.Description) == "" {
			return errors.New("description is required for event")
		}
	}

	// Validate tags belong to team
	for _, tagID := range input.TagIDs {
		tag, err := app.FindRecordById("tags", tagID)
		if err != nil {
			return errors.New("tag not found: " + tagID)
		}
		if tag.GetString("team") != teamID {
			return errors.New("tag does not belong to this team")
		}
	}

	return nil
}

// getCommodityDecimals returns the decimal places for a commodity code.
// Falls back to 2 if the commodity is not found.
func getCommodityDecimals(app core.App, teamID, code string) int {
	commodity, err := GetCommodityByCode(app, teamID, code)
	if err != nil || commodity == nil {
		return 2
	}
	return commodity.GetInt("decimals")
}

// parseEntryDate parses a date string in multiple formats.
func parseEntryDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)

	// Try full datetime format first
	if t, err := time.Parse("2006-01-02T15:04", dateStr); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02T15:04:05", dateStr); err == nil {
		return t, nil
	}
	// Try date-only format
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		// Default to end of day per spec
		return t.Add(23*time.Hour + 59*time.Minute + 59*time.Second), nil
	}
	return time.Time{}, errors.New("invalid date format")
}

// ParseEntryDate is the exported version for use in handlers.
func ParseEntryDate(dateStr string) (time.Time, error) {
	return parseEntryDate(dateStr)
}

// GetCommodityDecimalsForEntry returns decimal places for entry amount display.
func GetCommodityDecimalsForEntry(app core.App, teamID, code string) int {
	return getCommodityDecimals(app, teamID, code)
}

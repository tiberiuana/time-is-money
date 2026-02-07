package services

import (
	"errors"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// CommodityInput holds validated input for creating/updating a commodity.
type CommodityInput struct {
	Code     string
	Name     string
	Symbol   string
	Type     string
	Decimals int
}

// CommodityPreset represents a common commodity for quick-add.
type CommodityPreset struct {
	Code     string
	Name     string
	Symbol   string
	Type     string
	Decimals int
}

// CommonCommodities provides presets for frequently used commodities.
var CommonCommodities = []CommodityPreset{
	{Code: "EUR", Name: "Euro", Symbol: "€", Type: "currency", Decimals: 2},
	{Code: "USD", Name: "US Dollar", Symbol: "$", Type: "currency", Decimals: 2},
	{Code: "GBP", Name: "British Pound", Symbol: "£", Type: "currency", Decimals: 2},
	{Code: "CHF", Name: "Swiss Franc", Symbol: "Fr", Type: "currency", Decimals: 2},
	{Code: "JPY", Name: "Japanese Yen", Symbol: "¥", Type: "currency", Decimals: 0},
	{Code: "BTC", Name: "Bitcoin", Symbol: "₿", Type: "crypto", Decimals: 8},
	{Code: "ETH", Name: "Ethereum", Symbol: "Ξ", Type: "crypto", Decimals: 8},
}

// CommodityTypes lists valid commodity types.
var CommodityTypes = []string{"currency", "stock", "crypto", "other"}

// ValidateCommodity checks commodity data before save.
// If existingID is non-empty, it's an update; otherwise it's a create.
func ValidateCommodity(app core.App, teamID string, input CommodityInput, existingID string) error {
	// Validate code (required, uppercase)
	if input.Code == "" {
		return errors.New("commodity code is required")
	}
	if len(input.Code) > 10 {
		return errors.New("commodity code must be 10 characters or less")
	}

	// Validate decimals (0-8)
	if input.Decimals < 0 || input.Decimals > 8 {
		return errors.New("decimals must be between 0 and 8")
	}

	// Validate type
	validType := false
	for _, t := range CommodityTypes {
		if input.Type == t {
			validType = true
			break
		}
	}
	if !validType {
		return errors.New("invalid commodity type")
	}

	// Check for code uniqueness within team
	// Also check that team commodities don't override system commodities
	code := strings.ToUpper(input.Code)

	// Check for system commodity with same code (team = null)
	systemCommodity, err := app.FindFirstRecordByFilter(
		"commodities",
		"team = '' && code = {:code}",
		map[string]any{"code": code},
	)
	if err == nil && systemCommodity != nil {
		// System commodity exists
		if existingID == "" || existingID != systemCommodity.Id {
			return errors.New("a system commodity with this code already exists")
		}
	}

	// Check for team commodity with same code
	teamCommodity, err := app.FindFirstRecordByFilter(
		"commodities",
		"team = {:team} && code = {:code}",
		map[string]any{"team": teamID, "code": code},
	)
	if err == nil && teamCommodity != nil {
		// Team commodity exists - allow if it's the one being edited
		if existingID == "" || existingID != teamCommodity.Id {
			return errors.New("a commodity with this code already exists in your team")
		}
	}

	return nil
}

// CanDeleteCommodity checks if a commodity is in use.
// Returns (canDelete, reason).
func CanDeleteCommodity(app core.App, teamID, commodityID string) (bool, string) {
	// Get the commodity to check its code
	commodity, err := app.FindRecordById("commodities", commodityID)
	if err != nil {
		return false, "commodity not found"
	}

	code := commodity.GetString("code")

	// Check if it's the team's base currency
	team, err := app.FindRecordById("teams", teamID)
	if err == nil && team.GetString("base_currency") == code {
		return false, "cannot delete the team's base currency"
	}

	// Check if used by any accounts (primary_currency field)
	account, err := app.FindFirstRecordByFilter(
		"accounts",
		"team = {:team} && primary_currency = {:code}",
		map[string]any{"team": teamID, "code": code},
	)
	if err == nil && account != nil {
		return false, "commodity is used by account: " + account.GetString("name")
	}

	// Check if used by any entries (commodity field)
	entry, err := app.FindFirstRecordByFilter(
		"entries",
		"team = {:team} && commodity = {:code}",
		map[string]any{"team": teamID, "code": code},
	)
	if err == nil && entry != nil {
		return false, "commodity is used by entries in the journal"
	}

	return true, ""
}

// CanChangeDecimals checks if decimals can be changed for a commodity.
// Returns false if there are existing entries using this commodity.
func CanChangeDecimals(app core.App, teamID, commodityCode string) bool {
	entry, err := app.FindFirstRecordByFilter(
		"entries",
		"team = {:team} && commodity = {:code}",
		map[string]any{"team": teamID, "code": commodityCode},
	)
	return err != nil || entry == nil
}

// GetTeamCommodities returns all commodities visible to a team.
// This includes system commodities (team = null) and team-specific commodities.
func GetTeamCommodities(app core.App, teamID string) ([]*core.Record, error) {
	// Get system commodities (team = null/empty)
	systemCommodities, err := app.FindRecordsByFilter(
		"commodities",
		"team = ''",
		"code",
		0, 0,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// Get team commodities
	teamCommodities, err := app.FindRecordsByFilter(
		"commodities",
		"team = {:team}",
		"code",
		0, 0,
		map[string]any{"team": teamID},
	)
	if err != nil {
		return nil, err
	}

	// Combine: team commodities can override system commodities with same code
	codeMap := make(map[string]*core.Record)
	for _, c := range systemCommodities {
		codeMap[c.GetString("code")] = c
	}
	for _, c := range teamCommodities {
		codeMap[c.GetString("code")] = c
	}

	// Convert back to slice and sort by code
	result := make([]*core.Record, 0, len(codeMap))
	for _, c := range codeMap {
		result = append(result, c)
	}

	return result, nil
}

// GetCommodityByCode finds a commodity by code, checking team first then system.
func GetCommodityByCode(app core.App, teamID, code string) (*core.Record, error) {
	code = strings.ToUpper(code)

	// Try team-specific first
	commodity, err := app.FindFirstRecordByFilter(
		"commodities",
		"team = {:team} && code = {:code}",
		map[string]any{"team": teamID, "code": code},
	)
	if err == nil && commodity != nil {
		return commodity, nil
	}

	// Try system commodity
	commodity, err = app.FindFirstRecordByFilter(
		"commodities",
		"team = '' && code = {:code}",
		map[string]any{"code": code},
	)
	if err == nil && commodity != nil {
		return commodity, nil
	}

	return nil, errors.New("commodity not found")
}

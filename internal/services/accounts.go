package services

import (
	"errors"
	"sort"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// AccountInput holds validated input for creating/updating an account.
type AccountInput struct {
	Name             string
	Type             string
	Institution      string
	PrimaryCurrency  string
	AllowedCurrencies []string
	IsAsset          bool
	IsArchived       bool
	SortOrder        int
}

// AccountTypes lists valid account types.
var AccountTypes = []string{"checking", "savings", "credit_card", "loan", "mortgage", "investment", "wallet", "custom"}

// AccountTypeLabels maps account types to human-readable labels.
var AccountTypeLabels = map[string]string{
	"checking":    "Checking Account",
	"savings":     "Savings Account",
	"credit_card": "Credit Card",
	"loan":        "Loan",
	"mortgage":    "Mortgage",
	"investment":  "Investment Account",
	"wallet":      "Wallet",
	"custom":      "Custom",
}

// AccountTypeIcons maps account types to Tabler icon classes.
var AccountTypeIcons = map[string]string{
	"checking":    "ti-building-bank",
	"savings":     "ti-pig-money",
	"credit_card": "ti-credit-card",
	"loan":        "ti-receipt",
	"mortgage":    "ti-home",
	"investment":  "ti-chart-line",
	"wallet":      "ti-wallet",
	"custom":      "ti-dots",
}

// AccountTypeColors maps account types to Tabler color classes.
var AccountTypeColors = map[string]string{
	"checking":    "blue",
	"savings":     "green",
	"credit_card": "orange",
	"loan":        "red",
	"mortgage":    "purple",
	"investment":  "cyan",
	"wallet":      "yellow",
	"custom":      "secondary",
}

// ValidateAccount checks account data before save.
// If existingID is non-empty, it's an update; otherwise it's a create.
func ValidateAccount(app core.App, teamID string, input AccountInput, existingID string) error {
	// Validate name (required)
	if strings.TrimSpace(input.Name) == "" {
		return errors.New("account name is required")
	}

	// Validate type
	validType := false
	for _, t := range AccountTypes {
		if input.Type == t {
			validType = true
			break
		}
	}
	if !validType {
		return errors.New("invalid account type")
	}

	// Validate primary currency (required)
	if strings.TrimSpace(input.PrimaryCurrency) == "" {
		return errors.New("primary currency is required")
	}

	// Check if primary currency exists (either system or team commodity)
	_, err := GetCommodityByCode(app, teamID, input.PrimaryCurrency)
	if err != nil {
		// Allow using any commodity code even if not defined (per spec, commodities are optional)
		// This is valid per implementation.md: "Commodity codes are stored as plain strings"
	}

	// Check for name uniqueness within team
	existingAccount, err := app.FindFirstRecordByFilter(
		"accounts",
		"team = {:team} && name = {:name}",
		map[string]any{"team": teamID, "name": input.Name},
	)
	if err == nil && existingAccount != nil {
		// Account with this name exists - allow if it's the one being edited
		if existingID == "" || existingID != existingAccount.Id {
			return errors.New("an account with this name already exists")
		}
	}

	return nil
}

// CanDeleteAccount checks if an account can be deleted.
// Returns (canDelete, reason).
func CanDeleteAccount(app core.App, accountID string) (bool, string) {
	// Check if account has any entries
	entry, err := app.FindFirstRecordByFilter(
		"entries",
		"account = {:account}",
		map[string]any{"account": accountID},
	)
	if err == nil && entry != nil {
		return false, "account has existing entries"
	}

	return true, ""
}

// GetTeamAccounts returns all accounts for a team.
// If includeArchived is false, only active accounts are returned.
func GetTeamAccounts(app core.App, teamID string, includeArchived bool) ([]*core.Record, error) {
	filter := "team = {:team}"
	if !includeArchived {
		filter += " && is_archived = false"
	}

	accounts, err := app.FindRecordsByFilter(
		"accounts",
		filter,
		"sort_order, name",
		0, 0,
		map[string]any{"team": teamID},
	)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

// GetInstitutions returns unique institution names for a team's accounts.
// Used for autocomplete suggestions.
func GetInstitutions(app core.App, teamID string) ([]string, error) {
	accounts, err := app.FindRecordsByFilter(
		"accounts",
		"team = {:team}",
		"institution",
		0, 0,
		map[string]any{"team": teamID},
	)
	if err != nil {
		return nil, err
	}

	// Collect unique non-empty institutions
	institutionSet := make(map[string]struct{})
	for _, account := range accounts {
		institution := strings.TrimSpace(account.GetString("institution"))
		if institution != "" {
			institutionSet[institution] = struct{}{}
		}
	}

	// Convert to sorted slice
	institutions := make([]string, 0, len(institutionSet))
	for inst := range institutionSet {
		institutions = append(institutions, inst)
	}
	sort.Strings(institutions)

	return institutions, nil
}

// GetAccountTypeLabel returns the human-readable label for an account type.
func GetAccountTypeLabel(accountType string) string {
	if label, ok := AccountTypeLabels[accountType]; ok {
		return label
	}
	return accountType
}

// GetAccountTypeIcon returns the Tabler icon class for an account type.
func GetAccountTypeIcon(accountType string) string {
	if icon, ok := AccountTypeIcons[accountType]; ok {
		return icon
	}
	return "ti-dots"
}

// GetAccountTypeColor returns the Tabler color class for an account type.
func GetAccountTypeColor(accountType string) string {
	if color, ok := AccountTypeColors[accountType]; ok {
		return color
	}
	return "secondary"
}

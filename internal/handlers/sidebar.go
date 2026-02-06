package handlers

import (
	"sort"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// SidebarData holds data for rendering the sidebar.
type SidebarData struct {
	TeamName     string
	Institutions []InstitutionGroup
}

// InstitutionGroup groups accounts by institution.
type InstitutionGroup struct {
	Key      string // URL-safe key for HTML IDs
	Name     string // Institution name, or "Other" for accounts without institution
	Accounts []AccountSummary
}

// AccountSummary is minimal account info for sidebar.
type AccountSummary struct {
	ID   string
	Name string
	Type string
	Icon string // Tabler icon class based on type
}

// accountTypeIcons maps account types to Tabler icon classes.
var accountTypeIcons = map[string]string{
	"checking":    "ti-building-bank",
	"savings":     "ti-pig-money",
	"credit_card": "ti-credit-card",
	"loan":        "ti-receipt",
	"mortgage":    "ti-home",
	"investment":  "ti-chart-line",
	"wallet":      "ti-wallet",
	"custom":      "ti-dots",
}

// getAccountIcon returns the Tabler icon class for an account type.
func getAccountIcon(accountType string) string {
	if icon, ok := accountTypeIcons[accountType]; ok {
		return icon
	}
	return "ti-dots"
}

// getSidebarData builds sidebar data for the current team.
func getSidebarData(app core.App, teamID string) (*SidebarData, error) {
	// Find team
	team, err := app.FindRecordById("teams", teamID)
	if err != nil {
		return nil, err
	}

	// Get accounts for this team, excluding archived
	accounts, err := app.FindRecordsByFilter(
		"accounts",
		"team = {:team} && is_archived = false",
		"sort_order, name",
		0, 0,
		map[string]any{"team": teamID},
	)
	if err != nil {
		return nil, err
	}

	// Group accounts by institution
	institutionMap := make(map[string][]AccountSummary)
	for _, account := range accounts {
		institution := account.GetString("institution")
		if institution == "" {
			institution = "Other"
		}

		summary := AccountSummary{
			ID:   account.Id,
			Name: account.GetString("name"),
			Type: account.GetString("type"),
			Icon: getAccountIcon(account.GetString("type")),
		}

		institutionMap[institution] = append(institutionMap[institution], summary)
	}

	// Convert to sorted slice of InstitutionGroups
	var institutions []InstitutionGroup
	for name, accts := range institutionMap {
		// Sort accounts within each institution alphabetically
		sort.Slice(accts, func(i, j int) bool {
			return strings.ToLower(accts[i].Name) < strings.ToLower(accts[j].Name)
		})

		institutions = append(institutions, InstitutionGroup{
			Key:      makeKey(name),
			Name:     name,
			Accounts: accts,
		})
	}

	// Sort institutions alphabetically, but put "Other" at the end
	sort.Slice(institutions, func(i, j int) bool {
		if institutions[i].Name == "Other" {
			return false
		}
		if institutions[j].Name == "Other" {
			return true
		}
		return strings.ToLower(institutions[i].Name) < strings.ToLower(institutions[j].Name)
	})

	return &SidebarData{
		TeamName:     team.GetString("name"),
		Institutions: institutions,
	}, nil
}

// makeKey creates a URL-safe key from a string.
func makeKey(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	// Remove any non-alphanumeric characters except hyphens
	var result strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// Package seed populates the database with realistic test data for development and testing.
// Data is static and deterministic: the same records are created on every run.
// Run via: go run . seed --scale=1
package seed

import (
	"fmt"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// Seed creates test teams, users, commodities, accounts, entries, expectations and tags.
// scale is a multiplier for record counts: 1x, 10x, 100x, 1000x.
// Running seed twice will attempt to re-create records and skip those that already exist.
func Seed(app core.App, scale int) error {
	if scale < 1 {
		scale = 1
	}
	fmt.Printf("Seeding database at %dx scale...\n", scale)

	// Reference time: use a fixed date so data is reproducible.
	now := time.Date(2026, 2, 11, 12, 0, 0, 0, time.UTC)

	// -------------------------------------------------------------------
	// Users
	// -------------------------------------------------------------------
	alice, err := findOrCreateUser(app, "alice@test.com", "password123", "Alice")
	if err != nil {
		return fmt.Errorf("create alice: %w", err)
	}
	bob, err := findOrCreateUser(app, "bob@test.com", "password123", "Bob")
	if err != nil {
		return fmt.Errorf("create bob: %w", err)
	}
	carol, err := findOrCreateUser(app, "carol@test.com", "password123", "Carol")
	if err != nil {
		return fmt.Errorf("create carol: %w", err)
	}

	// -------------------------------------------------------------------
	// Teams
	// -------------------------------------------------------------------
	teamA, err := findOrCreateTeam(app, "Team A", "EUR", "Europe/Berlin")
	if err != nil {
		return fmt.Errorf("create team A: %w", err)
	}
	teamB, err := findOrCreateTeam(app, "Team B", "USD", "America/New_York")
	if err != nil {
		return fmt.Errorf("create team B: %w", err)
	}

	// -------------------------------------------------------------------
	// Team memberships
	// -------------------------------------------------------------------
	if err := findOrCreateMember(app, teamA.Id, alice.Id, "owner"); err != nil {
		return fmt.Errorf("add alice to team A: %w", err)
	}
	if err := findOrCreateMember(app, teamA.Id, bob.Id, "member"); err != nil {
		return fmt.Errorf("add bob to team A: %w", err)
	}
	if err := findOrCreateMember(app, teamB.Id, carol.Id, "owner"); err != nil {
		return fmt.Errorf("add carol to team B: %w", err)
	}

	// -------------------------------------------------------------------
	// Per-team data
	// -------------------------------------------------------------------
	if err := seedTeamData(app, teamA.Id, "EUR", now, scale); err != nil {
		return fmt.Errorf("seed team A data: %w", err)
	}
	if err := seedTeamData(app, teamB.Id, "USD", now, scale); err != nil {
		return fmt.Errorf("seed team B data: %w", err)
	}

	fmt.Println("Seeding complete.")
	return nil
}

// seedTeamData creates commodities, accounts, tags, entries and expectations for one team.
func seedTeamData(app core.App, teamID, baseCurrency string, now time.Time, scale int) error {
	// Commodities (5 per team, in addition to system commodities)
	commodityCodes := teamCommodityCodes(baseCurrency)
	for _, c := range commodityCodes {
		if err := findOrCreateCommodity(app, teamID, c.code, c.name, c.symbol, c.decimals, c.typ); err != nil {
			return fmt.Errorf("commodity %s: %w", c.code, err)
		}
	}

	// Accounts (5 per team)
	accounts, err := createTeamAccounts(app, teamID, baseCurrency)
	if err != nil {
		return err
	}

	// Tags (10 per team)
	tags, err := createTeamTags(app, teamID)
	if err != nil {
		return err
	}

	// Entries (50 * scale per team) — actual journal entries
	entriesCount := 50 * scale
	if err := createTeamEntries(app, teamID, baseCurrency, accounts, tags, now, entriesCount); err != nil {
		return err
	}

	// Expectations (20 * scale per team — mix of pending, overdue, matched)
	expectationsCount := 20 * scale
	if err := createTeamExpectations(app, teamID, baseCurrency, accounts, tags, now, expectationsCount); err != nil {
		return err
	}

	return nil
}

// ---------------------------------------------------------------------------
// Users
// ---------------------------------------------------------------------------

func findOrCreateUser(app core.App, email, password, name string) (*core.Record, error) {
	existing, err := app.FindAuthRecordByEmail("users", email)
	if err == nil {
		return existing, nil
	}

	collection, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	record.Set("email", email)
	record.Set("name", name)
	record.SetPassword(password)
	record.Set("emailVisibility", true)

	if err := app.Save(record); err != nil {
		return nil, err
	}
	fmt.Printf("  Created user: %s\n", email)
	return record, nil
}

// ---------------------------------------------------------------------------
// Teams
// ---------------------------------------------------------------------------

func findOrCreateTeam(app core.App, name, baseCurrency, timezone string) (*core.Record, error) {
	existing, err := app.FindFirstRecordByFilter(
		"teams",
		"name = {:name}",
		map[string]any{"name": name},
	)
	if err == nil {
		return existing, nil
	}

	collection, err := app.FindCollectionByNameOrId("teams")
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	record.Set("name", name)
	record.Set("base_currency", baseCurrency)
	record.Set("timezone", timezone)

	if err := app.Save(record); err != nil {
		return nil, err
	}
	fmt.Printf("  Created team: %s\n", name)
	return record, nil
}

// ---------------------------------------------------------------------------
// Team members
// ---------------------------------------------------------------------------

func findOrCreateMember(app core.App, teamID, userID, role string) error {
	existing, err := app.FindFirstRecordByFilter(
		"team_members",
		"team = {:team} && user = {:user}",
		map[string]any{"team": teamID, "user": userID},
	)
	if err == nil && existing != nil {
		return nil
	}

	collection, err := app.FindCollectionByNameOrId("team_members")
	if err != nil {
		return err
	}

	record := core.NewRecord(collection)
	record.Set("team", teamID)
	record.Set("user", userID)
	record.Set("role", role)

	return app.Save(record)
}

// ---------------------------------------------------------------------------
// Commodities
// ---------------------------------------------------------------------------

type commodityDef struct {
	code, name, symbol, typ string
	decimals                 int
}

func teamCommodityCodes(baseCurrency string) []commodityDef {
	// 5 team-specific commodities (complementing the system-wide EUR/USD/BTC)
	if baseCurrency == "EUR" {
		return []commodityDef{
			{"GBP", "British Pound", "£", "currency", 2},
			{"CHF", "Swiss Franc", "CHF", "currency", 2},
			{"ETH", "Ethereum", "Ξ", "crypto", 8},
			{"AAPL", "Apple Inc.", "AAPL", "stock", 2},
			{"MILES", "Airline Miles", "mi", "other", 0},
		}
	}
	return []commodityDef{
		{"EUR", "Euro", "€", "currency", 2},
		{"GBP", "British Pound", "£", "currency", 2},
		{"ETH", "Ethereum", "Ξ", "crypto", 8},
		{"GOOGL", "Alphabet Inc.", "GOOGL", "stock", 2},
		{"MILES", "Airline Miles", "mi", "other", 0},
	}
}

func findOrCreateCommodity(app core.App, teamID, code, name, symbol string, decimals int, typ string) error {
	existing, err := app.FindFirstRecordByFilter(
		"commodities",
		"team = {:team} && code = {:code}",
		map[string]any{"team": teamID, "code": code},
	)
	if err == nil && existing != nil {
		return nil
	}

	collection, err := app.FindCollectionByNameOrId("commodities")
	if err != nil {
		return err
	}

	record := core.NewRecord(collection)
	record.Set("team", teamID)
	record.Set("code", code)
	record.Set("name", name)
	record.Set("symbol", symbol)
	record.Set("decimals", decimals)
	record.Set("type", typ)

	return app.Save(record)
}

// ---------------------------------------------------------------------------
// Accounts
// ---------------------------------------------------------------------------

type accountDef struct {
	name, typ, institution, currency string
	isAsset                          bool
}

func teamAccountDefs(baseCurrency string) []accountDef {
	return []accountDef{
		{"Main Checking", "checking", "Local Bank", baseCurrency, true},
		{"Savings", "savings", "Local Bank", baseCurrency, true},
		{"Credit Card", "credit_card", "Visa", baseCurrency, false},
		{"Investment Portfolio", "investment", "Fidelity", baseCurrency, true},
		{"Cash Wallet", "wallet", "", baseCurrency, true},
	}
}

func createTeamAccounts(app core.App, teamID, baseCurrency string) ([]*core.Record, error) {
	defs := teamAccountDefs(baseCurrency)
	accounts := make([]*core.Record, 0, len(defs))

	for _, def := range defs {
		existing, err := app.FindFirstRecordByFilter(
			"accounts",
			"team = {:team} && name = {:name}",
			map[string]any{"team": teamID, "name": def.name},
		)
		if err == nil && existing != nil {
			accounts = append(accounts, existing)
			continue
		}

		collection, err := app.FindCollectionByNameOrId("accounts")
		if err != nil {
			return nil, err
		}

		record := core.NewRecord(collection)
		record.Set("team", teamID)
		record.Set("name", def.name)
		record.Set("type", def.typ)
		record.Set("institution", def.institution)
		record.Set("primary_currency", def.currency)
		record.Set("is_asset", def.isAsset)
		record.Set("is_archived", false)

		if err := app.Save(record); err != nil {
			return nil, fmt.Errorf("create account %s: %w", def.name, err)
		}
		accounts = append(accounts, record)
	}

	return accounts, nil
}

// ---------------------------------------------------------------------------
// Tags
// ---------------------------------------------------------------------------

var tagDefs = []struct {
	name, color string
}{
	{"groceries", "#4CAF50"},
	{"rent", "#F44336"},
	{"salary", "#2196F3"},
	{"utilities", "#FF9800"},
	{"transport", "#9C27B0"},
	{"dining", "#E91E63"},
	{"healthcare", "#00BCD4"},
	{"entertainment", "#FF5722"},
	{"savings", "#607D8B"},
	{"insurance", "#795548"},
}

func createTeamTags(app core.App, teamID string) ([]*core.Record, error) {
	tags := make([]*core.Record, 0, len(tagDefs))

	for _, def := range tagDefs {
		existing, err := app.FindFirstRecordByFilter(
			"tags",
			"team = {:team} && name = {:name}",
			map[string]any{"team": teamID, "name": def.name},
		)
		if err == nil && existing != nil {
			tags = append(tags, existing)
			continue
		}

		collection, err := app.FindCollectionByNameOrId("tags")
		if err != nil {
			return nil, err
		}

		record := core.NewRecord(collection)
		record.Set("team", teamID)
		record.Set("name", def.name)
		record.Set("color", def.color)

		if err := app.Save(record); err != nil {
			return nil, fmt.Errorf("create tag %s: %w", def.name, err)
		}
		tags = append(tags, record)
	}

	return tags, nil
}

// ---------------------------------------------------------------------------
// Entries
// ---------------------------------------------------------------------------

// entryTemplate describes one repeating entry pattern.
type entryTemplate struct {
	kind        string
	payee       string
	description string
	// amount in base currency cents (positive = income, negative = expense)
	amount    int64
	tagIdx    int // index into tags slice (mod len)
	accountIdx int // index into accounts slice
	// days relative to "now": negative = past, positive = future
	dayOffset int
}

// staticEntryTemplates are the patterns used to produce deterministic entries.
// For 50 entries we cycle through these templates.
var staticEntryTemplates = []entryTemplate{
	{"transaction", "Employer", "Monthly salary", 350000, 2, 0, -30},
	{"transaction", "Supermarket", "Weekly groceries", -8500, 0, 0, -28},
	{"transaction", "Landlord", "Rent payment", -120000, 1, 2, -27},
	{"transaction", "Electric Co.", "Electricity bill", -7500, 3, 0, -25},
	{"transaction", "Gas station", "Fuel", -6000, 4, 2, -24},
	{"transaction", "Restaurant", "Dinner out", -4500, 5, 4, -23},
	{"transaction", "Pharmacy", "Medication", -2200, 6, 0, -22},
	{"transaction", "Cinema", "Movie tickets", -3000, 7, 0, -21},
	{"transaction", "Insurance Co.", "Car insurance", -9500, 9, 0, -20},
	{"transaction", "Supermarket", "Groceries", -9200, 0, 0, -19},
	{"transaction", "Employer", "Bonus payment", 50000, 2, 0, -18},
	{"transaction", "Coffee Shop", "Coffee", -500, 5, 4, -17},
	{"transaction", "Bookstore", "Books", -3500, 7, 4, -16},
	{"transaction", "Gym", "Monthly membership", -4500, 4, 0, -15},
	{"transaction", "Supermarket", "Groceries", -8800, 0, 0, -14},
	{"transaction", "ATM Withdrawal", "Cash", -20000, 8, 0, -13},
	{"transaction", "Online Shop", "Clothing", -7200, 7, 2, -12},
	{"transaction", "Electric Co.", "Electricity", -6800, 3, 0, -11},
	{"transaction", "Gas station", "Fuel", -5800, 4, 2, -10},
	{"transaction", "Restaurant", "Lunch", -3200, 5, 4, -9},
	{"transaction", "Employer", "Monthly salary", 350000, 2, 0, -1},
	{"transaction", "Supermarket", "Groceries", -9100, 0, 0, -7},
	{"transaction", "Landlord", "Rent payment", -120000, 1, 0, -6},
	{"transaction", "Pharmacy", "Healthcare", -1800, 6, 0, -5},
	{"transaction", "Streaming Service", "Subscription", -1500, 7, 0, -4},
	{"balance_assertion", "", "Balance check - checking", 500000, -1, 0, -3},
	{"balance_assertion", "", "Balance check - savings", 1200000, -1, 1, -3},
	{"transaction", "Coffee Shop", "Coffee", -450, 5, 4, -2},
	{"transaction", "Transport", "Monthly pass", -8000, 4, 0, -2},
	{"exchange_rate", "", "", 0, -1, -1, -1},
	{"transaction", "Supermarket", "Groceries", -7500, 0, 0, -1},
	{"event", "", "Started new savings plan", 0, -1, -1, 0},
	{"transaction", "Restaurant", "Dinner", -5500, 5, 4, -1},
	{"transaction", "Gym", "Personal trainer", -6000, 4, 0, -3},
	{"transaction", "Online Shop", "Electronics", -15000, 7, 2, -4},
	{"transaction", "Insurance Co.", "Health insurance", -8500, 9, 0, -5},
	{"transaction", "ATM Withdrawal", "Cash", -15000, 8, 0, -6},
	{"transaction", "Bookstore", "Books", -2800, 7, 4, -8},
	{"transaction", "Streaming Service", "Subscription", -1500, 7, 0, -30},
	{"transaction", "Coffee Shop", "Coffee", -480, 5, 4, -12},
	{"transaction", "Gas station", "Fuel", -6200, 4, 2, -16},
	{"transaction", "Electric Co.", "Electricity", -7100, 3, 0, -18},
	{"transaction", "Pharmacy", "Medicine", -3200, 6, 0, -20},
	{"transaction", "Restaurant", "Lunch", -2900, 5, 4, -22},
	{"transaction", "Online Shop", "Home goods", -8900, 7, 2, -24},
	{"transaction", "Cinema", "Movie", -2400, 7, 4, -26},
	{"transaction", "Gym", "Membership", -4500, 4, 0, -28},
	{"transaction", "Coffee Shop", "Coffee", -520, 5, 4, -29},
	{"transaction", "Supermarket", "Weekly shop", -9800, 0, 0, -31},
	{"transaction", "Employer", "Monthly salary", 350000, 2, 0, -60},
}

func createTeamEntries(app core.App, teamID, baseCurrency string, accounts, tags []*core.Record, now time.Time, count int) error {
	// Check if entries already exist for this team
	existing, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && is_expectation = false",
		"",
		1, 0,
		map[string]any{"team": teamID},
	)
	if err == nil && len(existing) > 0 {
		return nil // Already seeded
	}

	collection, err := app.FindCollectionByNameOrId("entries")
	if err != nil {
		return err
	}

	// Find exchange rate commodity pair
	var fromCommodity, toCommodity string
	if baseCurrency == "EUR" {
		fromCommodity = "USD"
		toCommodity = "EUR"
	} else {
		fromCommodity = "EUR"
		toCommodity = "USD"
	}

	for i := 0; i < count; i++ {
		tmpl := staticEntryTemplates[i%len(staticEntryTemplates)]
		entryDate := now.AddDate(0, 0, tmpl.dayOffset-(i/len(staticEntryTemplates))*30)

		record := core.NewRecord(collection)
		record.Set("team", teamID)
		record.Set("is_expectation", false)
		record.Set("kind", tmpl.kind)
		record.Set("date", entryDate.Format(time.RFC3339))

		switch tmpl.kind {
		case "transaction":
			if tmpl.accountIdx >= 0 && tmpl.accountIdx < len(accounts) {
				record.Set("account", accounts[tmpl.accountIdx].Id)
			} else {
				record.Set("account", accounts[0].Id)
			}
			record.Set("amount", tmpl.amount)
			record.Set("commodity", baseCurrency)
			if tmpl.payee != "" {
				record.Set("payee", tmpl.payee)
			}
			if tmpl.description != "" {
				record.Set("description", tmpl.description)
			}
			if tmpl.tagIdx >= 0 && len(tags) > 0 {
				record.Set("tags", []string{tags[tmpl.tagIdx%len(tags)].Id})
			}

		case "balance_assertion":
			if tmpl.accountIdx >= 0 && tmpl.accountIdx < len(accounts) {
				record.Set("account", accounts[tmpl.accountIdx].Id)
			}
			record.Set("amount", tmpl.amount)
			record.Set("commodity", baseCurrency)
			if tmpl.description != "" {
				record.Set("description", tmpl.description)
			}

		case "exchange_rate":
			record.Set("from_commodity", fromCommodity)
			record.Set("to_commodity", toCommodity)
			// rate: 1 USD = 0.92 EUR → stored as 92000000 (8 decimals)
			record.Set("rate", int64(92000000))

		case "event":
			record.Set("description", tmpl.description)
		}

		if err := app.Save(record); err != nil {
			return fmt.Errorf("save entry %d: %w", i, err)
		}
	}

	return nil
}

// ---------------------------------------------------------------------------
// Expectations
// ---------------------------------------------------------------------------

type expectationTemplate struct {
	payee       string
	description string
	amount      int64
	accountIdx  int
	tagIdx      int
	dayOffset   int    // days from now (negative=overdue, positive=future)
	status      string // pending, overdue, matched, ignored
}

var staticExpectationTemplates = []expectationTemplate{
	// Future/pending
	{"Employer", "Expected salary", 350000, 0, 2, 15, "pending"},
	{"Landlord", "Rent due", -120000, 0, 1, 18, "pending"},
	{"Electric Co.", "Electricity bill", -7500, 0, 3, 20, "pending"},
	{"Gym", "Monthly membership", -4500, 0, 4, 22, "pending"},
	{"Streaming Service", "Subscription", -1500, 0, 7, 25, "pending"},
	{"Insurance Co.", "Car insurance", -9500, 0, 9, 28, "pending"},
	{"Employer", "Salary next month", 350000, 0, 2, 45, "pending"},
	{"Landlord", "Rent next month", -120000, 0, 1, 48, "pending"},
	{"Gas station", "Expected fuel", -6000, 2, 4, 10, "pending"},
	{"Supermarket", "Weekly groceries", -9000, 0, 0, 7, "pending"},
	// Overdue (past date, unmatched)
	{"Doctor", "Medical appointment", -8500, 0, 6, -5, "overdue"},
	{"Transport", "Monthly pass renewal", -8000, 0, 4, -8, "overdue"},
	{"Employer", "Expected bonus", 25000, 0, 2, -10, "overdue"},
	{"Online Shop", "Pending order", -4500, 2, 7, -12, "overdue"},
	{"Pharmacy", "Prescription refill", -2200, 0, 6, -15, "overdue"},
	// Matched (linked to an existing entry)
	{"Employer", "Salary (matched)", 350000, 0, 2, -30, "matched"},
	{"Landlord", "Rent (matched)", -120000, 0, 1, -27, "matched"},
	{"Electric Co.", "Electric bill (matched)", -7500, 0, 3, -25, "matched"},
	// Ignored
	{"Unknown Vendor", "Cancelled order", -2000, 0, 7, -20, "ignored"},
	{"Old subscription", "Cancelled service", -1000, 0, 7, -40, "ignored"},
}

func createTeamExpectations(app core.App, teamID, baseCurrency string, accounts, tags []*core.Record, now time.Time, count int) error {
	// Check if expectations already exist for this team
	existing, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && is_expectation = true",
		"",
		1, 0,
		map[string]any{"team": teamID},
	)
	if err == nil && len(existing) > 0 {
		return nil // Already seeded
	}

	collection, err := app.FindCollectionByNameOrId("entries")
	if err != nil {
		return err
	}

	for i := 0; i < count; i++ {
		tmpl := staticExpectationTemplates[i%len(staticExpectationTemplates)]
		// Spread repetitions further into the future
		dayOffset := tmpl.dayOffset + (i/len(staticExpectationTemplates))*30
		entryDate := now.AddDate(0, 0, dayOffset)

		record := core.NewRecord(collection)
		record.Set("team", teamID)
		record.Set("is_expectation", true)
		record.Set("kind", "transaction")
		record.Set("date", entryDate.Format(time.RFC3339))
		record.Set("status", tmpl.status)

		if tmpl.accountIdx >= 0 && tmpl.accountIdx < len(accounts) {
			record.Set("account", accounts[tmpl.accountIdx].Id)
		}
		record.Set("amount", tmpl.amount)
		record.Set("commodity", baseCurrency)
		if tmpl.payee != "" {
			record.Set("payee", tmpl.payee)
		}
		if tmpl.description != "" {
			record.Set("description", tmpl.description)
		}
		if tmpl.tagIdx >= 0 && len(tags) > 0 {
			record.Set("tags", []string{tags[tmpl.tagIdx%len(tags)].Id})
		}

		if err := app.Save(record); err != nil {
			return fmt.Errorf("save expectation %d: %w", i, err)
		}
	}

	return nil
}

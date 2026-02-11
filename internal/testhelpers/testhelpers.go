// Package testhelpers provides utilities for setting up test environments.
// It creates an in-memory Pocketbase app with all migrations applied,
// and helpers to create test data (users, teams, accounts, entries).
package testhelpers

import (
	"fmt"
	"os"
	"time"

	_ "time-is-money/internal/migrations"

	"github.com/pocketbase/pocketbase/core"
)

// NewTestApp creates a fresh PocketBase app with all migrations applied in a temp directory.
// Caller must call Cleanup() when done.
func NewTestApp() (*TestEnv, error) {
	dir, err := os.MkdirTemp("", "tim_test_*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}

	app := core.NewBaseApp(core.BaseAppConfig{
		DataDir:       dir,
		EncryptionEnv: "test_enc",
	})

	if err := app.Bootstrap(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("bootstrap: %w", err)
	}

	if err := app.RunAllMigrations(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// Disable log retention to avoid goroutine issues in tests.
	app.Settings().Logs.MaxDays = 0

	return &TestEnv{App: app, dir: dir}, nil
}

// TestEnv wraps a test PocketBase app instance.
type TestEnv struct {
	App *core.BaseApp
	dir string
}

// Cleanup removes the temp directory and resets bootstrap state.
func (e *TestEnv) Cleanup() {
	e.App.ResetBootstrapState()
	os.RemoveAll(e.dir)
}

// CreateUser creates a test user and returns the record.
func CreateUser(app core.App, email, password, name string) (*core.Record, error) {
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
	return record, nil
}

// CreateTeam creates a test team and returns the record.
func CreateTeam(app core.App, name, baseCurrency, timezone string) (*core.Record, error) {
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
	return record, nil
}

// AddTeamMember adds a user to a team as the given role.
func AddTeamMember(app core.App, teamID, userID, role string) (*core.Record, error) {
	collection, err := app.FindCollectionByNameOrId("team_members")
	if err != nil {
		return nil, err
	}
	record := core.NewRecord(collection)
	record.Set("team", teamID)
	record.Set("user", userID)
	record.Set("role", role)
	if err := app.Save(record); err != nil {
		return nil, err
	}
	return record, nil
}

// CreateAccount creates an account for a team.
func CreateAccount(app core.App, teamID, name, accountType, primaryCurrency string, isAsset bool) (*core.Record, error) {
	collection, err := app.FindCollectionByNameOrId("accounts")
	if err != nil {
		return nil, err
	}
	record := core.NewRecord(collection)
	record.Set("team", teamID)
	record.Set("name", name)
	record.Set("type", accountType)
	record.Set("primary_currency", primaryCurrency)
	record.Set("is_asset", isAsset)
	record.Set("is_archived", false)
	if err := app.Save(record); err != nil {
		return nil, err
	}
	return record, nil
}

// CreateTransaction creates a transaction entry.
func CreateTransaction(app core.App, teamID, userID, accountID, commodity string, amount int64, date time.Time, payee string) (*core.Record, error) {
	return createEntry(app, teamID, userID, accountID, "transaction", commodity, amount, date, payee, false, "")
}

// CreateBalanceAssertion creates a balance assertion entry.
func CreateBalanceAssertion(app core.App, teamID, userID, accountID, commodity string, amount int64, date time.Time) (*core.Record, error) {
	return createEntry(app, teamID, userID, accountID, "balance_assertion", commodity, amount, date, "", false, "")
}

// CreateExpectation creates an expectation entry.
func CreateExpectation(app core.App, teamID, userID, accountID, commodity string, amount int64, date time.Time, payee string) (*core.Record, error) {
	return createEntry(app, teamID, userID, accountID, "transaction", commodity, amount, date, payee, true, "pending")
}

func createEntry(app core.App, teamID, userID, accountID, kind, commodity string, amount int64, date time.Time, payee string, isExpectation bool, status string) (*core.Record, error) {
	collection, err := app.FindCollectionByNameOrId("entries")
	if err != nil {
		return nil, err
	}
	record := core.NewRecord(collection)
	record.Set("team", teamID)
	record.Set("created_by", userID)
	record.Set("kind", kind)
	record.Set("account", accountID)
	record.Set("commodity", commodity)
	record.Set("amount", amount)
	record.Set("date", date)
	record.Set("payee", payee)
	record.Set("is_expectation", isExpectation)
	if isExpectation && status != "" {
		record.Set("status", status)
	}
	if err := app.Save(record); err != nil {
		return nil, err
	}
	return record, nil
}

// MustSetup creates a complete test environment: app, user, team, member.
// Returns env, userID, teamID. Panics on error (for use in test setup).
func MustSetup(t interface{ Fatal(...any) }) (*TestEnv, string, string) {
	env, err := NewTestApp()
	if err != nil {
		t.Fatal("NewTestApp:", err)
	}

	user, err := CreateUser(env.App, "test@example.com", "password123", "Test User")
	if err != nil {
		env.Cleanup()
		t.Fatal("CreateUser:", err)
	}

	team, err := CreateTeam(env.App, "Test Team", "EUR", "UTC")
	if err != nil {
		env.Cleanup()
		t.Fatal("CreateTeam:", err)
	}

	if _, err := AddTeamMember(env.App, team.Id, user.Id, "owner"); err != nil {
		env.Cleanup()
		t.Fatal("AddTeamMember:", err)
	}

	return env, user.Id, team.Id
}


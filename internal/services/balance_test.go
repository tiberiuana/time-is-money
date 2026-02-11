package services

import (
	"testing"
	"time"

	"time-is-money/internal/testhelpers"
)

// balanceTestEnv holds shared test infrastructure for balance tests.
type balanceTestEnv struct {
	env     *testhelpers.TestEnv
	userID  string
	teamID  string
	account string // accountID of a EUR checking account
}

func setupBalanceTest(t *testing.T) *balanceTestEnv {
	t.Helper()
	env, userID, teamID := testhelpers.MustSetup(t)
	t.Cleanup(env.Cleanup)

	account, err := testhelpers.CreateAccount(env.App, teamID, "Checking", "checking", "EUR", true)
	if err != nil {
		t.Fatal("CreateAccount:", err)
	}
	return &balanceTestEnv{env: env, userID: userID, teamID: teamID, account: account.Id}
}

func TestCalculateBalance_NoData(t *testing.T) {
	bte := setupBalanceTest(t)

	asOf := time.Now()
	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", asOf)
	if err != nil {
		t.Fatalf("CalculateBalance() error = %v", err)
	}
	if balance != 0 {
		t.Errorf("expected balance 0 for empty account, got %d", balance)
	}
}

func TestCalculateBalance_OnlyTransactions(t *testing.T) {
	bte := setupBalanceTest(t)

	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	// +1000, +500, -200 → net 1300
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, base, "income"); err != nil {
		t.Fatal(err)
	}
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 50000, base.Add(time.Hour), "bonus"); err != nil {
		t.Fatal(err)
	}
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", -20000, base.Add(2*time.Hour), "rent"); err != nil {
		t.Fatal(err)
	}

	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", base.Add(3*time.Hour))
	if err != nil {
		t.Fatalf("CalculateBalance() error = %v", err)
	}
	if balance != 130000 {
		t.Errorf("expected 130000, got %d", balance)
	}
}

func TestCalculateBalance_SingleAssertion(t *testing.T) {
	bte := setupBalanceTest(t)

	assertionDate := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	if _, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 200000, assertionDate); err != nil {
		t.Fatal(err)
	}

	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", assertionDate)
	if err != nil {
		t.Fatalf("CalculateBalance() error = %v", err)
	}
	if balance != 200000 {
		t.Errorf("expected 200000, got %d", balance)
	}
}

func TestCalculateBalance_AssertionPlusTransactions(t *testing.T) {
	bte := setupBalanceTest(t)

	assertionDate := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	afterDate := time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC)

	// Old transactions before assertion should NOT be counted (assertion anchors the balance)
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 99999, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "old"); err != nil {
		t.Fatal(err)
	}

	// Balance assertion sets the anchor
	if _, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 500000, assertionDate); err != nil {
		t.Fatal(err)
	}

	// Transactions after assertion should be summed
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 10000, assertionDate.Add(time.Hour), "after1"); err != nil {
		t.Fatal(err)
	}
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", -5000, assertionDate.Add(2*time.Hour), "after2"); err != nil {
		t.Fatal(err)
	}

	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", afterDate)
	if err != nil {
		t.Fatalf("CalculateBalance() error = %v", err)
	}
	// assertion (500000) + 10000 - 5000 = 505000
	if balance != 505000 {
		t.Errorf("expected 505000, got %d", balance)
	}
}

func TestCalculateBalance_UsesLatestAssertion(t *testing.T) {
	bte := setupBalanceTest(t)

	// Two assertions: the later one should be used as anchor
	date1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	date2 := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	if _, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, date1); err != nil {
		t.Fatal(err)
	}
	if _, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 300000, date2); err != nil {
		t.Fatal(err)
	}

	asOf := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", asOf)
	if err != nil {
		t.Fatalf("CalculateBalance() error = %v", err)
	}
	// Should start from date2 assertion (300000), no transactions after
	if balance != 300000 {
		t.Errorf("expected 300000 (from latest assertion), got %d", balance)
	}
}

func TestCalculateBalance_AsOfDateExclusion(t *testing.T) {
	bte := setupBalanceTest(t)

	date := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	laterDate := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)

	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 10000, date, "tx"); err != nil {
		t.Fatal(err)
	}
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 20000, laterDate, "future"); err != nil {
		t.Fatal(err)
	}

	// Balance as-of date should not include transactions after
	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", date)
	if err != nil {
		t.Fatalf("CalculateBalance() error = %v", err)
	}
	if balance != 10000 {
		t.Errorf("expected 10000 (as-of first tx only), got %d", balance)
	}
}

func TestCalculateBalance_DifferentCommodities(t *testing.T) {
	bte := setupBalanceTest(t)

	date := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)

	// EUR transactions
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, date, "eur"); err != nil {
		t.Fatal(err)
	}
	// USD transactions on same account (multi-commodity)
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "USD", 50000, date, "usd"); err != nil {
		t.Fatal(err)
	}

	eurBalance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", date.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	usdBalance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "USD", date.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	if eurBalance != 100000 {
		t.Errorf("EUR balance: expected 100000, got %d", eurBalance)
	}
	if usdBalance != 50000 {
		t.Errorf("USD balance: expected 50000, got %d", usdBalance)
	}
}

func TestCalculateBalance_TeamIsolation(t *testing.T) {
	bte := setupBalanceTest(t)

	// Create a second team with its own account
	team2, err := testhelpers.CreateTeam(bte.env.App, "Team 2", "USD", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	user2, err := testhelpers.CreateUser(bte.env.App, "other@example.com", "password123", "Other")
	if err != nil {
		t.Fatal(err)
	}
	account2, err := testhelpers.CreateAccount(bte.env.App, team2.Id, "Account 2", "checking", "EUR", true)
	if err != nil {
		t.Fatal(err)
	}

	date := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)

	// Team1 transaction
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, date, "t1"); err != nil {
		t.Fatal(err)
	}
	// Team2 transaction on same accountID type (different account)
	if _, err := testhelpers.CreateTransaction(bte.env.App, team2.Id, user2.Id, account2.Id, "EUR", 999999, date, "t2"); err != nil {
		t.Fatal(err)
	}

	// Querying team1 account should only see team1 data
	balance, err := CalculateBalance(bte.env.App, bte.teamID, bte.account, "EUR", date.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if balance != 100000 {
		t.Errorf("team isolation: expected 100000, got %d", balance)
	}
}

func TestCheckDiscrepancy_NoDiscrepancy(t *testing.T) {
	bte := setupBalanceTest(t)

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	assertionDate := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)

	// Create transaction totaling 100000 before assertion
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, base, "income"); err != nil {
		t.Fatal(err)
	}

	// Create an assertion matching computed balance
	assertionRec, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, assertionDate)
	if err != nil {
		t.Fatal(err)
	}

	disc, err := CheckDiscrepancy(bte.env.App, bte.teamID, assertionRec)
	if err != nil {
		t.Fatalf("CheckDiscrepancy() error = %v", err)
	}
	if disc != nil {
		t.Errorf("expected nil discrepancy, got %+v", disc)
	}
}

func TestCheckDiscrepancy_WithDiscrepancy(t *testing.T) {
	bte := setupBalanceTest(t)

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	assertionDate := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)

	// Transactions total 100000
	if _, err := testhelpers.CreateTransaction(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 100000, base, "income"); err != nil {
		t.Fatal(err)
	}

	// Assertion claims 120000 (20000 discrepancy)
	assertionRec, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 120000, assertionDate)
	if err != nil {
		t.Fatal(err)
	}

	disc, err := CheckDiscrepancy(bte.env.App, bte.teamID, assertionRec)
	if err != nil {
		t.Fatalf("CheckDiscrepancy() error = %v", err)
	}
	if disc == nil {
		t.Fatal("expected non-nil discrepancy")
	}
	if disc.Computed != 100000 {
		t.Errorf("Computed: expected 100000, got %d", disc.Computed)
	}
	if disc.Asserted != 120000 {
		t.Errorf("Asserted: expected 120000, got %d", disc.Asserted)
	}
	if disc.Difference != 20000 {
		t.Errorf("Difference: expected 20000, got %d", disc.Difference)
	}
}

func TestCheckDiscrepancy_FirstAssertion(t *testing.T) {
	bte := setupBalanceTest(t)

	// First-ever assertion with no prior transactions: computed = 0
	assertionDate := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	assertionRec, err := testhelpers.CreateBalanceAssertion(bte.env.App, bte.teamID, bte.userID, bte.account, "EUR", 50000, assertionDate)
	if err != nil {
		t.Fatal(err)
	}

	disc, err := CheckDiscrepancy(bte.env.App, bte.teamID, assertionRec)
	if err != nil {
		t.Fatal(err)
	}
	if disc == nil {
		t.Fatal("expected discrepancy (computed=0, asserted=50000)")
	}
	if disc.Computed != 0 {
		t.Errorf("Computed: expected 0, got %d", disc.Computed)
	}
	if disc.Asserted != 50000 {
		t.Errorf("Asserted: expected 50000, got %d", disc.Asserted)
	}
}

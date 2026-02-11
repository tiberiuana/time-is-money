package services

import (
	"testing"
	"time"

	"time-is-money/internal/testhelpers"
)

// matchingTestEnv holds common test state for matching tests.
type matchingTestEnv struct {
	env     *testhelpers.TestEnv
	userID  string
	teamID  string
	account string
}

func setupMatchingTest(t *testing.T) *matchingTestEnv {
	t.Helper()
	env, userID, teamID := testhelpers.MustSetup(t)
	t.Cleanup(env.Cleanup)

	account, err := testhelpers.CreateAccount(env.App, teamID, "Checking", "checking", "EUR", true)
	if err != nil {
		t.Fatal("CreateAccount:", err)
	}
	return &matchingTestEnv{env: env, userID: userID, teamID: teamID, account: account.Id}
}

func TestTryAutoMatch_ExactMatch(t *testing.T) {
	m := setupMatchingTest(t)

	date := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	// Create a pending expectation
	exp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Grocery Store")
	if err != nil {
		t.Fatal(err)
	}

	// Create a matching actual entry
	entry, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Grocery Store")
	if err != nil {
		t.Fatal(err)
	}

	// Run auto-match
	TryAutoMatch(m.env.App, m.teamID, entry)

	// Verify the expectation was matched
	updatedExp, err := m.env.App.FindRecordById("entries", exp.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedExp.GetString("status") != "matched" {
		t.Errorf("expectation status: expected 'matched', got %q", updatedExp.GetString("status"))
	}
	if updatedExp.GetString("matched_entry") != entry.Id {
		t.Errorf("matched_entry: expected %q, got %q", entry.Id, updatedExp.GetString("matched_entry"))
	}
}

func TestTryAutoMatch_NoMatchDifferentAmount(t *testing.T) {
	m := setupMatchingTest(t)

	date := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	exp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Grocery Store")
	if err != nil {
		t.Fatal(err)
	}

	// Different amount
	entry, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 49999, date, "Grocery Store")
	if err != nil {
		t.Fatal(err)
	}

	TryAutoMatch(m.env.App, m.teamID, entry)

	// Expectation should remain pending
	updatedExp, err := m.env.App.FindRecordById("entries", exp.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedExp.GetString("status") != "pending" {
		t.Errorf("expectation status: expected 'pending' (no match), got %q", updatedExp.GetString("status"))
	}
}

func TestTryAutoMatch_NoMatchDifferentDate(t *testing.T) {
	m := setupMatchingTest(t)

	expDate := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
	// Entry is more than 1 month away - outside matching window
	entryDate := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)

	exp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, expDate, "Salary")
	if err != nil {
		t.Fatal(err)
	}

	entry, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, entryDate, "Salary")
	if err != nil {
		t.Fatal(err)
	}

	TryAutoMatch(m.env.App, m.teamID, entry)

	updatedExp, err := m.env.App.FindRecordById("entries", exp.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedExp.GetString("status") != "pending" {
		t.Errorf("expectation status: expected 'pending' (date too far), got %q", updatedExp.GetString("status"))
	}
}

func TestTryAutoMatch_NoMatchDifferentPayee(t *testing.T) {
	m := setupMatchingTest(t)

	date := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	exp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Landlord")
	if err != nil {
		t.Fatal(err)
	}

	// Same amount and date, but different payee
	entry, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "OtherPayee")
	if err != nil {
		t.Fatal(err)
	}

	TryAutoMatch(m.env.App, m.teamID, entry)

	updatedExp, err := m.env.App.FindRecordById("entries", exp.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedExp.GetString("status") != "pending" {
		t.Errorf("expectation status: expected 'pending' (different payee), got %q", updatedExp.GetString("status"))
	}
}

func TestTryAutoMatch_MultipleCandidatesExactWins(t *testing.T) {
	m := setupMatchingTest(t)

	date := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
	nearDate := date.Add(2 * 24 * time.Hour) // 2 days later, within window

	// Two expectations: one exact match candidate, one near-but-not-exact
	expExact, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Rent")
	if err != nil {
		t.Fatal(err)
	}
	expNear, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, nearDate, "Rent")
	if err != nil {
		t.Fatal(err)
	}

	// Entry exactly matches expExact
	entry, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Rent")
	if err != nil {
		t.Fatal(err)
	}

	TryAutoMatch(m.env.App, m.teamID, entry)

	// expExact should be matched
	updatedExact, err := m.env.App.FindRecordById("entries", expExact.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedExact.GetString("status") != "matched" {
		t.Errorf("exact expectation: expected 'matched', got %q", updatedExact.GetString("status"))
	}

	// expNear should still be pending
	updatedNear, err := m.env.App.FindRecordById("entries", expNear.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedNear.GetString("status") != "pending" {
		t.Errorf("near expectation: expected 'pending', got %q", updatedNear.GetString("status"))
	}
}

func TestTryAutoMatch_SkipsExpectations(t *testing.T) {
	m := setupMatchingTest(t)

	date := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	// An expectation should not be matched against another expectation
	exp1, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Rent")
	if err != nil {
		t.Fatal(err)
	}

	// exp2 is another expectation (is_expectation=true); TryAutoMatch should skip it
	exp2, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, date, "Rent")
	if err != nil {
		t.Fatal(err)
	}

	// Try to match exp2 as if it were a new entry (it's an expectation, should be skipped)
	TryAutoMatch(m.env.App, m.teamID, exp2)

	// exp1 should remain pending (exp2 was skipped because it's an expectation)
	updatedExp1, err := m.env.App.FindRecordById("entries", exp1.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedExp1.GetString("status") != "pending" {
		t.Errorf("exp1: expected 'pending' (not matched against expectation), got %q", updatedExp1.GetString("status"))
	}
}

func TestGetMatchCandidates_ReturnsNearbyEntries(t *testing.T) {
	m := setupMatchingTest(t)

	expDate := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	// Create an expectation
	exp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, expDate, "Salary")
	if err != nil {
		t.Fatal(err)
	}

	// Create entries: one within window, one outside window
	withinDate := expDate.Add(5 * 24 * time.Hour) // 5 days later
	outsideDate := expDate.Add(40 * 24 * time.Hour) // 40 days later (outside ±1 month)

	entry1, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, withinDate, "Salary")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, outsideDate, "Salary"); err != nil {
		t.Fatal(err)
	}

	candidates, err := GetMatchCandidates(m.env.App, m.teamID, exp)
	if err != nil {
		t.Fatalf("GetMatchCandidates() error = %v", err)
	}

	if len(candidates) != 1 {
		t.Errorf("expected 1 candidate, got %d", len(candidates))
	}
	if len(candidates) > 0 && candidates[0].Id != entry1.Id {
		t.Errorf("expected candidate ID %q, got %q", entry1.Id, candidates[0].Id)
	}
}

func TestGetMatchCandidates_ExcludesAlreadyMatched(t *testing.T) {
	m := setupMatchingTest(t)

	expDate := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)

	exp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, expDate, "Salary")
	if err != nil {
		t.Fatal(err)
	}

	// Create an entry and mark it as already matched
	entry, err := testhelpers.CreateTransaction(m.env.App, m.teamID, m.userID, m.account, "EUR", 50000, expDate, "Salary")
	if err != nil {
		t.Fatal(err)
	}
	// Manually link the entry as matched (simulate a prior match)
	entry.Set("matched_entry", exp.Id)
	if err := m.env.App.Save(entry); err != nil {
		t.Fatal(err)
	}

	candidates, err := GetMatchCandidates(m.env.App, m.teamID, exp)
	if err != nil {
		t.Fatalf("GetMatchCandidates() error = %v", err)
	}

	// Already matched entry should not appear as a candidate
	if len(candidates) != 0 {
		t.Errorf("expected 0 candidates (entry already matched), got %d", len(candidates))
	}
}

func TestMarkOverdueExpectations(t *testing.T) {
	m := setupMatchingTest(t)

	pastDate := time.Now().Add(-48 * time.Hour) // 2 days ago
	futureDate := time.Now().Add(48 * time.Hour) // 2 days from now

	// Past expectation - should become overdue
	pastExp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 10000, pastDate, "Past")
	if err != nil {
		t.Fatal(err)
	}

	// Future expectation - should remain pending
	futureExp, err := testhelpers.CreateExpectation(m.env.App, m.teamID, m.userID, m.account, "EUR", 10000, futureDate, "Future")
	if err != nil {
		t.Fatal(err)
	}

	if err := MarkOverdueExpectations(m.env.App, m.teamID); err != nil {
		t.Fatalf("MarkOverdueExpectations() error = %v", err)
	}

	updatedPast, err := m.env.App.FindRecordById("entries", pastExp.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedPast.GetString("status") != "overdue" {
		t.Errorf("past expectation: expected 'overdue', got %q", updatedPast.GetString("status"))
	}

	updatedFuture, err := m.env.App.FindRecordById("entries", futureExp.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedFuture.GetString("status") != "pending" {
		t.Errorf("future expectation: expected 'pending', got %q", updatedFuture.GetString("status"))
	}
}

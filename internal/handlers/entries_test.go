package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"time-is-money/internal/testhelpers"
)

// testDate returns a fixed date for use in test entries.
func testDate() time.Time {
	return time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
}

// unauthPost creates an unauthenticated POST request with form data.
func unauthPost(path string, data url.Values) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func TestShowCreateEntry_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/entries/new")
	assertRedirect(t, resp, "/login")
}

func TestShowCreateEntry_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/entries/new")
	assertRedirect(t, resp, "/teams")
}

func TestShowCreateEntry_Returns200WithTeam(t *testing.T) {
	h := newHandlerTestEnv(t)
	h.createTestAccount(t, "Checking")

	resp := h.getWithTeam(t, "/entries/new")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowCreateEntry_TransactionKind(t *testing.T) {
	h := newHandlerTestEnv(t)
	h.createTestAccount(t, "Checking")

	resp := h.getWithTeam(t, "/entries/new?kind=transaction")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowCreateEntry_BalanceAssertionKind(t *testing.T) {
	h := newHandlerTestEnv(t)
	h.createTestAccount(t, "Checking")

	resp := h.getWithTeam(t, "/entries/new?kind=balance_assertion")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowCreateEntry_ExpectationMode(t *testing.T) {
	h := newHandlerTestEnv(t)
	h.createTestAccount(t, "Checking")

	resp := h.getWithTeam(t, "/entries/new?expectation=1")
	assertStatus(t, resp, http.StatusOK)
}

func TestHandleCreateEntry_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	data := url.Values{"kind": {"transaction"}}
	resp := h.do(unauthPost("/entries", data))
	assertRedirect(t, resp, "/login")
}

func TestHandleCreateEntry_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)
	h.createTestAccount(t, "Checking")

	data := url.Values{"kind": {"transaction"}}
	resp := h.postForm(t, "/entries", data)
	assertRedirect(t, resp, "/teams")
}

func TestHandleCreateEntry_TransactionCreatesAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	data := url.Values{
		"kind":      {"transaction"},
		"date":      {todayStr()},
		"account":   {account.Id},
		"amount":    {"100.00"},
		"commodity": {"EUR"},
		"payee":     {"Test Payee"},
	}
	resp := h.postFormWithTeam(t, "/entries", data)
	assertRedirect(t, resp, "/timeline")

	// Verify the entry was saved
	records, err := h.env.App.FindRecordsByFilter(
		"entries",
		"team = {:team} && kind = 'transaction' && is_expectation = false",
		"date", 0, 0,
		map[string]any{"team": h.teamID},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		t.Error("expected entry to be saved in database")
	}
}

func TestHandleCreateEntry_BalanceAssertionCreatesAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	data := url.Values{
		"kind":      {"balance_assertion"},
		"date":      {todayStr()},
		"account":   {account.Id},
		"amount":    {"5000.00"},
		"commodity": {"EUR"},
	}
	resp := h.postFormWithTeam(t, "/entries", data)
	assertRedirect(t, resp, "/timeline")
}

func TestHandleCreateEntry_ExpectationCreatesAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	data := url.Values{
		"kind":           {"transaction"},
		"date":           {todayStr()},
		"account":        {account.Id},
		"amount":         {"200.00"},
		"commodity":      {"EUR"},
		"payee":          {"Expected Payee"},
		"is_expectation": {"1"},
	}
	resp := h.postFormWithTeam(t, "/entries", data)
	assertRedirect(t, resp, "/timeline")

	records, err := h.env.App.FindRecordsByFilter(
		"entries",
		"team = {:team} && is_expectation = true",
		"date", 0, 0,
		map[string]any{"team": h.teamID},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		t.Error("expected expectation to be saved in database")
	}
}

func TestShowEditEntry_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/entries/someID")
	assertRedirect(t, resp, "/login")
}

func TestShowEditEntry_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/entries/someID")
	assertRedirect(t, resp, "/teams")
}

func TestShowEditEntry_NonExistentRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.getWithTeam(t, "/entries/nonexistentid")
	assertRedirect(t, resp, "/timeline")
}

func TestShowEditEntry_ExistingEntryReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	entry, err := testhelpers.CreateTransaction(h.env.App, h.teamID, h.userID, account.Id, "EUR", 10000, testDate(), "Payee")
	if err != nil {
		t.Fatal(err)
	}

	resp := h.getWithTeam(t, "/entries/"+entry.Id)
	assertStatus(t, resp, http.StatusOK)
}

func TestHandleDeleteEntry_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.do(unauthPost("/entries/someID/delete", url.Values{}))
	assertRedirect(t, resp, "/login")
}

func TestHandleDeleteEntry_DeletesAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	entry, err := testhelpers.CreateTransaction(h.env.App, h.teamID, h.userID, account.Id, "EUR", 10000, testDate(), "Payee")
	if err != nil {
		t.Fatal(err)
	}

	resp := h.postFormWithTeam(t, "/entries/"+entry.Id+"/delete", url.Values{})
	if resp.StatusCode != http.StatusFound {
		t.Errorf("expected redirect after delete, got %d", resp.StatusCode)
	}

	_, err = h.env.App.FindRecordById("entries", entry.Id)
	if err == nil {
		t.Error("expected entry to be deleted")
	}
}

func TestHandleDeleteEntry_WrongTeamCannotDelete(t *testing.T) {
	h := newHandlerTestEnv(t)

	// Create entry in a different team
	team2, err := testhelpers.CreateTeam(h.env.App, "Other Team", "USD", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	user2, err := testhelpers.CreateUser(h.env.App, "other2b@example.com", "pass1234", "Other")
	if err != nil {
		t.Fatal(err)
	}
	account2, err := testhelpers.CreateAccount(h.env.App, team2.Id, "Acct2", "checking", "USD", true)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := testhelpers.CreateTransaction(h.env.App, team2.Id, user2.Id, account2.Id, "USD", 10000, testDate(), "Payee")
	if err != nil {
		t.Fatal(err)
	}

	// Test user (in team1) tries to delete entry from team2
	h.postFormWithTeam(t, "/entries/"+entry.Id+"/delete", url.Values{})

	// Entry should still exist
	_, err = h.env.App.FindRecordById("entries", entry.Id)
	if err != nil {
		t.Error("entry from another team should not be deleted by a different team's user")
	}
}

func TestHandleUpdateEntry_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.do(unauthPost("/entries/someID", url.Values{}))
	assertRedirect(t, resp, "/login")
}

func TestHandleUpdateEntry_UpdatesAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	entry, err := testhelpers.CreateTransaction(h.env.App, h.teamID, h.userID, account.Id, "EUR", 10000, testDate(), "Old Payee")
	if err != nil {
		t.Fatal(err)
	}

	data := url.Values{
		"kind":      {"transaction"},
		"date":      {todayStr()},
		"account":   {account.Id},
		"amount":    {"150.00"},
		"commodity": {"EUR"},
		"payee":     {"New Payee"},
	}
	resp := h.postFormWithTeam(t, "/entries/"+entry.Id, data)
	if resp.StatusCode != http.StatusFound {
		t.Errorf("expected redirect after update, got %d", resp.StatusCode)
	}

	// Verify payee was updated
	updated, err := h.env.App.FindRecordById("entries", entry.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GetString("payee") != "New Payee" {
		t.Errorf("payee: expected 'New Payee', got %q", updated.GetString("payee"))
	}
}

package handlers

import (
	"net/http"
	"testing"

	"time-is-money/internal/testhelpers"
)

func TestShowTimeline_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/timeline")
	assertRedirect(t, resp, "/login")
}

func TestShowTimeline_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	// Authenticated but no team selected
	resp := h.get(t, "/timeline")
	assertRedirect(t, resp, "/teams")
}

func TestShowTimeline_Returns200WithTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.getWithTeam(t, "/timeline")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowTimeline_WithEntriesReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	// Create a transaction so the timeline has content
	if _, err := testhelpers.CreateTransaction(h.env.App, h.teamID, h.userID, account.Id, "EUR", 50000, testDate(), "Test Transaction"); err != nil {
		t.Fatal(err)
	}

	resp := h.getWithTeam(t, "/timeline")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowTimeline_WithExpectationsReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	if _, err := testhelpers.CreateExpectation(h.env.App, h.teamID, h.userID, account.Id, "EUR", 20000, testDate(), "Expected Income"); err != nil {
		t.Fatal(err)
	}

	resp := h.getWithTeam(t, "/timeline")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowTimeline_FilterEntriesOnly(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.getWithTeam(t, "/timeline?filter=entries")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowTimeline_FilterExpectationsOnly(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.getWithTeam(t, "/timeline?filter=expected")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowTimeline_FilterByAccount(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Savings")

	resp := h.getWithTeam(t, "/timeline?account="+account.Id)
	assertStatus(t, resp, http.StatusOK)
}

func TestAccountTimeline_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/accounts/someID/timeline")
	assertRedirect(t, resp, "/login")
}

func TestAccountTimeline_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/accounts/someID/timeline")
	assertRedirect(t, resp, "/teams")
}

func TestAccountTimeline_RedirectsToTimelineWithFilter(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	// /accounts/{id}/timeline redirects to /timeline?account={id}
	resp := h.getWithTeam(t, "/accounts/"+account.Id+"/timeline")
	if resp.StatusCode != http.StatusFound {
		t.Errorf("expected redirect, got %d", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	expected := "/timeline?account=" + account.Id
	if loc != expected {
		t.Errorf("redirect: got %q, want %q", loc, expected)
	}
}

func TestEntryPartial_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/partials/entry/someID")
	assertRedirect(t, resp, "/login")
}

func TestEntryPartial_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/partials/entry/someID")
	assertRedirect(t, resp, "/teams")
}

func TestEntryPartial_ExistingEntryReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)
	account := h.createTestAccount(t, "Checking")

	entry, err := testhelpers.CreateTransaction(h.env.App, h.teamID, h.userID, account.Id, "EUR", 10000, testDate(), "Test")
	if err != nil {
		t.Fatal(err)
	}

	resp := h.getWithTeam(t, "/partials/entry/"+entry.Id)
	assertStatus(t, resp, http.StatusOK)
}

func TestShowDashboard_RequiresAuth(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/dashboard")
	assertRedirect(t, resp, "/login")
}

func TestShowDashboard_RequiresTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/dashboard")
	assertRedirect(t, resp, "/teams")
}

func TestShowDashboard_Returns200WithTeam(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.getWithTeam(t, "/dashboard")
	assertStatus(t, resp, http.StatusOK)
}

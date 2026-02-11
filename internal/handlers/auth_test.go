package handlers

import (
	"net/http"
	"net/url"
	"testing"
)

func TestShowLogin_Returns200(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/login")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowLogin_AuthenticatedRedirectsToDashboard(t *testing.T) {
	h := newHandlerTestEnv(t)

	// Authenticated user visiting /login should be redirected to /dashboard
	resp := h.get(t, "/login")
	assertRedirect(t, resp, "/dashboard")
}

func TestShowRegister_Returns200(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.unauthenticated("/register")
	assertStatus(t, resp, http.StatusOK)
}

func TestShowRegister_AuthenticatedRedirectsToDashboard(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/register")
	assertRedirect(t, resp, "/dashboard")
}

func TestHandleLogin_ValidCredentialsRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)

	// The test user is already created with testUserEmail/testUserPassword.
	data := url.Values{
		"email":    {testUserEmail},
		"password": {testUserPassword},
	}
	resp := h.postUnauthForm("/login", data)

	// Should redirect - either to /dashboard (if auto-selected team) or /teams
	if resp.StatusCode != http.StatusFound {
		t.Errorf("expected redirect on valid login, got %d", resp.StatusCode)
	}
	loc := resp.Header.Get("Location")
	if loc != "/dashboard" && loc != "/teams" {
		t.Errorf("unexpected redirect location after login: %q", loc)
	}
}

func TestHandleLogin_InvalidPasswordReturns200WithError(t *testing.T) {
	h := newHandlerTestEnv(t)

	data := url.Values{
		"email":    {testUserEmail},
		"password": {"wrongpassword"},
	}
	resp := h.postUnauthForm("/login", data)

	// Should re-render login with error (200, not redirect)
	assertStatus(t, resp, http.StatusOK)
}

func TestHandleLogin_UnknownEmailReturns200WithError(t *testing.T) {
	h := newHandlerTestEnv(t)

	data := url.Values{
		"email":    {"nobody@example.com"},
		"password": {"somepassword"},
	}
	resp := h.postUnauthForm("/login", data)

	assertStatus(t, resp, http.StatusOK)
}

func TestHandleRegister_ValidDataCreatesUserAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)

	data := url.Values{
		"name":             {"New User"},
		"email":            {"newuser@example.com"},
		"password":         {"securepass123"},
		"password_confirm": {"securepass123"},
	}
	resp := h.postUnauthForm("/register", data)

	// Should redirect to /teams after registration
	assertRedirect(t, resp, "/teams")
}

func TestHandleRegister_PasswordMismatchReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)

	data := url.Values{
		"name":             {"New User"},
		"email":            {"newuser2@example.com"},
		"password":         {"securepass123"},
		"password_confirm": {"differentpass"},
	}
	resp := h.postUnauthForm("/register", data)

	assertStatus(t, resp, http.StatusOK)
}

func TestHandleRegister_ShortPasswordReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)

	data := url.Values{
		"name":             {"New User"},
		"email":            {"newuser3@example.com"},
		"password":         {"short"},
		"password_confirm": {"short"},
	}
	resp := h.postUnauthForm("/register", data)

	assertStatus(t, resp, http.StatusOK)
}

func TestHandleRegister_DuplicateEmailReturns200(t *testing.T) {
	h := newHandlerTestEnv(t)

	// testUserEmail already exists in the test environment
	data := url.Values{
		"name":             {"Duplicate"},
		"email":            {testUserEmail},
		"password":         {"securepass123"},
		"password_confirm": {"securepass123"},
	}
	resp := h.postUnauthForm("/register", data)

	assertStatus(t, resp, http.StatusOK)
}

func TestHandleLogout_ClearsSessionAndRedirects(t *testing.T) {
	h := newHandlerTestEnv(t)

	resp := h.get(t, "/logout")
	assertRedirect(t, resp, "/login")
}

func TestRequireAuth_UnauthenticatedRedirectsToLogin(t *testing.T) {
	h := newHandlerTestEnv(t)

	// Any auth-protected page should redirect to /login when unauthenticated
	resp := h.unauthenticated("/dashboard")
	assertRedirect(t, resp, "/login")
}

func TestRequireTeam_NoTeamRedirectsToTeams(t *testing.T) {
	h := newHandlerTestEnv(t)

	// Authenticated but no team cookie: should redirect to /teams
	resp := h.get(t, "/dashboard")
	assertRedirect(t, resp, "/teams")
}

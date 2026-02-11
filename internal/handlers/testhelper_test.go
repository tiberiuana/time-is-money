package handlers

// This file provides shared test infrastructure for handler integration tests.
// Each test creates a fresh in-memory PocketBase app with all migrations applied,
// registers the application routes, and makes HTTP requests through a test server.

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"time-is-money/internal/testhelpers"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// handlerTestEnv holds a running test environment with HTTP server.
type handlerTestEnv struct {
	env    *testhelpers.TestEnv
	mux    http.Handler
	userID string
	teamID string
}

// newHandlerTestEnv creates a test environment with routes registered.
func newHandlerTestEnv(t *testing.T) *handlerTestEnv {
	t.Helper()

	env, userID, teamID := testhelpers.MustSetup(t)
	t.Cleanup(env.Cleanup)

	router, err := apis.NewRouter(env.App)
	if err != nil {
		t.Fatal("apis.NewRouter:", err)
	}

	serveEvent := &core.ServeEvent{
		App:    env.App,
		Router: router,
	}

	if err := env.App.OnServe().Trigger(serveEvent, func(e *core.ServeEvent) error {
		RegisterRoutes(e)
		return e.Next()
	}); err != nil {
		t.Fatal("OnServe trigger:", err)
	}

	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal("BuildMux:", err)
	}

	return &handlerTestEnv{
		env:    env,
		mux:    mux,
		userID: userID,
		teamID: teamID,
	}
}

// getAuthToken returns a valid auth token for the test user.
func (h *handlerTestEnv) getAuthToken(t *testing.T) string {
	t.Helper()
	user, err := h.env.App.FindRecordById("users", h.userID)
	if err != nil {
		t.Fatal("FindRecordById user:", err)
	}
	token, err := user.NewAuthToken()
	if err != nil {
		t.Fatal("NewAuthToken:", err)
	}
	return token
}

// do performs an HTTP request and returns the response.
func (h *handlerTestEnv) do(req *http.Request) *http.Response {
	recorder := httptest.NewRecorder()
	h.mux.ServeHTTP(recorder, req)
	return recorder.Result()
}

// get performs an authenticated GET request.
func (h *handlerTestEnv) get(t *testing.T, path string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: authCookieName, Value: h.getAuthToken(t)})
	return h.do(req)
}

// getWithTeam performs an authenticated GET request with team cookie set.
func (h *handlerTestEnv) getWithTeam(t *testing.T, path string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: authCookieName, Value: h.getAuthToken(t)})
	req.AddCookie(&http.Cookie{Name: teamCookieName, Value: h.teamID})
	return h.do(req)
}

// postForm performs an authenticated POST request with form data.
func (h *handlerTestEnv) postForm(t *testing.T, path string, data url.Values) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: authCookieName, Value: h.getAuthToken(t)})
	return h.do(req)
}

// postFormWithTeam performs an authenticated POST request with form data and team cookie.
func (h *handlerTestEnv) postFormWithTeam(t *testing.T, path string, data url.Values) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: authCookieName, Value: h.getAuthToken(t)})
	req.AddCookie(&http.Cookie{Name: teamCookieName, Value: h.teamID})
	return h.do(req)
}

// unauthenticated performs a GET request without auth cookie.
func (h *handlerTestEnv) unauthenticated(path string) *http.Response {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	return h.do(req)
}

// postUnauthForm performs a POST without auth cookie.
func (h *handlerTestEnv) postUnauthForm(path string, data url.Values) *http.Response {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return h.do(req)
}

// assertStatus checks the response status code.
func assertStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Errorf("status: got %d, want %d", resp.StatusCode, want)
	}
}

// assertRedirect checks that the response is a redirect to the given path.
func assertRedirect(t *testing.T, resp *http.Response, wantPath string) {
	t.Helper()
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusMovedPermanently {
		t.Errorf("expected redirect (3xx), got status %d", resp.StatusCode)
		return
	}
	loc := resp.Header.Get("Location")
	if loc != wantPath {
		t.Errorf("redirect location: got %q, want %q", loc, wantPath)
	}
}

// createTestAccount creates a EUR checking account for the test team.
func (h *handlerTestEnv) createTestAccount(t *testing.T, name string) *core.Record {
	t.Helper()
	account, err := testhelpers.CreateAccount(h.env.App, h.teamID, name, "checking", "EUR", true)
	if err != nil {
		t.Fatal("CreateAccount:", err)
	}
	return account
}

// todayStr returns today's date as "YYYY-MM-DD" in UTC.
func todayStr() string {
	return time.Now().UTC().Format("2006-01-02")
}

const (
	testUserEmail    = "test@example.com"
	testUserPassword = "password123"
)

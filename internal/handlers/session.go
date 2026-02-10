package handlers

import (
	"net/http"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

const (
	teamCookieName     = "tim_team"
	teamCookieDuration = 365 * 24 * time.Hour // 1 year
)

// getActiveTeamID retrieves the currently selected team from session/cookie.
// Returns empty string if no team is selected.
func getActiveTeamID(e *core.RequestEvent) string {
	cookie, err := e.Request.Cookie(teamCookieName)
	if err != nil || cookie.Value == "" {
		return ""
	}
	return cookie.Value
}

// setActiveTeam stores the selected team in session/cookie.
func setActiveTeam(e *core.RequestEvent, teamID string) {
	e.SetCookie(&http.Cookie{
		Name:     teamCookieName,
		Value:    teamID,
		Path:     "/",
		HttpOnly: true,
		Secure:   e.Request.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(teamCookieDuration.Seconds()),
	})
}

// getAuthToken returns the raw Pocketbase auth token from the request cookie.
// Returns empty string if not authenticated.
func getAuthToken(e *core.RequestEvent) string {
	cookie, err := e.Request.Cookie("pb_auth")
	if err != nil || cookie.Value == "" {
		return ""
	}
	return cookie.Value
}

// clearActiveTeam removes the team selection (used on logout).
func clearActiveTeam(e *core.RequestEvent) {
	e.SetCookie(&http.Cookie{
		Name:     teamCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   e.Request.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1, // Delete the cookie
	})
}

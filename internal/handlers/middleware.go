package handlers

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

const authCookieName = "pb_auth"

// loadAuthFromCookie tries to load the authenticated user from the pb_auth cookie.
// Returns the user record if authenticated, nil otherwise.
func loadAuthFromCookie(e *core.RequestEvent) *core.Record {
	// First check if already authenticated via Pocketbase's built-in mechanism
	if e.Auth != nil {
		return e.Auth
	}

	// Try to get auth from cookie
	cookie, err := e.Request.Cookie(authCookieName)
	if err != nil || cookie.Value == "" {
		return nil
	}

	// Parse the JWT token and get the auth record
	record, err := e.App.FindAuthRecordByToken(cookie.Value)
	if err != nil {
		return nil
	}

	return record
}

// requireAuth middleware checks for authenticated user.
// Redirects to /login if not authenticated.
func requireAuth(next func(*core.RequestEvent) error) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		auth := loadAuthFromCookie(e)
		if auth == nil {
			return e.Redirect(http.StatusFound, "/login")
		}
		// Store auth in request event for handlers to use
		e.Auth = auth
		return next(e)
	}
}

// requireGuest middleware ensures user is NOT authenticated.
// Redirects to /dashboard if already logged in.
// Used for login/register pages.
func requireGuest(next func(*core.RequestEvent) error) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		auth := loadAuthFromCookie(e)
		if auth != nil {
			return e.Redirect(http.StatusFound, "/dashboard")
		}
		return next(e)
	}
}

// requireTeam middleware checks that a team is selected AND that the user is a member of that team.
// Redirects to /teams if no team selected or invalid.
// Must be used after requireAuth.
func requireTeam(next func(*core.RequestEvent) error) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		teamID := getActiveTeamID(e)
		if teamID == "" {
			return e.Redirect(http.StatusFound, "/teams")
		}

		// Verify the team exists
		team, err := e.App.FindRecordById("teams", teamID)
		if err != nil {
			clearActiveTeam(e)
			return e.Redirect(http.StatusFound, "/teams")
		}

		// Verify user is a member of this team
		membership, err := e.App.FindFirstRecordByFilter(
			"team_members",
			"team = {:team} && user = {:user}",
			map[string]any{"team": teamID, "user": e.Auth.Id},
		)
		if err != nil || membership == nil {
			clearActiveTeam(e)
			return e.Redirect(http.StatusFound, "/teams")
		}

		// Store team and membership in request context for handlers
		e.Set("team", team)
		e.Set("teamMember", membership)

		return next(e)
	}
}

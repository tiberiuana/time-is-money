package handlers

import (
	"net/http"
	"strings"

	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

// Common timezones for the dropdown
var commonTimezones = []string{
	"UTC",
	"America/New_York",
	"America/Chicago",
	"America/Denver",
	"America/Los_Angeles",
	"America/Sao_Paulo",
	"Europe/London",
	"Europe/Paris",
	"Europe/Berlin",
	"Europe/Moscow",
	"Asia/Dubai",
	"Asia/Kolkata",
	"Asia/Shanghai",
	"Asia/Tokyo",
	"Asia/Singapore",
	"Australia/Sydney",
	"Pacific/Auckland",
}

func registerTeamRoutes(se *core.ServeEvent) {
	// Team selection/listing page
	se.Router.GET("/teams", requireAuth(showTeams))

	// Create team form
	se.Router.GET("/teams/new", requireAuth(showCreateTeam))

	// Create team submission
	se.Router.POST("/teams", requireAuth(handleCreateTeam))

	// Select/switch team
	se.Router.POST("/teams/{id}/select", requireAuth(handleSelectTeam))
}

// showTeams lists all teams the user belongs to.
// If user has no teams, shows empty state with create button.
// If user has exactly one team and no team is currently selected, auto-select it.
func showTeams(e *core.RequestEvent) error {
	teams, err := getUserTeams(e.App, e.Auth.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// If user has no teams, show the teams page (with empty state)
	// If user has exactly one team and no team is selected, auto-select it
	if len(teams) == 1 && getActiveTeamID(e) == "" {
		setActiveTeam(e, teams[0].ID())
		return e.Redirect(http.StatusFound, "/dashboard")
	}

	// Build template data
	type teamData struct {
		ID           string
		Name         string
		Role         string
		BaseCurrency string
		Timezone     string
	}
	var teamList []teamData
	for _, t := range teams {
		teamList = append(teamList, teamData{
			ID:           t.ID(),
			Name:         t.Name(),
			Role:         t.Role(),
			BaseCurrency: t.BaseCurrency(),
			Timezone:     t.Timezone(),
		})
	}

	html, err := templates.RenderAuth("teams.html", templates.Data{
		"Title": "Your Teams",
		"Teams": teamList,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showCreateTeam renders the team creation form.
func showCreateTeam(e *core.RequestEvent) error {
	html, err := templates.RenderAuth("team_new.html", templates.Data{
		"Title":     "Create Team",
		"Timezones": commonTimezones,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleCreateTeam processes team creation.
// 1. Create team record with base_currency set to EUR
// 2. Create team_member record with role="owner"
// 3. Set active team in session
// 4. Redirect to dashboard
func handleCreateTeam(e *core.RequestEvent) error {
	name := strings.TrimSpace(e.Request.FormValue("name"))
	timezone := e.Request.FormValue("timezone")
	baseCurrency := e.Request.FormValue("base_currency")

	// Validate name
	if name == "" {
		return renderCreateTeamError(e, name, timezone, baseCurrency, "Team name is required")
	}

	// Default timezone
	if timezone == "" {
		timezone = "UTC"
	}

	// Default base currency
	if baseCurrency == "" {
		baseCurrency = "EUR"
	}

	// Create team record
	teamsCollection, err := e.App.FindCollectionByNameOrId("teams")
	if err != nil {
		return renderCreateTeamError(e, name, timezone, baseCurrency, "Failed to create team")
	}

	team := core.NewRecord(teamsCollection)
	team.Set("name", name)
	team.Set("timezone", timezone)
	team.Set("base_currency", baseCurrency)

	if err := e.App.Save(team); err != nil {
		return renderCreateTeamError(e, name, timezone, baseCurrency, "Failed to create team")
	}

	// Create team_member record with role="owner"
	membersCollection, err := e.App.FindCollectionByNameOrId("team_members")
	if err != nil {
		// Rollback: delete the team
		e.App.Delete(team)
		return renderCreateTeamError(e, name, timezone, baseCurrency, "Failed to create team membership")
	}

	member := core.NewRecord(membersCollection)
	member.Set("team", team.Id)
	member.Set("user", e.Auth.Id)
	member.Set("role", "owner")

	if err := e.App.Save(member); err != nil {
		// Rollback: delete the team
		e.App.Delete(team)
		return renderCreateTeamError(e, name, timezone, baseCurrency, "Failed to create team membership")
	}

	// Set active team
	setActiveTeam(e, team.Id)

	// Redirect to dashboard
	return e.Redirect(http.StatusFound, "/dashboard")
}

func renderCreateTeamError(e *core.RequestEvent, name, timezone, baseCurrency, errorMsg string) error {
	html, err := templates.RenderAuth("team_new.html", templates.Data{
		"Title":        "Create Team",
		"Error":        errorMsg,
		"Name":         name,
		"Timezone":     timezone,
		"BaseCurrency": baseCurrency,
		"Timezones":    commonTimezones,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleSelectTeam switches to a different team.
// Verifies user is member, sets active team, redirects to dashboard.
func handleSelectTeam(e *core.RequestEvent) error {
	teamID := e.Request.PathValue("id")

	// Verify the team exists
	team, err := e.App.FindRecordById("teams", teamID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Verify user is a member of this team
	_, err = e.App.FindFirstRecordByFilter(
		"team_members",
		"team = {:team} && user = {:user}",
		map[string]any{"team": team.Id, "user": e.Auth.Id},
	)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Set active team
	setActiveTeam(e, team.Id)

	// Redirect to dashboard
	return e.Redirect(http.StatusFound, "/dashboard")
}

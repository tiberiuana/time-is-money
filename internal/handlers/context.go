package handlers

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
)

// TeamContext holds the current team and membership info.
type TeamContext struct {
	Team   *core.Record
	Member *core.Record
	User   *core.Record
}

// getTeamContext retrieves team context from request.
// Should be called after requireAuth and requireTeam middleware.
func getTeamContext(e *core.RequestEvent) (*TeamContext, error) {
	team, ok := e.Get("team").(*core.Record)
	if !ok || team == nil {
		return nil, errors.New("no team in context")
	}

	member, ok := e.Get("teamMember").(*core.Record)
	if !ok || member == nil {
		return nil, errors.New("no team member in context")
	}

	if e.Auth == nil {
		return nil, errors.New("no authenticated user")
	}

	return &TeamContext{
		Team:   team,
		Member: member,
		User:   e.Auth,
	}, nil
}

// getUserTeams returns all teams the user is a member of, along with their membership info.
func getUserTeams(app core.App, userID string) ([]*TeamWithMembership, error) {
	memberships, err := app.FindRecordsByFilter(
		"team_members",
		"user = {:user}",
		"", // No sorting (team_members has no created field)
		0, 0,
		map[string]any{"user": userID},
	)
	if err != nil {
		return nil, err
	}

	var teams []*TeamWithMembership
	for _, m := range memberships {
		teamID := m.GetString("team")
		team, err := app.FindRecordById("teams", teamID)
		if err != nil {
			continue // Skip if team no longer exists
		}
		teams = append(teams, &TeamWithMembership{
			Team:       team,
			Membership: m,
		})
	}

	return teams, nil
}

// TeamWithMembership combines team record with the user's membership.
type TeamWithMembership struct {
	Team       *core.Record
	Membership *core.Record
}

// ID returns the team ID.
func (t *TeamWithMembership) ID() string {
	return t.Team.Id
}

// Name returns the team name.
func (t *TeamWithMembership) Name() string {
	return t.Team.GetString("name")
}

// Role returns the user's role in this team.
func (t *TeamWithMembership) Role() string {
	return t.Membership.GetString("role")
}

// BaseCurrency returns the team's base currency.
func (t *TeamWithMembership) BaseCurrency() string {
	return t.Team.GetString("base_currency")
}

// Timezone returns the team's timezone.
func (t *TeamWithMembership) Timezone() string {
	return t.Team.GetString("timezone")
}

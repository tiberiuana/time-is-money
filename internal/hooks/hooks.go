// Package hooks registers Pocketbase record hooks for validation and side effects.
package hooks

import (
	"errors"
	"fmt"

	"github.com/pocketbase/pocketbase/core"
)

// Register attaches all record hooks to the app.
func Register(app core.App) {
	registerTagHooks(app)
	registerEntryHooks(app)
	registerExpectationHooks(app)
}

// crossTeamErr returns an error for when a referenced record belongs to a different team.
func crossTeamErr(collection string) error {
	return fmt.Errorf("referenced %s does not belong to this team", collection)
}

// ensureRecordTeam verifies that a record in collection with the given ID
// belongs to teamID. Returns nil if relatedID is empty (optional relation).
func ensureRecordTeam(app core.App, collection, relatedID, teamID string) error {
	if relatedID == "" {
		return nil
	}
	related, err := app.FindRecordById(collection, relatedID)
	if err != nil {
		return errors.New("referenced " + collection + " not found")
	}
	if related.GetString("team") != teamID {
		return crossTeamErr(collection)
	}
	return nil
}

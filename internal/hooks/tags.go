package hooks

import (
	"time-is-money/internal/services"

	"github.com/pocketbase/pocketbase/core"
)

// registerTagHooks attaches validation hooks for the tags collection.
func registerTagHooks(app core.App) {
	// Validate on create and update: prevent cycles in parent_tags DAG.
	app.OnRecordValidate("tags").BindFunc(func(e *core.RecordEvent) error {
		record := e.Record
		teamID := record.GetString("team")
		parentTags := record.GetStringSlice("parent_tags")

		// Validate all parent tags belong to the same team.
		for _, parentID := range parentTags {
			if err := ensureRecordTeam(app, "tags", parentID, teamID); err != nil {
				return err
			}
		}

		// Cycle check: only relevant when there is an existing ID (create has no
		// ancestors yet, but we still check in case parents form a cycle among
		// themselves via this new node being pointed to by them later — for
		// creates we check that none of the parents already reference this node
		// indirectly, which can only happen on update).
		if record.Id != "" && len(parentTags) > 0 {
			if err := services.CheckTagCycles(app, record.Id, parentTags); err != nil {
				return err
			}
		}

		return e.Next()
	})
}

package hooks

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
)

// registerExpectationHooks attaches validation hooks for expectation-specific fields.
func registerExpectationHooks(app core.App) {
	// When updating an entry that is an expectation, validate status transitions.
	app.OnRecordUpdate("entries").BindFunc(func(e *core.RecordEvent) error {
		record := e.Record
		if !record.GetBool("is_expectation") {
			return e.Next()
		}

		// If status is being set to "matched", matched_entry must be provided.
		if record.GetString("status") == "matched" && record.GetString("matched_entry") == "" {
			return errors.New("matched status requires matched_entry to be set")
		}

		return e.Next()
	})
}

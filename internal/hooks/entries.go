package hooks

import (
	"errors"

	"time-is-money/internal/services"

	"github.com/pocketbase/pocketbase/core"
)

// registerEntryHooks attaches validation and side-effect hooks for the entries collection.
func registerEntryHooks(app core.App) {
	// Validate required fields per kind and team isolation on create and update.
	app.OnRecordValidate("entries").BindFunc(func(e *core.RecordEvent) error {
		record := e.Record
		teamID := record.GetString("team")
		kind := record.GetString("kind")

		switch kind {
		case "transaction", "balance_assertion":
			accountID := record.GetString("account")
			if accountID == "" {
				return errors.New("account is required for " + kind)
			}
			if err := ensureRecordTeam(app, "accounts", accountID, teamID); err != nil {
				return err
			}
			if record.GetString("commodity") == "" {
				return errors.New("commodity is required for " + kind)
			}
			if record.GetFloat("amount") == 0 && record.GetString("amount") == "" {
				// Amount field uses number type; 0 is valid for balance assertions.
				// Only reject if the field was never set (empty string in raw form).
				// Pocketbase stores numbers, so we can't distinguish 0 from unset
				// at hook level — amount=0 is allowed (e.g. zero balance assertion).
			}

		case "exchange_rate":
			if record.GetString("from_commodity") == "" {
				return errors.New("from_commodity is required for exchange rate")
			}
			if record.GetString("to_commodity") == "" {
				return errors.New("to_commodity is required for exchange rate")
			}
			if record.GetFloat("rate") == 0 {
				return errors.New("rate is required for exchange rate")
			}

		case "event":
			if record.GetString("description") == "" {
				return errors.New("description is required for event")
			}

		case "":
			return errors.New("kind is required")

		default:
			return errors.New("invalid entry kind: " + kind)
		}

		// Validate tag team isolation.
		for _, tagID := range record.GetStringSlice("tags") {
			if err := ensureRecordTeam(app, "tags", tagID, teamID); err != nil {
				return err
			}
		}

		return e.Next()
	})

	// After a real entry is created, try to auto-match it to a pending expectation.
	app.OnRecordAfterCreateSuccess("entries").BindFunc(func(e *core.RecordEvent) error {
		record := e.Record
		if record.GetBool("is_expectation") {
			return e.Next()
		}
		// Only auto-match transactions (not balance assertions, exchange rates, events).
		if record.GetString("kind") != "transaction" {
			return e.Next()
		}
		teamID := record.GetString("team")
		services.TryAutoMatch(app, teamID, record)
		return e.Next()
	})
}

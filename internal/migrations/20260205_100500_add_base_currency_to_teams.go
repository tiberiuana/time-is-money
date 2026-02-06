package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("teams")
		if err != nil {
			return err
		}

		// base_currency stores commodity code as text (e.g., "EUR", "USD")
		// This matches the implementation.md spec which defines it as text
		collection.Fields.Add(&core.TextField{
			Name:     "base_currency",
			Required: true,
		})

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("teams")
		if err != nil {
			return err
		}

		collection.Fields.RemoveByName("base_currency")

		return app.Save(collection)
	})
}

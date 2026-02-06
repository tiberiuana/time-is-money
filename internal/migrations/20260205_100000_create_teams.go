package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection := core.NewBaseCollection("teams")

		collection.Fields.Add(&core.TextField{
			Name:     "name",
			Required: true,
		})

		// base_currency will be added in a later migration after commodities exists
		// For now, we store it as text (commodity code like "EUR", "USD")

		collection.Fields.Add(&core.TextField{
			Name: "timezone",
		})

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("teams")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

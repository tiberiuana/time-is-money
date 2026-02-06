package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		// Find referenced collections
		teamsCollection, err := app.FindCollectionByNameOrId("teams")
		if err != nil {
			return err
		}

		collection := core.NewBaseCollection("accounts")

		collection.Fields.Add(&core.RelationField{
			Name:          "team",
			Required:      true,
			CollectionId:  teamsCollection.Id,
			CascadeDelete: true,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "name",
			Required: true,
		})

		collection.Fields.Add(&core.SelectField{
			Name:     "type",
			Required: true,
			Values:   []string{"checking", "savings", "credit_card", "loan", "mortgage", "investment", "wallet", "custom"},
		})

		collection.Fields.Add(&core.TextField{
			Name:     "institution",
			Required: false,
		})

		// primary_currency stores commodity code as text (e.g., "EUR", "USD")
		collection.Fields.Add(&core.TextField{
			Name:     "primary_currency",
			Required: true,
		})

		// allowed_currencies stores array of commodity codes, null means any allowed
		collection.Fields.Add(&core.JSONField{
			Name:     "allowed_currencies",
			Required: false,
		})

		collection.Fields.Add(&core.BoolField{
			Name:     "is_asset",
			Required: false,
		})

		collection.Fields.Add(&core.BoolField{
			Name:     "is_archived",
			Required: false,
		})

		collection.Fields.Add(&core.NumberField{
			Name:     "sort_order",
			Required: false,
		})

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("accounts")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

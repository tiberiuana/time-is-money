package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("entries")
		if err != nil {
			return err
		}

		// Self-referential relation for transfer pairs
		collection.Fields.Add(&core.RelationField{
			Name:          "linked_entry",
			Required:      false,
			CollectionId:  collection.Id,
			MaxSelect:     1,
			CascadeDelete: false,
		})

		// Self-referential relation linking expectation ↔ actual entry
		collection.Fields.Add(&core.RelationField{
			Name:          "matched_entry",
			Required:      false,
			CollectionId:  collection.Id,
			MaxSelect:     1,
			CascadeDelete: false,
		})

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("entries")
		if err != nil {
			return err
		}

		collection.Fields.RemoveByName("linked_entry")
		collection.Fields.RemoveByName("matched_entry")

		return app.Save(collection)
	})
}

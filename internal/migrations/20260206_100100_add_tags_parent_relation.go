package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("tags")
		if err != nil {
			return err
		}

		// Self-referential relation for DAG hierarchy
		collection.Fields.Add(&core.RelationField{
			Name:          "parent_tags",
			Required:      false,
			CollectionId:  collection.Id,
			MaxSelect:     0, // Unlimited (multiple parents allowed)
			CascadeDelete: false,
		})

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("tags")
		if err != nil {
			return err
		}

		collection.Fields.RemoveByName("parent_tags")

		return app.Save(collection)
	})
}

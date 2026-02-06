package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		teamsCollection, err := app.FindCollectionByNameOrId("teams")
		if err != nil {
			return err
		}

		collection := core.NewBaseCollection("tags")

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

		collection.Fields.Add(&core.TextField{
			Name:     "color",
			Required: false,
		})

		// Unique index on (team, name)
		collection.AddIndex("idx_tags_team_name", true, "team, name", "")

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("tags")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

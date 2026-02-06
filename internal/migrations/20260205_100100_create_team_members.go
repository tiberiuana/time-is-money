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

		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		collection := core.NewBaseCollection("team_members")

		collection.Fields.Add(&core.RelationField{
			Name:          "team",
			Required:      true,
			CollectionId:  teamsCollection.Id,
			CascadeDelete: true,
		})

		collection.Fields.Add(&core.RelationField{
			Name:          "user",
			Required:      true,
			CollectionId:  usersCollection.Id,
			CascadeDelete: true,
		})

		collection.Fields.Add(&core.SelectField{
			Name:     "role",
			Required: true,
			Values:   []string{"owner", "member"},
		})

		// Add unique index on (team, user)
		collection.AddIndex("idx_team_members_unique", true, "team, user", "")

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("team_members")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

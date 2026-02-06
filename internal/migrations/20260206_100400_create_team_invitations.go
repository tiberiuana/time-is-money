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

		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		collection := core.NewBaseCollection("team_invitations")

		collection.Fields.Add(&core.RelationField{
			Name:          "team",
			Required:      true,
			CollectionId:  teamsCollection.Id,
			CascadeDelete: true,
		})

		// Unique token for invite links (32-char random string)
		collection.Fields.Add(&core.TextField{
			Name:     "token",
			Required: true,
		})

		// Optional email for email-specific invites
		collection.Fields.Add(&core.TextField{
			Name:     "email",
			Required: false,
		})

		collection.Fields.Add(&core.DateField{
			Name:     "expires_at",
			Required: true,
		})

		// Null until used
		collection.Fields.Add(&core.DateField{
			Name:     "used_at",
			Required: false,
		})

		// Null until used
		collection.Fields.Add(&core.RelationField{
			Name:          "used_by",
			Required:      false,
			CollectionId:  usersCollection.Id,
			CascadeDelete: false,
		})

		collection.Fields.Add(&core.RelationField{
			Name:          "created_by",
			Required:      true,
			CollectionId:  usersCollection.Id,
			CascadeDelete: false,
		})

		// Unique index on token
		collection.AddIndex("idx_team_invitations_token", true, "token", "")

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("team_invitations")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

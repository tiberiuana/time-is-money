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

		collection := core.NewBaseCollection("commodities")

		// team is nullable - null means system-wide commodity
		collection.Fields.Add(&core.RelationField{
			Name:          "team",
			Required:      false,
			CollectionId:  teamsCollection.Id,
			CascadeDelete: true,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "code",
			Required: true,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "name",
			Required: false,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "symbol",
			Required: false,
		})

		collection.Fields.Add(&core.NumberField{
			Name:     "decimals",
			Required: false,
			Min:      floatPtr(0),
			Max:      floatPtr(8),
		})

		collection.Fields.Add(&core.SelectField{
			Name:     "type",
			Required: true,
			Values:   []string{"currency", "stock", "crypto", "other"},
		})

		// Unique index on (team, code) - handles null team correctly in SQLite
		collection.AddIndex("idx_commodities_team_code", true, "team, code", "")

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("commodities")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

func floatPtr(f float64) *float64 {
	return &f
}

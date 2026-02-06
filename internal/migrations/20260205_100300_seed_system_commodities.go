package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("commodities")
		if err != nil {
			return err
		}

		// System commodities (team = null)
		commodities := []struct {
			code     string
			name     string
			symbol   string
			decimals float64
			typ      string
		}{
			{"EUR", "Euro", "\u20ac", 2, "currency"},
			{"USD", "US Dollar", "$", 2, "currency"},
			{"BTC", "Bitcoin", "\u20bf", 8, "crypto"},
		}

		for _, c := range commodities {
			record := core.NewRecord(collection)
			// team is left empty (null) for system commodities
			record.Set("code", c.code)
			record.Set("name", c.name)
			record.Set("symbol", c.symbol)
			record.Set("decimals", c.decimals)
			record.Set("type", c.typ)

			if err := app.Save(record); err != nil {
				return err
			}
		}

		return nil
	}, func(app core.App) error {
		// Delete system commodities (where team is null)
		collection, err := app.FindCollectionByNameOrId("commodities")
		if err != nil {
			return err
		}

		records, err := app.FindRecordsByFilter(
			collection.Id,
			"team = ''",
			"",
			0,
			0,
		)
		if err != nil {
			return err
		}

		for _, record := range records {
			if err := app.Delete(record); err != nil {
				return err
			}
		}

		return nil
	})
}

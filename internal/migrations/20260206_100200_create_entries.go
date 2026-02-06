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

		accountsCollection, err := app.FindCollectionByNameOrId("accounts")
		if err != nil {
			return err
		}

		tagsCollection, err := app.FindCollectionByNameOrId("tags")
		if err != nil {
			return err
		}

		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		collection := core.NewBaseCollection("entries")

		// Team relation
		collection.Fields.Add(&core.RelationField{
			Name:          "team",
			Required:      true,
			CollectionId:  teamsCollection.Id,
			CascadeDelete: true,
		})

		// Unified table: is_expectation distinguishes actual entries from expectations
		collection.Fields.Add(&core.BoolField{
			Name:     "is_expectation",
			Required: false,
		})

		// Entry kind
		collection.Fields.Add(&core.SelectField{
			Name:     "kind",
			Required: true,
			Values:   []string{"transaction", "balance_assertion", "exchange_rate", "event"},
		})

		// Date (required, stored in team timezone)
		collection.Fields.Add(&core.DateField{
			Name:     "date",
			Required: true,
		})

		// Account (required for transaction/balance_assertion)
		collection.Fields.Add(&core.RelationField{
			Name:          "account",
			Required:      false,
			CollectionId:  accountsCollection.Id,
			CascadeDelete: false,
		})

		// Amount (uint64, required for transaction/balance_assertion/exchange_rate)
		collection.Fields.Add(&core.NumberField{
			Name:     "amount",
			Required: false,
			OnlyInt:  true,
		})

		// Commodity code (text, required for transaction/balance_assertion)
		collection.Fields.Add(&core.TextField{
			Name:     "commodity",
			Required: false,
		})

		// Exchange rate fields
		collection.Fields.Add(&core.TextField{
			Name:     "from_commodity",
			Required: false,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "to_commodity",
			Required: false,
		})

		collection.Fields.Add(&core.NumberField{
			Name:     "rate",
			Required: false,
			OnlyInt:  true,
		})

		// Transaction fields
		collection.Fields.Add(&core.TextField{
			Name:     "payee",
			Required: false,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "description",
			Required: false,
		})

		// Tags (multiple relation)
		collection.Fields.Add(&core.RelationField{
			Name:          "tags",
			Required:      false,
			CollectionId:  tagsCollection.Id,
			MaxSelect:     0, // Unlimited
			CascadeDelete: false,
		})

		// Expectation-specific fields
		collection.Fields.Add(&core.SelectField{
			Name:     "status",
			Required: false,
			Values:   []string{"pending", "overdue", "matched", "ignored"},
		})

		collection.Fields.Add(&core.TextField{
			Name:     "series_id",
			Required: false,
		})

		collection.Fields.Add(&core.TextField{
			Name:     "recurrence_rule",
			Required: false,
		})

		collection.Fields.Add(&core.DateField{
			Name:     "recurrence_end",
			Required: false,
		})

		// Created by user
		collection.Fields.Add(&core.RelationField{
			Name:          "created_by",
			Required:      false,
			CollectionId:  usersCollection.Id,
			CascadeDelete: false,
		})

		// Indexes for efficient queries
		collection.AddIndex("idx_entries_team_date", false, "team, date", "")
		collection.AddIndex("idx_entries_team_account_date", false, "team, account, date", "")
		collection.AddIndex("idx_entries_team_account_commodity_date", false, "team, account, commodity, date", "")
		collection.AddIndex("idx_entries_team_expectation_status", false, "team, is_expectation, status", "")
		collection.AddIndex("idx_entries_series_id", false, "series_id", "")

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("entries")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

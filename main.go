package main

import (
	"log"

	"time-is-money/internal/handlers"
	"time-is-money/internal/hooks"
	_ "time-is-money/internal/migrations"
	"time-is-money/internal/seed"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
)

func main() {
	app := pocketbase.New()

	hooks.Register(app)

	// Register the seed CLI command.
	var scale int
	seedCmd := &cobra.Command{
		Use:   "seed",
		Short: "Populate the database with test data",
		RunE: func(cmd *cobra.Command, args []string) error {
			return seed.Seed(app, scale)
		},
	}
	seedCmd.Flags().IntVar(&scale, "scale", 1, "Data scale multiplier (1, 10, 100, 1000)")
	app.RootCmd.AddCommand(seedCmd)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		handlers.RegisterRoutes(se)
		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

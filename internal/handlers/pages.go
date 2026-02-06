package handlers

import (
	"net/http"

	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerPageRoutes(se *core.ServeEvent) {
	// Root redirects to dashboard (which will redirect to login/teams if needed)
	se.Router.GET("/", func(e *core.RequestEvent) error {
		return e.Redirect(http.StatusFound, "/dashboard")
	})

	// Dashboard - requires auth and team
	se.Router.GET("/dashboard", requireAuth(requireTeam(showDashboard)))

	// Legacy home page redirect
	se.Router.GET("/home", func(e *core.RequestEvent) error {
		return e.Redirect(http.StatusFound, "/dashboard")
	})

	se.Router.GET("/test", func(e *core.RequestEvent) error {
		collection, err := e.App.FindCollectionByNameOrId("users")
		if err != nil {
			return e.InternalServerError("", err)
		}

		users, err := e.App.FindAllRecords("users")
		if err != nil {
			return e.InternalServerError("", err)
		}

		fields := collection.Fields.FieldNames()

		type userRow struct {
			ID       string
			Email    string
			Verified bool
			Created  string
			Updated  string
		}
		var rows []userRow
		for _, u := range users {
			rows = append(rows, userRow{
				ID:       u.Id,
				Email:    u.Email(),
				Verified: u.Verified(),
				Created:  u.GetString("created"),
				Updated:  u.GetString("updated"),
			})
		}

		html, err := templates.Render("test.html", templates.Data{
			"Title":          "Test",
			"ActiveNav":      "test",
			"CollectionName": collection.Name,
			"Fields":         fields,
			"Users":          rows,
			"UserCount":      len(rows),
		})
		if err != nil {
			return e.InternalServerError("", err)
		}
		return e.HTML(http.StatusOK, html)
	})
}

// showDashboard renders the main dashboard page.
func showDashboard(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Count total accounts for dashboard display
	accountCount := 0
	for _, inst := range sidebar.Institutions {
		accountCount += len(inst.Accounts)
	}

	html, err := templates.RenderApp("dashboard.html", templates.Data{
		"Title":         "Dashboard",
		"ActiveNav":     "dashboard",
		"Team":          ctx.Team.GetString("name"),
		"TeamID":        ctx.Team.Id,
		"BaseCurrency":  ctx.Team.GetString("base_currency"),
		"UserName":      ctx.User.GetString("name"),
		"UserEmail":     ctx.User.Email(),
		"Sidebar":       sidebar,
		"ActiveAccount": "",
		"AccountCount":  accountCount,
	})
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

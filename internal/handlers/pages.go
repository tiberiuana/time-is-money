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

		var rows []templates.TestUserRow
		for _, u := range users {
			rows = append(rows, templates.TestUserRow{
				ID:       u.Id,
				Email:    u.Email(),
				Verified: u.Verified(),
				Created:  u.GetString("created"),
				Updated:  u.GetString("updated"),
			})
		}

		html, err := templates.Render(templates.Test(templates.TestData{
			LayoutData: templates.LayoutData{
				Title:     "Test",
				ActiveNav: "test",
			},
			CollectionName: collection.Name,
			Fields:         fields,
			Users:          rows,
			UserCount:      len(rows),
		}))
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

	// Convert sidebar data to template format
	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.Dashboard(templates.DashboardData{
		LayoutAppData: templates.LayoutAppData{
			Title:         "Dashboard",
			ActiveNav:     "dashboard",
			Team:          ctx.Team.GetString("name"),
			TeamID:        ctx.Team.Id,
			BaseCurrency:  ctx.Team.GetString("base_currency"),
			UserName:      ctx.User.GetString("name"),
			UserEmail:     ctx.User.Email(),
			Sidebar:       templateSidebar,
			ActiveAccount: "",
		},
		AccountCount: accountCount,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// convertSidebarData converts handler SidebarData to template SidebarData.
func convertSidebarData(s *SidebarData) *templates.SidebarData {
	if s == nil {
		return nil
	}
	var institutions []templates.SidebarInstitution
	for _, inst := range s.Institutions {
		var accounts []templates.SidebarAccount
		for _, acct := range inst.Accounts {
			accounts = append(accounts, templates.SidebarAccount{
				ID:   acct.ID,
				Name: acct.Name,
				Icon: acct.Icon,
			})
		}
		institutions = append(institutions, templates.SidebarInstitution{
			Key:      inst.Key,
			Name:     inst.Name,
			Accounts: accounts,
		})
	}
	return &templates.SidebarData{
		Institutions: institutions,
	}
}

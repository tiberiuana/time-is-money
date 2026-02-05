package handlers

import (
	"net/http"

	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerPageRoutes(se *core.ServeEvent) {
	se.Router.GET("/", func(e *core.RequestEvent) error {
		return e.Redirect(http.StatusFound, "/home")
	})

	se.Router.GET("/home", func(e *core.RequestEvent) error {
		users, err := e.App.FindAllRecords("users")
		if err != nil {
			return e.InternalServerError("", err)
		}

		type userInfo struct {
			ID    string
			Email string
		}
		var userList []userInfo
		for _, u := range users {
			userList = append(userList, userInfo{
				ID:    u.Id,
				Email: u.Email(),
			})
		}

		html, err := templates.Render("home.html", templates.Data{
			"Title":     "Home",
			"ActiveNav": "home",
			"Users":     userList,
			"UserCount": len(userList),
		})
		if err != nil {
			return e.InternalServerError("", err)
		}
		return e.HTML(http.StatusOK, html)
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

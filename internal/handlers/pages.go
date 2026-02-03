package handlers

import (
	"net/http"

	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerPageRoutes(se *core.ServeEvent) {
	se.Router.GET("/", func(e *core.RequestEvent) error {
		html, err := templates.Render("home.html", templates.Data{
			"Title": "Home",
		})
		if err != nil {
			return e.InternalServerError("", err)
		}
		return e.HTML(http.StatusOK, html)
	})
}

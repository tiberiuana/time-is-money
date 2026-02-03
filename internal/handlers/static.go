package handlers

import (
	"time-is-money/assets"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

func registerStaticRoutes(se *core.ServeEvent) {
	se.Router.GET("/assets/{path...}", apis.Static(assets.PublicFS(), false))
}

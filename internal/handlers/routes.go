package handlers

import (
	"github.com/pocketbase/pocketbase/core"
)

// RegisterRoutes sets up all application routes.
func RegisterRoutes(se *core.ServeEvent) {
	registerStaticRoutes(se)
	registerPageRoutes(se)
}

package handlers

import (
	"github.com/pocketbase/pocketbase/core"
)

// RegisterRoutes sets up all application routes.
func RegisterRoutes(se *core.ServeEvent) {
	// Register global middleware for HTML error pages on browser requests
	se.Router.BindFunc(errorPageMiddleware)

	registerStaticRoutes(se)
	registerAuthRoutes(se)
	registerTeamRoutes(se)
	registerPageRoutes(se)
	registerCommodityRoutes(se)
	registerAccountRoutes(se)
	registerTagRoutes(se)
	registerTimelineRoutes(se)
	registerEntryRoutes(se)
	registerTransferRoutes(se)
	registerExpectationRoutes(se)
}

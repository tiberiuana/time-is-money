package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerCommodityRoutes(se *core.ServeEvent) {
	// List commodities
	se.Router.GET("/commodities", requireAuth(requireTeam(showCommodities)))

	// Create commodity form
	se.Router.GET("/commodities/new", requireAuth(requireTeam(showCreateCommodity)))

	// Create commodity submission
	se.Router.POST("/commodities", requireAuth(requireTeam(handleCreateCommodity)))

	// Edit commodity form
	se.Router.GET("/commodities/{id}", requireAuth(requireTeam(showEditCommodity)))

	// Update commodity submission
	se.Router.POST("/commodities/{id}", requireAuth(requireTeam(handleUpdateCommodity)))

	// Delete commodity
	se.Router.POST("/commodities/{id}/delete", requireAuth(requireTeam(handleDeleteCommodity)))
}

// showCommodities lists all commodities for the current team.
func showCommodities(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Get all commodities visible to this team
	commodities, err := services.GetTeamCommodities(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	baseCurrency := ctx.Team.GetString("base_currency")

	// Build view models
	var commodityViews []templates.CommodityItem
	for _, c := range commodities {
		isSystem := c.GetString("team") == ""
		commodityViews = append(commodityViews, templates.CommodityItem{
			ID:       c.Id,
			Code:     c.GetString("code"),
			Name:     c.GetString("name"),
			Symbol:   c.GetString("symbol"),
			Type:     c.GetString("type"),
			Decimals: c.GetInt("decimals"),
			IsBase:   c.GetString("code") == baseCurrency,
			IsSystem: isSystem,
			CanEdit:  !isSystem, // Can only edit team commodities
		})
	}

	// Sort by code
	sort.Slice(commodityViews, func(i, j int) bool {
		return commodityViews[i].Code < commodityViews[j].Code
	})

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.Commodities(templates.CommoditiesData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Commodities",
			ActiveNav:    "commodities",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: baseCurrency,
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		Commodities: commodityViews,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showCreateCommodity renders the commodity creation form.
func showCreateCommodity(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	templateSidebar := convertSidebarData(sidebar)
	presets := convertCommodityPresets(services.CommonCommodities)

	html, err := templates.Render(templates.CommodityForm(templates.CommodityFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Add Commodity",
			ActiveNav:    "commodities",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		IsEdit:            false,
		CommodityTypes:    services.CommodityTypes,
		CommonPresets:     presets,
		Decimals:          2, // Default
		Type:              "currency",
		CanChangeDecimals: true,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleCreateCommodity processes commodity creation.
func handleCreateCommodity(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	code := strings.ToUpper(strings.TrimSpace(e.Request.FormValue("code")))
	name := strings.TrimSpace(e.Request.FormValue("name"))
	symbol := strings.TrimSpace(e.Request.FormValue("symbol"))
	commodityType := e.Request.FormValue("type")
	decimalsStr := e.Request.FormValue("decimals")

	decimals := 2
	if d, err := strconv.Atoi(decimalsStr); err == nil {
		decimals = d
	}

	// If name is empty, use code
	if name == "" {
		name = code
	}

	input := services.CommodityInput{
		Code:     code,
		Name:     name,
		Symbol:   symbol,
		Type:     commodityType,
		Decimals: decimals,
	}

	// Validate
	if err := services.ValidateCommodity(e.App, ctx.Team.Id, input, ""); err != nil {
		return renderCommodityFormError(e, ctx, nil, input, err.Error())
	}

	// Create commodity
	collection, err := e.App.FindCollectionByNameOrId("commodities")
	if err != nil {
		return renderCommodityFormError(e, ctx, nil, input, "Failed to create commodity")
	}

	commodity := core.NewRecord(collection)
	commodity.Set("team", ctx.Team.Id)
	commodity.Set("code", code)
	commodity.Set("name", name)
	commodity.Set("symbol", symbol)
	commodity.Set("type", commodityType)
	commodity.Set("decimals", decimals)

	if err := e.App.Save(commodity); err != nil {
		return renderCommodityFormError(e, ctx, nil, input, "Failed to save commodity")
	}

	return e.Redirect(http.StatusFound, "/commodities")
}

// showEditCommodity renders the commodity edit form.
func showEditCommodity(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	commodityID := e.Request.PathValue("id")
	commodity, err := e.App.FindRecordById("commodities", commodityID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/commodities")
	}

	// Check ownership - must be a team commodity (not system)
	if commodity.GetString("team") != ctx.Team.Id {
		if commodity.GetString("team") == "" {
			// System commodity - show read-only view with message
			return renderCommodityFormReadOnly(e, ctx, commodity)
		}
		// Wrong team
		return e.Redirect(http.StatusFound, "/commodities")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	baseCurrency := ctx.Team.GetString("base_currency")
	code := commodity.GetString("code")
	canDelete, deleteReason := services.CanDeleteCommodity(e.App, ctx.Team.Id, commodity.Id)
	canChangeDecimals := services.CanChangeDecimals(e.App, ctx.Team.Id, code)

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.CommodityForm(templates.CommodityFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Edit Commodity",
			ActiveNav:    "commodities",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: baseCurrency,
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		IsEdit:            true,
		CommodityID:       commodity.Id,
		Code:              code,
		Name:              commodity.GetString("name"),
		Symbol:            commodity.GetString("symbol"),
		Type:              commodity.GetString("type"),
		Decimals:          commodity.GetInt("decimals"),
		CommodityTypes:    services.CommodityTypes,
		IsBase:            code == baseCurrency,
		CanDelete:         canDelete,
		DeleteReason:      deleteReason,
		CanChangeDecimals: canChangeDecimals,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// renderCommodityFormReadOnly shows a read-only view for system commodities.
func renderCommodityFormReadOnly(e *core.RequestEvent, ctx *TeamContext, commodity *core.Record) error {
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.CommodityForm(templates.CommodityFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "View Commodity",
			ActiveNav:    "commodities",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		IsEdit:         true,
		IsReadOnly:     true,
		CommodityID:    commodity.Id,
		Code:           commodity.GetString("code"),
		Name:           commodity.GetString("name"),
		Symbol:         commodity.GetString("symbol"),
		Type:           commodity.GetString("type"),
		Decimals:       commodity.GetInt("decimals"),
		CommodityTypes: services.CommodityTypes,
		SystemMessage:  "This is a system commodity and cannot be edited.",
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleUpdateCommodity processes commodity updates.
func handleUpdateCommodity(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	commodityID := e.Request.PathValue("id")
	commodity, err := e.App.FindRecordById("commodities", commodityID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/commodities")
	}

	// Check ownership
	if commodity.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/commodities")
	}

	code := strings.ToUpper(strings.TrimSpace(e.Request.FormValue("code")))
	name := strings.TrimSpace(e.Request.FormValue("name"))
	symbol := strings.TrimSpace(e.Request.FormValue("symbol"))
	commodityType := e.Request.FormValue("type")
	decimalsStr := e.Request.FormValue("decimals")

	decimals := commodity.GetInt("decimals")
	if d, err := strconv.Atoi(decimalsStr); err == nil {
		decimals = d
	}

	// If name is empty, use code
	if name == "" {
		name = code
	}

	input := services.CommodityInput{
		Code:     code,
		Name:     name,
		Symbol:   symbol,
		Type:     commodityType,
		Decimals: decimals,
	}

	// Check if decimals is changing and if it's allowed
	oldCode := commodity.GetString("code")
	if decimals != commodity.GetInt("decimals") {
		if !services.CanChangeDecimals(e.App, ctx.Team.Id, oldCode) {
			return renderCommodityFormError(e, ctx, commodity, input, "Cannot change decimals: commodity has existing entries")
		}
	}

	// Validate
	if err := services.ValidateCommodity(e.App, ctx.Team.Id, input, commodity.Id); err != nil {
		return renderCommodityFormError(e, ctx, commodity, input, err.Error())
	}

	// Update commodity
	commodity.Set("code", code)
	commodity.Set("name", name)
	commodity.Set("symbol", symbol)
	commodity.Set("type", commodityType)
	commodity.Set("decimals", decimals)

	if err := e.App.Save(commodity); err != nil {
		return renderCommodityFormError(e, ctx, commodity, input, "Failed to save commodity")
	}

	// If code changed and this was the base currency, update the team
	if oldCode != code && ctx.Team.GetString("base_currency") == oldCode {
		ctx.Team.Set("base_currency", code)
		if err := e.App.Save(ctx.Team); err != nil {
			// Non-fatal, commodity was saved
		}
	}

	return e.Redirect(http.StatusFound, "/commodities")
}

// handleDeleteCommodity deletes a commodity.
func handleDeleteCommodity(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	commodityID := e.Request.PathValue("id")
	commodity, err := e.App.FindRecordById("commodities", commodityID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/commodities")
	}

	// Check ownership
	if commodity.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/commodities")
	}

	// Check if can delete
	canDelete, reason := services.CanDeleteCommodity(e.App, ctx.Team.Id, commodity.Id)
	if !canDelete {
		input := services.CommodityInput{
			Code:     commodity.GetString("code"),
			Name:     commodity.GetString("name"),
			Symbol:   commodity.GetString("symbol"),
			Type:     commodity.GetString("type"),
			Decimals: commodity.GetInt("decimals"),
		}
		return renderCommodityFormError(e, ctx, commodity, input, "Cannot delete: "+reason)
	}

	// Delete
	if err := e.App.Delete(commodity); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/commodities")
}

// renderCommodityFormError re-renders the form with an error message.
func renderCommodityFormError(e *core.RequestEvent, ctx *TeamContext, commodity *core.Record, input services.CommodityInput, errorMsg string) error {
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	isEdit := commodity != nil
	commodityID := ""
	if commodity != nil {
		commodityID = commodity.Id
	}

	baseCurrency := ctx.Team.GetString("base_currency")
	canDelete := false
	deleteReason := ""
	canChangeDecimals := true

	if commodity != nil {
		canDelete, deleteReason = services.CanDeleteCommodity(e.App, ctx.Team.Id, commodity.Id)
		canChangeDecimals = services.CanChangeDecimals(e.App, ctx.Team.Id, commodity.GetString("code"))
	}

	templateSidebar := convertSidebarData(sidebar)
	presets := convertCommodityPresets(services.CommonCommodities)

	html, err := templates.Render(templates.CommodityForm(templates.CommodityFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Edit Commodity",
			ActiveNav:    "commodities",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: baseCurrency,
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		Error:             errorMsg,
		IsEdit:            isEdit,
		CommodityID:       commodityID,
		Code:              input.Code,
		Name:              input.Name,
		Symbol:            input.Symbol,
		Type:              input.Type,
		Decimals:          input.Decimals,
		CommodityTypes:    services.CommodityTypes,
		CommonPresets:     presets,
		IsBase:            input.Code == baseCurrency,
		CanDelete:         canDelete,
		DeleteReason:      deleteReason,
		CanChangeDecimals: canChangeDecimals,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// convertCommodityPresets converts services.CommodityPreset to templates.CommodityPreset.
func convertCommodityPresets(presets []services.CommodityPreset) []templates.CommodityPreset {
	result := make([]templates.CommodityPreset, len(presets))
	for i, p := range presets {
		result[i] = templates.CommodityPreset{
			Code:     p.Code,
			Name:     p.Name,
			Symbol:   p.Symbol,
			Type:     p.Type,
			Decimals: p.Decimals,
		}
	}
	return result
}

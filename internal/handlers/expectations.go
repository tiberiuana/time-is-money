package handlers

import (
	"net/http"
	"time"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)


func registerExpectationRoutes(se *core.ServeEvent) {
	// Confirm expectation: open pre-filled entry form
	se.Router.GET("/expectations/{id}/confirm", requireAuth(requireTeam(showConfirmExpectation)))

	// Match expectation to existing entry
	se.Router.POST("/expectations/{id}/match", requireAuth(requireTeam(handleMatchExpectation)))

	// Ignore expectation
	se.Router.POST("/expectations/{id}/ignore", requireAuth(requireTeam(handleIgnoreExpectation)))

	// Mark overdue expectations (called internally; exposed for admin use)
	se.Router.POST("/expectations/mark-overdue", requireAuth(requireTeam(handleMarkOverdue)))

	// Cancel all future occurrences in a recurring series
	se.Router.POST("/series/{id}/cancel", requireAuth(requireTeam(handleCancelSeries)))
}

// showConfirmExpectation opens the entry form pre-filled with the expectation's values.
func showConfirmExpectation(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	expID := e.Request.PathValue("id")
	exp, err := e.App.FindRecordById("entries", expID)
	if err != nil || exp.GetString("team") != ctx.Team.Id || !exp.GetBool("is_expectation") {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	accounts, err := services.GetTeamAccounts(e.App, ctx.Team.Id, false)
	if err != nil {
		return e.InternalServerError("", err)
	}

	commodities, err := services.GetTeamCommodities(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	allTags, err := services.GetTeamTags(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Pre-fill from expectation
	selectedTagIDs := exp.GetStringSlice("tags")
	selectedTags := buildTagOptionsFromIDs(allTags, selectedTagIDs)

	commodity := exp.GetString("commodity")
	amountStr := ""
	if commodity != "" {
		decimals := services.GetCommodityDecimalsForEntry(e.App, ctx.Team.Id, commodity)
		amountVal := int64(exp.GetFloat("amount"))
		amountStr = services.FormatAmount(amountVal, decimals)
	}

	rateStr := ""
	if exp.GetString("kind") == "exchange_rate" {
		rateVal := int64(exp.GetFloat("rate"))
		rateStr = services.FormatAmount(rateVal, 8)
	}

	dateStr := exp.GetDateTime("date").Time().Format("2006-01-02")

	html, err := templates.Render(templates.EntryForm(templates.EntryFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Confirm Expectation",
			ActiveNav:    "timeline",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      convertSidebarData(sidebar),
		},
		IsEdit:           false,
		IsExpectation:    false, // Confirming creates an actual entry
		ConfirmExpID:     expID,  // Pass expectation ID so handler can link them
		Kind:             exp.GetString("kind"),
		Date:             dateStr,
		AccountID:        exp.GetString("account"),
		Amount:           amountStr,
		Commodity:        commodity,
		FromCommodity:    exp.GetString("from_commodity"),
		ToCommodity:      exp.GetString("to_commodity"),
		Rate:             rateStr,
		Payee:            exp.GetString("payee"),
		Description:      exp.GetString("description"),
		SelectedTags:     selectedTags,
		Accounts:         buildAccountOptions(accounts),
		Commodities:      buildCommodityOptions(commodities),
		AllTags:          buildTagOptions(allTags),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleMatchExpectation links an expectation to an existing entry.
func handleMatchExpectation(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	expID := e.Request.PathValue("id")
	exp, err := e.App.FindRecordById("entries", expID)
	if err != nil || exp.GetString("team") != ctx.Team.Id || !exp.GetBool("is_expectation") {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	entryID := e.Request.FormValue("entry_id")
	if entryID == "" {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil || entry.GetString("team") != ctx.Team.Id || entry.GetBool("is_expectation") {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	// Link them
	exp.Set("status", "matched")
	exp.Set("matched_entry", entryID)
	if err := e.App.Save(exp); err != nil {
		return e.InternalServerError("", err)
	}

	entry.Set("matched_entry", expID)
	if err := e.App.Save(entry); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// handleIgnoreExpectation dismisses an expectation.
func handleIgnoreExpectation(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	expID := e.Request.PathValue("id")
	exp, err := e.App.FindRecordById("entries", expID)
	if err != nil || exp.GetString("team") != ctx.Team.Id || !exp.GetBool("is_expectation") {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	exp.Set("status", "ignored")
	if err := e.App.Save(exp); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// handleMarkOverdue updates pending expectations whose date has passed to "overdue".
func handleMarkOverdue(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	if err := services.MarkOverdueExpectations(e.App, ctx.Team.Id); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// buildMatchCandidates returns unmatched entries within ±1 month of an expectation.
func buildMatchCandidates(app core.App, teamID string, exp *core.Record) ([]*core.Record, error) {
	expDate := exp.GetDateTime("date").Time()
	windowStart := expDate.AddDate(0, -1, 0)
	windowEnd := expDate.AddDate(0, 1, 0)
	accountID := exp.GetString("account")
	commodity := exp.GetString("commodity")

	filter := "team = {:team} && is_expectation = false && matched_entry = '' && date >= {:start} && date <= {:end}"
	params := map[string]any{
		"team":  teamID,
		"start": windowStart.Format(time.RFC3339),
		"end":   windowEnd.Format(time.RFC3339),
	}
	if accountID != "" {
		filter += " && account = {:account}"
		params["account"] = accountID
	}
	if commodity != "" {
		filter += " && commodity = {:commodity}"
		params["commodity"] = commodity
	}

	return app.FindRecordsByFilter("entries", filter, "date", 50, 0, params)
}

// handleCancelSeries cancels all future pending occurrences of a recurring series.
func handleCancelSeries(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	seriesID := e.Request.PathValue("id")
	if seriesID == "" {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	if err := services.CancelFutureOccurrences(e.App, ctx.Team.Id, seriesID, time.Now()); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

package handlers

import (
	"net/http"
	"time"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerTimelineRoutes(se *core.ServeEvent) {
	// Main timeline view
	se.Router.GET("/timeline", requireAuth(requireTeam(showTimeline)))

	// Account-scoped timeline (alternative route)
	se.Router.GET("/accounts/{id}/timeline", requireAuth(requireTeam(showAccountTimeline)))

	// Partial: single entry HTML fragment (used by real-time updates)
	se.Router.GET("/partials/entry/{id}", requireAuth(requireTeam(getEntryPartial)))
}

// showTimeline displays the main timeline view.
func showTimeline(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Mark any overdue expectations on each page load (cheap operation)
	_ = services.MarkOverdueExpectations(e.App, ctx.Team.Id)

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Parse filter from query params
	filterType := e.Request.URL.Query().Get("filter")
	accountID := e.Request.URL.Query().Get("account")

	filter := services.DefaultTimelineFilter(ctx.Team.Id)
	filter.AccountID = accountID

	// Apply filter type
	switch filterType {
	case "entries":
		filter.ShowExpected = false
	case "expected":
		filter.ShowEntries = false
	}

	// Get timeline items
	items, err := services.GetTimelineItems(e.App, filter)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Deduplicate transfer pairs: only show the source (negative) side
	items = deduplicateTransfers(items)

	// Get team timezone
	loc := getTeamLocation(ctx.Team)

	// Group by date
	groups := services.GroupTimelineByDate(items, loc)

	// Get account name if filtered
	var filteredAccountName string
	if accountID != "" {
		account, err := e.App.FindRecordById("accounts", accountID)
		if err == nil {
			filteredAccountName = account.GetString("name")
		}
	}

	// Build template data
	templateSidebar := convertSidebarData(sidebar)
	timelineItems := buildTimelineViewItems(e.App, ctx.Team.Id, items)
	timelineGroups := buildTimelineViewGroups(e.App, ctx.Team.Id, groups)

	html, err := templates.Render(templates.Timeline(templates.TimelineData{
		LayoutAppData: templates.LayoutAppData{
			Title:         buildTimelineTitle(filteredAccountName),
			ActiveNav:     "timeline",
			ActiveAccount: accountID,
			Team:          ctx.Team.GetString("name"),
			TeamID:        ctx.Team.Id,
			BaseCurrency:  ctx.Team.GetString("base_currency"),
			UserName:      ctx.User.GetString("name"),
			UserEmail:     ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:       templateSidebar,
		},
		Groups:              timelineGroups,
		FilterType:          filterType,
		FilteredAccountID:   accountID,
		FilteredAccountName: filteredAccountName,
		TotalCount:          len(timelineItems),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showAccountTimeline shows timeline filtered to a specific account.
func showAccountTimeline(e *core.RequestEvent) error {
	accountID := e.Request.PathValue("id")
	// Redirect to main timeline with account filter
	return e.Redirect(http.StatusFound, "/timeline?account="+accountID)
}

// getTeamLocation returns the team's timezone location.
func getTeamLocation(team *core.Record) *time.Location {
	tz := team.GetString("timezone")
	if tz == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

// buildTimelineTitle creates the page title.
func buildTimelineTitle(accountName string) string {
	if accountName != "" {
		return "Timeline - " + accountName
	}
	return "Timeline"
}

// buildTimelineViewItems converts service items to template items.
func buildTimelineViewItems(app core.App, teamID string, items []services.TimelineItem) []templates.TimelineItemView {
	views := make([]templates.TimelineItemView, len(items))
	for i, item := range items {
		views[i] = convertTimelineItem(app, teamID, item)
	}
	return views
}

// buildTimelineViewGroups converts service groups to template groups.
func buildTimelineViewGroups(app core.App, teamID string, groups []services.TimelineGroup) []templates.TimelineGroupView {
	views := make([]templates.TimelineGroupView, len(groups))
	for i, group := range groups {
		items := make([]templates.TimelineItemView, len(group.Items))
		for j, item := range group.Items {
			items[j] = convertTimelineItem(app, teamID, item)
		}
		views[i] = templates.TimelineGroupView{
			DateLabel: group.DateLabel,
			Items:     items,
		}
	}
	return views
}

// deduplicateTransfers removes the destination (positive) side of transfer pairs,
// keeping only the source (negative) side so transfers appear once in the timeline.
func deduplicateTransfers(items []services.TimelineItem) []services.TimelineItem {
	// Collect all linked entry IDs that are the positive side of a transfer
	skipIDs := make(map[string]bool)
	for _, item := range items {
		if item.IsTransfer && item.Amount < 0 {
			// This is the source side; mark its peer (destination) to skip
			skipIDs[item.LinkedEntryID] = true
		}
	}
	result := make([]services.TimelineItem, 0, len(items))
	for _, item := range items {
		if skipIDs[item.Record.Id] {
			continue
		}
		result = append(result, item)
	}
	return result
}

// convertTimelineItem converts a service item to a template view.
func convertTimelineItem(app core.App, teamID string, item services.TimelineItem) templates.TimelineItemView {
	// Format amount - for transfers show the absolute value
	displayAmount := item.Amount
	if item.IsTransfer && displayAmount < 0 {
		displayAmount = -displayAmount
	}
	formattedAmount := services.FormatAmountWithSymbol(
		displayAmount,
		item.Commodity.Decimals,
		item.Commodity.Code,
		item.Commodity.Symbol,
	)

	// Get sign class for amount coloring
	var amountClass string
	if item.Kind == "balance_assertion" {
		amountClass = "text-primary"
	} else if item.IsTransfer {
		amountClass = "text-secondary"
	} else if item.Amount > 0 {
		amountClass = "text-success"
	} else if item.Amount < 0 {
		amountClass = "text-danger"
	}

	// Build tags list
	var tags []templates.TimelineTagView
	for _, tag := range item.Tags {
		tags = append(tags, templates.TimelineTagView{
			ID:    tag.Id,
			Name:  tag.GetString("name"),
			Color: tag.GetString("color"),
		})
	}

	// Determine display description
	displayText := item.Description
	if displayText == "" && item.Payee != "" {
		displayText = item.Payee
	}
	if displayText == "" {
		displayText = services.GetKindLabel(item.Kind)
	}

	// Discrepancy info for balance assertions
	var hasDiscrepancy bool
	var discrepancyComputed, discrepancyDifference string
	if item.Discrepancy != nil {
		hasDiscrepancy = true
		discrepancyComputed = services.FormatAmountWithSymbol(
			item.Discrepancy.Computed,
			item.Commodity.Decimals,
			item.Commodity.Code,
			item.Commodity.Symbol,
		)
		discrepancyDifference = services.FormatAmountWithSymbol(
			item.Discrepancy.Difference,
			item.Commodity.Decimals,
			item.Commodity.Code,
			item.Commodity.Symbol,
		)
	}

	// Transfer edit URL: only set on the source (negative) side
	var transferEditURL string
	if item.IsTransfer && item.Amount < 0 {
		transferEditURL = "/transfers/" + item.Record.Id
	}

	// Build match candidates for overdue expectations
	var matchCandidates []templates.MatchCandidateView
	if item.IsExpectation && item.Status == "overdue" {
		candidates, _ := services.GetMatchCandidates(app, teamID, item.Record)
		for _, c := range candidates {
			cCommodity := c.GetString("commodity")
			cDecimals := services.GetCommodityDecimalsForEntry(app, teamID, cCommodity)
			cAmount := int64(c.GetFloat("amount"))
			cFormatted := services.FormatAmountWithSymbol(cAmount, cDecimals, cCommodity, cCommodity)
			cDate := c.GetDateTime("date").Time().Format("2006-01-02")
			cDesc := c.GetString("description")
			if cDesc == "" {
				cDesc = c.GetString("payee")
			}
			if cDesc == "" {
				cDesc = services.GetKindLabel(c.GetString("kind"))
			}
			matchCandidates = append(matchCandidates, templates.MatchCandidateView{
				ID:          c.Id,
				DisplayText: cDesc,
				Date:        cDate,
				Amount:      cFormatted,
			})
		}
	}

	// Exchange rate display fields
	fromCommodity := item.Record.GetString("from_commodity")
	toCommodity := item.Record.GetString("to_commodity")
	var rateFormatted string
	if item.Kind == "exchange_rate" {
		rate := int64(item.Record.GetFloat("rate"))
		fromDec := services.GetCommodityDecimalsForEntry(app, teamID, fromCommodity)
		rateFormatted = services.FormatAmount(rate, fromDec)
	}

	matchedEntryID := item.Record.GetString("matched_entry")

	return templates.TimelineItemView{
		ID:                    item.Record.Id,
		IsExpectation:         item.IsExpectation,
		Kind:                  item.Kind,
		KindLabel:             services.GetKindLabel(item.Kind),
		KindIcon:              services.GetKindIcon(item.Kind),
		Date:                  item.Date.Format("15:04"),
		FullDate:              item.Date.Format("2006-01-02 15:04"),
		AccountID:             "",
		AccountName:           item.AccountName,
		FormattedAmount:       formattedAmount,
		AmountClass:           amountClass,
		Payee:                 item.Payee,
		Description:           item.Description,
		DisplayText:           displayText,
		Status:                item.Status,
		StatusLabel:           services.GetStatusLabel(item.Status),
		StatusColor:           services.GetStatusColor(item.Status),
		Tags:                  tags,
		HasDiscrepancy:        hasDiscrepancy,
		DiscrepancyComputed:   discrepancyComputed,
		DiscrepancyDifference: discrepancyDifference,
		IsTransfer:            item.IsTransfer,
		TransferEditURL:       transferEditURL,
		PeerAccountName:       item.PeerAccountName,
		MatchCandidates:       matchCandidates,
		MatchedEntryID:        matchedEntryID,
		SeriesID:              item.Record.GetString("series_id"),
		FromCommodity:         fromCommodity,
		ToCommodity:           toCommodity,
		RateFormatted:         rateFormatted,
	}
}

// getEntryPartial returns a rendered HTML fragment for a single entry/expectation.
// Used by real-time SSE updates to refresh individual timeline rows without a page reload.
func getEntryPartial(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	record, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.NotFoundError("entry not found", nil)
	}

	// Verify the entry belongs to the current team
	if record.GetString("team") != ctx.Team.Id {
		return e.ForbiddenError("", nil)
	}

	item, err := services.BuildTimelineItemFromRecord(e.App, record, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	view := convertTimelineItem(e.App, ctx.Team.Id, item)

	html, err := templates.Render(templates.TimelineItemPartial(view))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

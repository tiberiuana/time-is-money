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
}

// showTimeline displays the main timeline view.
func showTimeline(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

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
	timelineItems := buildTimelineViewItems(items)
	timelineGroups := buildTimelineViewGroups(groups)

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
func buildTimelineViewItems(items []services.TimelineItem) []templates.TimelineItemView {
	views := make([]templates.TimelineItemView, len(items))
	for i, item := range items {
		views[i] = convertTimelineItem(item)
	}
	return views
}

// buildTimelineViewGroups converts service groups to template groups.
func buildTimelineViewGroups(groups []services.TimelineGroup) []templates.TimelineGroupView {
	views := make([]templates.TimelineGroupView, len(groups))
	for i, group := range groups {
		items := make([]templates.TimelineItemView, len(group.Items))
		for j, item := range group.Items {
			items[j] = convertTimelineItem(item)
		}
		views[i] = templates.TimelineGroupView{
			DateLabel: group.DateLabel,
			Items:     items,
		}
	}
	return views
}

// convertTimelineItem converts a service item to a template view.
func convertTimelineItem(item services.TimelineItem) templates.TimelineItemView {
	// Format amount
	formattedAmount := services.FormatAmountWithSymbol(
		item.Amount,
		item.Commodity.Decimals,
		item.Commodity.Code,
		item.Commodity.Symbol,
	)

	// Get sign class for amount coloring
	var amountClass string
	if item.Kind == "balance_assertion" {
		// Balance assertions are always neutral colored
		amountClass = "text-primary"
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

	return templates.TimelineItemView{
		ID:                    item.Record.Id,
		IsExpectation:         item.IsExpectation,
		Kind:                  item.Kind,
		KindLabel:             services.GetKindLabel(item.Kind),
		KindIcon:              services.GetKindIcon(item.Kind),
		Date:                  item.Date.Format("15:04"),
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
	}
}

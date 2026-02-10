package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerEntryRoutes(se *core.ServeEvent) {
	// New entry form
	se.Router.GET("/entries/new", requireAuth(requireTeam(showCreateEntry)))

	// Create entry
	se.Router.POST("/entries", requireAuth(requireTeam(handleCreateEntry)))

	// View/edit entry
	se.Router.GET("/entries/{id}", requireAuth(requireTeam(showEditEntry)))

	// Update entry
	se.Router.POST("/entries/{id}", requireAuth(requireTeam(handleUpdateEntry)))

	// Delete entry
	se.Router.POST("/entries/{id}/delete", requireAuth(requireTeam(handleDeleteEntry)))
}

// showCreateEntry renders the entry creation form.
func showCreateEntry(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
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

	tags, err := services.GetTeamTags(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Default date to today
	today := currentDateStr(ctx.Team)

	// Kind from query param (e.g., ?kind=balance_assertion)
	kind := e.Request.URL.Query().Get("kind")
	if kind == "" {
		kind = "transaction"
	}

	// expectation from query param (?expectation=1)
	isExpectation := e.Request.URL.Query().Get("expectation") == "1"

	// Pre-select account from query param
	defaultAccountID := e.Request.URL.Query().Get("account")
	defaultCommodity := ctx.Team.GetString("base_currency")

	// If account is pre-selected, use its primary currency
	if defaultAccountID != "" {
		for _, a := range accounts {
			if a.Id == defaultAccountID {
				defaultCommodity = a.GetString("primary_currency")
				break
			}
		}
	}

	templateSidebar := convertSidebarData(sidebar)

	pageTitle := "New Entry"
	if isExpectation {
		pageTitle = "New Expectation"
	}

	html, err := templates.Render(templates.EntryForm(templates.EntryFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:         pageTitle,
			ActiveNav:     "timeline",
			ActiveAccount: defaultAccountID,
			Team:          ctx.Team.GetString("name"),
			TeamID:        ctx.Team.Id,
			BaseCurrency:  ctx.Team.GetString("base_currency"),
			UserName:      ctx.User.GetString("name"),
			UserEmail:     ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:       templateSidebar,
		},
		IsEdit:           false,
		IsExpectation:    isExpectation,
		Kind:             kind,
		Date:             today,
		AccountID:        defaultAccountID,
		Commodity:        defaultCommodity,
		DefaultAccountID: defaultAccountID,
		Accounts:         buildAccountOptions(accounts),
		Commodities:      buildCommodityOptions(commodities),
		AllTags:          buildTagOptions(tags),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleCreateEntry processes entry creation.
func handleCreateEntry(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	input := readEntryInput(e)

	if err := services.ValidateEntry(e.App, ctx.Team.Id, input); err != nil {
		return renderEntryFormError(e, ctx, nil, input, err.Error())
	}

	collection, err := e.App.FindCollectionByNameOrId("entries")
	if err != nil {
		return renderEntryFormError(e, ctx, nil, input, "Failed to create entry")
	}

	record := core.NewRecord(collection)
	if err := applyEntryInput(e.App, ctx.Team.Id, record, input); err != nil {
		return renderEntryFormError(e, ctx, nil, input, err.Error())
	}
	record.Set("team", ctx.Team.Id)
	record.Set("created_by", ctx.User.Id)
	record.Set("is_expectation", input.IsExpectation)
	if input.IsExpectation {
		record.Set("status", "pending")
	}

	// Handle recurring expectations
	isRecurring := e.Request.FormValue("is_recurring") == "1"
	if input.IsExpectation && isRecurring {
		recurInput := readRecurrenceInput(e)
		parsedDate, _ := services.ParseEntryDate(input.Date)
		ruleStr, err := services.BuildRRule(recurInput, parsedDate)
		if err != nil {
			return renderEntryFormError(e, ctx, nil, input, "Invalid recurrence rule: "+err.Error())
		}
		var endDate *time.Time
		if recurInput.EndDate != "" {
			t, err := time.Parse("2006-01-02", recurInput.EndDate)
			if err == nil {
				endDate = &t
			}
		}
		// Set recurrence fields on template record before creating series
		record.Set("recurrence_rule", ruleStr)
		if endDate != nil {
			record.Set("recurrence_end", *endDate)
		}
		_, err = services.CreateRecurringSeries(e.App, ctx.Team.Id, ctx.User.Id, record, ruleStr, endDate)
		if err != nil {
			return renderEntryFormError(e, ctx, nil, input, "Failed to create recurring series: "+err.Error())
		}
		return e.Redirect(http.StatusFound, "/timeline")
	}

	if err := e.App.Save(record); err != nil {
		return renderEntryFormError(e, ctx, nil, input, "Failed to save entry")
	}

	// If confirming an expectation, link them; otherwise try auto-match
	confirmExpID := e.Request.FormValue("confirm_exp_id")
	if confirmExpID != "" {
		if exp, err := e.App.FindRecordById("entries", confirmExpID); err == nil &&
			exp.GetString("team") == ctx.Team.Id && exp.GetBool("is_expectation") {
			exp.Set("status", "matched")
			exp.Set("matched_entry", record.Id)
			_ = e.App.Save(exp)
			record.Set("matched_entry", confirmExpID)
			_ = e.App.Save(record)
		}
	} else if !input.IsExpectation {
		services.TryAutoMatch(e.App, ctx.Team.Id, record)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// showEditEntry renders the entry edit form.
func showEditEntry(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	// Verify ownership
	if entry.GetString("team") != ctx.Team.Id {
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

	// Build selected tags
	selectedTagIDs := entry.GetStringSlice("tags")
	selectedTags := buildTagOptionsFromIDs(allTags, selectedTagIDs)

	// Format amount for display
	amountStr := ""
	commodity := entry.GetString("commodity")
	if commodity != "" {
		decimals := services.GetCommodityDecimalsForEntry(e.App, ctx.Team.Id, commodity)
		amountVal := int64(entry.GetFloat("amount"))
		amountStr = services.FormatAmount(amountVal, decimals)
	}

	// Format rate for display
	rateStr := ""
	if entry.GetString("kind") == "exchange_rate" {
		rateVal := int64(entry.GetFloat("rate"))
		rateStr = services.FormatAmount(rateVal, 8)
	}

	// Format date for input
	dateStr := entry.GetDateTime("date").Time().Format("2006-01-02")

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.EntryForm(templates.EntryFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:         "Edit Entry",
			ActiveNav:     "timeline",
			ActiveAccount: entry.GetString("account"),
			Team:          ctx.Team.GetString("name"),
			TeamID:        ctx.Team.Id,
			BaseCurrency:  ctx.Team.GetString("base_currency"),
			UserName:      ctx.User.GetString("name"),
			UserEmail:     ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:       templateSidebar,
		},
		IsEdit:        true,
		EntryID:       entry.Id,
		Kind:          entry.GetString("kind"),
		Date:          dateStr,
		AccountID:     entry.GetString("account"),
		Amount:        amountStr,
		Commodity:     commodity,
		FromCommodity: entry.GetString("from_commodity"),
		ToCommodity:   entry.GetString("to_commodity"),
		Rate:          rateStr,
		Payee:         entry.GetString("payee"),
		Description:   entry.GetString("description"),
		SelectedTags:  selectedTags,
		IsExpectation: entry.GetBool("is_expectation"),
		Accounts:      buildAccountOptions(accounts),
		Commodities:   buildCommodityOptions(commodities),
		AllTags:       buildTagOptions(allTags),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleUpdateEntry processes entry updates.
func handleUpdateEntry(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	// Verify ownership
	if entry.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	input := readEntryInput(e)

	if err := services.ValidateEntry(e.App, ctx.Team.Id, input); err != nil {
		return renderEntryFormError(e, ctx, entry, input, err.Error())
	}

	if err := applyEntryInput(e.App, ctx.Team.Id, entry, input); err != nil {
		return renderEntryFormError(e, ctx, entry, input, err.Error())
	}

	if err := e.App.Save(entry); err != nil {
		return renderEntryFormError(e, ctx, entry, input, "Failed to save entry")
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// handleDeleteEntry deletes an entry.
func handleDeleteEntry(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	// Verify ownership
	if entry.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	if err := e.App.Delete(entry); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// readEntryInput parses the entry form input from a request.
func readEntryInput(e *core.RequestEvent) services.EntryInput {
	tagIDs := e.Request.Form["tags"]

	return services.EntryInput{
		Kind:          e.Request.FormValue("kind"),
		Date:          strings.TrimSpace(e.Request.FormValue("date")),
		AccountID:     e.Request.FormValue("account"),
		Amount:        strings.TrimSpace(e.Request.FormValue("amount")),
		Commodity:     strings.ToUpper(strings.TrimSpace(e.Request.FormValue("commodity"))),
		FromCommodity: strings.ToUpper(strings.TrimSpace(e.Request.FormValue("from_commodity"))),
		ToCommodity:   strings.ToUpper(strings.TrimSpace(e.Request.FormValue("to_commodity"))),
		Rate:          strings.TrimSpace(e.Request.FormValue("rate")),
		Payee:         strings.TrimSpace(e.Request.FormValue("payee")),
		Description:   strings.TrimSpace(e.Request.FormValue("description")),
		TagIDs:        tagIDs,
		IsExpectation: e.Request.FormValue("is_expectation") == "1",
	}
}

// applyEntryInput sets record fields from validated input.
func applyEntryInput(app core.App, teamID string, record *core.Record, input services.EntryInput) error {
	parsedDate, err := services.ParseEntryDate(input.Date)
	if err != nil {
		return err
	}

	record.Set("kind", input.Kind)
	record.Set("date", parsedDate)
	record.Set("description", input.Description)

	switch input.Kind {
	case "transaction", "balance_assertion":
		record.Set("account", input.AccountID)
		record.Set("commodity", input.Commodity)

		decimals := services.GetCommodityDecimalsForEntry(app, teamID, input.Commodity)
		amountVal, err := services.ParseAmount(input.Amount, decimals)
		if err != nil {
			return err
		}
		record.Set("amount", amountVal)

		if input.Kind == "transaction" {
			record.Set("payee", input.Payee)
		}
		record.Set("tags", input.TagIDs)

	case "exchange_rate":
		record.Set("from_commodity", input.FromCommodity)
		record.Set("to_commodity", input.ToCommodity)
		rateVal, err := services.ParseAmount(input.Rate, 8)
		if err != nil {
			return err
		}
		record.Set("rate", rateVal)
		// Clear account/amount/commodity fields
		record.Set("account", "")
		record.Set("amount", 0)
		record.Set("commodity", "")

	case "event":
		record.Set("tags", input.TagIDs)
		// Clear account/amount/commodity fields
		record.Set("account", "")
		record.Set("amount", 0)
		record.Set("commodity", "")
	}

	return nil
}

// renderEntryFormError re-renders the form with an error.
func renderEntryFormError(e *core.RequestEvent, ctx *TeamContext, entry *core.Record, input services.EntryInput, errorMsg string) error {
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

	isEdit := entry != nil
	entryID := ""
	if entry != nil {
		entryID = entry.Id
	}

	selectedTags := buildTagOptionsFromIDs(allTags, input.TagIDs)

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.EntryForm(templates.EntryFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        titleForEntryForm(isEdit),
			ActiveNav:    "timeline",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		Error:         errorMsg,
		IsEdit:        isEdit,
		IsExpectation: input.IsExpectation,
		EntryID:       entryID,
		Kind:          input.Kind,
		Date:          input.Date,
		AccountID:     input.AccountID,
		Amount:        input.Amount,
		Commodity:     input.Commodity,
		FromCommodity: input.FromCommodity,
		ToCommodity:   input.ToCommodity,
		Rate:          input.Rate,
		Payee:         input.Payee,
		Description:   input.Description,
		SelectedTags:  selectedTags,
		Accounts:      buildAccountOptions(accounts),
		Commodities:   buildCommodityOptions(commodities),
		AllTags:       buildTagOptions(allTags),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// buildAccountOptions converts account records to template options.
func buildAccountOptions(accounts []*core.Record) []templates.AccountOption {
	opts := make([]templates.AccountOption, len(accounts))
	for i, a := range accounts {
		opts[i] = templates.AccountOption{
			ID:              a.Id,
			Name:            a.GetString("name"),
			Institution:     a.GetString("institution"),
			PrimaryCurrency: a.GetString("primary_currency"),
			TypeIcon:        getAccountIcon(a.GetString("type")),
		}
	}
	return opts
}

// buildTagOptions converts tag records to template options.
func buildTagOptions(tags []*core.Record) []templates.TagOption {
	opts := make([]templates.TagOption, len(tags))
	for i, t := range tags {
		opts[i] = templates.TagOption{
			ID:   t.Id,
			Name: t.GetString("name"),
		}
	}
	return opts
}

// buildTagOptionsFromIDs filters all tags to only those in the given ID slice.
func buildTagOptionsFromIDs(allTags []*core.Record, ids []string) []templates.TagOption {
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}
	var result []templates.TagOption
	for _, t := range allTags {
		if _, ok := idSet[t.Id]; ok {
			result = append(result, templates.TagOption{
				ID:   t.Id,
				Name: t.GetString("name"),
			})
		}
	}
	return result
}

// currentDateStr returns today's date in "2006-01-02" format using team timezone.
func currentDateStr(team *core.Record) string {
	loc := getTeamLocation(team)
	return time.Now().In(loc).Format("2006-01-02")
}

// readRecurrenceInput parses recurrence form fields into a RecurrenceInput.
func readRecurrenceInput(e *core.RequestEvent) services.RecurrenceInput {
	interval := 1
	if v := e.Request.FormValue("recur_interval"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			interval = n
		}
	}
	endCount := 0
	if v := e.Request.FormValue("recur_end_count"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			endCount = n
		}
	}
	byMonthDay := 0
	if v := e.Request.FormValue("recur_by_month_day"); v != "" {
		if n, err := parseInt(v); err == nil && n >= 1 && n <= 31 {
			byMonthDay = n
		}
	}
	endType := e.Request.FormValue("recur_end_type")
	return services.RecurrenceInput{
		Frequency:   e.Request.FormValue("recur_frequency"),
		Interval:    interval,
		EndNever:    endType == "never" || endType == "",
		EndCount:    endCount,
		EndDate:     e.Request.FormValue("recur_end_date"),
		ByDay:       e.Request.FormValue("recur_by_day"),
		ByMonthDay:  byMonthDay,
	}
}

// parseInt parses a string to int.
func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// titleForEntryForm returns the page title for the entry form.
func titleForEntryForm(isEdit bool) string {
	if isEdit {
		return "Edit Entry"
	}
	return "New Entry"
}

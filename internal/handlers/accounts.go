package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerAccountRoutes(se *core.ServeEvent) {
	// List accounts
	se.Router.GET("/accounts", requireAuth(requireTeam(showAccounts)))

	// Create account form
	se.Router.GET("/accounts/new", requireAuth(requireTeam(showCreateAccount)))

	// Create account submission
	se.Router.POST("/accounts", requireAuth(requireTeam(handleCreateAccount)))

	// Account detail page
	se.Router.GET("/accounts/{id}", requireAuth(requireTeam(showAccountDetail)))

	// Edit account form
	se.Router.GET("/accounts/{id}/edit", requireAuth(requireTeam(showEditAccount)))

	// Update account submission
	se.Router.POST("/accounts/{id}", requireAuth(requireTeam(handleUpdateAccount)))

	// Delete account
	se.Router.POST("/accounts/{id}/delete", requireAuth(requireTeam(handleDeleteAccount)))
}

// showAccounts lists all accounts for the current team.
func showAccounts(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Check if we should show archived accounts
	showArchived := e.Request.URL.Query().Get("archived") == "true"

	// Get all accounts (including archived for counting)
	allAccounts, err := services.GetTeamAccounts(e.App, ctx.Team.Id, true)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Count archived accounts
	archivedCount := 0
	for _, a := range allAccounts {
		if a.GetBool("is_archived") {
			archivedCount++
		}
	}

	// Filter accounts based on showArchived flag
	var accountsToShow []*core.Record
	if showArchived {
		accountsToShow = allAccounts
	} else {
		for _, a := range allAccounts {
			if !a.GetBool("is_archived") {
				accountsToShow = append(accountsToShow, a)
			}
		}
	}

	// Build view models
	var accountViews []templates.AccountItem
	for _, a := range accountsToShow {
		accountType := a.GetString("type")
		accountViews = append(accountViews, templates.AccountItem{
			ID:              a.Id,
			Name:            a.GetString("name"),
			Type:            accountType,
			TypeLabel:       services.GetAccountTypeLabel(accountType),
			TypeIcon:        services.GetAccountTypeIcon(accountType),
			TypeColor:       services.GetAccountTypeColor(accountType),
			Institution:     a.GetString("institution"),
			PrimaryCurrency: a.GetString("primary_currency"),
			IsAsset:         a.GetBool("is_asset"),
			IsArchived:      a.GetBool("is_archived"),
		})
	}

	// Sort by institution, then name
	sort.Slice(accountViews, func(i, j int) bool {
		if accountViews[i].Institution != accountViews[j].Institution {
			// Put empty institution last
			if accountViews[i].Institution == "" {
				return false
			}
			if accountViews[j].Institution == "" {
				return true
			}
			return strings.ToLower(accountViews[i].Institution) < strings.ToLower(accountViews[j].Institution)
		}
		return strings.ToLower(accountViews[i].Name) < strings.ToLower(accountViews[j].Name)
	})

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.Accounts(templates.AccountsData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Accounts",
			ActiveNav:    "accounts",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		Accounts:      accountViews,
		ShowArchived:  showArchived,
		ArchivedCount: archivedCount,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showAccountDetail renders the account detail page with balances and filtered timeline.
func showAccountDetail(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	accountID := e.Request.PathValue("id")
	account, err := e.App.FindRecordById("accounts", accountID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Check ownership
	if account.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Mark overdue expectations
	_ = services.MarkOverdueExpectations(e.App, ctx.Team.Id)

	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Calculate balance for primary currency
	primaryCurrency := account.GetString("primary_currency")
	isAsset := account.GetBool("is_asset")
	now := time.Now()

	balance, err := services.CalculateBalance(e.App, ctx.Team.Id, accountID, primaryCurrency, now)
	if err != nil {
		balance = 0
	}

	dec := services.GetCommodityDecimalsForEntry(e.App, ctx.Team.Id, primaryCurrency)
	sym := primaryCurrency
	if c, cerr := services.GetCommodityByCode(e.App, ctx.Team.Id, primaryCurrency); cerr == nil {
		s := c.GetString("symbol")
		if s != "" {
			sym = s
		}
	}
	formattedBalance := services.FormatAmountWithSymbol(balance, dec, primaryCurrency, sym)

	balances := []templates.AccountDetailBalance{
		{
			Commodity:        primaryCurrency,
			FormattedBalance: formattedBalance,
			IsAsset:          isAsset,
		},
	}

	// Get timeline items filtered to this account
	filterType := e.Request.URL.Query().Get("filter")

	filter := services.DefaultTimelineFilter(ctx.Team.Id)
	filter.AccountID = accountID
	switch filterType {
	case "entries":
		filter.ShowExpected = false
	case "expected":
		filter.ShowEntries = false
	}

	items, err := services.GetTimelineItems(e.App, filter)
	if err != nil {
		items = nil
	}

	items = deduplicateTransfers(items)

	loc := getTeamLocation(ctx.Team)
	groups := services.GroupTimelineByDate(items, loc)
	timelineGroups := buildTimelineViewGroups(e.App, ctx.Team.Id, groups)

	accountType := account.GetString("type")
	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.AccountDetail(templates.AccountDetailData{
		LayoutAppData: templates.LayoutAppData{
			Title:         account.GetString("name"),
			ActiveNav:     "accounts",
			ActiveAccount: accountID,
			Team:          ctx.Team.GetString("name"),
			TeamID:        ctx.Team.Id,
			BaseCurrency:  ctx.Team.GetString("base_currency"),
			UserName:      ctx.User.GetString("name"),
			UserEmail:     ctx.User.Email(),
			AuthToken:     getAuthToken(e),
			Sidebar:       templateSidebar,
		},
		AccountID:        accountID,
		AccountName:      account.GetString("name"),
		AccountType:      accountType,
		AccountTypeLabel: services.GetAccountTypeLabel(accountType),
		AccountTypeIcon:  services.GetAccountTypeIcon(accountType),
		AccountTypeColor: services.GetAccountTypeColor(accountType),
		Institution:      account.GetString("institution"),
		PrimaryCurrency:  primaryCurrency,
		IsAsset:          isAsset,
		IsArchived:       account.GetBool("is_archived"),
		Balances:         balances,
		TimelineGroups:   timelineGroups,
		TimelineFilterType: filterType,
		TimelineTotalCount: len(items),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showCreateAccount renders the account creation form.
func showCreateAccount(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Get institutions for autocomplete
	institutions, err := services.GetInstitutions(e.App, ctx.Team.Id)
	if err != nil {
		institutions = []string{}
	}

	// Get commodities for dropdown
	commodities, err := services.GetTeamCommodities(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	templateSidebar := convertSidebarData(sidebar)
	accountTypes := buildAccountTypeOptions()
	commodityOptions := buildCommodityOptions(commodities)

	// Default to team's base currency
	defaultCurrency := ctx.Team.GetString("base_currency")

	html, err := templates.Render(templates.AccountForm(templates.AccountFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Add Account",
			ActiveNav:    "accounts",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		IsEdit:          false,
		Type:            "checking", // Default type
		PrimaryCurrency: defaultCurrency,
		IsAsset:         true, // Default to asset
		AccountTypes:    accountTypes,
		Commodities:     commodityOptions,
		Institutions:    institutions,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleCreateAccount processes account creation.
func handleCreateAccount(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	name := strings.TrimSpace(e.Request.FormValue("name"))
	accountType := e.Request.FormValue("type")
	institution := strings.TrimSpace(e.Request.FormValue("institution"))
	primaryCurrency := strings.ToUpper(strings.TrimSpace(e.Request.FormValue("primary_currency")))
	isAsset := e.Request.FormValue("is_asset") == "true"

	input := services.AccountInput{
		Name:            name,
		Type:            accountType,
		Institution:     institution,
		PrimaryCurrency: primaryCurrency,
		IsAsset:         isAsset,
	}

	// Validate
	if err := services.ValidateAccount(e.App, ctx.Team.Id, input, ""); err != nil {
		return renderAccountFormError(e, ctx, nil, input, err.Error())
	}

	// Create account
	collection, err := e.App.FindCollectionByNameOrId("accounts")
	if err != nil {
		return renderAccountFormError(e, ctx, nil, input, "Failed to create account")
	}

	account := core.NewRecord(collection)
	account.Set("team", ctx.Team.Id)
	account.Set("name", name)
	account.Set("type", accountType)
	account.Set("institution", institution)
	account.Set("primary_currency", primaryCurrency)
	account.Set("is_asset", isAsset)
	account.Set("is_archived", false)
	account.Set("sort_order", 0)

	if err := e.App.Save(account); err != nil {
		return renderAccountFormError(e, ctx, nil, input, "Failed to save account")
	}

	return e.Redirect(http.StatusFound, "/accounts")
}

// showEditAccount renders the account edit form.
func showEditAccount(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	accountID := e.Request.PathValue("id")
	account, err := e.App.FindRecordById("accounts", accountID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Check ownership - must belong to current team
	if account.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Get institutions for autocomplete
	institutions, err := services.GetInstitutions(e.App, ctx.Team.Id)
	if err != nil {
		institutions = []string{}
	}

	// Get commodities for dropdown
	commodities, err := services.GetTeamCommodities(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	canDelete, deleteReason := services.CanDeleteAccount(e.App, account.Id)

	templateSidebar := convertSidebarData(sidebar)
	accountTypes := buildAccountTypeOptions()
	commodityOptions := buildCommodityOptions(commodities)

	html, err := templates.Render(templates.AccountForm(templates.AccountFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:         "Edit Account",
			ActiveNav:     "accounts",
			ActiveAccount: account.Id,
			Team:          ctx.Team.GetString("name"),
			TeamID:        ctx.Team.Id,
			BaseCurrency:  ctx.Team.GetString("base_currency"),
			UserName:      ctx.User.GetString("name"),
			UserEmail:     ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:       templateSidebar,
		},
		IsEdit:          true,
		AccountID:       account.Id,
		Name:            account.GetString("name"),
		Type:            account.GetString("type"),
		Institution:     account.GetString("institution"),
		PrimaryCurrency: account.GetString("primary_currency"),
		IsAsset:         account.GetBool("is_asset"),
		IsArchived:      account.GetBool("is_archived"),
		SortOrder:       account.GetInt("sort_order"),
		AccountTypes:    accountTypes,
		Commodities:     commodityOptions,
		Institutions:    institutions,
		CanDelete:       canDelete,
		DeleteReason:    deleteReason,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleUpdateAccount processes account updates.
func handleUpdateAccount(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	accountID := e.Request.PathValue("id")
	account, err := e.App.FindRecordById("accounts", accountID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Check ownership
	if account.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	name := strings.TrimSpace(e.Request.FormValue("name"))
	accountType := e.Request.FormValue("type")
	institution := strings.TrimSpace(e.Request.FormValue("institution"))
	primaryCurrency := strings.ToUpper(strings.TrimSpace(e.Request.FormValue("primary_currency")))
	isAsset := e.Request.FormValue("is_asset") == "true"
	isArchived := e.Request.FormValue("is_archived") == "true"
	sortOrderStr := e.Request.FormValue("sort_order")

	sortOrder := account.GetInt("sort_order")
	if s, err := strconv.Atoi(sortOrderStr); err == nil {
		sortOrder = s
	}

	input := services.AccountInput{
		Name:            name,
		Type:            accountType,
		Institution:     institution,
		PrimaryCurrency: primaryCurrency,
		IsAsset:         isAsset,
		IsArchived:      isArchived,
		SortOrder:       sortOrder,
	}

	// Validate
	if err := services.ValidateAccount(e.App, ctx.Team.Id, input, account.Id); err != nil {
		return renderAccountFormError(e, ctx, account, input, err.Error())
	}

	// Update account
	account.Set("name", name)
	account.Set("type", accountType)
	account.Set("institution", institution)
	account.Set("primary_currency", primaryCurrency)
	account.Set("is_asset", isAsset)
	account.Set("is_archived", isArchived)
	account.Set("sort_order", sortOrder)

	if err := e.App.Save(account); err != nil {
		return renderAccountFormError(e, ctx, account, input, "Failed to save account")
	}

	return e.Redirect(http.StatusFound, "/accounts/"+account.Id)
}

// handleDeleteAccount deletes an account.
func handleDeleteAccount(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	accountID := e.Request.PathValue("id")
	account, err := e.App.FindRecordById("accounts", accountID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Check ownership
	if account.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/accounts")
	}

	// Check if can delete
	canDelete, reason := services.CanDeleteAccount(e.App, account.Id)
	if !canDelete {
		input := services.AccountInput{
			Name:            account.GetString("name"),
			Type:            account.GetString("type"),
			Institution:     account.GetString("institution"),
			PrimaryCurrency: account.GetString("primary_currency"),
			IsAsset:         account.GetBool("is_asset"),
			IsArchived:      account.GetBool("is_archived"),
			SortOrder:       account.GetInt("sort_order"),
		}
		return renderAccountFormError(e, ctx, account, input, "Cannot delete: "+reason)
	}

	// Delete
	if err := e.App.Delete(account); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/accounts")
}

// renderAccountFormError re-renders the form with an error message.
func renderAccountFormError(e *core.RequestEvent, ctx *TeamContext, account *core.Record, input services.AccountInput, errorMsg string) error {
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	isEdit := account != nil
	accountID := ""
	if account != nil {
		accountID = account.Id
	}

	// Get institutions for autocomplete
	institutions, err := services.GetInstitutions(e.App, ctx.Team.Id)
	if err != nil {
		institutions = []string{}
	}

	// Get commodities for dropdown
	commodities, err := services.GetTeamCommodities(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	canDelete := false
	deleteReason := ""
	if account != nil {
		canDelete, deleteReason = services.CanDeleteAccount(e.App, account.Id)
	}

	templateSidebar := convertSidebarData(sidebar)
	accountTypes := buildAccountTypeOptions()
	commodityOptions := buildCommodityOptions(commodities)

	html, err := templates.Render(templates.AccountForm(templates.AccountFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Edit Account",
			ActiveNav:    "accounts",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		Error:           errorMsg,
		IsEdit:          isEdit,
		AccountID:       accountID,
		Name:            input.Name,
		Type:            input.Type,
		Institution:     input.Institution,
		PrimaryCurrency: input.PrimaryCurrency,
		IsAsset:         input.IsAsset,
		IsArchived:      input.IsArchived,
		SortOrder:       input.SortOrder,
		AccountTypes:    accountTypes,
		Commodities:     commodityOptions,
		Institutions:    institutions,
		CanDelete:       canDelete,
		DeleteReason:    deleteReason,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// buildAccountTypeOptions builds the list of account type options for templates.
func buildAccountTypeOptions() []templates.AccountTypeOption {
	options := make([]templates.AccountTypeOption, len(services.AccountTypes))
	for i, t := range services.AccountTypes {
		options[i] = templates.AccountTypeOption{
			Value: t,
			Label: services.GetAccountTypeLabel(t),
			Icon:  services.GetAccountTypeIcon(t),
			Color: services.GetAccountTypeColor(t),
		}
	}
	return options
}

// buildCommodityOptions builds the list of commodity options for templates.
func buildCommodityOptions(commodities []*core.Record) []templates.CommodityOption {
	options := make([]templates.CommodityOption, len(commodities))
	for i, c := range commodities {
		options[i] = templates.CommodityOption{
			Code:   c.GetString("code"),
			Name:   c.GetString("name"),
			Symbol: c.GetString("symbol"),
		}
	}
	// Sort by code
	sort.Slice(options, func(i, j int) bool {
		return options[i].Code < options[j].Code
	})
	return options
}

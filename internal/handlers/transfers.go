package handlers

import (
	"net/http"
	"strings"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerTransferRoutes(se *core.ServeEvent) {
	// New transfer form
	se.Router.GET("/transfers/new", requireAuth(requireTeam(showCreateTransfer)))

	// Create transfer
	se.Router.POST("/transfers", requireAuth(requireTeam(handleCreateTransfer)))

	// Edit transfer (identified by source entry ID)
	se.Router.GET("/transfers/{id}", requireAuth(requireTeam(showEditTransfer)))

	// Update transfer
	se.Router.POST("/transfers/{id}", requireAuth(requireTeam(handleUpdateTransfer)))

	// Unlink transfer
	se.Router.POST("/transfers/{id}/unlink", requireAuth(requireTeam(handleUnlinkTransfer)))

	// Delete both sides of transfer
	se.Router.POST("/transfers/{id}/delete", requireAuth(requireTeam(handleDeleteTransfer)))
}

func showCreateTransfer(e *core.RequestEvent) error {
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

	today := currentDateStr(ctx.Team)
	defaultAccountID := e.Request.URL.Query().Get("account")
	defaultCommodity := ctx.Team.GetString("base_currency")
	if defaultAccountID != "" {
		for _, a := range accounts {
			if a.Id == defaultAccountID {
				defaultCommodity = a.GetString("primary_currency")
				break
			}
		}
	}

	html, err := templates.Render(templates.TransferForm(templates.TransferFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "New Transfer",
			ActiveNav:    "timeline",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      convertSidebarData(sidebar),
		},
		IsEdit:          false,
		Date:            today,
		SourceAccountID: defaultAccountID,
		Commodity:       defaultCommodity,
		Accounts:        buildAccountOptions(accounts),
		Commodities:     buildCommodityOptions(commodities),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

func handleCreateTransfer(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	input := readTransferInput(e)

	if err := services.ValidateTransfer(e.App, ctx.Team.Id, input); err != nil {
		return renderTransferFormError(e, ctx, "", input, err.Error())
	}

	_, _, err = services.CreateTransfer(e.App, ctx.Team.Id, ctx.User.Id, input)
	if err != nil {
		return renderTransferFormError(e, ctx, "", input, "Failed to create transfer")
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

func showEditTransfer(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}
	if entry.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/timeline")
	}
	if !services.IsTransfer(entry) {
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

	// Determine source (negative) and destination (positive)
	srcEntry, dstEntry := resolveTransferPair(e.App, entry)

	commodity := srcEntry.GetString("commodity")
	decimals := services.GetCommodityDecimalsForEntry(e.App, ctx.Team.Id, commodity)
	rawAmt := int64(srcEntry.GetFloat("amount"))
	if rawAmt < 0 {
		rawAmt = -rawAmt
	}
	amountStr := services.FormatAmount(rawAmt, decimals)
	dateStr := srcEntry.GetDateTime("date").Time().Format("2006-01-02")

	html, err := templates.Render(templates.TransferForm(templates.TransferFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Edit Transfer",
			ActiveNav:    "timeline",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      convertSidebarData(sidebar),
		},
		IsEdit:          true,
		SourceEntryID:   srcEntry.Id,
		SourceAccountID: srcEntry.GetString("account"),
		DestAccountID:   dstEntry.GetString("account"),
		Amount:          amountStr,
		Commodity:       commodity,
		Date:            dateStr,
		Description:     srcEntry.GetString("description"),
		Accounts:        buildAccountOptions(accounts),
		Commodities:     buildCommodityOptions(commodities),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

func handleUpdateTransfer(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}
	if entry.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	input := readTransferInput(e)

	if err := services.ValidateTransfer(e.App, ctx.Team.Id, input); err != nil {
		return renderTransferFormError(e, ctx, entryID, input, err.Error())
	}

	if err := services.UpdateTransfer(e.App, ctx.Team.Id, entryID, input); err != nil {
		return renderTransferFormError(e, ctx, entryID, input, err.Error())
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

func handleUnlinkTransfer(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}
	if entry.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	if err := services.UnlinkTransfer(e.App, ctx.Team.Id, entryID); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

func handleDeleteTransfer(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	entryID := e.Request.PathValue("id")
	entry, err := e.App.FindRecordById("entries", entryID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/timeline")
	}
	if entry.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/timeline")
	}

	// Delete both sides of the transfer
	linkedID := entry.GetString("linked_entry")
	if err := e.App.Delete(entry); err != nil {
		return e.InternalServerError("", err)
	}
	if linkedID != "" {
		linked, err := e.App.FindRecordById("entries", linkedID)
		if err == nil {
			_ = e.App.Delete(linked)
		}
	}

	return e.Redirect(http.StatusFound, "/timeline")
}

// readTransferInput parses transfer form input.
func readTransferInput(e *core.RequestEvent) services.TransferInput {
	return services.TransferInput{
		SourceAccountID: e.Request.FormValue("source_account"),
		DestAccountID:   e.Request.FormValue("dest_account"),
		Amount:          strings.TrimSpace(e.Request.FormValue("amount")),
		Commodity:       strings.ToUpper(strings.TrimSpace(e.Request.FormValue("commodity"))),
		Date:            strings.TrimSpace(e.Request.FormValue("date")),
		Description:     strings.TrimSpace(e.Request.FormValue("description")),
	}
}

// resolveTransferPair returns (source, destination) entries.
// Source is the negative entry (money out), destination is positive (money in).
func resolveTransferPair(app core.App, entry *core.Record) (*core.Record, *core.Record) {
	peer := services.GetTransferPeer(app, entry)
	if peer == nil {
		return entry, entry // Fallback: shouldn't happen
	}
	if int64(entry.GetFloat("amount")) < 0 {
		return entry, peer // entry is source
	}
	return peer, entry // peer is source
}

// renderTransferFormError re-renders the transfer form with an error message.
func renderTransferFormError(e *core.RequestEvent, ctx *TeamContext, sourceEntryID string, input services.TransferInput, errorMsg string) error {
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

	isEdit := sourceEntryID != ""

	html, err := templates.Render(templates.TransferForm(templates.TransferFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        titleForTransferForm(isEdit),
			ActiveNav:    "timeline",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      convertSidebarData(sidebar),
		},
		Error:           errorMsg,
		IsEdit:          isEdit,
		SourceEntryID:   sourceEntryID,
		SourceAccountID: input.SourceAccountID,
		DestAccountID:   input.DestAccountID,
		Amount:          input.Amount,
		Commodity:       input.Commodity,
		Date:            input.Date,
		Description:     input.Description,
		Accounts:        buildAccountOptions(accounts),
		Commodities:     buildCommodityOptions(commodities),
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

func titleForTransferForm(isEdit bool) string {
	if isEdit {
		return "Edit Transfer"
	}
	return "New Transfer"
}

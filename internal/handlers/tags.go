package handlers

import (
	"net/http"
	"sort"
	"strings"

	"time-is-money/internal/services"
	"time-is-money/internal/templates"

	"github.com/pocketbase/pocketbase/core"
)

func registerTagRoutes(se *core.ServeEvent) {
	// List tags
	se.Router.GET("/tags", requireAuth(requireTeam(showTags)))

	// Create tag form
	se.Router.GET("/tags/new", requireAuth(requireTeam(showCreateTag)))

	// Create tag submission
	se.Router.POST("/tags", requireAuth(requireTeam(handleCreateTag)))

	// Edit tag form
	se.Router.GET("/tags/{id}", requireAuth(requireTeam(showEditTag)))

	// Update tag submission
	se.Router.POST("/tags/{id}", requireAuth(requireTeam(handleUpdateTag)))

	// Delete tag
	se.Router.POST("/tags/{id}/delete", requireAuth(requireTeam(handleDeleteTag)))
}

// showTags lists all tags for the current team.
func showTags(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Get all tags for this team
	tags, err := services.GetTeamTags(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Build view models
	var tagViews []templates.TagItem
	for _, t := range tags {
		parentNames := services.GetTagParentNames(e.App, t)
		childNames := services.GetTagChildNames(e.App, ctx.Team.Id, t.Id)
		usageCount := services.GetTagUsageCount(e.App, ctx.Team.Id, t.Id)

		tagViews = append(tagViews, templates.TagItem{
			ID:          t.Id,
			Name:        t.GetString("name"),
			Color:       t.GetString("color"),
			ParentNames: parentNames,
			ChildNames:  childNames,
			UsageCount:  usageCount,
		})
	}

	// Sort by name
	sort.Slice(tagViews, func(i, j int) bool {
		return tagViews[i].Name < tagViews[j].Name
	})

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.Tags(templates.TagsData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Tags",
			ActiveNav:    "tags",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		Tags: tagViews,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// showCreateTag renders the tag creation form.
func showCreateTag(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Get all tags for parent selection
	tags, err := services.GetTeamTags(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	allTags := make([]templates.TagOption, len(tags))
	for i, t := range tags {
		allTags[i] = templates.TagOption{
			ID:   t.Id,
			Name: t.GetString("name"),
		}
	}

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.TagForm(templates.TagFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Add Tag",
			ActiveNav:    "tags",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		IsEdit:   false,
		AllTags:  allTags,
		Color:    "#206bc4", // Default Tabler blue
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleCreateTag processes tag creation.
func handleCreateTag(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	name := strings.TrimSpace(e.Request.FormValue("name"))
	color := strings.TrimSpace(e.Request.FormValue("color"))
	parentTagIDs := e.Request.Form["parent_tags"]

	input := services.TagInput{
		Name:       name,
		Color:      color,
		ParentTags: parentTagIDs,
	}

	// Validate
	if err := services.ValidateTag(e.App, ctx.Team.Id, input, ""); err != nil {
		return renderTagFormError(e, ctx, nil, input, err.Error())
	}

	// Create tag
	collection, err := e.App.FindCollectionByNameOrId("tags")
	if err != nil {
		return renderTagFormError(e, ctx, nil, input, "Failed to create tag")
	}

	tag := core.NewRecord(collection)
	tag.Set("team", ctx.Team.Id)
	tag.Set("name", name)
	tag.Set("color", color)
	tag.Set("parent_tags", parentTagIDs)

	if err := e.App.Save(tag); err != nil {
		return renderTagFormError(e, ctx, nil, input, "Failed to save tag")
	}

	return e.Redirect(http.StatusFound, "/tags")
}

// showEditTag renders the tag edit form.
func showEditTag(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	tagID := e.Request.PathValue("id")
	tag, err := e.App.FindRecordById("tags", tagID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/tags")
	}

	// Check ownership
	if tag.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/tags")
	}

	// Get sidebar data
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	// Get all tags for parent selection (excluding this tag)
	allTagRecords, err := services.GetTeamTags(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	var allTags []templates.TagOption
	for _, t := range allTagRecords {
		if t.Id != tagID {
			allTags = append(allTags, templates.TagOption{
				ID:   t.Id,
				Name: t.GetString("name"),
			})
		}
	}

	// Get current parent tags
	parentTagIDs := tag.GetStringSlice("parent_tags")
	selectedParents := make([]templates.TagOption, 0, len(parentTagIDs))
	for _, parentID := range parentTagIDs {
		parent, err := e.App.FindRecordById("tags", parentID)
		if err == nil {
			selectedParents = append(selectedParents, templates.TagOption{
				ID:   parent.Id,
				Name: parent.GetString("name"),
			})
		}
	}

	canDelete, deleteReason := services.CanDeleteTag(e.App, ctx.Team.Id, tag.Id)
	childNames := services.GetTagChildNames(e.App, ctx.Team.Id, tag.Id)

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.TagForm(templates.TagFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Edit Tag",
			ActiveNav:    "tags",
			Team:         ctx.Team.GetString("name"),
			TeamID:       ctx.Team.Id,
			BaseCurrency: ctx.Team.GetString("base_currency"),
			UserName:     ctx.User.GetString("name"),
			UserEmail:    ctx.User.Email(),
			AuthToken: getAuthToken(e),
			Sidebar:      templateSidebar,
		},
		IsEdit:          true,
		TagID:           tag.Id,
		Name:            tag.GetString("name"),
		Color:           tag.GetString("color"),
		SelectedParents: selectedParents,
		AllTags:         allTags,
		ChildNames:      childNames,
		CanDelete:       canDelete,
		DeleteReason:    deleteReason,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

// handleUpdateTag processes tag updates.
func handleUpdateTag(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	tagID := e.Request.PathValue("id")
	tag, err := e.App.FindRecordById("tags", tagID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/tags")
	}

	// Check ownership
	if tag.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/tags")
	}

	name := strings.TrimSpace(e.Request.FormValue("name"))
	color := strings.TrimSpace(e.Request.FormValue("color"))
	parentTagIDs := e.Request.Form["parent_tags"]

	input := services.TagInput{
		Name:       name,
		Color:      color,
		ParentTags: parentTagIDs,
	}

	// Validate
	if err := services.ValidateTag(e.App, ctx.Team.Id, input, tag.Id); err != nil {
		return renderTagFormError(e, ctx, tag, input, err.Error())
	}

	// Update tag
	tag.Set("name", name)
	tag.Set("color", color)
	tag.Set("parent_tags", parentTagIDs)

	if err := e.App.Save(tag); err != nil {
		return renderTagFormError(e, ctx, tag, input, "Failed to save tag")
	}

	return e.Redirect(http.StatusFound, "/tags")
}

// handleDeleteTag deletes a tag.
func handleDeleteTag(e *core.RequestEvent) error {
	ctx, err := getTeamContext(e)
	if err != nil {
		return e.Redirect(http.StatusFound, "/teams")
	}

	tagID := e.Request.PathValue("id")
	tag, err := e.App.FindRecordById("tags", tagID)
	if err != nil {
		return e.Redirect(http.StatusFound, "/tags")
	}

	// Check ownership
	if tag.GetString("team") != ctx.Team.Id {
		return e.Redirect(http.StatusFound, "/tags")
	}

	// Check if can delete
	canDelete, reason := services.CanDeleteTag(e.App, ctx.Team.Id, tag.Id)
	if !canDelete {
		input := services.TagInput{
			Name:       tag.GetString("name"),
			Color:      tag.GetString("color"),
			ParentTags: tag.GetStringSlice("parent_tags"),
		}
		return renderTagFormError(e, ctx, tag, input, "Cannot delete: "+reason)
	}

	// Delete
	if err := e.App.Delete(tag); err != nil {
		return e.InternalServerError("", err)
	}

	return e.Redirect(http.StatusFound, "/tags")
}

// renderTagFormError re-renders the form with an error message.
func renderTagFormError(e *core.RequestEvent, ctx *TeamContext, tag *core.Record, input services.TagInput, errorMsg string) error {
	sidebar, err := getSidebarData(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	isEdit := tag != nil
	tagID := ""
	if tag != nil {
		tagID = tag.Id
	}

	// Get all tags for parent selection
	allTagRecords, err := services.GetTeamTags(e.App, ctx.Team.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	var allTags []templates.TagOption
	for _, t := range allTagRecords {
		if tagID == "" || t.Id != tagID {
			allTags = append(allTags, templates.TagOption{
				ID:   t.Id,
				Name: t.GetString("name"),
			})
		}
	}

	// Convert selected parent IDs to TagOptions
	selectedParents := make([]templates.TagOption, 0, len(input.ParentTags))
	for _, parentID := range input.ParentTags {
		parent, err := e.App.FindRecordById("tags", parentID)
		if err == nil {
			selectedParents = append(selectedParents, templates.TagOption{
				ID:   parent.Id,
				Name: parent.GetString("name"),
			})
		}
	}

	canDelete := false
	deleteReason := ""
	var childNames []string
	if tag != nil {
		canDelete, deleteReason = services.CanDeleteTag(e.App, ctx.Team.Id, tag.Id)
		childNames = services.GetTagChildNames(e.App, ctx.Team.Id, tag.Id)
	}

	templateSidebar := convertSidebarData(sidebar)

	html, err := templates.Render(templates.TagForm(templates.TagFormData{
		LayoutAppData: templates.LayoutAppData{
			Title:        "Edit Tag",
			ActiveNav:    "tags",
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
		TagID:           tagID,
		Name:            input.Name,
		Color:           input.Color,
		SelectedParents: selectedParents,
		AllTags:         allTags,
		ChildNames:      childNames,
		CanDelete:       canDelete,
		DeleteReason:    deleteReason,
	}))
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.HTML(http.StatusOK, html)
}

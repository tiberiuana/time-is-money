package services

import (
	"errors"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// TagInput holds validated input for creating/updating a tag.
type TagInput struct {
	Name       string
	Color      string
	ParentTags []string // Tag IDs
}

// ValidateTag checks tag data before save.
// If existingID is non-empty, it's an update; otherwise it's a create.
func ValidateTag(app core.App, teamID string, input TagInput, existingID string) error {
	// Validate name (required)
	if strings.TrimSpace(input.Name) == "" {
		return errors.New("tag name is required")
	}
	if len(input.Name) > 100 {
		return errors.New("tag name must be 100 characters or less")
	}

	// Validate color (optional, but if provided must be valid hex)
	if input.Color != "" {
		if !isValidHexColor(input.Color) {
			return errors.New("color must be a valid hex color (e.g., #FF5733)")
		}
	}

	// Check for name uniqueness within team
	existingTag, err := app.FindFirstRecordByFilter(
		"tags",
		"team = {:team} && name = {:name}",
		map[string]any{"team": teamID, "name": input.Name},
	)
	if err == nil && existingTag != nil {
		// Tag with this name exists - allow if it's the one being edited
		if existingID == "" || existingID != existingTag.Id {
			return errors.New("a tag with this name already exists in your team")
		}
	}

	// Validate parent tags exist and belong to team
	for _, parentID := range input.ParentTags {
		parent, err := app.FindRecordById("tags", parentID)
		if err != nil {
			return errors.New("parent tag not found: " + parentID)
		}
		if parent.GetString("team") != teamID {
			return errors.New("parent tag does not belong to this team")
		}
	}

	// Check for cycles if we're editing an existing tag
	if existingID != "" && len(input.ParentTags) > 0 {
		if err := CheckTagCycles(app, existingID, input.ParentTags); err != nil {
			return err
		}
	}

	return nil
}

// isValidHexColor checks if a string is a valid hex color.
func isValidHexColor(color string) bool {
	if len(color) != 7 && len(color) != 4 {
		return false
	}
	if color[0] != '#' {
		return false
	}
	for i := 1; i < len(color); i++ {
		c := color[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// CheckTagCycles verifies that adding parentTags to tagID won't create a cycle.
// A cycle exists if any of the parent tags (or their ancestors) include tagID.
func CheckTagCycles(app core.App, tagID string, parentTags []string) error {
	// For each proposed parent, check if tagID is in its ancestry chain
	for _, parentID := range parentTags {
		if parentID == tagID {
			return errors.New("a tag cannot be its own parent")
		}

		// Check if tagID is an ancestor of parentID (would create a cycle)
		if isAncestor(app, tagID, parentID, make(map[string]bool)) {
			return errors.New("cannot add parent tag: would create a cycle in the hierarchy")
		}
	}

	return nil
}

// isAncestor checks if targetID is an ancestor of currentID in the tag DAG.
// visited tracks which nodes we've already checked to handle complex DAGs.
func isAncestor(app core.App, targetID, currentID string, visited map[string]bool) bool {
	if visited[currentID] {
		return false // Already checked this path
	}
	visited[currentID] = true

	// Get the current tag
	current, err := app.FindRecordById("tags", currentID)
	if err != nil {
		return false
	}

	// Get parent tag IDs
	parentIDs := current.GetStringSlice("parent_tags")
	for _, parentID := range parentIDs {
		if parentID == targetID {
			return true // Found the target in ancestors
		}
		// Recursively check parent's ancestors
		if isAncestor(app, targetID, parentID, visited) {
			return true
		}
	}

	return false
}

// CanDeleteTag checks if a tag can be deleted.
// Returns (canDelete, reason).
func CanDeleteTag(app core.App, teamID, tagID string) (bool, string) {
	// Check if tag is used by any entries
	entry, err := app.FindFirstRecordByFilter(
		"entries",
		"team = {:team} && tags ~ {:tagID}",
		map[string]any{"team": teamID, "tagID": tagID},
	)
	if err == nil && entry != nil {
		return false, "tag is used by entries in the journal"
	}

	// Check if tag is used as a parent by other tags
	childTag, err := app.FindFirstRecordByFilter(
		"tags",
		"team = {:team} && parent_tags ~ {:tagID}",
		map[string]any{"team": teamID, "tagID": tagID},
	)
	if err == nil && childTag != nil {
		return false, "tag is a parent of other tags (remove those relationships first)"
	}

	return true, ""
}

// GetTeamTags returns all tags for a team, sorted by name.
func GetTeamTags(app core.App, teamID string) ([]*core.Record, error) {
	return app.FindRecordsByFilter(
		"tags",
		"team = {:team}",
		"name",
		0, 0,
		map[string]any{"team": teamID},
	)
}

// GetTagUsageCount returns the number of entries using a tag.
func GetTagUsageCount(app core.App, teamID, tagID string) int {
	entries, err := app.FindRecordsByFilter(
		"entries",
		"team = {:team} && tags ~ {:tagID}",
		"",
		0, 0,
		map[string]any{"team": teamID, "tagID": tagID},
	)
	if err != nil {
		return 0
	}
	return len(entries)
}

// GetTagParentNames returns the names of a tag's parent tags.
func GetTagParentNames(app core.App, tagRecord *core.Record) []string {
	parentIDs := tagRecord.GetStringSlice("parent_tags")
	names := make([]string, 0, len(parentIDs))

	for _, parentID := range parentIDs {
		parent, err := app.FindRecordById("tags", parentID)
		if err == nil {
			names = append(names, parent.GetString("name"))
		}
	}

	return names
}

// GetTagChildNames returns the names of tags that have this tag as a parent.
func GetTagChildNames(app core.App, teamID, tagID string) []string {
	children, err := app.FindRecordsByFilter(
		"tags",
		"team = {:team} && parent_tags ~ {:tagID}",
		"name",
		0, 0,
		map[string]any{"team": teamID, "tagID": tagID},
	)
	if err != nil {
		return nil
	}

	names := make([]string, len(children))
	for i, child := range children {
		names[i] = child.GetString("name")
	}
	return names
}

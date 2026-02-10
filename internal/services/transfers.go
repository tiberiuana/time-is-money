package services

import (
	"errors"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// TransferInput holds input for creating a transfer.
type TransferInput struct {
	SourceAccountID string
	DestAccountID   string
	Amount          string // Raw user input (positive value)
	Commodity       string
	Date            string
	Description     string
}

// ValidateTransfer validates transfer input.
func ValidateTransfer(app core.App, teamID string, input TransferInput) error {
	if strings.TrimSpace(input.SourceAccountID) == "" {
		return errors.New("source account is required")
	}
	if strings.TrimSpace(input.DestAccountID) == "" {
		return errors.New("destination account is required")
	}
	if input.SourceAccountID == input.DestAccountID {
		return errors.New("source and destination accounts must be different")
	}

	// Verify source account belongs to team
	src, err := app.FindRecordById("accounts", input.SourceAccountID)
	if err != nil {
		return errors.New("source account not found")
	}
	if src.GetString("team") != teamID {
		return errors.New("source account does not belong to this team")
	}

	// Verify destination account belongs to team
	dst, err := app.FindRecordById("accounts", input.DestAccountID)
	if err != nil {
		return errors.New("destination account not found")
	}
	if dst.GetString("team") != teamID {
		return errors.New("destination account does not belong to this team")
	}

	if strings.TrimSpace(input.Commodity) == "" {
		return errors.New("commodity is required")
	}
	if strings.TrimSpace(input.Amount) == "" {
		return errors.New("amount is required")
	}

	decimals := getCommodityDecimals(app, teamID, input.Commodity)
	val, err := ParseAmount(input.Amount, decimals)
	if err != nil {
		return errors.New("invalid amount: " + err.Error())
	}
	if val <= 0 {
		return errors.New("transfer amount must be positive")
	}

	if strings.TrimSpace(input.Date) == "" {
		return errors.New("date is required")
	}
	if _, err := parseEntryDate(input.Date); err != nil {
		return errors.New("invalid date format")
	}

	return nil
}

// CreateTransfer creates two linked transaction entries (source negative, dest positive).
// Returns the source and destination entry IDs.
func CreateTransfer(app core.App, teamID, userID string, input TransferInput) (srcID, dstID string, err error) {
	collection, err := app.FindCollectionByNameOrId("entries")
	if err != nil {
		return "", "", err
	}

	parsedDate, err := parseEntryDate(input.Date)
	if err != nil {
		return "", "", err
	}

	decimals := getCommodityDecimals(app, teamID, input.Commodity)
	amountVal, err := ParseAmount(input.Amount, decimals)
	if err != nil {
		return "", "", err
	}

	description := strings.TrimSpace(input.Description)

	// Create source record (negative amount = money out)
	srcRecord := core.NewRecord(collection)
	srcRecord.Set("team", teamID)
	srcRecord.Set("created_by", userID)
	srcRecord.Set("is_expectation", false)
	srcRecord.Set("kind", "transaction")
	srcRecord.Set("date", parsedDate)
	srcRecord.Set("account", input.SourceAccountID)
	srcRecord.Set("amount", -amountVal) // Negative: money leaving source
	srcRecord.Set("commodity", input.Commodity)
	srcRecord.Set("description", description)

	// Create destination record (positive amount = money in)
	dstRecord := core.NewRecord(collection)
	dstRecord.Set("team", teamID)
	dstRecord.Set("created_by", userID)
	dstRecord.Set("is_expectation", false)
	dstRecord.Set("kind", "transaction")
	dstRecord.Set("date", parsedDate)
	dstRecord.Set("account", input.DestAccountID)
	dstRecord.Set("amount", amountVal) // Positive: money entering destination
	dstRecord.Set("commodity", input.Commodity)
	dstRecord.Set("description", description)

	// Save source first to get its ID
	if err := app.Save(srcRecord); err != nil {
		return "", "", err
	}

	// Link destination to source
	dstRecord.Set("linked_entry", srcRecord.Id)
	if err := app.Save(dstRecord); err != nil {
		// Clean up source if destination fails
		_ = app.Delete(srcRecord)
		return "", "", err
	}

	// Link source to destination
	srcRecord.Set("linked_entry", dstRecord.Id)
	if err := app.Save(srcRecord); err != nil {
		// Best effort: destination exists but link may be missing
		return srcRecord.Id, dstRecord.Id, nil
	}

	return srcRecord.Id, dstRecord.Id, nil
}

// UpdateTransfer updates both sides of a transfer.
func UpdateTransfer(app core.App, teamID string, entryID string, input TransferInput) error {
	entry, err := app.FindRecordById("entries", entryID)
	if err != nil {
		return errors.New("entry not found")
	}
	if entry.GetString("team") != teamID {
		return errors.New("entry does not belong to this team")
	}

	linkedID := entry.GetString("linked_entry")
	if linkedID == "" {
		return errors.New("entry is not part of a transfer")
	}

	linked, err := app.FindRecordById("entries", linkedID)
	if err != nil {
		return errors.New("linked entry not found")
	}

	parsedDate, err := parseEntryDate(input.Date)
	if err != nil {
		return err
	}

	decimals := getCommodityDecimals(app, teamID, input.Commodity)
	amountVal, err := ParseAmount(input.Amount, decimals)
	if err != nil {
		return err
	}
	if amountVal <= 0 {
		return errors.New("transfer amount must be positive")
	}

	description := strings.TrimSpace(input.Description)

	// Determine which is source (negative) and which is destination (positive)
	srcEntry := entry
	dstEntry := linked
	if int64(entry.GetFloat("amount")) > 0 {
		// entry is the destination, linked is the source
		srcEntry = linked
		dstEntry = entry
	}

	srcEntry.Set("date", parsedDate)
	srcEntry.Set("account", input.SourceAccountID)
	srcEntry.Set("amount", -amountVal)
	srcEntry.Set("commodity", input.Commodity)
	srcEntry.Set("description", description)

	dstEntry.Set("date", parsedDate)
	dstEntry.Set("account", input.DestAccountID)
	dstEntry.Set("amount", amountVal)
	dstEntry.Set("commodity", input.Commodity)
	dstEntry.Set("description", description)

	if err := app.Save(srcEntry); err != nil {
		return err
	}
	return app.Save(dstEntry)
}

// UnlinkTransfer removes the link between transfer entries.
func UnlinkTransfer(app core.App, teamID string, entryID string) error {
	entry, err := app.FindRecordById("entries", entryID)
	if err != nil {
		return errors.New("entry not found")
	}
	if entry.GetString("team") != teamID {
		return errors.New("entry does not belong to this team")
	}

	linkedID := entry.GetString("linked_entry")
	if linkedID == "" {
		return nil // Already unlinked
	}

	linked, err := app.FindRecordById("entries", linkedID)
	if err == nil {
		linked.Set("linked_entry", "")
		_ = app.Save(linked)
	}

	entry.Set("linked_entry", "")
	return app.Save(entry)
}

// IsTransfer returns true if an entry is part of a transfer pair.
func IsTransfer(entry *core.Record) bool {
	return entry.GetString("linked_entry") != ""
}

// GetTransferPeer returns the other entry in a transfer pair, or nil.
func GetTransferPeer(app core.App, entry *core.Record) *core.Record {
	linkedID := entry.GetString("linked_entry")
	if linkedID == "" {
		return nil
	}
	linked, err := app.FindRecordById("entries", linkedID)
	if err != nil {
		return nil
	}
	return linked
}

// GetTransferDisplayTime returns a display string for a transfer's date.
func GetTransferDisplayTime(entry *core.Record) string {
	return entry.GetDateTime("date").Time().Format("2006-01-02")
}

// parseTransferDate is an alias for parseEntryDate.
func parseTransferDate(dateStr string) (time.Time, error) {
	return parseEntryDate(dateStr)
}

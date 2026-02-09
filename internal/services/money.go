package services

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Amount represents a monetary value with its commodity context.
type Amount struct {
	Value    int64  // Stored in smallest unit (cents, satoshis, etc.)
	Decimals int    // Number of decimal places for this commodity
	Code     string // Commodity code (e.g., "EUR", "BTC")
	Symbol   string // Display symbol (e.g., "€", "₿")
}

// ParseAmount converts a user input string to the smallest unit integer
// based on the number of decimal places.
// Examples:
//   - "10.99" with decimals=2 → 1099
//   - "0.00000001" with decimals=8 → 1
//   - "1000" with decimals=0 → 1000
//   - "-50.25" with decimals=2 → -5025
func ParseAmount(input string, decimals int) (int64, error) {
	if input == "" {
		return 0, errors.New("amount cannot be empty")
	}

	// Validate decimals range
	if decimals < 0 || decimals > 18 {
		return 0, fmt.Errorf("decimals must be between 0 and 18, got %d", decimals)
	}

	// Trim whitespace
	input = strings.TrimSpace(input)

	// Handle negative sign
	negative := false
	if strings.HasPrefix(input, "-") {
		negative = true
		input = strings.TrimPrefix(input, "-")
	}

	// Remove any currency symbols or commas that users might enter
	input = strings.ReplaceAll(input, ",", "")
	input = strings.TrimSpace(input)

	// Parse as float for easier handling
	f, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount format: %w", err)
	}

	// Check for valid range
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errors.New("amount is not a valid number")
	}

	// Convert to smallest unit
	multiplier := math.Pow10(decimals)
	value := int64(math.Round(f * multiplier))

	if negative {
		value = -value
	}

	return value, nil
}

// FormatAmount converts a stored integer value to a display string
// with the appropriate number of decimal places.
// Examples:
//   - 1099 with decimals=2 → "10.99"
//   - 1 with decimals=8 → "0.00000001"
//   - 1000 with decimals=0 → "1000"
//   - -5025 with decimals=2 → "-50.25"
func FormatAmount(value int64, decimals int) string {
	if decimals < 0 || decimals > 18 {
		return fmt.Sprintf("ERROR: invalid decimals %d", decimals)
	}

	if decimals == 0 {
		return strconv.FormatInt(value, 10)
	}

	// Handle negative values
	negative := value < 0
	if negative {
		value = -value
	}

	divisor := math.Pow10(decimals)
	result := strconv.FormatFloat(float64(value)/divisor, 'f', decimals, 64)

	if negative {
		result = "-" + result
	}

	return result
}

// FormatAmountWithSymbol formats an amount with the commodity symbol.
// Symbol placement depends on common conventions:
// - EUR, GBP, CHF: symbol after (e.g., "10.99 €")
// - USD, most others: symbol before (e.g., "$10.99")
func FormatAmountWithSymbol(value int64, decimals int, code string, symbol string) string {
	formatted := FormatAmount(value, decimals)

	// If no symbol provided, use code
	if symbol == "" {
		symbol = code
	}

	// Determine symbol placement based on currency conventions
	// Symbol after: EUR, GBP, CHF, and most European currencies
	// Symbol before: USD, and most others
	symbolAfter := []string{"EUR", "GBP", "CHF", "NOK", "SEK", "DKK", "PLN", "CZK", "RON"}

	for _, curr := range symbolAfter {
		if code == curr {
			return formatted + " " + symbol
		}
	}

	// Default: symbol before
	return symbol + formatted
}

// CommodityInfo holds the essential commodity information for formatting.
// This allows the function to work with any record-like structure.
type CommodityInfo interface {
	GetInt(key string) int
	GetString(key string) string
}

// FormatWithCommodity formats an amount using a commodity record.
// The commodity parameter can be any type that implements CommodityInfo
// (typically a *core.Record from Pocketbase).
func FormatWithCommodity(value int64, commodity CommodityInfo) string {
	if commodity == nil {
		return FormatAmount(value, 2) // Default to 2 decimals
	}

	decimals := commodity.GetInt("decimals")
	code := commodity.GetString("code")
	symbol := commodity.GetString("symbol")

	return FormatAmountWithSymbol(value, decimals, code, symbol)
}

// NewAmount creates an Amount from parsed components.
func NewAmount(value int64, decimals int, code string, symbol string) Amount {
	return Amount{
		Value:    value,
		Decimals: decimals,
		Code:     code,
		Symbol:   symbol,
	}
}

// String returns a formatted string representation of the amount.
func (a Amount) String() string {
	return FormatAmountWithSymbol(a.Value, a.Decimals, a.Code, a.Symbol)
}

// Formatted returns just the numeric part without symbol.
func (a Amount) Formatted() string {
	return FormatAmount(a.Value, a.Decimals)
}

// IsZero returns true if the amount value is zero.
func (a Amount) IsZero() bool {
	return a.Value == 0
}

// IsNegative returns true if the amount value is negative.
func (a Amount) IsNegative() bool {
	return a.Value < 0
}

// IsPositive returns true if the amount value is positive.
func (a Amount) IsPositive() bool {
	return a.Value > 0
}

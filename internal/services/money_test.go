package services

import (
	"testing"
)

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		decimals int
		want     int64
		wantErr  bool
	}{
		// Basic currency (2 decimals)
		{name: "simple currency", input: "10.99", decimals: 2, want: 1099, wantErr: false},
		{name: "whole number currency", input: "100", decimals: 2, want: 10000, wantErr: false},
		{name: "zero", input: "0", decimals: 2, want: 0, wantErr: false},
		{name: "zero with decimals", input: "0.00", decimals: 2, want: 0, wantErr: false},

		// Negative amounts
		{name: "negative currency", input: "-50.25", decimals: 2, want: -5025, wantErr: false},
		{name: "negative whole", input: "-100", decimals: 2, want: -10000, wantErr: false},

		// Crypto with 8 decimals (satoshis)
		{name: "one satoshi", input: "0.00000001", decimals: 8, want: 1, wantErr: false},
		{name: "bitcoin amount", input: "0.5", decimals: 8, want: 50000000, wantErr: false},
		{name: "full bitcoin", input: "1", decimals: 8, want: 100000000, wantErr: false},

		// Zero decimals (JPY, etc.)
		{name: "yen simple", input: "1000", decimals: 0, want: 1000, wantErr: false},
		{name: "yen with decimal", input: "1000.50", decimals: 0, want: 1001, wantErr: false}, // rounds

		// Edge cases - rounding
		{name: "round up", input: "10.995", decimals: 2, want: 1100, wantErr: false},
		{name: "round down", input: "10.994", decimals: 2, want: 1099, wantErr: false},

		// Whitespace handling
		{name: "leading space", input: "  10.99", decimals: 2, want: 1099, wantErr: false},
		{name: "trailing space", input: "10.99  ", decimals: 2, want: 1099, wantErr: false},
		{name: "spaces around", input: "  10.99  ", decimals: 2, want: 1099, wantErr: false},

		// Comma handling (common user input)
		{name: "comma thousands", input: "1,000.99", decimals: 2, want: 100099, wantErr: false},
		{name: "multiple commas", input: "1,000,000.50", decimals: 2, want: 100000050, wantErr: false},

		// Error cases
		{name: "empty string", input: "", decimals: 2, want: 0, wantErr: true},
		{name: "invalid format", input: "abc", decimals: 2, want: 0, wantErr: true},
		{name: "multiple decimals", input: "10.99.50", decimals: 2, want: 0, wantErr: true},
		{name: "invalid decimals negative", input: "10.99", decimals: -1, want: 0, wantErr: true},
		{name: "invalid decimals too high", input: "10.99", decimals: 19, want: 0, wantErr: true},

		// Very small amounts
		{name: "smallest eth", input: "0.000000000000000001", decimals: 18, want: 1, wantErr: false},

		// Large amounts
		{name: "million", input: "1000000", decimals: 2, want: 100000000, wantErr: false},
		{name: "million with decimals", input: "1000000.99", decimals: 2, want: 100000099, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAmount(tt.input, tt.decimals)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseAmount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatAmount(t *testing.T) {
	tests := []struct {
		name     string
		value    int64
		decimals int
		want     string
	}{
		// Basic currency (2 decimals)
		{name: "simple currency", value: 1099, decimals: 2, want: "10.99"},
		{name: "whole number", value: 10000, decimals: 2, want: "100.00"},
		{name: "zero", value: 0, decimals: 2, want: "0.00"},

		// Negative amounts
		{name: "negative currency", value: -5025, decimals: 2, want: "-50.25"},
		{name: "negative whole", value: -10000, decimals: 2, want: "-100.00"},

		// Crypto (8 decimals)
		{name: "one satoshi", value: 1, decimals: 8, want: "0.00000001"},
		{name: "half bitcoin", value: 50000000, decimals: 8, want: "0.50000000"},
		{name: "full bitcoin", value: 100000000, decimals: 8, want: "1.00000000"},

		// Zero decimals (JPY)
		{name: "yen", value: 1000, decimals: 0, want: "1000"},
		{name: "zero yen", value: 0, decimals: 0, want: "0"},

		// Leading zeros
		{name: "small amount", value: 1, decimals: 2, want: "0.01"},
		{name: "tiny amount", value: 1, decimals: 4, want: "0.0001"},

		// Large amounts
		{name: "million", value: 100000000, decimals: 2, want: "1000000.00"},
		{name: "million with cents", value: 100000099, decimals: 2, want: "1000000.99"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatAmount(tt.value, tt.decimals)
			if got != tt.want {
				t.Errorf("FormatAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatAmountWithSymbol(t *testing.T) {
	tests := []struct {
		name     string
		value    int64
		decimals int
		code     string
		symbol   string
		want     string
	}{
		// Symbol before (USD default)
		{name: "USD", value: 1099, decimals: 2, code: "USD", symbol: "$", want: "$10.99"},
		{name: "BTC", value: 100000000, decimals: 8, code: "BTC", symbol: "₿", want: "₿1.00000000"},

		// Symbol after (European)
		{name: "EUR", value: 1099, decimals: 2, code: "EUR", symbol: "€", want: "10.99 €"},
		{name: "GBP", value: 1099, decimals: 2, code: "GBP", symbol: "£", want: "10.99 £"},
		{name: "CHF", value: 1099, decimals: 2, code: "CHF", symbol: "Fr", want: "10.99 Fr"},

		// No symbol provided - use code
		{name: "no symbol", value: 1099, decimals: 2, code: "XYZ", symbol: "", want: "XYZ10.99"},

		// Negative amounts
		{name: "negative USD", value: -5025, decimals: 2, code: "USD", symbol: "$", want: "$-50.25"},
		{name: "negative EUR", value: -5025, decimals: 2, code: "EUR", symbol: "€", want: "-50.25 €"},

		// Zero
		{name: "zero USD", value: 0, decimals: 2, code: "USD", symbol: "$", want: "$0.00"},
		{name: "zero EUR", value: 0, decimals: 2, code: "EUR", symbol: "€", want: "0.00 €"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatAmountWithSymbol(tt.value, tt.decimals, tt.code, tt.symbol)
			if got != tt.want {
				t.Errorf("FormatAmountWithSymbol() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAmountType(t *testing.T) {
	t.Run("NewAmount", func(t *testing.T) {
		amt := NewAmount(1099, 2, "USD", "$")
		if amt.Value != 1099 {
			t.Errorf("Value = %v, want 1099", amt.Value)
		}
		if amt.Decimals != 2 {
			t.Errorf("Decimals = %v, want 2", amt.Decimals)
		}
		if amt.Code != "USD" {
			t.Errorf("Code = %v, want USD", amt.Code)
		}
		if amt.Symbol != "$" {
			t.Errorf("Symbol = %v, want $", amt.Symbol)
		}
	})

	t.Run("String", func(t *testing.T) {
		amt := NewAmount(1099, 2, "USD", "$")
		got := amt.String()
		want := "$10.99"
		if got != want {
			t.Errorf("String() = %v, want %v", got, want)
		}
	})

	t.Run("Formatted", func(t *testing.T) {
		amt := NewAmount(1099, 2, "USD", "$")
		got := amt.Formatted()
		want := "10.99"
		if got != want {
			t.Errorf("Formatted() = %v, want %v", got, want)
		}
	})

	t.Run("IsZero", func(t *testing.T) {
		amt := NewAmount(0, 2, "USD", "$")
		if !amt.IsZero() {
			t.Error("IsZero() = false, want true")
		}

		amt2 := NewAmount(1099, 2, "USD", "$")
		if amt2.IsZero() {
			t.Error("IsZero() = true, want false")
		}
	})

	t.Run("IsNegative", func(t *testing.T) {
		amt := NewAmount(-1099, 2, "USD", "$")
		if !amt.IsNegative() {
			t.Error("IsNegative() = false, want true")
		}

		amt2 := NewAmount(1099, 2, "USD", "$")
		if amt2.IsNegative() {
			t.Error("IsNegative() = true, want false")
		}
	})

	t.Run("IsPositive", func(t *testing.T) {
		amt := NewAmount(1099, 2, "USD", "$")
		if !amt.IsPositive() {
			t.Error("IsPositive() = false, want true")
		}

		amt2 := NewAmount(-1099, 2, "USD", "$")
		if amt2.IsPositive() {
			t.Error("IsPositive() = true, want false")
		}
	})
}

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		decimals int
	}{
		{name: "currency", input: "10.99", decimals: 2},
		{name: "crypto", input: "0.00000001", decimals: 8},
		{name: "yen", input: "1000", decimals: 0},
		{name: "negative", input: "-50.25", decimals: 2},
		{name: "large", input: "1000000.99", decimals: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse then format should return the same value (normalized)
			parsed, err := ParseAmount(tt.input, tt.decimals)
			if err != nil {
				t.Fatalf("ParseAmount() error = %v", err)
			}

			formatted := FormatAmount(parsed, tt.decimals)

			// Parse again to compare (handles normalization like "10" -> "10.00")
			reparsed, err := ParseAmount(formatted, tt.decimals)
			if err != nil {
				t.Fatalf("ParseAmount(formatted) error = %v", err)
			}

			if parsed != reparsed {
				t.Errorf("Round-trip failed: %v -> %v -> %v (values: %d != %d)",
					tt.input, formatted, formatted, parsed, reparsed)
			}
		})
	}
}

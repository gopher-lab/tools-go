package helpers

import (
	"fmt"
	"strings"

	"github.com/gopher-lab/tools-go/core"
)

// ValidatePrice ensures price is positive and reasonable.
//
// Returns an error if price is zero or negative.
func ValidatePrice(price float64) error {
	if price <= 0 {
		return fmt.Errorf("price must be positive, got: %s", FormatPrice(price))
	}
	return nil
}

// ValidateSize ensures size is positive and above minimum threshold.
//
// Returns an error if size is zero or negative.
func ValidateSize(size float64) error {
	if size <= 0 {
		return fmt.Errorf("size must be positive, got: %.6f", size)
	}
	return nil
}

// ValidateNoLongPosition ensures no existing long position exists for the pair.
//
// Returns an error with details if a long position already exists,
// guiding the user to close it first or understand that adding would increase size.
func ValidateNoLongPosition(w core.Wallet, pair string) error {
	existingPos, err := w.GetPosition(pair)
	if err == nil && existingPos != nil && existingPos.Quantity > 0 {
		if existingPos.Side == "BUY" || existingPos.Side == "long" {
			return fmt.Errorf(
				"already have LONG position: %s %s @ %s (PnL: %s). "+
					"To close this position, use close_long. "+
					"Calling long again would ADD to position (increase size)",
				FormatSize(existingPos.Quantity),
				pair,
				FormatPrice(existingPos.EntryPrice),
				FormatPnLPercent(existingPos.UnrealizedPnL),
			)
		}
	}
	return nil
}

// ValidateNoShortPosition ensures no existing short position exists for the pair.
//
// Returns an error with details if a short position already exists,
// guiding the user to close it first or understand that adding would increase size.
func ValidateNoShortPosition(w core.Wallet, pair string) error {
	existingPos, err := w.GetPosition(pair)
	if err == nil && existingPos != nil && existingPos.Quantity > 0 {
		if existingPos.Side == "SELL" || existingPos.Side == "short" {
			return fmt.Errorf(
				"already have SHORT position: %s %s @ %s (PnL: %s). "+
					"To close this position, use close_short. "+
					"Calling short again would ADD to position (increase size)",
				FormatSize(existingPos.Quantity),
				pair,
				FormatPrice(existingPos.EntryPrice),
				FormatPnLPercent(existingPos.UnrealizedPnL),
			)
		}
	}
	return nil
}

// ValidatePair ensures the pair format is valid.
//
// Expected format: exchange:SYMBOL.P (e.g., BINANCE:BTCUSDT.P, HYPERLIQUID:ETH.P)
// Returns an error if the format is invalid.
func ValidatePair(pair string) error {
	if pair == "" {
		return fmt.Errorf("pair cannot be empty")
	}

	// Basic format check: should contain a colon
	if !strings.Contains(pair, ":") {
		return fmt.Errorf("invalid pair format: %s (expected exchange:SYMBOL)", pair)
	}

	parts := strings.Split(pair, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid pair format: %s (expected exchange:SYMBOL)", pair)
	}

	if parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid pair format: %s (exchange and symbol cannot be empty)", pair)
	}

	return nil
}


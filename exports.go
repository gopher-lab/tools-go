// Package tools provides trading tools for AI agent runtimes.
//
// This file exports public APIs from the helpers package for use by
// external packages. Internal tool implementations should use helpers.* directly.
package tools

import (
	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"
)

// Re-export helper functions for convenience.
// These are the most commonly used functions by consumers.

// ApplyTPSL sets stop loss and take profit on a position in state.
func ApplyTPSL(state core.State, pair string, stopLoss, takeProfit float64) error {
	return helpers.ApplyTPSL(state, pair, stopLoss, takeProfit)
}

// DetectCloseReason determines the close reason based on exit price vs TP/SL.
func DetectCloseReason(side string, exitPrice, takeProfit, stopLoss float64) core.CloseReason {
	return helpers.DetectCloseReason(side, exitPrice, takeProfit, stopLoss)
}

// FormatPrice formats a price with appropriate precision.
func FormatPrice(price float64) string {
	return helpers.FormatPrice(price)
}

// FormatSize formats a position size with appropriate precision.
func FormatSize(size float64) string {
	return helpers.FormatSize(size)
}

// FormatPnLPercent formats PnL as percentage with sign.
func FormatPnLPercent(pnl float64) string {
	return helpers.FormatPnLPercent(pnl)
}

// FormatPriceCompact formats price without minimum decimal requirement.
func FormatPriceCompact(price float64) string {
	return helpers.FormatPriceCompact(price)
}

// FormatUSD formats USD amounts with 2 decimal places.
func FormatUSD(amount float64) string {
	return helpers.FormatUSD(amount)
}

// ValidateNoLongPosition ensures no existing long position exists for the pair.
func ValidateNoLongPosition(w core.Wallet, pair string) error {
	return helpers.ValidateNoLongPosition(w, pair)
}

// ValidateNoShortPosition ensures no existing short position exists for the pair.
func ValidateNoShortPosition(w core.Wallet, pair string) error {
	return helpers.ValidateNoShortPosition(w, pair)
}

// ValidatePrice ensures price is positive.
func ValidatePrice(price float64) error {
	return helpers.ValidatePrice(price)
}

// ValidateSize ensures size is positive.
func ValidateSize(size float64) error {
	return helpers.ValidateSize(size)
}

// CalculateSize calculates position size (legacy mode).
func CalculateSize(balance, price, riskPercent, leverage, maxMarginUsage float64) (float64, error) {
	return helpers.CalculateSize(balance, price, riskPercent, leverage, maxMarginUsage)
}

// CalculateSizeByEquityRisk calculates position size using equity-based risk.
func CalculateSizeByEquityRisk(balance, entryPrice, stopLossPrice, equityRiskPercent, leverage, maxMarginUsage float64, side string) (float64, float64, error) {
	return helpers.CalculateSizeByEquityRisk(balance, entryPrice, stopLossPrice, equityRiskPercent, leverage, maxMarginUsage, side)
}

// SyncWalletToState syncs positions from wallet to agent state.
func SyncWalletToState(w core.Wallet, state core.State) {
	helpers.SyncWalletToState(w, state)
}

// SaveStateAndBroadcast saves state and broadcasts to UI.
func SaveStateAndBroadcast(state core.State, persistence core.StatePersistence, onStateUpdate func()) error {
	return helpers.SaveStateAndBroadcast(state, persistence, onStateUpdate)
}

// GetWalletValueUSD calculates the total wallet value in USD.
func GetWalletValueUSD(state core.State) float64 {
	return helpers.GetWalletValueUSD(state)
}

// GetEffectiveLeverage returns the configured leverage or default.
func GetEffectiveLeverage(config core.Config) float64 {
	return helpers.GetEffectiveLeverage(config)
}

// GetEffectiveMaxMargin returns the configured max margin usage or default.
func GetEffectiveMaxMargin(config core.Config) float64 {
	return helpers.GetEffectiveMaxMargin(config)
}

// GetEffectiveRiskPerTrade returns the risk % to use for a trade.
func GetEffectiveRiskPerTrade(argsRisk float64, config core.Config) float64 {
	return helpers.GetEffectiveRiskPerTrade(argsRisk, config)
}

// IsEquityMode returns true if the agent uses equity-based risk sizing.
func IsEquityMode(config core.Config) bool {
	return helpers.IsEquityMode(config)
}

// GetIntervals returns the configured intervals or default.
func GetIntervals(config core.Config) []string {
	return helpers.GetIntervals(config)
}

// Default configuration values.
const (
	DefaultLeverage       = helpers.DefaultLeverage
	DefaultMaxMarginUsage = helpers.DefaultMaxMarginUsage
	DefaultRiskPerTrade   = helpers.DefaultRiskPerTrade
	DefaultTimeWindow     = helpers.DefaultTimeWindow
	DefaultStopPercent    = helpers.DefaultStopPercent
	DefaultTargetRR       = helpers.DefaultTargetRR
	StartingBalance       = helpers.StartingBalance
)

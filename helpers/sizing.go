package helpers

import (
	"fmt"
	"math"

	"github.com/gopher-lab/tools-go/core"
)

// CalculatePositionSize determines position size based on config mode (equity vs legacy).
//
// This is the main entry point for position sizing. It orchestrates the sizing logic:
//  1. Gets balance from wallet
//  2. Determines effective risk, leverage, and margin settings
//  3. Uses equity-based or legacy sizing based on config
//  4. Respects manual size if allowed by config
func CalculatePositionSize(
	wallet core.Wallet,
	config core.Config,
	price, argsRiskPercent, manualAmount, stopLoss float64,
	side string,
) (float64, error) {
	// Get balance
	balance, err := wallet.GetBalance("USDC")
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}

	// Get effective config values
	leverage := GetEffectiveLeverage(config)
	maxMarginUsage := GetEffectiveMaxMargin(config)
	riskPercent := GetEffectiveRiskPerTrade(argsRiskPercent, config)

	// Use manual amount if provided and allowed
	if manualAmount > 0 && AllowsManualSize(config) {
		return manualAmount, nil
	}

	// Use equity-based sizing when:
	// 1. In equity mode (risk_mode: "equity" or empty)
	// 2. Stop loss is provided (required for equity calculation)
	if IsEquityMode(config) && stopLoss > 0 {
		size, _, err := CalculateSizeByEquityRisk(
			balance,
			price,
			stopLoss,
			riskPercent,
			leverage,
			maxMarginUsage,
			side,
		)
		if err != nil {
			// Fall back to legacy sizing if equity calc fails
			return CalculateSize(balance, price, riskPercent, leverage, maxMarginUsage)
		}
		return size, nil
	}

	// Legacy sizing (price-based risk allocation)
	return CalculateSize(balance, price, riskPercent, leverage, maxMarginUsage)
}

// CalculateSize calculates position size based on risk parameters.
//
// LEGACY MODE: Treats riskPercent as "% of balance to allocate as margin"
//
// WARNING: This does NOT calculate true equity risk! With 5% risk and 10x leverage,
// you're putting 50% of equity at risk if stopped out at 10% price move.
//
// For true equity-based risk, use CalculateSizeByEquityRisk instead.
func CalculateSize(balance, price, riskPercent, leverage, maxMarginUsage float64) (float64, error) {
	if balance <= 0 || price <= 0 {
		return 0, fmt.Errorf("invalid balance or price")
	}

	// Calculate size from risk (legacy: treats risk% as capital allocation)
	riskAmount := balance * (riskPercent / 100.0)
	notional := riskAmount * leverage
	size := notional / price

	// Validate against margin limits
	marginNeeded := notional / leverage
	marginPercent := (marginNeeded / balance) * 100

	if marginPercent > maxMarginUsage {
		// Reduce size to fit margin limit
		maxMargin := balance * (maxMarginUsage / 100.0)
		notional = maxMargin * leverage
		size = notional / price
	}

	// Round to 3 decimal places (safer for exchanges)
	size = Round(size, 3)

	return size, nil
}

// CalculateSizeByEquityRisk calculates position size such that hitting the stop loss
// results in losing exactly equityRiskPercent of total equity.
//
// This is TRUE risk-based position sizing that accounts for leverage.
//
// Formula:
//
//	maxLossDollars = balance × equityRiskPercent%
//	priceRisk = |entry - stopLoss| / entry
//	positionNotional = maxLossDollars / priceRisk
//	marginNeeded = positionNotional / leverage
//	size = positionNotional / price
func CalculateSizeByEquityRisk(balance, entryPrice, stopLossPrice, equityRiskPercent, leverage, maxMarginUsage float64, side string) (float64, float64, error) {
	if balance <= 0 || entryPrice <= 0 || stopLossPrice <= 0 {
		return 0, 0, fmt.Errorf("invalid balance, entry price, or stop loss")
	}
	if leverage <= 0 {
		leverage = 1.0 // Default to spot (1x)
	}

	// Calculate max dollar loss allowed
	maxLossDollars := balance * (equityRiskPercent / 100.0)

	// Calculate price risk (% distance from entry to stop)
	var priceRisk float64
	if side == "long" {
		priceRisk = (entryPrice - stopLossPrice) / entryPrice
	} else {
		// Short: stop is above entry
		priceRisk = (stopLossPrice - entryPrice) / entryPrice
	}

	if priceRisk <= 0 {
		return 0, 0, fmt.Errorf("invalid stop loss: must be below entry for long, above for short")
	}

	// Calculate position notional that would lose maxLossDollars at stop
	positionNotional := maxLossDollars / priceRisk

	// Calculate margin needed
	marginNeeded := positionNotional / leverage
	marginPercent := (marginNeeded / balance) * 100

	// If margin exceeds limit, scale down position
	if marginPercent > maxMarginUsage {
		// Scale to max margin usage
		marginNeeded = balance * (maxMarginUsage / 100.0)
		positionNotional = marginNeeded * leverage
	}

	// Calculate size in base units
	size := positionNotional / entryPrice

	// Round to 3 decimal places (safer for exchanges)
	size = Round(size, 3)

	return size, marginNeeded, nil
}

// CalculateStopLossForEquityRisk calculates where to place stop loss to achieve
// a specific equity risk, given the position size and leverage.
func CalculateStopLossForEquityRisk(balance, entryPrice, positionSize, equityRiskPercent, leverage float64, side string) float64 {
	if balance <= 0 || entryPrice <= 0 || positionSize <= 0 {
		return 0
	}
	if leverage <= 0 {
		leverage = 1.0
	}

	// Calculate max dollar loss allowed
	maxLossDollars := balance * (equityRiskPercent / 100.0)

	// Calculate position notional
	positionNotional := positionSize * entryPrice

	// Calculate required price risk
	priceRisk := maxLossDollars / positionNotional

	// Calculate stop loss price
	if side == "long" {
		return entryPrice * (1 - priceRisk)
	}
	// Short: stop is above entry
	return entryPrice * (1 + priceRisk)
}

// CalculateActualEquityRisk calculates the actual equity risk % for a given position.
func CalculateActualEquityRisk(balance, entryPrice, stopLossPrice, positionSize float64, side string) float64 {
	if balance <= 0 || entryPrice <= 0 || stopLossPrice <= 0 || positionSize <= 0 {
		return 0
	}

	// Calculate loss in dollars if stop is hit
	var priceDiff float64
	if side == "long" {
		priceDiff = entryPrice - stopLossPrice
	} else {
		priceDiff = stopLossPrice - entryPrice
	}

	lossDollars := positionSize * math.Abs(priceDiff)
	return (lossDollars / balance) * 100
}

// Round rounds a float to specified decimal places.
func Round(value float64, decimals int) float64 {
	multiplier := 1.0
	for i := 0; i < decimals; i++ {
		multiplier *= 10
	}
	if value >= 0 {
		return float64(int64(value*multiplier+0.5)) / multiplier
	}
	return float64(int64(value*multiplier-0.5)) / multiplier
}


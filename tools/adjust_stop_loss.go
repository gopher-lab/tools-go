package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// AdjustStopLossToolDescription is the short description for UI display.
const AdjustStopLossToolDescription = "Adjust stop loss on an open position to manage risk"

// AdjustStopLossToolPrompt is the default prompt for the LLM.
const AdjustStopLossToolPrompt = `Adjust the stop loss on an existing position. Use this to:
- Move stop loss to break-even when position is in profit (eliminates risk)
- Trail stop loss as price moves favorably (lock in profits)
- Tighten stop loss to protect unrealized gains
- Never widen stop loss (only make it more protective)

This tool actively manages winning positions without closing them, allowing profits to run while protecting against reversals.`

// AdjustStopLossTool adjusts stop loss on open positions.
type AdjustStopLossTool struct {
	ctx *roottools.Context
}

// AdjustStopLossArgs defines adjust stop loss tool arguments.
type AdjustStopLossArgs struct {
	Pair      string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	NewStop   float64 `json:"new_stop"`
	Reasoning string  `json:"reasoning"`
}

// NewAdjustStopLossTool creates an adjust stop loss tool.
func NewAdjustStopLossTool(ctx *roottools.Context) *AdjustStopLossTool {
	return &AdjustStopLossTool{ctx: ctx}
}

func (t *AdjustStopLossTool) Name() string        { return "adjust_stop_loss" }
func (t *AdjustStopLossTool) Category() string    { return "risk_management" }
func (t *AdjustStopLossTool) Schema() interface{} { return &AdjustStopLossArgs{} }
func (t *AdjustStopLossTool) Description() string { return AdjustStopLossToolDescription }

func (t *AdjustStopLossTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), AdjustStopLossToolPrompt)
}

func (t *AdjustStopLossTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a AdjustStopLossArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Validate new stop loss price
	if err := helpers.ValidatePrice(a.NewStop); err != nil {
		return "", fmt.Errorf("invalid new stop loss: %w", err)
	}

	// Find the position in active positions
	position, ok := helpers.GetPositionFromState(t.ctx.State, a.Pair)
	if !ok {
		return "", fmt.Errorf("no active position found for %s", a.Pair)
	}

	// Store old stop loss for logging
	oldStop := position.StopLoss

	// Validate stop loss adjustment based on position side
	if err := validateStopLossAdjustment(position, a.NewStop, oldStop); err != nil {
		return "", err
	}

	// Update the stop loss using thread-safe method
	if err := helpers.ApplyTPSL(t.ctx.State, a.Pair, a.NewStop, position.TakeProfit); err != nil {
		return "", fmt.Errorf("failed to update stop loss: %w", err)
	}

	// Determine adjustment type and protected profit
	adjustmentType := getAdjustmentType(position, oldStop, a.NewStop)
	protectedProfit := calculateProtectedProfit(position, a.NewStop)

	// Record the action
	details := fmt.Sprintf("Stop loss %s on %s %s position from %s to %s",
		adjustmentType, a.Pair, position.Side,
		helpers.FormatPrice(oldStop), helpers.FormatPrice(a.NewStop))

	if protectedProfit > 0 {
		details += fmt.Sprintf(" (protecting %s profit)", helpers.FormatPnLPercent(protectedProfit))
	}

	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	helpers.RecordNonTradeAction(t.ctx.State, walletValue, "adjust_stop_loss", a.Pair, details, a.Reasoning)

	// Save state and broadcast to UI
	if err := helpers.SaveStateAndBroadcast(t.ctx.State, t.ctx.Persistence, t.ctx.OnStateUpdate); err != nil {
		return "", fmt.Errorf("failed to save/broadcast: %w", err)
	}

	// Return success message
	resultMsg := fmt.Sprintf("✓ Stop loss %s to %s on %s %s position",
		adjustmentType, helpers.FormatPrice(a.NewStop), position.Side, a.Pair)

	if protectedProfit > 0 {
		resultMsg += fmt.Sprintf(" (protecting %s profit)", helpers.FormatPnLPercent(protectedProfit))
	}

	return resultMsg, nil
}

// validateStopLossAdjustment validates the stop loss change based on position side.
func validateStopLossAdjustment(position *core.Position, newStop, oldStop float64) error {
	switch position.Side {
	case "long":
		// For longs: new stop should be below entry, and not worse than old stop
		if newStop > position.EntryPrice {
			return fmt.Errorf("stop loss (%s) cannot be above entry price (%s) for long position",
				helpers.FormatPrice(newStop), helpers.FormatPrice(position.EntryPrice))
		}
		if oldStop > 0 && newStop < oldStop {
			return fmt.Errorf("new stop loss (%s) cannot be worse (lower) than current stop (%s) for long position",
				helpers.FormatPrice(newStop), helpers.FormatPrice(oldStop))
		}
	case "short":
		// For shorts: new stop should be above entry, and not worse than old stop
		if newStop < position.EntryPrice {
			return fmt.Errorf("stop loss (%s) cannot be below entry price (%s) for short position",
				helpers.FormatPrice(newStop), helpers.FormatPrice(position.EntryPrice))
		}
		if oldStop > 0 && newStop > oldStop {
			return fmt.Errorf("new stop loss (%s) cannot be worse (higher) than current stop (%s) for short position",
				helpers.FormatPrice(newStop), helpers.FormatPrice(oldStop))
		}
	}
	return nil
}

// getAdjustmentType determines the type of stop loss adjustment.
func getAdjustmentType(position *core.Position, oldStop, newStop float64) string {
	if oldStop == 0 {
		return "set"
	}
	if (position.Side == "long" && newStop >= position.EntryPrice) ||
		(position.Side == "short" && newStop <= position.EntryPrice) {
		return "moved to break-even"
	}
	if (position.Side == "long" && newStop > oldStop) ||
		(position.Side == "short" && newStop < oldStop) {
		return "tightened"
	}
	return "adjusted"
}

// calculateProtectedProfit calculates profit protected by the new stop.
func calculateProtectedProfit(position *core.Position, newStop float64) float64 {
	if position.Side == "long" && newStop >= position.EntryPrice {
		return (newStop - position.EntryPrice) / position.EntryPrice * 100
	}
	if position.Side == "short" && newStop <= position.EntryPrice {
		return (position.EntryPrice - newStop) / position.EntryPrice * 100
	}
	return 0
}


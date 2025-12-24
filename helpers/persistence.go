package helpers

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gopher-lab/tools-go/core"
)

// StartingBalance is the initial balance for paper trading accounts.
// This is used to calculate wallet value and PnL.
const StartingBalance = 10000.0

// GetWalletValueUSD calculates the total wallet value in USD.
//
// Formula: Total Value = Starting Balance + Realized PnL + Unrealized PnL
func GetWalletValueUSD(state core.State) float64 {
	positions := state.GetActivePositionsCopy()
	metrics := state.GetPerformanceMetrics()
	realizedPnL := metrics.TotalPnL

	// Calculate unrealized PnL from positions
	var unrealizedPnL float64
	for _, pos := range positions {
		unrealizedPnL += pos.UnrealizedUSD
	}

	return StartingBalance + realizedPnL + unrealizedPnL
}

// RecordWalletSnapshot records wallet state to persistent storage on trade actions.
//
// This is called after successful trades to maintain an audit trail.
// The function is non-blocking and logs errors internally.
func RecordWalletSnapshot(ctx context.Context, persistence core.StatePersistence, agentName string, state core.State) {
	if persistence == nil {
		return
	}

	positions := state.GetActivePositionsCopy()
	metrics := state.GetPerformanceMetrics()
	realizedPnL := metrics.TotalPnL

	// Calculate values
	var unrealizedPnL, marginUsed float64
	for _, pos := range positions {
		unrealizedPnL += pos.UnrealizedUSD
		marginUsed += pos.MarginUsed
	}

	totalValue := StartingBalance + realizedPnL + unrealizedPnL
	cashBalance := StartingBalance + realizedPnL - marginUsed

	persistence.RecordWalletSnapshot(
		ctx,
		agentName,
		totalValue,
		cashBalance,
		marginUsed,
		unrealizedPnL,
		realizedPnL,
		len(positions),
	)
}

// RecordTradeAction persists a trade action to storage and state.
//
// This function handles the complete action recording flow:
//  1. Generates a unique action ID
//  2. Creates the action struct
//  3. Writes synchronously to persistent storage (for durability)
//  4. Adds to state cache (for fast UI access)
//
// Returns the generated action ID for linking to positions.
func RecordTradeAction(
	ctx context.Context,
	state core.State,
	persistence core.StatePersistence,
	agentName string,
	walletValue float64,
	actionType, pair, details, reasoning string,
) (string, error) {
	// Generate unique action ID
	actionID := fmt.Sprintf("trade_%d", time.Now().Unix())

	// Create action struct
	action := core.Action{
		ID:        actionID,
		Timestamp: time.Now(),
		Type:      actionType,
		Pair:      pair,
		Details:   details,
		Reasoning: reasoning,
		Success:   true,
	}

	// Write synchronously to persistent storage (trade actions are critical)
	if persistence != nil {
		if err := persistence.WriteActionSync(ctx, action, agentName, walletValue); err != nil {
			log.Printf("[%s] WARNING: Failed to persist trade action to DB: %v", agentName, err)
			// Don't fail the trade - it was already executed
		}
	}

	// Also add to state cache for fast UI access
	state.AddAction(action)

	return actionID, nil
}

// RecordNonTradeAction records a non-critical action (like adjust_stop_loss).
//
// Unlike RecordTradeAction, this uses the async persistence path
// since the action isn't tied to an executed trade.
func RecordNonTradeAction(
	state core.State,
	walletValue float64,
	actionType, pair, details, reasoning string,
) {
	action := core.Action{
		ID:        fmt.Sprintf("action_%d", time.Now().Unix()),
		Timestamp: time.Now(),
		Type:      actionType,
		Pair:      pair,
		Details:   details,
		Reasoning: reasoning,
		Success:   true,
	}

	// Use the async persistence path for non-critical actions
	state.AddActionWithPersistence(action, walletValue)
}


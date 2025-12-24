package helpers

import (
	"fmt"

	"github.com/gopher-lab/tools-go/core"
)

// MinPositionSize is the minimum position size threshold.
// Positions below this are considered closed.
const MinPositionSize = 0.0001

// SyncWalletToState syncs positions and balances from wallet to agent state.
//
// This function handles the synchronization of wallet positions to the agent's
// state representation. It's thread-safe and preserves TP/SL values.
//
// For wallets that implement SyncableWallet, it delegates to the wallet's
// built-in SyncToState method. Otherwise, it performs the sync manually.
//
// Key behaviors:
//   - Preserves existing TP/SL values when updating positions
//   - Skips positions with invalid prices (preserves existing state)
//   - Thread-safe via atomic state setters
//   - O(1) lookups instead of O(n²) searches
func SyncWalletToState(w core.Wallet, state core.State) {
	// Use SyncableWallet.SyncToState() when available
	if syncable, ok := w.(core.SyncableWallet); ok {
		syncable.SyncToState(state)
		return
	}

	// Fallback: manual sync for non-syncable wallets
	allWalletPositions := w.GetAllPositions()

	// Build map of existing positions for O(1) TP/SL preservation
	existingPositions := state.GetActivePositionsCopy()
	existingPosMap := make(map[string]core.Position, len(existingPositions))
	for _, pos := range existingPositions {
		existingPosMap[pos.Pair] = pos
	}

	// Sync ALL positions from wallet to state
	activePositions := make([]core.Position, 0, len(allWalletPositions))

	for pair, walletPos := range allWalletPositions {
		// Skip positions with zero or near-zero quantity (fully closed)
		if walletPos.Quantity < MinPositionSize {
			continue
		}

		currentPrice := walletPos.CurrentPrice

		// Preserve existing position state if no valid price
		if !IsValidPrice(currentPrice) {
			if existingPos, ok := existingPosMap[pair]; ok {
				activePositions = append(activePositions, existingPos)
			}
			continue
		}

		// Preserve existing TP/SL (O(1) lookup)
		var stopLoss, takeProfit float64
		if existingPos, ok := existingPosMap[pair]; ok {
			stopLoss = existingPos.StopLoss
			takeProfit = existingPos.TakeProfit
		}

		// Build position from wallet data
		statePos := BuildPositionFromWallet(walletPos, stopLoss, takeProfit)
		activePositions = append(activePositions, statePos)
	}

	// Use thread-safe setter
	state.SetActivePositions(activePositions)
}

// SaveStateAndBroadcast saves agent state and broadcasts to UI.
//
// This ensures ALL persistence is complete before the UI receives updates.
// The order is critical:
//  1. Save state (synchronous - waits for confirmation)
//  2. Broadcast to UI (triggers state load from cache)
func SaveStateAndBroadcast(state core.State, persistence core.StatePersistence, onStateUpdate func()) error {
	// 1. Save state first (synchronous)
	if persistence != nil {
		if err := persistence.SaveAgentState(state); err != nil {
			return fmt.Errorf("failed to save state: %w", err)
		}
	}

	// 2. Broadcast AFTER save is complete
	if onStateUpdate != nil {
		onStateUpdate()
	}

	return nil
}

// IsValidPrice returns true if the price is valid (positive and not zero).
func IsValidPrice(price float64) bool {
	return price > 0
}

// BuildPositionFromWallet creates a state Position from wallet position data.
func BuildPositionFromWallet(walletPos *core.WalletPosition, stopLoss, takeProfit float64) core.Position {
	// Normalize side
	side := walletPos.Side
	switch side {
	case "BUY":
		side = "long"
	case "SELL":
		side = "short"
	}

	// Calculate PnL
	var unrealizedPnL, unrealizedUSD float64
	if walletPos.EntryPrice > 0 && walletPos.CurrentPrice > 0 {
		if side == "long" {
			unrealizedPnL = ((walletPos.CurrentPrice - walletPos.EntryPrice) / walletPos.EntryPrice) * 100
		} else {
			unrealizedPnL = ((walletPos.EntryPrice - walletPos.CurrentPrice) / walletPos.EntryPrice) * 100
		}
		unrealizedUSD = walletPos.Quantity * (walletPos.CurrentPrice - walletPos.EntryPrice)
		if side == "short" {
			unrealizedUSD = -unrealizedUSD
		}
	}

	return core.Position{
		Pair:          walletPos.Symbol,
		Side:          side,
		EntryPrice:    walletPos.EntryPrice,
		CurrentPrice:  walletPos.CurrentPrice,
		Quantity:      walletPos.Quantity,
		Leverage:      walletPos.Leverage,
		MarginUsed:    walletPos.MarginUsed,
		UnrealizedPnL: unrealizedPnL,
		UnrealizedUSD: unrealizedUSD,
		StopLoss:      stopLoss,
		TakeProfit:    takeProfit,
		EntryTime:     walletPos.EntryTime,
		EntryOrderID:  walletPos.EntryOrderID,
	}
}


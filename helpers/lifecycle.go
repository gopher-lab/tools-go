package helpers

import (
	"context"
	"log"

	"github.com/gopher-lab/tools-go/core"
)

// AfterOpenParams contains parameters for AfterPositionOpened.
type AfterOpenParams struct {
	Wallet           core.Wallet
	State            core.State
	Config           core.Config
	Persistence      core.StatePersistence
	Pair             string
	Side             string // "long" or "short"
	ActionID         string
	OrderID          string
	StopLoss         float64
	TakeProfit       float64
	OnPositionOpened func(symbol string) // Optional: callback for position tracker
	OnStateUpdate    func()              // Optional: callback for UI broadcast
}

// AfterPositionOpened handles all post-open bookkeeping.
//
// This function consolidates the common tasks performed after opening a position:
//  1. Records wallet snapshot to persistent storage
//  2. Records position to active_positions table
//  3. Applies TP/SL to state
//  4. Notifies position tracker for real-time price updates
//  5. Saves state and broadcasts to UI
func AfterPositionOpened(ctx context.Context, p AfterOpenParams) {
	agentName := ""
	if p.Config != nil {
		agentName = p.Config.GetName()
	}

	// 1. Record wallet snapshot
	if p.Persistence != nil && agentName != "" {
		RecordWalletSnapshot(ctx, p.Persistence, agentName, p.State)
	}

	// 2. Record position to persistent storage
	if p.Persistence != nil && agentName != "" {
		if pos, err := p.Wallet.GetPosition(p.Pair); err == nil && pos != nil {
			leverage := GetEffectiveLeverage(p.Config)
			p.Persistence.RecordPositionOpened(
				ctx,
				agentName,
				pos,
				p.Side,
				p.ActionID,
				p.OrderID,
				p.StopLoss,
				p.TakeProfit,
				leverage,
			)
		}
	}

	// 3. Apply TP/SL to state
	if p.StopLoss > 0 || p.TakeProfit > 0 {
		if err := ApplyTPSL(p.State, p.Pair, p.StopLoss, p.TakeProfit); err != nil {
			log.Printf("[%s] Warning: Failed to set TP/SL: %v\n", agentName, err)
		}
	}

	// 4. Notify position tracker for real-time price updates
	if p.OnPositionOpened != nil {
		p.OnPositionOpened(p.Pair)
	}

	// 5. Save state and broadcast to UI
	if err := SaveStateAndBroadcast(p.State, p.Persistence, p.OnStateUpdate); err != nil {
		log.Printf("[%s] Failed to save/broadcast after %s: %v\n", agentName, p.Side, err)
	}
}

// AfterCloseParams contains parameters for AfterPositionClosed.
type AfterCloseParams struct {
	Wallet           core.Wallet
	State            core.State
	Config           core.Config
	Persistence      core.StatePersistence
	Pair             string
	CloseAmount      float64
	OnPositionClosed func() // Optional: triggers immediate trade recording
	OnStateUpdate    func() // Optional: callback for UI broadcast
}

// AfterPositionClosed handles all post-close bookkeeping.
//
// This function consolidates the common tasks performed after closing a position:
//  1. Records wallet snapshot to persistent storage
//  2. Checks if full or partial close
//  3. Updates/removes from active_positions table
//  4. Cleans up scaling state (for full closes)
//  5. Triggers OnPositionClosed callback
//  6. Saves state and broadcasts to UI
func AfterPositionClosed(ctx context.Context, p AfterCloseParams) {
	agentName := ""
	if p.Config != nil {
		agentName = p.Config.GetName()
	}

	// 1. Record wallet snapshot
	if p.Persistence != nil && agentName != "" {
		RecordWalletSnapshot(ctx, p.Persistence, agentName, p.State)
	}

	// 2. Check if position was fully closed or partially closed
	isFullClose := IsFullClose(p.Wallet, p.Pair)

	// 3. Handle position state updates
	if isFullClose {
		// Full close: Remove from active_positions table and cleanup scaling
		if p.Persistence != nil && agentName != "" {
			p.Persistence.RecordPositionClosed(ctx, agentName, p.Pair)
		}
		p.State.CleanupScaling(p.Pair)
	} else {
		// Partial close: Update position quantity in persistent storage
		if p.Persistence != nil && agentName != "" {
			if postPos, err := p.Wallet.GetPosition(p.Pair); err == nil && postPos != nil {
				p.Persistence.RecordPositionPartialClose(ctx, agentName, p.Pair, postPos.Quantity)

				// Update scaling state remaining_size
				if scaling := p.State.GetScalingState(p.Pair); scaling != nil {
					scaling.RemainingSize = postPos.Quantity
				}
			}
		}
	}

	// 4. Trigger OnPositionClosed callback for immediate trade recording
	if p.OnPositionClosed != nil {
		p.OnPositionClosed()
	}

	// 5. Save state and broadcast to UI
	if err := SaveStateAndBroadcast(p.State, p.Persistence, p.OnStateUpdate); err != nil {
		log.Printf("[%s] Failed to save/broadcast after close: %v\n", agentName, err)
	}
}


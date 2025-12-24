package helpers

import (
	"github.com/gopher-lab/tools-go/core"
)

// ApplyTPSL sets stop loss and take profit on a position in state.
//
// This function delegates to the thread-safe State.SetPositionTPSL
// method to prevent race conditions. It finds the position by pair
// and updates its TP/SL values atomically.
func ApplyTPSL(state core.State, pair string, stopLoss, takeProfit float64) error {
	return state.SetPositionTPSL(pair, stopLoss, takeProfit)
}

// DetectCloseReason determines the close reason based on exit price vs TP/SL.
//
// For LONG positions:
//   - exitPrice >= takeProfit → TakeProfit (price went UP to target)
//   - exitPrice <= stopLoss → StopLoss (price went DOWN to stop)
//
// For SHORT positions:
//   - exitPrice <= takeProfit → TakeProfit (price went DOWN to target)
//   - exitPrice >= stopLoss → StopLoss (price went UP to stop)
//
// If no TP/SL was set or price didn't hit either, returns Manual.
func DetectCloseReason(side string, exitPrice, takeProfit, stopLoss float64) core.CloseReason {
	if side == "long" {
		// LONG: profit when price goes UP
		if takeProfit > 0 && exitPrice >= takeProfit {
			return core.CloseReasonTakeProfit
		}
		if stopLoss > 0 && exitPrice <= stopLoss {
			return core.CloseReasonStopLoss
		}
	} else {
		// SHORT: profit when price goes DOWN
		if takeProfit > 0 && exitPrice <= takeProfit {
			return core.CloseReasonTakeProfit
		}
		if stopLoss > 0 && exitPrice >= stopLoss {
			return core.CloseReasonStopLoss
		}
	}

	return core.CloseReasonManual
}


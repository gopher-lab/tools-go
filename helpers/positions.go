package helpers

import (
	"github.com/gopher-lab/tools-go/core"
)

// GetPositionFromWallet gets a position from the wallet with nil safety.
//
// Returns (position, true) if found and has quantity > 0.
// Returns (nil, false) if not found, error, or quantity is 0.
func GetPositionFromWallet(w core.Wallet, pair string) (*core.WalletPosition, bool) {
	pos, err := w.GetPosition(pair)
	if err != nil || pos == nil || pos.Quantity <= 0 {
		return nil, false
	}
	return pos, true
}

// GetPositionFromState gets a position from state.ActivePositions.
//
// Returns (position, true) if found.
// Returns (nil, false) if not found.
func GetPositionFromState(state core.State, pair string) (*core.Position, bool) {
	positions := state.GetActivePositionsCopy()
	for i := range positions {
		if positions[i].Pair == pair {
			return &positions[i], true
		}
	}
	return nil, false
}

// HasLongPosition returns true if a long position exists for the pair.
func HasLongPosition(w core.Wallet, pair string) bool {
	pos, ok := GetPositionFromWallet(w, pair)
	if !ok {
		return false
	}
	return pos.Side == "BUY" || pos.Side == "long"
}

// HasShortPosition returns true if a short position exists for the pair.
func HasShortPosition(w core.Wallet, pair string) bool {
	pos, ok := GetPositionFromWallet(w, pair)
	if !ok {
		return false
	}
	return pos.Side == "SELL" || pos.Side == "short"
}

// HasAnyPosition returns true if any position (long or short) exists for the pair.
func HasAnyPosition(w core.Wallet, pair string) bool {
	_, ok := GetPositionFromWallet(w, pair)
	return ok
}

// GetPositionSide returns the side of an existing position ("long", "short", or "").
func GetPositionSide(w core.Wallet, pair string) string {
	pos, ok := GetPositionFromWallet(w, pair)
	if !ok {
		return ""
	}
	// Normalize side
	switch pos.Side {
	case "BUY", "long":
		return "long"
	case "SELL", "short":
		return "short"
	default:
		return pos.Side
	}
}

// IsFullClose checks if a position was fully closed after a close order.
//
// Returns true if:
//   - Position doesn't exist in wallet
//   - Position has zero or near-zero quantity
func IsFullClose(w core.Wallet, pair string) bool {
	pos, err := w.GetPosition(pair)
	if err != nil || pos == nil || pos.Quantity <= 0 {
		return true
	}
	return false
}


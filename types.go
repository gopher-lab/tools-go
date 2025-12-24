// Package tools provides trading tools for AI agent runtimes.
//
// This file re-exports types from the core package for convenience.
// Users can import either this package or core directly.
package tools

import (
	"github.com/gopher-lab/tools-go/core"
)

// Type aliases for convenience - users can use either tools.X or core.X

// Position represents a trading position.
type Position = core.Position

// WalletPosition represents a position as returned by the wallet.
type WalletPosition = core.WalletPosition

// Action represents an agent action for logging/audit.
type Action = core.Action

// CloseReason indicates why a position was closed.
type CloseReason = core.CloseReason

// Side represents the direction of a trade.
type Side = core.Side

// PairArgs defines arguments for pair management tools.
type PairArgs = core.PairArgs

// NoArgs is used for tools with no required arguments.
type NoArgs = core.NoArgs

// TradeArgs defines common arguments for trading tools.
type TradeArgs = core.TradeArgs

// CloseArgs defines common arguments for close tools.
type CloseArgs = core.CloseArgs

// PerformanceMetrics tracks agent trading performance.
type PerformanceMetrics = core.PerformanceMetrics

// ScalingState tracks position scaling (partial closes).
type ScalingState = core.ScalingState

// Candle represents OHLCV candle data.
type Candle = core.Candle

// CloseReason constants
const (
	CloseReasonManual      = core.CloseReasonManual
	CloseReasonTakeProfit  = core.CloseReasonTakeProfit
	CloseReasonStopLoss    = core.CloseReasonStopLoss
	CloseReasonLiquidation = core.CloseReasonLiquidation
)

// Side constants
const (
	SideLong  = core.SideLong
	SideShort = core.SideShort
)

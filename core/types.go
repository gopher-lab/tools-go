// Package core provides core types and interfaces for the tools package.
// This package has no dependencies on other tools-go packages to avoid import cycles.
package core

import (
	"time"
)

// Position represents a trading position.
type Position struct {
	Pair          string    `json:"pair"`
	Side          string    `json:"side"` // "long" or "short" (normalized)
	EntryPrice    float64   `json:"entry_price"`
	CurrentPrice  float64   `json:"current_price"`
	Quantity      float64   `json:"quantity"`
	Leverage      float64   `json:"leverage"`
	MarginUsed    float64   `json:"margin_used"`
	UnrealizedPnL float64   `json:"unrealized_pnl"`       // Percentage
	UnrealizedUSD float64   `json:"unrealized_pnl_usd"`   // USD value
	StopLoss      float64   `json:"stop_loss,omitempty"`
	TakeProfit    float64   `json:"take_profit,omitempty"`
	EntryTime     time.Time `json:"entry_time"`
	EntryOrderID  string    `json:"entry_order_id,omitempty"`
}

// WalletPosition represents a position as returned by the wallet.
// This is the raw position data before normalization.
type WalletPosition struct {
	Symbol        string
	Side          string // "BUY"/"SELL" or "long"/"short"
	Quantity      float64
	EntryPrice    float64
	CurrentPrice  float64
	EntryTime     time.Time
	Leverage      float64
	MarginUsed    float64
	UnrealizedPnL float64
	EntryOrderID  string
}

// Action represents an agent action for logging/audit.
type Action struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"` // "long", "short", "close_long", etc.
	Pair      string    `json:"pair"`
	Details   string    `json:"details"`
	Reasoning string    `json:"reasoning,omitempty"`
	Success   bool      `json:"success"`
}

// CloseReason indicates why a position was closed.
type CloseReason string

const (
	// CloseReasonManual indicates the position was closed manually by the agent.
	CloseReasonManual CloseReason = "manual"

	// CloseReasonTakeProfit indicates the position hit take profit.
	CloseReasonTakeProfit CloseReason = "take_profit"

	// CloseReasonStopLoss indicates the position hit stop loss.
	CloseReasonStopLoss CloseReason = "stop_loss"

	// CloseReasonLiquidation indicates the position was liquidated.
	CloseReasonLiquidation CloseReason = "liquidation"
)

// String returns the string representation of the close reason.
func (r CloseReason) String() string {
	return string(r)
}

// Side represents the direction of a trade (long or short).
type Side string

const (
	// SideLong represents a long position (betting on price increase).
	SideLong Side = "long"

	// SideShort represents a short position (betting on price decrease).
	SideShort Side = "short"
)

// String returns the string representation of the side.
func (s Side) String() string {
	return string(s)
}

// IsLong returns true if this is a long position.
func (s Side) IsLong() bool {
	return s == SideLong
}

// IsShort returns true if this is a short position.
func (s Side) IsShort() bool {
	return s == SideShort
}

// Opposite returns the opposite side (long → short, short → long).
func (s Side) Opposite() Side {
	if s == SideLong {
		return SideShort
	}
	return SideLong
}

// ActionVerb returns the action verb for opening a position.
func (s Side) ActionVerb() string {
	if s == SideLong {
		return "Long"
	}
	return "Short"
}

// CloseVerb returns the action verb for closing a position.
func (s Side) CloseVerb() string {
	if s == SideLong {
		return "Close Long"
	}
	return "Close Short"
}

// PairArgs defines arguments for pair management tools.
type PairArgs struct {
	Pair      string `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Reasoning string `json:"reasoning"`
}

// NoArgs is used for tools with no required arguments.
type NoArgs struct {
	Dummy string `json:"dummy,omitempty"`
}

// TradeArgs defines common arguments for trading tools.
type TradeArgs struct {
	Pair        string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount,omitempty"`
	RiskPercent float64 `json:"risk_percent,omitempty"`
	Reasoning   string  `json:"reasoning,omitempty"`
	StopLoss    float64 `json:"stop_loss,omitempty"`
	ExitPrice   float64 `json:"exit_price,omitempty"` // Take profit price
}

// CloseArgs defines common arguments for close tools.
type CloseArgs struct {
	Pair      string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Amount    float64 `json:"amount"`
	Price     float64 `json:"price"`
	Reasoning string  `json:"reasoning,omitempty"`
}

// PerformanceMetrics tracks agent trading performance.
type PerformanceMetrics struct {
	TotalPnL       float64 `json:"total_pnl"`
	WinRate        float64 `json:"win_rate"`
	TotalTrades    int     `json:"total_trades"`
	WinningTrades  int     `json:"winning_trades"`
	LosingTrades   int     `json:"losing_trades"`
	LargestWin     float64 `json:"largest_win"`
	LargestLoss    float64 `json:"largest_loss"`
	AverageWin     float64 `json:"average_win"`
	AverageLoss    float64 `json:"average_loss"`
	ProfitFactor   float64 `json:"profit_factor"`
	MaxDrawdown    float64 `json:"max_drawdown"`
	SharpeRatio    float64 `json:"sharpe_ratio"`
}

// ScalingState tracks position scaling (partial closes).
type ScalingState struct {
	RemainingSize   float64
	OriginalSize    float64
	ScaleOutCount   int
	LastScaleTime   string
	TargetRemaining float64
}

// Candle represents OHLCV candle data.
type Candle struct {
	Timestamp int64
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
}


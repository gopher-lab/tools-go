package core

import (
	"context"
)

// Wallet defines the interface for wallet operations.
// Implementations must be thread-safe.
type Wallet interface {
	// GetBalance returns the available balance for a currency.
	GetBalance(currency string) (float64, error)

	// GetPosition returns a position for a trading pair.
	// Returns nil if no position exists.
	GetPosition(pair string) (*WalletPosition, error)

	// GetAllPositions returns all open positions.
	GetAllPositions() map[string]*WalletPosition

	// PlaceBuyOrder places a buy order (opens long or closes short).
	PlaceBuyOrder(ctx context.Context, pair string, amount, price float64) (orderID string, err error)

	// PlaceSellOrder places a sell order (opens short or closes long).
	PlaceSellOrder(ctx context.Context, pair string, amount, price float64) (orderID string, err error)

	// PlaceBuyOrderWithTPSL places a buy order with take profit and stop loss.
	PlaceBuyOrderWithTPSL(ctx context.Context, pair string, amount, price, stopLoss, takeProfit float64) (orderID string, err error)

	// PlaceSellOrderWithTPSL places a sell order with take profit and stop loss.
	PlaceSellOrderWithTPSL(ctx context.Context, pair string, amount, price, stopLoss, takeProfit float64) (orderID string, err error)
}

// State defines the interface for agent state operations.
// Implementations must be thread-safe.
type State interface {
	// GetAgentName returns the agent's name/identifier.
	GetAgentName() string

	// GetActivePositionsCopy returns a thread-safe copy of active positions.
	GetActivePositionsCopy() []Position

	// SetActivePositions atomically sets all active positions.
	SetActivePositions(positions []Position)

	// SetPositionTPSL sets TP/SL for a position by pair.
	SetPositionTPSL(pair string, stopLoss, takeProfit float64) error

	// AddAction adds an action to the action history.
	AddAction(action Action)

	// AddActionWithPersistence adds an action with async persistence.
	AddActionWithPersistence(action Action, walletValue float64)

	// GetPerformanceMetrics returns the current performance metrics.
	GetPerformanceMetrics() PerformanceMetrics

	// GetTradingPairs returns the list of trading pairs.
	GetTradingPairs() []string

	// SetTradingPairs sets the list of trading pairs.
	SetTradingPairs(pairs []string)

	// GetScalingState returns scaling state for a pair (optional).
	GetScalingState(pair string) *ScalingState

	// CleanupScaling removes scaling state for a pair.
	CleanupScaling(pair string)
}

// Config defines the interface for agent configuration.
type Config interface {
	// GetName returns the agent name.
	GetName() string

	// GetMaxLeverage returns the maximum leverage allowed.
	GetMaxLeverage() float64

	// GetMaxMarginUsage returns the max margin usage percentage.
	GetMaxMarginUsage() float64

	// GetRiskPerTrade returns the risk per trade percentage.
	GetRiskPerTrade() float64

	// GetRiskMode returns the risk calculation mode ("equity" or "legacy").
	GetRiskMode() string

	// GetAllowManualSize returns whether manual position sizing is allowed.
	GetAllowManualSize() bool

	// GetTimeWindow returns the analysis time window (e.g., "14d").
	GetTimeWindow() string

	// GetDefaultStopPercent returns the default stop loss percentage.
	GetDefaultStopPercent() float64

	// GetDefaultTargetRR returns the default risk/reward ratio.
	GetDefaultTargetRR() float64

	// GetIntervals returns the analysis intervals (e.g., ["1h", "4h"]).
	GetIntervals() []string

	// GetToolPrompts returns custom tool prompts (tool name -> prompt).
	GetToolPrompts() map[string]string
}

// MarketDataProvider defines the interface for market data access.
type MarketDataProvider interface {
	// GetLatestPrice returns the latest price for a symbol.
	GetLatestPrice(ctx context.Context, symbol string) (float64, error)

	// GetCandles returns historical candle data.
	// Returns OHLCV data for the specified interval and limit.
	GetCandles(ctx context.Context, symbol, interval string, limit int) ([]Candle, error)
}

// StatePersistence defines optional persistence operations.
// Implementations can provide database persistence.
type StatePersistence interface {
	// SaveAgentState saves the agent state (e.g., to Redis).
	SaveAgentState(state State) error

	// WriteActionSync writes an action synchronously to persistent storage.
	WriteActionSync(ctx context.Context, action Action, agentName string, walletValue float64) error

	// RecordWalletSnapshot records a wallet snapshot.
	RecordWalletSnapshot(ctx context.Context, agentName string, totalValue, cashBalance, marginUsed, unrealizedPnL, realizedPnL float64, positionCount int)

	// RecordPositionOpened records a position opening.
	RecordPositionOpened(ctx context.Context, agentName string, pos *WalletPosition, side, actionID, orderID string, stopLoss, takeProfit, leverage float64)

	// RecordPositionClosed records a position closing.
	RecordPositionClosed(ctx context.Context, agentName, pair string)

	// RecordPositionPartialClose records a partial close.
	RecordPositionPartialClose(ctx context.Context, agentName, pair string, remainingQty float64)
}

// SyncableWallet is an optional interface for wallets that can sync to state.
type SyncableWallet interface {
	Wallet
	// SyncToState syncs wallet positions to agent state.
	SyncToState(state State)
}


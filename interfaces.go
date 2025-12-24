package tools

import (
	"github.com/gopher-lab/tools-go/core"
)

// Interface aliases for convenience - users can use either tools.X or core.X

// Wallet defines the interface for wallet operations.
type Wallet = core.Wallet

// State defines the interface for agent state operations.
type State = core.State

// Config defines the interface for agent configuration.
type Config = core.Config

// MarketDataProvider defines the interface for market data access.
type MarketDataProvider = core.MarketDataProvider

// StatePersistence defines optional persistence operations.
type StatePersistence = core.StatePersistence

// SyncableWallet is an optional interface for wallets that can sync to state.
type SyncableWallet = core.SyncableWallet

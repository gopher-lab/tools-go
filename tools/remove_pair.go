package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// RemovePairToolDescription is the short description for UI display.
const RemovePairToolDescription = "Remove trading pair from watchlist (closes positions if any)"

// RemovePairToolPrompt is the default prompt for the LLM.
const RemovePairToolPrompt = `Remove a pair from the trading list. This will close the position if it exists and liquidates any open positions. Use it only to stop trading a pair.`

// RemovePairTool removes a trading pair from the active list.
type RemovePairTool struct {
	ctx *roottools.Context
}

// NewRemovePairTool creates a remove pair tool.
func NewRemovePairTool(ctx *roottools.Context) *RemovePairTool {
	return &RemovePairTool{ctx: ctx}
}

func (t *RemovePairTool) Name() string        { return "remove_pair" }
func (t *RemovePairTool) Category() string    { return "pairs" }
func (t *RemovePairTool) Schema() interface{} { return &core.PairArgs{} }
func (t *RemovePairTool) Description() string { return RemovePairToolDescription }

func (t *RemovePairTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), RemovePairToolPrompt)
}

func (t *RemovePairTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a core.PairArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Find and remove the pair
	existingPairs := t.ctx.State.GetTradingPairs()
	found := false
	newPairs := make([]string, 0, len(existingPairs))
	for _, existingPair := range existingPairs {
		if existingPair == a.Pair {
			found = true
		} else {
			newPairs = append(newPairs, existingPair)
		}
	}

	if !found {
		return fmt.Sprintf("Pair %s is not in active trading pairs", a.Pair), nil
	}

	// Liquidate position if exists
	if pos, ok := helpers.GetPositionFromWallet(t.ctx.Wallet, a.Pair); ok {
		t.liquidatePosition(ctx, a.Pair, pos.Quantity, pos.CurrentPrice, pos.EntryPrice)
	}

	t.ctx.State.SetTradingPairs(newPairs)

	// Notify agent to clean up pair-specific caches
	if t.ctx.OnPairRemoved != nil {
		t.ctx.OnPairRemoved(a.Pair)
	}

	// Record the action
	details := fmt.Sprintf("Removed %s from active trading pairs", a.Pair)
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	helpers.RecordNonTradeAction(t.ctx.State, walletValue, "pair_remove", a.Pair, details, a.Reasoning)

	// Save state and broadcast
	if err := helpers.SaveStateAndBroadcast(t.ctx.State, t.ctx.Persistence, t.ctx.OnStateUpdate); err != nil {
		return "", fmt.Errorf("failed to save/broadcast after removing pair: %w", err)
	}

	return fmt.Sprintf("Removed %s from active trading pairs. Reasoning: %s", a.Pair, a.Reasoning), nil
}

// liquidatePosition closes any open position when removing a pair.
func (t *RemovePairTool) liquidatePosition(ctx context.Context, pair string, quantity, currentPrice, entryPrice float64) {
	// Determine price for liquidation
	price := currentPrice
	if price == 0 {
		price = entryPrice
	}

	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	agentName := ""
	if t.ctx.Config != nil {
		agentName = t.ctx.Config.GetName()
	}

	// Place sell order to close position
	if orderID, err := t.ctx.Wallet.PlaceSellOrder(ctx, pair, quantity, price); err != nil {
		// Log failure but continue removing the pair
		details := fmt.Sprintf("Failed to liquidate %s %s @ %s: %v",
			helpers.FormatSize(quantity), pair, helpers.FormatPrice(price), err)
		helpers.RecordNonTradeAction(t.ctx.State, walletValue, "pair_liquidate", pair, details, "Auto-liquidate on pair removal")
	} else {
		// Sync wallet to state
		helpers.SyncWalletToState(t.ctx.Wallet, t.ctx.State)

		// Log successful liquidation
		details := fmt.Sprintf("Liquidated %s %s @ %s (Order: %s)",
			helpers.FormatSize(quantity), pair, helpers.FormatPrice(price), orderID)
		helpers.RecordNonTradeAction(t.ctx.State, walletValue, "pair_liquidate", pair, details, "Auto-liquidate on pair removal")

		// Record position closed
		if t.ctx.Persistence != nil && agentName != "" {
			t.ctx.Persistence.RecordPositionClosed(ctx, agentName, pair)
		}

		// Trigger immediate trade recording
		if t.ctx.OnPositionClosed != nil {
			t.ctx.OnPositionClosed()
		}

		// Save and broadcast immediately
		helpers.SaveStateAndBroadcast(t.ctx.State, t.ctx.Persistence, t.ctx.OnStateUpdate)
	}
}


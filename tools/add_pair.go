package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// AddPairToolDescription is the short description for UI display.
const AddPairToolDescription = "Add trading pair to active watchlist for monitoring and trading"

// AddPairToolPrompt is the default prompt for the LLM.
const AddPairToolPrompt = `Add a pair to the trading list`

// AddPairTool adds a trading pair to the active list.
type AddPairTool struct {
	ctx *roottools.Context
}

// NewAddPairTool creates an add pair tool.
func NewAddPairTool(ctx *roottools.Context) *AddPairTool {
	return &AddPairTool{ctx: ctx}
}

func (t *AddPairTool) Name() string        { return "add_pair" }
func (t *AddPairTool) Category() string    { return "pairs" }
func (t *AddPairTool) Schema() interface{} { return &core.PairArgs{} }
func (t *AddPairTool) Description() string { return AddPairToolDescription }

func (t *AddPairTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), AddPairToolPrompt)
}

func (t *AddPairTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a core.PairArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Check if pair already exists
	existingPairs := t.ctx.State.GetTradingPairs()
	for _, existingPair := range existingPairs {
		if existingPair == a.Pair {
			return fmt.Sprintf("Pair %s is already in active trading pairs", a.Pair), nil
		}
	}

	// Add pair
	newPairs := append(existingPairs, a.Pair)
	t.ctx.State.SetTradingPairs(newPairs)

	// Record the action
	details := fmt.Sprintf("Added %s to active trading pairs", a.Pair)
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	helpers.RecordNonTradeAction(t.ctx.State, walletValue, "pair_add", a.Pair, details, a.Reasoning)

	// Save state and broadcast
	if err := helpers.SaveStateAndBroadcast(t.ctx.State, t.ctx.Persistence, t.ctx.OnStateUpdate); err != nil {
		return "", fmt.Errorf("failed to save/broadcast after adding pair: %w", err)
	}

	return fmt.Sprintf("Added %s to active trading pairs. Reasoning: %s", a.Pair, a.Reasoning), nil
}


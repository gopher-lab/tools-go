package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// ListPairsToolDescription is the short description for UI display.
const ListPairsToolDescription = "View all trading pairs currently in your watchlist"

// ListPairsToolPrompt is the default prompt for the LLM.
const ListPairsToolPrompt = `List the current trading pairs`

// ListPairsTool lists active trading pairs.
type ListPairsTool struct {
	ctx *roottools.Context
}

// NewListPairsTool creates a list pairs tool.
func NewListPairsTool(ctx *roottools.Context) *ListPairsTool {
	return &ListPairsTool{ctx: ctx}
}

func (t *ListPairsTool) Name() string        { return "list_current_pairs" }
func (t *ListPairsTool) Category() string    { return "pairs" }
func (t *ListPairsTool) Schema() interface{} { return &core.NoArgs{} }
func (t *ListPairsTool) Description() string { return ListPairsToolDescription }

func (t *ListPairsTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), ListPairsToolPrompt)
}

func (t *ListPairsTool) Execute(ctx context.Context, args interface{}) (string, error) {
	pairs := t.ctx.State.GetTradingPairs()
	if len(pairs) == 0 {
		return "No active trading pairs. Use 'add_pair' to add pairs to trade.", nil
	}

	summary := fmt.Sprintf("Active trading pairs (%d):\n", len(pairs))
	for _, pair := range pairs {
		summary += fmt.Sprintf("  %s\n", pair)
	}

	return summary, nil
}


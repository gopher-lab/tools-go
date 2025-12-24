package tools

import (
	"context"
	"fmt"
	"log"

	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// WaitToolDescription is the short description for UI display.
const WaitToolDescription = "Wait for better market conditions without taking any action"

// WaitToolPrompt is the default prompt for the LLM.
const WaitToolPrompt = `Wait and observe the market without trading. Use this when:
- Market conditions are unclear or consolidating
- No high-conviction setup is present
- Risk/reward is unfavorable
- Volume is too low
- It's better to preserve capital than force a trade`

// WaitTool represents the decision to not trade.
type WaitTool struct {
	ctx *roottools.Context
}

// WaitArgs defines wait tool arguments.
type WaitArgs struct {
	Pair   string `json:"pair" required:"true" description:"The trading pair being analyzed (e.g., BINANCE:BTCUSDT.P)"`
	Reason string `json:"reason" description:"Why we're waiting for better market conditions"`
}

// NewWaitTool creates a wait tool.
func NewWaitTool(ctx *roottools.Context) *WaitTool {
	return &WaitTool{ctx: ctx}
}

func (t *WaitTool) Name() string        { return "wait" }
func (t *WaitTool) Category() string    { return "strategy" }
func (t *WaitTool) Schema() interface{} { return &WaitArgs{} }
func (t *WaitTool) Description() string { return WaitToolDescription }

func (t *WaitTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), WaitToolPrompt)
}

func (t *WaitTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a WaitArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Use current pair from context if LLM didn't provide one
	pair := a.Pair
	if pair == "" {
		pair = roottools.PairFromContext(ctx)
	}

	// Build details message
	var details string
	if pair != "" {
		details = fmt.Sprintf("Waiting for better market conditions on %s", pair)
	} else {
		details = "Waiting for better market conditions"
	}

	// Record the wait decision
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	helpers.RecordNonTradeAction(t.ctx.State, walletValue, "wait", pair, details, a.Reason)

	// Save state and broadcast
	if err := helpers.SaveStateAndBroadcast(t.ctx.State, t.ctx.Persistence, t.ctx.OnStateUpdate); err != nil {
		agentName := ""
		if t.ctx.Config != nil {
			agentName = t.ctx.Config.GetName()
		}
		log.Printf("[%s] Warning: failed to save/broadcast wait decision: %v\n", agentName, err)
	}

	if pair != "" {
		return fmt.Sprintf("✓ Waiting on %s", pair), nil
	}
	return "✓ Waiting for better market conditions", nil
}


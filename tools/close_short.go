package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// CloseShortToolDescription is the short description for UI display.
const CloseShortToolDescription = "Close leveraged short position and realize profit/loss"

// CloseShortToolPrompt is the default prompt for the LLM.
const CloseShortToolPrompt = `Close an existing SHORT perpetual position. Returns margin and realizes P&L. Specify the amount to close (partial or full position). Records completed trade when position fully closed.`

// CloseShortTool closes short perpetual positions.
type CloseShortTool struct {
	ctx *roottools.Context
}

// CloseShortArgs defines close short tool arguments.
type CloseShortArgs struct {
	Pair      string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Amount    float64 `json:"amount"`
	Price     float64 `json:"price"`
	Reasoning string  `json:"reasoning,omitempty"`
}

// NewCloseShortTool creates a close short tool.
func NewCloseShortTool(ctx *roottools.Context) *CloseShortTool {
	return &CloseShortTool{ctx: ctx}
}

func (t *CloseShortTool) Name() string        { return "close_short" }
func (t *CloseShortTool) Category() string    { return "perps" }
func (t *CloseShortTool) Schema() interface{} { return &CloseShortArgs{} }
func (t *CloseShortTool) Description() string { return CloseShortToolDescription }

func (t *CloseShortTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), CloseShortToolPrompt)
}

func (t *CloseShortTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a CloseShortArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Validate inputs
	if err := helpers.ValidatePrice(a.Price); err != nil {
		return "", err
	}
	if err := helpers.ValidateSize(a.Amount); err != nil {
		return "", err
	}

	// Place close order
	orderID, err := helpers.CloseShort(ctx, t.ctx.Wallet, a.Pair, a.Amount, a.Price)
	if err != nil {
		return "", err
	}

	// Sync wallet to state
	helpers.SyncWalletToState(t.ctx.Wallet, t.ctx.State)

	// Record trade action
	details := helpers.FormatOrderDetails("Close Short", a.Amount, a.Pair, a.Price, orderID)
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	agentName := ""
	if t.ctx.Config != nil {
		agentName = t.ctx.Config.GetName()
	}
	helpers.RecordTradeAction(ctx, t.ctx.State, t.ctx.Persistence, agentName, walletValue, "close_short", a.Pair, details, a.Reasoning)

	// Post-trade bookkeeping
	helpers.AfterPositionClosed(ctx, helpers.AfterCloseParams{
		Wallet:           t.ctx.Wallet,
		State:            t.ctx.State,
		Config:           t.ctx.Config,
		Persistence:      t.ctx.Persistence,
		Pair:             a.Pair,
		CloseAmount:      a.Amount,
		OnPositionClosed: t.ctx.OnPositionClosed,
		OnStateUpdate:    t.ctx.OnStateUpdate,
	})

	return fmt.Sprintf("Short position closed: %s", orderID), nil
}


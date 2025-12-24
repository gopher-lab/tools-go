package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// CloseLongToolDescription is the short description for UI display.
const CloseLongToolDescription = "Close leveraged long position and realize profit/loss"

// CloseLongToolPrompt is the default prompt for the LLM.
const CloseLongToolPrompt = `Close an existing LONG perpetual position. Returns margin and realizes P&L. Specify the amount to close (partial or full position). Records completed trade when position fully closed.`

// CloseLongTool closes long perpetual positions.
type CloseLongTool struct {
	ctx *roottools.Context
}

// CloseLongArgs defines close long tool arguments.
type CloseLongArgs struct {
	Pair      string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Amount    float64 `json:"amount"`
	Price     float64 `json:"price"`
	Reasoning string  `json:"reasoning,omitempty"`
}

// NewCloseLongTool creates a close long tool.
func NewCloseLongTool(ctx *roottools.Context) *CloseLongTool {
	return &CloseLongTool{ctx: ctx}
}

func (t *CloseLongTool) Name() string        { return "close_long" }
func (t *CloseLongTool) Category() string    { return "perps" }
func (t *CloseLongTool) Schema() interface{} { return &CloseLongArgs{} }
func (t *CloseLongTool) Description() string { return CloseLongToolDescription }

func (t *CloseLongTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), CloseLongToolPrompt)
}

func (t *CloseLongTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a CloseLongArgs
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
	orderID, err := helpers.CloseLong(ctx, t.ctx.Wallet, a.Pair, a.Amount, a.Price)
	if err != nil {
		return "", err
	}

	// Sync wallet to state
	helpers.SyncWalletToState(t.ctx.Wallet, t.ctx.State)

	// Record trade action
	details := helpers.FormatOrderDetails("Close Long", a.Amount, a.Pair, a.Price, orderID)
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	agentName := ""
	if t.ctx.Config != nil {
		agentName = t.ctx.Config.GetName()
	}
	helpers.RecordTradeAction(ctx, t.ctx.State, t.ctx.Persistence, agentName, walletValue, "close_long", a.Pair, details, a.Reasoning)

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

	return fmt.Sprintf("Long position closed: %s", orderID), nil
}


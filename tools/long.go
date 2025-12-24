package tools

import (
	"context"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// LongToolDescription is the short description for UI display.
const LongToolDescription = "Open leveraged long position on perpetual (bet on price increase)"

// LongToolPrompt is the default prompt for the LLM.
const LongToolPrompt = `Open a leveraged LONG position on perpetual contracts. Cannot be used if you already have a LONG - will reject with error. Use risk_percent for auto-sizing (recommended). Set stop_loss and exit_price for risk management. Positions use leverage from agent config.`

// LongTool executes leveraged long orders on perpetuals.
type LongTool struct {
	ctx *roottools.Context
}

// LongArgs defines long tool arguments.
type LongArgs struct {
	Pair        string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount,omitempty"`
	RiskPercent float64 `json:"risk_percent,omitempty"`
	Reasoning   string  `json:"reasoning,omitempty"`
	StopLoss    float64 `json:"stop_loss,omitempty"`
	ExitPrice   float64 `json:"exit_price,omitempty"`
}

// NewLongTool creates a long tool.
func NewLongTool(ctx *roottools.Context) *LongTool {
	return &LongTool{ctx: ctx}
}

func (t *LongTool) Name() string        { return "long" }
func (t *LongTool) Category() string    { return "perps" }
func (t *LongTool) Schema() interface{} { return &LongArgs{} }
func (t *LongTool) Description() string { return LongToolDescription }

func (t *LongTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), LongToolPrompt)
}

func (t *LongTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a LongArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Validate
	if err := helpers.ValidateNoLongPosition(t.ctx.Wallet, a.Pair); err != nil {
		return "", err
	}
	if err := helpers.ValidatePrice(a.Price); err != nil {
		return "", err
	}

	// Calculate position size
	amount, err := helpers.CalculatePositionSize(
		t.ctx.Wallet,
		t.ctx.Config,
		a.Price,
		a.RiskPercent,
		a.Amount,
		a.StopLoss,
		"long",
	)
	if err != nil {
		return "", err
	}
	if err := helpers.ValidateSize(amount); err != nil {
		return "", err
	}

	// Place order
	orderID, err := helpers.OpenLong(ctx, t.ctx.Wallet, a.Pair, amount, a.Price, a.StopLoss, a.ExitPrice)
	if err != nil {
		return "", err
	}

	// Sync wallet to state
	helpers.SyncWalletToState(t.ctx.Wallet, t.ctx.State)

	// Record trade action
	details := helpers.FormatOrderDetailsWithTPSL("Long", amount, a.Pair, a.Price, orderID, a.StopLoss, a.ExitPrice)
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	agentName := ""
	if t.ctx.Config != nil {
		agentName = t.ctx.Config.GetName()
	}
	actionID, _ := helpers.RecordTradeAction(ctx, t.ctx.State, t.ctx.Persistence, agentName, walletValue, "long", a.Pair, details, a.Reasoning)

	// Post-trade bookkeeping
	helpers.AfterPositionOpened(ctx, helpers.AfterOpenParams{
		Wallet:           t.ctx.Wallet,
		State:            t.ctx.State,
		Config:           t.ctx.Config,
		Persistence:      t.ctx.Persistence,
		Pair:             a.Pair,
		Side:             core.SideLong.String(),
		ActionID:         actionID,
		OrderID:          orderID,
		StopLoss:         a.StopLoss,
		TakeProfit:       a.ExitPrice,
		OnPositionOpened: t.ctx.OnPositionOpened,
		OnStateUpdate:    t.ctx.OnStateUpdate,
	})

	return helpers.FormatTradeResponse(core.SideLong, orderID, a.StopLoss, a.ExitPrice), nil
}


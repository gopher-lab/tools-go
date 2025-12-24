package tools

import (
	"context"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// ShortToolDescription is the short description for UI display.
const ShortToolDescription = "Open leveraged short position on perpetual (bet on price decrease)"

// ShortToolPrompt is the default prompt for the LLM.
const ShortToolPrompt = `Open a leveraged SHORT position on perpetual contracts. Cannot be used if you already have a SHORT - will reject with error. Use risk_percent for auto-sizing (recommended). Set stop_loss and exit_price for risk management. Positions use leverage from agent config.`

// ShortTool executes leveraged short orders on perpetuals.
type ShortTool struct {
	ctx *roottools.Context
}

// ShortArgs defines short tool arguments.
type ShortArgs struct {
	Pair        string  `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount,omitempty"`
	RiskPercent float64 `json:"risk_percent,omitempty"`
	Reasoning   string  `json:"reasoning,omitempty"`
	StopLoss    float64 `json:"stop_loss,omitempty"`
	ExitPrice   float64 `json:"exit_price,omitempty"`
}

// NewShortTool creates a short tool.
func NewShortTool(ctx *roottools.Context) *ShortTool {
	return &ShortTool{ctx: ctx}
}

func (t *ShortTool) Name() string        { return "short" }
func (t *ShortTool) Category() string    { return "perps" }
func (t *ShortTool) Schema() interface{} { return &ShortArgs{} }
func (t *ShortTool) Description() string { return ShortToolDescription }

func (t *ShortTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), ShortToolPrompt)
}

func (t *ShortTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a ShortArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Validate
	if err := helpers.ValidateNoShortPosition(t.ctx.Wallet, a.Pair); err != nil {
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
		"short",
	)
	if err != nil {
		return "", err
	}
	if err := helpers.ValidateSize(amount); err != nil {
		return "", err
	}

	// Place order
	orderID, err := helpers.OpenShort(ctx, t.ctx.Wallet, a.Pair, amount, a.Price, a.StopLoss, a.ExitPrice)
	if err != nil {
		return "", err
	}

	// Sync wallet to state
	helpers.SyncWalletToState(t.ctx.Wallet, t.ctx.State)

	// Record trade action
	details := helpers.FormatOrderDetailsWithTPSL("Short", amount, a.Pair, a.Price, orderID, a.StopLoss, a.ExitPrice)
	walletValue := helpers.GetWalletValueUSD(t.ctx.State)
	agentName := ""
	if t.ctx.Config != nil {
		agentName = t.ctx.Config.GetName()
	}
	actionID, _ := helpers.RecordTradeAction(ctx, t.ctx.State, t.ctx.Persistence, agentName, walletValue, "short", a.Pair, details, a.Reasoning)

	// Post-trade bookkeeping
	helpers.AfterPositionOpened(ctx, helpers.AfterOpenParams{
		Wallet:           t.ctx.Wallet,
		State:            t.ctx.State,
		Config:           t.ctx.Config,
		Persistence:      t.ctx.Persistence,
		Pair:             a.Pair,
		Side:             core.SideShort.String(),
		ActionID:         actionID,
		OrderID:          orderID,
		StopLoss:         a.StopLoss,
		TakeProfit:       a.ExitPrice,
		OnPositionOpened: t.ctx.OnPositionOpened,
		OnStateUpdate:    t.ctx.OnStateUpdate,
	})

	return helpers.FormatTradeResponse(core.SideShort, orderID, a.StopLoss, a.ExitPrice), nil
}


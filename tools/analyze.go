package tools

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/core"
	"github.com/gopher-lab/tools-go/helpers"

	roottools "github.com/gopher-lab/tools-go"
)

// AnalyzeToolDescription is the short description for UI display.
const AnalyzeToolDescription = "Analyze market conditions and technical indicators for a trading pair"

// AnalyzeToolPrompt is the default prompt for the LLM.
const AnalyzeToolPrompt = `Analyze the market for a SINGLE pair`

// AnalyzeTool provides market analysis and data retrieval.
type AnalyzeTool struct {
	ctx *roottools.Context

	// GetIndicatorSummary is an optional callback to get technical indicator summary.
	// If not provided, indicator analysis will be skipped.
	GetIndicatorSummary func(pair string, intervals []string, marketClient core.MarketDataProvider, config core.Config) (string, error)

	// GetLatestCandles is an optional callback to get formatted candle data.
	// If not provided, candle data will be skipped.
	GetLatestCandles func(pair string, intervals []string, marketClient core.MarketDataProvider, config core.Config) (string, error)
}

// AnalyzeArgs defines analyze tool arguments.
type AnalyzeArgs struct {
	Pair string `json:"pair" required:"true" description:"The trading pair (e.g., BINANCE:BTCUSDT.P)"`
}

// NewAnalyzeTool creates an analyze tool.
func NewAnalyzeTool(ctx *roottools.Context) *AnalyzeTool {
	return &AnalyzeTool{ctx: ctx}
}

// WithIndicatorSummary sets the indicator summary callback.
func (t *AnalyzeTool) WithIndicatorSummary(fn func(pair string, intervals []string, marketClient core.MarketDataProvider, config core.Config) (string, error)) *AnalyzeTool {
	t.GetIndicatorSummary = fn
	return t
}

// WithLatestCandles sets the candle data callback.
func (t *AnalyzeTool) WithLatestCandles(fn func(pair string, intervals []string, marketClient core.MarketDataProvider, config core.Config) (string, error)) *AnalyzeTool {
	t.GetLatestCandles = fn
	return t
}

func (t *AnalyzeTool) Name() string        { return "analyze_market" }
func (t *AnalyzeTool) Category() string    { return "analysis" }
func (t *AnalyzeTool) Schema() interface{} { return &AnalyzeArgs{} }
func (t *AnalyzeTool) Description() string { return AnalyzeToolDescription }

func (t *AnalyzeTool) Prompt() string {
	return helpers.GetPrompt(t.ctx.Config, t.Name(), AnalyzeToolPrompt)
}

func (t *AnalyzeTool) Execute(ctx context.Context, args interface{}) (string, error) {
	// Parse arguments
	var a AnalyzeArgs
	if err := helpers.ParseArgsWithDirect(args, &a); err != nil {
		return "", err
	}

	// Get position info
	positionInfo := t.getPositionInfo(a.Pair)

	// Get wallet balance
	balance, err := t.ctx.Wallet.GetBalance("USDC")
	if err != nil {
		return "", fmt.Errorf("failed to get wallet balance: %w", err)
	}
	walletBalanceInfo := fmt.Sprintf("Wallet Balance: $%.2f USDC", balance)

	// Get pair summary (candles + indicators)
	pairSummary, err := t.analyzePairSummary(a.Pair)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Position: %s\n%s\nPair Summary: %s",
		positionInfo, walletBalanceInfo, pairSummary), nil
}

// getPositionInfo returns formatted position information.
func (t *AnalyzeTool) getPositionInfo(pair string) string {
	pos, ok := helpers.GetPositionFromWallet(t.ctx.Wallet, pair)
	if !ok {
		return fmt.Sprintf("Position: NONE %s", pair)
	}

	return fmt.Sprintf("Position: %s %s @ %.2f (PnL: %.2f%%)",
		pos.Side, pair, pos.EntryPrice, pos.UnrealizedPnL)
}

// analyzePairSummary returns market analysis for a pair.
func (t *AnalyzeTool) analyzePairSummary(pair string) (string, error) {
	summary := "Market analysis for " + pair + ":\n"

	intervals := helpers.GetIntervals(t.ctx.Config)

	// Get indicator summary if callback is provided
	if t.GetIndicatorSummary != nil {
		indicatorSummary, err := t.GetIndicatorSummary(pair, intervals, t.ctx.MarketClient, t.ctx.Config)
		if err != nil {
			summary += fmt.Sprintf("Indicator analysis: Error - %v\n", err)
		} else {
			summary += fmt.Sprintf("Indicator summary:\n%s\n", indicatorSummary)
		}
	}

	// Get latest candles if callback is provided
	if t.GetLatestCandles != nil {
		latestCandles, err := t.GetLatestCandles(pair, intervals, t.ctx.MarketClient, t.ctx.Config)
		if err != nil {
			summary += fmt.Sprintf("Candle data: Error - %v\n", err)
		} else {
			summary += fmt.Sprintf("Latest candles:\n%s\n", latestCandles)
		}
	}

	// If no callbacks provided, return basic message
	if t.GetIndicatorSummary == nil && t.GetLatestCandles == nil {
		summary += "No market data providers configured. Set GetIndicatorSummary and/or GetLatestCandles callbacks."
	}

	return summary, nil
}


package tools

import (
	roottools "github.com/gopher-lab/tools-go"
)

// DefaultTools returns all standard trading tools.
// Use this as the factory function for NewRegistryWithTools.
func DefaultTools(ctx *roottools.Context) []roottools.Tool {
	return []roottools.Tool{
		// 1. Analysis (Start with market understanding)
		NewAnalyzeTool(ctx),

		// 2. Pair Management (Setup trading universe)
		NewAddPairTool(ctx),
		NewListPairsTool(ctx),
		NewRemovePairTool(ctx),

		// 3. Perpetual Trading (Leveraged positions)
		NewLongTool(ctx),
		NewCloseLongTool(ctx),
		NewShortTool(ctx),
		NewCloseShortTool(ctx),

		// 4. Risk Management (Position protection)
		NewAdjustStopLossTool(ctx),

		// 5. Strategy Management (Planning & patience)
		NewWaitTool(ctx),
	}
}

// NewDefaultRegistry creates a registry with all standard tools.
func NewDefaultRegistry(ctx *roottools.Context) *roottools.Registry {
	return roottools.NewRegistryWithTools(ctx, DefaultTools)
}


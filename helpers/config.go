package helpers

import (
	"github.com/gopher-lab/tools-go/core"
)

// Default values for agent configuration.
// These are used when config values are zero/empty.
const (
	DefaultLeverage       = 10.0  // 10x leverage
	DefaultMaxMarginUsage = 50.0  // 50% of balance as margin
	DefaultRiskPerTrade   = 5.0   // 5% risk per trade
	DefaultTimeWindow     = "14d" // 14 days of historical data
	DefaultStopPercent    = 5.0   // 5% stop loss distance
	DefaultTargetRR       = 3.0   // 3:1 risk/reward target
)

// GetEffectiveLeverage returns the configured leverage or default (10x).
func GetEffectiveLeverage(config core.Config) float64 {
	if config == nil {
		return DefaultLeverage
	}
	leverage := config.GetMaxLeverage()
	if leverage == 0 {
		return DefaultLeverage
	}
	return leverage
}

// GetEffectiveMaxMargin returns the configured max margin usage or default (50%).
func GetEffectiveMaxMargin(config core.Config) float64 {
	if config == nil {
		return DefaultMaxMarginUsage
	}
	maxMargin := config.GetMaxMarginUsage()
	if maxMargin == 0 {
		return DefaultMaxMarginUsage
	}
	return maxMargin
}

// GetEffectiveRiskPerTrade returns the risk % to use for a trade.
//
// Fallback chain: argsRisk → config.RiskPerTrade → default (5%)
func GetEffectiveRiskPerTrade(argsRisk float64, config core.Config) float64 {
	// First priority: args-provided risk
	if argsRisk > 0 {
		return argsRisk
	}

	// Second priority: config-level risk
	if config != nil {
		configRisk := config.GetRiskPerTrade()
		if configRisk > 0 {
			return configRisk
		}
	}

	// Default fallback
	return DefaultRiskPerTrade
}

// GetTimeWindow returns the configured time window or default ("14d").
func GetTimeWindow(config core.Config) string {
	if config == nil {
		return DefaultTimeWindow
	}
	window := config.GetTimeWindow()
	if window == "" {
		return DefaultTimeWindow
	}
	return window
}

// GetDefaultStopPercent returns the configured default stop % or default (5%).
func GetDefaultStopPercent(config core.Config) float64 {
	if config == nil {
		return DefaultStopPercent
	}
	stopPct := config.GetDefaultStopPercent()
	if stopPct == 0 {
		return DefaultStopPercent
	}
	return stopPct
}

// GetDefaultTargetRR returns the configured default R/R target or default (3.0).
func GetDefaultTargetRR(config core.Config) float64 {
	if config == nil {
		return DefaultTargetRR
	}
	targetRR := config.GetDefaultTargetRR()
	if targetRR == 0 {
		return DefaultTargetRR
	}
	return targetRR
}

// IsEquityMode returns true if the agent uses equity-based risk sizing.
//
// In equity mode, risk_percent represents the % of equity that would be lost
// if the stop loss is hit. This is true position sizing based on risk.
//
// In legacy/price mode, risk_percent represents the % of balance to allocate
// as margin, which doesn't account for stop loss distance.
//
// Defaults to true (equity mode) when RiskMode is empty or "equity".
func IsEquityMode(config core.Config) bool {
	if config == nil {
		return true // Default to equity mode
	}
	riskMode := config.GetRiskMode()
	return riskMode == "" || riskMode == "equity"
}

// AllowsManualSize returns true if the agent allows manual position sizing.
//
// When true, the LLM can specify exact position sizes via the amount parameter.
// When false, position sizes are always calculated based on risk parameters.
func AllowsManualSize(config core.Config) bool {
	if config == nil {
		return false
	}
	return config.GetAllowManualSize()
}

// GetIntervals returns the configured intervals or a sensible default.
func GetIntervals(config core.Config) []string {
	if config == nil {
		return []string{"1h"}
	}
	intervals := config.GetIntervals()
	if len(intervals) == 0 {
		return []string{"1h"} // Default to 1-hour candles
	}
	return intervals
}

// GetPrompt returns the tool prompt, checking for agent-specific override first.
func GetPrompt(config core.Config, toolName, defaultPrompt string) string {
	if config != nil {
		prompts := config.GetToolPrompts()
		if prompts != nil {
			if override, ok := prompts[toolName]; ok && override != "" {
				return override
			}
		}
	}
	return defaultPrompt
}

// HasPromptOverride returns true if the tool has a custom prompt configured.
func HasPromptOverride(config core.Config, toolName string) bool {
	if config == nil {
		return false
	}
	prompts := config.GetToolPrompts()
	if prompts == nil {
		return false
	}
	override, ok := prompts[toolName]
	return ok && override != ""
}


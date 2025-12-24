package helpers

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gopher-lab/tools-go/core"
)

// FormatPrice formats a price with appropriate precision for display.
//
// Examples:
//   - 104532.45     → "104532.45"
//   - 0.00001834    → "0.00001834"
func FormatPrice(price float64) string {
	if price == 0 {
		return "0"
	}

	absPrice := math.Abs(price)

	// For very small prices, show more decimals
	if absPrice < 0.0001 {
		return strconv.FormatFloat(price, 'f', 8, 64)
	}
	if absPrice < 0.01 {
		return strconv.FormatFloat(price, 'f', 6, 64)
	}
	if absPrice < 1 {
		return strconv.FormatFloat(price, 'f', 4, 64)
	}
	if absPrice < 100 {
		return strconv.FormatFloat(price, 'f', 4, 64)
	}

	// For larger prices, 2 decimals is sufficient
	return strconv.FormatFloat(price, 'f', 2, 64)
}

// FormatPriceCompact formats price without minimum decimal requirement.
func FormatPriceCompact(price float64) string {
	if price == 0 {
		return "0"
	}

	formatted := strconv.FormatFloat(price, 'f', -1, 64)

	// Trim unnecessary trailing zeros but keep at least 2 decimals for readability
	if strings.Contains(formatted, ".") {
		formatted = strings.TrimRight(formatted, "0")
		formatted = strings.TrimRight(formatted, ".")
	}

	return formatted
}

// FormatSize formats a position size with appropriate precision.
//
// Examples:
//   - 20000.0   → "20000"
//   - 1.234567  → "1.234567"
func FormatSize(size float64) string {
	if size == 0 {
		return "0"
	}

	// For whole numbers, don't show decimals
	if size == float64(int64(size)) {
		return strconv.FormatInt(int64(size), 10)
	}

	// For small sizes, show more precision
	if math.Abs(size) < 1 {
		return strconv.FormatFloat(size, 'f', 6, 64)
	}

	// Trim trailing zeros
	formatted := strconv.FormatFloat(size, 'f', 6, 64)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")

	return formatted
}

// FormatPnL formats PnL in dollars with sign.
//
// Examples:
//   - 500.50   → "$500.50"
//   - -250.75  → "-$250.75"
func FormatPnL(pnl float64) string {
	if pnl >= 0 {
		return fmt.Sprintf("$%s", FormatUSD(pnl))
	}
	return fmt.Sprintf("-$%s", FormatUSD(-pnl))
}

// FormatPnLPercent formats PnL as percentage with sign.
//
// Examples:
//   - 5.5     → "5.50%"
//   - -2.12   → "-2.12%"
func FormatPnLPercent(pnl float64) string {
	return fmt.Sprintf("%.2f%%", pnl)
}

// FormatUSD formats USD amounts with 2 decimal places.
func FormatUSD(amount float64) string {
	return strconv.FormatFloat(amount, 'f', 2, 64)
}

// FormatLeverage formats leverage with 1 decimal place.
func FormatLeverage(leverage float64) string {
	if leverage == float64(int64(leverage)) {
		return fmt.Sprintf("%dx", int64(leverage))
	}
	return fmt.Sprintf("%.1fx", leverage)
}

// FormatTradeDetails builds a trade details string for action logging.
//
// Examples:
//   - "Long 0.5 BINANCE:BTCUSDT.P @ 104532.45"
//   - "Long 0.5 BINANCE:BTCUSDT.P @ 104532.45, SL: 100000.00, TP: 110000.00"
func FormatTradeDetails(action string, amount float64, pair string, price, stopLoss, takeProfit float64) string {
	details := fmt.Sprintf("%s %s %s @ %s",
		action,
		FormatSize(amount),
		pair,
		FormatPrice(price),
	)

	if stopLoss > 0 {
		details += fmt.Sprintf(", SL: %s", FormatPrice(stopLoss))
	}
	if takeProfit > 0 {
		details += fmt.Sprintf(", TP: %s", FormatPrice(takeProfit))
	}

	return details
}

// FormatOrderDetails builds order details string including order ID.
//
// Examples:
//   - "Long 0.5 BINANCE:BTCUSDT.P @ 104532.45 (Order: ord_123)"
func FormatOrderDetails(action string, amount float64, pair string, price float64, orderID string) string {
	return fmt.Sprintf("%s %s %s @ %s (Order: %s)",
		action,
		FormatSize(amount),
		pair,
		FormatPrice(price),
		orderID,
	)
}

// FormatOrderDetailsWithTPSL builds order details with TP/SL included.
func FormatOrderDetailsWithTPSL(action string, amount float64, pair string, price float64, orderID string, stopLoss, takeProfit float64) string {
	details := FormatOrderDetails(action, amount, pair, price, orderID)
	if stopLoss > 0 {
		details += fmt.Sprintf(", Stop Loss: %s", FormatPrice(stopLoss))
	}
	if takeProfit > 0 {
		details += fmt.Sprintf(", Take Profit: %s", FormatPrice(takeProfit))
	}
	return details
}

// FormatTradeResponse builds a response message for opened positions.
func FormatTradeResponse(side core.Side, orderID string, stopLoss, takeProfit float64) string {
	response := fmt.Sprintf("%s position opened: %s", side.ActionVerb(), orderID)
	if stopLoss > 0 {
		response += fmt.Sprintf(" (Stop Loss set at %s)", FormatPrice(stopLoss))
	}
	if takeProfit > 0 {
		response += fmt.Sprintf(" (Take Profit set at %s)", FormatPrice(takeProfit))
	}
	return response
}

// FormatCloseResponse builds a response message for closed positions.
func FormatCloseResponse(side core.Side, orderID string) string {
	return fmt.Sprintf("%s position closed: %s", side.ActionVerb(), orderID)
}


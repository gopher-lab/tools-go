package helpers

import (
	"context"
	"fmt"

	"github.com/gopher-lab/tools-go/core"
)

// OpenLong places a leveraged long order with optional TP/SL.
//
// This wraps Wallet.PlaceBuyOrderWithTPSL with consistent error handling.
func OpenLong(
	ctx context.Context,
	w core.Wallet,
	pair string,
	amount, price, stopLoss, takeProfit float64,
) (string, error) {
	orderID, err := w.PlaceBuyOrderWithTPSL(ctx, pair, amount, price, stopLoss, takeProfit)
	if err != nil {
		return "", fmt.Errorf("failed to open long %s: %w", pair, err)
	}
	return orderID, nil
}

// OpenShort places a leveraged short order with optional TP/SL.
//
// This wraps Wallet.PlaceSellOrderWithTPSL with consistent error handling.
// Note: Short positions are opened via sell orders in perpetual markets.
func OpenShort(
	ctx context.Context,
	w core.Wallet,
	pair string,
	amount, price, stopLoss, takeProfit float64,
) (string, error) {
	orderID, err := w.PlaceSellOrderWithTPSL(ctx, pair, amount, price, stopLoss, takeProfit)
	if err != nil {
		return "", fmt.Errorf("failed to open short %s: %w", pair, err)
	}
	return orderID, nil
}

// CloseLong closes a long position via sell order.
//
// This wraps Wallet.PlaceSellOrder with consistent error handling.
// Closing a long means selling the position.
func CloseLong(
	ctx context.Context,
	w core.Wallet,
	pair string,
	amount, price float64,
) (string, error) {
	orderID, err := w.PlaceSellOrder(ctx, pair, amount, price)
	if err != nil {
		return "", fmt.Errorf("failed to close long %s: %w", pair, err)
	}
	return orderID, nil
}

// CloseShort closes a short position via buy order.
//
// This wraps Wallet.PlaceBuyOrder with consistent error handling.
// Closing a short means buying back the position.
func CloseShort(
	ctx context.Context,
	w core.Wallet,
	pair string,
	amount, price float64,
) (string, error) {
	orderID, err := w.PlaceBuyOrder(ctx, pair, amount, price)
	if err != nil {
		return "", fmt.Errorf("failed to close short %s: %w", pair, err)
	}
	return orderID, nil
}


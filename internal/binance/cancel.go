package binance

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// CancelOrder cancels one open Spot order via DELETE /api/v3/order,
// behind the same guardrails as PlaceOrder: read-only off, dry-run
// explicitly off and the symbol on the allowlist. Cancelling never
// moves money out of the account, but it is still a write, so every
// brake applies; withdrawal endpoints remain unconditionally
// blocked by guard. The request is signed and never retried.
func (c *Client) CancelOrder(ctx context.Context, symbol, orderID string) error {
	if c.cfg.ReadOnly {
		return ErrReadOnly
	}
	if c.cfg.DryRun {
		return ErrDryRun
	}
	if len(c.cfg.AllowedSymbols) == 0 {
		return fmt.Errorf("cancelar órdenes exige BINANCE_ALLOWED_SYMBOLS")
	}
	syms, err := normalizeSymbols([]string{symbol})
	if err != nil {
		return err
	}
	allowed := false
	for _, s := range c.cfg.AllowedSymbols {
		if s == syms[0] {
			allowed = true
		}
	}
	if !allowed {
		return fmt.Errorf("símbolo %s fuera de BINANCE_ALLOWED_SYMBOLS", syms[0])
	}
	id, err := strconv.ParseInt(strings.TrimSpace(orderID), 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("orderId debe ser un entero > 0")
	}
	params := url.Values{
		"symbol":  {syms[0]},
		"orderId": {strconv.FormatInt(id, 10)},
	}
	var cancelled Order
	return c.do(ctx, http.MethodDelete, "/api/v3/order", params, true, &cancelled)
}

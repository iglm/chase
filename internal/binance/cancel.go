package binance

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/efectos"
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
	// Frente B: cancelar la misma orden es el mismo paso; la
	// sonda lee su estado. Positivo autoritativo si ya no está
	// abierta; si sigue abierta tras un desenlace ambiguo, el
	// negativo no se declara absent: cuarentena manual.
	ficha := efectos.Ficha{
		ID:          "binance-cancel-" + syms[0] + "-" + strconv.FormatInt(id, 10),
		Herramienta: "binance.cancelOrder", Destino: syms[0],
		Resumen:          "cancelar orden " + strconv.FormatInt(id, 10),
		ArgsHash:         efectos.HashArgs(syms[0], strconv.FormatInt(id, 10)),
		Irreversible:     true,
		TieneSonda:       true,
		ManualConfirmado: true,
	}
	sonda := func(ctx context.Context, _ efectos.Efecto) (efectos.SondaResultado, error) {
		q := url.Values{"symbol": {syms[0]}, "orderId": {strconv.FormatInt(id, 10)}}
		var orden Order
		if err := c.do(ctx, http.MethodGet, "/api/v3/order", q, true, &orden); err != nil {
			return efectos.SondaResultado{}, err
		}
		abierta := orden.Status == "NEW" || orden.Status == "PARTIALLY_FILLED"
		return efectos.SondaResultado{
			Presente: !abierta, Autitativo: false,
			Evidencia: "GET /api/v3/order: estado " + orden.Status,
		}, nil
	}
	_, err = conEfectos(ctx, ficha, sonda, func() (string, error) {
		if err := c.do(ctx, http.MethodDelete, "/api/v3/order", params, true, &cancelled); err != nil {
			return "", err
		}
		return "orden cancelada " + cancelled.Status, nil
	})
	return err
}

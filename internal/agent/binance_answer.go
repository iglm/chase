package agent

// Binance en lenguaje natural y por nombre de herramienta (0 tokens):
//   binance_ping · estado de binance
//   binance_price BTCUSDT ETHUSDT · precio binance BTCUSDT
//   binance_balance · saldo binance
//   binance_orders BTCUSDT · órdenes binance BTCUSDT
//   binance_order_test BTCUSDT BUY MARKET 0.001
//   prueba orden binance BTCUSDT BUY LIMIT 0.001 90000
// Solo lectura por defecto; la orden real NO existe en el chat,
// solo su validación /api/v3/order/test. Retiros: nunca.

import (
	"context"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/binance"
)

func (a *Agent) binanceAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := normLow(trimmed)
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	fields := strings.Fields(trimmed)
	lowFields := strings.Fields(low)

	isBinance := strings.Contains(low, "binance")
	if !isBinance {
		return Reply{}, false
	}
	client, err := binance.FromEnvClient()
	if err != nil {
		return det("🟡 Binance no está bien configurado: " + shortErr(err) + "\nGuía: docs/BINANCE.md (testnet y solo lectura por defecto).")
	}
	ctx := context.Background()
	setupHint := "\nConfigura BINANCE_API_KEY/BINANCE_API_SECRET en tu entorno o archivo 0600 (docs/BINANCE.md). Nunca pegues la clave en el chat."

	switch {
	case strings.Contains(low, "binance_ping") || low == "estado de binance" || low == "estado binance" || low == "ping binance" || low == "binance ping":
		r, err := client.Ping(ctx)
		if err != nil {
			return det("🟡 No pude contactar Binance: " + shortErr(err))
		}
		return det(binance.FormatPing(r))

	case strings.Contains(low, "binance_balance") || strings.Contains(low, "saldo binance") || strings.Contains(low, "balance binance") || strings.Contains(low, "saldos binance"):
		r, err := client.Balance(ctx)
		if err != nil {
			return det("🟡 No pude leer saldos Binance: " + shortErr(err) + setupHint)
		}
		return det(binance.FormatBalance(client.Env(), r))

	case strings.Contains(low, "binance_orders") || strings.Contains(low, "ordenes binance") || strings.Contains(low, "órdenes binance"):
		symbol := ""
		for _, f := range fields {
			up := strings.ToUpper(strings.Trim(f, "¿?¡!.,"))
			if strings.HasSuffix(up, "USDT") && len(up) > 4 {
				symbol = up
			}
		}
		r, err := client.Orders(ctx, symbol, 10)
		if err != nil {
			return det("🟡 No pude leer órdenes Binance: " + shortErr(err) + setupHint)
		}
		return det(binance.FormatOrders(client.Env(), r))

	case strings.Contains(low, "binance_order_test") || strings.Contains(low, "prueba orden binance") || strings.Contains(low, "prueba de orden binance"):
		// Args after the trigger: SYMBOL SIDE TYPE QTY [PRICE]
		var args []string
		for i, f := range lowFields {
			if f == "binance_order_test" || (f == "binance" && i >= 2) {
				args = fields[i+1:]
				break
			}
		}
		if len(args) < 4 {
			return det("🟡 Uso: binance_order_test BTCUSDT BUY MARKET 0.001\n" +
				"o LIMIT con precio: binance_order_test BTCUSDT BUY LIMIT 0.001 90000\n" +
				"Solo valida la orden en Binance; no ejecuta dinero real. 0 tokens.")
		}
		req := binance.OrderRequest{Symbol: args[0], Side: args[1], Type: args[2], Quantity: args[3]}
		if len(args) > 4 {
			req.Price = args[4]
		}
		if err := client.OrderTest(ctx, req); err != nil {
			return det("🟡 La orden de prueba no validó: " + shortErr(err) + setupHint)
		}
		return det(fmt.Sprintf("🟡 Orden de prueba válida en Binance %s: %s %s %s %s. No se ejecutó nada; Chase en el chat no pone órdenes reales. 0 tokens.",
			client.Env(), strings.ToUpper(req.Symbol), strings.ToUpper(req.Side), strings.ToUpper(req.Type), req.Quantity))

	case strings.Contains(low, "binance_price") || strings.Contains(low, "precio binance") || strings.Contains(low, "precios binance"):
		var symbols []string
		for _, f := range fields {
			up := strings.ToUpper(strings.Trim(f, "¿?¡!.,"))
			if strings.HasSuffix(up, "USDT") && len(up) > 4 {
				symbols = append(symbols, up)
			}
		}
		if len(symbols) == 0 {
			symbols = []string{"BTCUSDT"}
		}
		ts, err := client.Price(ctx, symbols)
		if err != nil {
			return det("🟡 No pude leer precios Binance: " + shortErr(err))
		}
		return det(binance.FormatTickers(client.Env(), ts))

	case strings.Contains(low, "retiro") || strings.Contains(low, "retira") || strings.Contains(low, "withdraw"):
		return det("🟡 Retiros de Binance: nunca en Chase 🐶. El cliente bloquea esos endpoints en código, aunque tu clave tuviera permiso. Los retiros se hacen a mano en Binance.")
	}
	return Reply{}, false
}

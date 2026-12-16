package binance

import (
	"fmt"
	"strings"
	"time"
)

// ToolNames lists the deterministic Chase tools this package backs.
func ToolNames() []string {
	return []string{"binance_ping", "binance_price", "binance_balance", "binance_orders", "binance_order_test"}
}

func trimNum(s string) string {
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

// FormatPing renders binance_ping in Spanish.
func FormatPing(r PingResult) string {
	mode := "solo lectura"
	if !r.ReadOnly {
		mode = "lectura/escritura (guardarraíles activos)"
	}
	creds := "sin credenciales (solo precios públicos)"
	if r.HasCreds {
		creds = "credenciales cargadas (nunca se muestran)"
	}
	dry := ""
	if r.DryRun {
		dry = " · dry-run"
	}
	return fmt.Sprintf("🟡 Binance %s OK · latencia %d ms · desfase de reloj %+d ms · %s%s · %s · 0 tokens",
		r.Env, r.Latency.Milliseconds(), r.OffsetMS, mode, dry, creds)
}

// FormatTickers renders binance_price in Spanish.
func FormatTickers(env string, ts []Ticker) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🟡 Binance %s · precio y variación 24h · 0 tokens:", env)
	for _, t := range ts {
		fmt.Fprintf(&b, "\n- %s: %s (%s%% en 24h · máx %s · mín %s)",
			t.Symbol, trimNum(t.LastPrice), trimNum(t.PriceChangePercent), trimNum(t.HighPrice), trimNum(t.LowPrice))
	}
	return b.String()
}

// FormatBalance renders binance_balance in Spanish. Balances are
// the owner's own data, shown only in their chat.
func FormatBalance(env string, r BalanceResult) string {
	if len(r.Lines) == 0 {
		return fmt.Sprintf("🟡 Binance %s: sin saldos Spot distintos de cero · solo lectura · 0 tokens", env)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🟡 Binance %s · saldos Spot (solo lectura, 0 tokens):", env)
	for _, l := range r.Lines {
		est := "sin precio USDT"
		if l.HasEstUSDT {
			est = fmt.Sprintf("≈ %.2f USDT", l.EstUSDT)
		}
		fmt.Fprintf(&b, "\n- %s: %.8g libre + %.8g bloqueado = %.8g (%s)",
			l.Asset, l.Free, l.Locked, l.Total, est)
	}
	fmt.Fprintf(&b, "\nTotal estimado: %.2f USDT", r.TotalEstUSDT)
	if r.Partial {
		b.WriteString(" (parcial: algún activo sin par USDT)")
	}
	return b.String()
}

func formatOrder(o Order) string {
	when := ""
	if o.Time > 0 {
		when = " · " + time.UnixMilli(o.Time).Format("2006-01-02 15:04")
	}
	return fmt.Sprintf("#%d %s %s %s %s · cant %s (ejecutada %s) · precio %s%s",
		o.OrderID, o.Symbol, o.Side, o.Type, o.Status, trimNum(o.OrigQty), trimNum(o.ExecutedQty), trimNum(o.Price), when)
}

// FormatOrders renders binance_orders in Spanish.
func FormatOrders(env string, r OrdersResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🟡 Binance %s · órdenes (solo lectura, 0 tokens)", env)
	if len(r.Open) == 0 {
		b.WriteString("\nAbiertas: ninguna")
	} else {
		fmt.Fprintf(&b, "\nAbiertas (%d):", len(r.Open))
		for _, o := range r.Open {
			b.WriteString("\n- " + formatOrder(o))
		}
	}
	if len(r.History) > 0 {
		fmt.Fprintf(&b, "\nHistorial reciente (%d):", len(r.History))
		for _, o := range r.History {
			b.WriteString("\n- " + formatOrder(o))
		}
	}
	return b.String()
}

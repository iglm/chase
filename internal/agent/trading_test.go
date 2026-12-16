package agent

import (
	"strings"
	"testing"
)

func TestTradingAnswerEstadoYNoSecuestro(t *testing.T) {
	a := &Agent{}
	rep, ok := a.tradingAnswer("estado trading")
	if !ok || rep.Route != "tool" || !strings.Contains(rep.Text, "modo=paper") {
		t.Fatalf("estado trading: %+v %v", rep, ok)
	}
	if _, ok := a.tradingAnswer("cuánto es 2+2"); ok {
		t.Fatal("trading secuestró una cuenta")
	}
	if _, ok := a.tradingAnswer("qué es el trading"); ok {
		t.Fatal("trading secuestró conversación general")
	}
	sym, tf := tradingSymbolTF("analiza ETHUSDT 4h")
	if sym != "ETHUSDT" || tf != "4h" {
		t.Fatalf("symbol/tf: %s %s", sym, tf)
	}
}

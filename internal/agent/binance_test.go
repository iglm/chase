package agent

import (
	"strings"
	"testing"
)

// Superficie de chat Binance: herramientas por nombre y lenguaje
// natural a 0 tokens, retiros rechazados y cero secuestro ajeno.
// Sin red: sin credenciales el saldo falla antes de salir.
func TestBinanceChatSurface(t *testing.T) {
	t.Setenv("BINANCE_API_KEY", "")
	t.Setenv("BINANCE_API_SECRET", "")
	t.Setenv("BINANCE_ENV_FILE", "")
	t.Setenv("BINANCE_ENV", "testnet")
	a := testAgent(t, nil)

	rep, ok := a.binanceAnswer("binance_order_test")
	if !ok || rep.Route != "tool" || !strings.Contains(rep.Text, "Uso: binance_order_test") {
		t.Fatalf("uso order_test: %+v ok=%v", rep, ok)
	}
	rep, ok = a.binanceAnswer("saldo binance")
	if !ok || !strings.Contains(rep.Text, "BINANCE_API_KEY") || !strings.Contains(rep.Text, "Nunca pegues la clave") {
		t.Fatalf("saldo sin credenciales: %+v ok=%v", rep, ok)
	}
	rep, ok = a.binanceAnswer("retira 100 USDT de binance")
	if !ok || !strings.Contains(rep.Text, "nunca en Chase") {
		t.Fatalf("retiro: %+v ok=%v", rep, ok)
	}
	if _, ok := a.binanceAnswer("cuánto es 2+2"); ok {
		t.Fatal("secuestro de frase ajena")
	}
	if _, ok := a.binanceAnswer("qué es binance"); ok {
		t.Fatal("pregunta abierta secuestrada: debe ir al modelo/web")
	}
}

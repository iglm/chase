package localmodel

import "testing"

// Motor y cliente deben declarar la misma ventana: arrancar
// llama-server en 2048 con CHASE_MODEL_CONTEXT_TOKENS=8192 era el
// HTTP 400 del Qwen local en vivo.
func TestEngineContextTokensAlineado(t *testing.T) {
	t.Setenv("CHASE_MODEL_CONTEXT_TOKENS", "8192")
	if got := engineContextTokens(); got != 8192 {
		t.Fatalf("declarado 8192 -> motor %d", got)
	}
	t.Setenv("CHASE_MODEL_CONTEXT_TOKENS", "99999")
	if got := engineContextTokens(); got != 8192 {
		t.Fatalf("tope probado: %d", got)
	}
	t.Setenv("CHASE_MODEL_CONTEXT_TOKENS", "")
	t.Setenv("CHASE_CONTEXT_TOKENS", "")
	if got := engineContextTokens(); got != 2048 {
		t.Fatalf("sin declarar -> piso 2048, dio %d", got)
	}
}

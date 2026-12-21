package model

import (
	"errors"
	"testing"
)

// HTTP 400 vivo del Qwen2.5 1.5B local (2026-12-20): llama.cpp
// redacta el overflow como «exceeds the available context size»;
// sin reconocerlo no había reintento por mitades y respondía el
// respaldo.
func TestOverflowLlamaCppReconocido(t *testing.T) {
	err := errors.New(`model API 400: {"error":{"code":400,"message":"request (3210 tokens) exceeds the available context size (2048 tokens)","type":"exceed_context_size_error","n_ctx":2048}}`)
	if !isContextOverflow(err) {
		t.Fatal("el 400 real de llama.cpp debe ser overflow de contexto")
	}
}

// Turno fuerte sobre motor local sigue tiny: frontier lo dejaba
// sin recorte de ventana ni tope de salida.
func TestPerfilLocalMandaSobreStrong(t *testing.T) {
	c := &Client{Provider: "llamacpp", BaseURL: "http://127.0.0.1:8080/v1", Cheap: "qwen2.5-1.5b-instruct"}
	if got := c.ProfileFor(true); got != ProfileTiny {
		t.Fatalf("ProfileFor(strong) local = %s, quiero tiny", got)
	}
}

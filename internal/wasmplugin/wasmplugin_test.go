package wasmplugin

import (
	"context"
	"testing"
	"time"
)

// Módulo WASM mínimo: exporta run() -> i32 42.
var modulo42 = []byte{
	0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
	0x01, 0x05, 0x01, 0x60, 0x00, 0x01, 0x7f,
	0x03, 0x02, 0x01, 0x00,
	0x07, 0x07, 0x01, 0x03, 'r', 'u', 'n', 0x00, 0x00,
	0x0a, 0x06, 0x01, 0x04, 0x00, 0x41, 0x2a, 0x0b,
}

func TestEjecutarSandbox(t *testing.T) {
	valor, err := Ejecutar(context.Background(), modulo42, "run", 5*time.Second)
	if err != nil || valor != 42 {
		t.Fatalf("valor=%d err=%v", valor, err)
	}
	if _, err := Ejecutar(context.Background(), []byte{1, 2, 3}, "run", time.Second); err == nil {
		t.Fatal("módulo inválido debió rechazarse")
	}
}

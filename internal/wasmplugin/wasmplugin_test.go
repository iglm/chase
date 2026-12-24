package wasmplugin

import (
	"context"
	"runtime"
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

// Módulo que exporta run() en bucle infinito: loop { br 0 }.
var moduloBucle = []byte{
	0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
	0x01, 0x04, 0x01, 0x60, 0x00, 0x00,
	0x03, 0x02, 0x01, 0x00,
	0x07, 0x07, 0x01, 0x03, 'r', 'u', 'n', 0x00, 0x00,
	0x0a, 0x09, 0x01, 0x07, 0x00, 0x03, 0x40, 0x0c, 0x00, 0x0b, 0x0b,
}

// A3 (auditoría Gemini 2026-12-23, M-393): el timeout no solo
// responde, también mata la goroutine del plugin en bucle.
func TestEjecutarBucleInfinitoSeCancela(t *testing.T) {
	antes := runtime.NumGoroutine()
	inicio := time.Now()
	if _, err := Ejecutar(context.Background(), moduloBucle, "run", 300*time.Millisecond); err == nil {
		t.Fatal("bucle infinito debe cortarse por límite de tiempo")
	}
	if time.Since(inicio) > 5*time.Second {
		t.Fatalf("el corte tardó demasiado: %s", time.Since(inicio))
	}
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		if runtime.NumGoroutine() <= antes+1 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("la goroutine del plugin sigue viva tras el timeout: antes=%d ahora=%d", antes, runtime.NumGoroutine())
}

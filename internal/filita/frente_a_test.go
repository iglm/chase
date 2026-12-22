package filita

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Frente A (2026-12-21): el Plazo ya no es un campo muerto. Una
// misión que lo ignora cierra Cancelada declarada, su resultado
// tardío se descarta sin doble entrega y el huérfano queda
// contado hasta que sale de verdad.
func TestPlazoCierraDeclaradoYDescartaTardio(t *testing.T) {
	c := Nueva()
	c.Plazo = 60 * time.Millisecond
	release := make(chan struct{})
	m, _ := c.Encolar("doc", "tarea", []byte("contenido"))
	start := time.Now()
	c.DrenarContext(context.Background(), func(ctx context.Context, m *Mision) (string, error) {
		<-release // ignora la cancelación a propósito
		return "tarde", nil
	})
	if time.Since(start) > 2*time.Second {
		t.Fatal("Drenar se colgó pese al Plazo")
	}
	got, ok := c.Buscar(m.ID)
	if !ok || got.Estado != Cancelada || got.Resultado != "" || !strings.Contains(got.Motivo, "plazo") {
		t.Fatalf("cierre no declarado: %+v", got)
	}
	if c.Huerfanos() != 1 {
		t.Fatalf("huérfano no contado: %d", c.Huerfanos())
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for c.Huerfanos() != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if c.Huerfanos() != 0 {
		t.Fatal("el huérfano no salió tras soltarlo")
	}
	got, _ = c.Buscar(m.ID)
	if got.Estado != Cancelada || got.Resultado != "" {
		t.Fatalf("el resultado tardío pisó el cierre: %+v", got)
	}
}

// Contexto del turno ya cancelado: la misión ni siquiera ejecuta
// (tras el cierre declarado no se llama modelo ni herramienta).
func TestContextoCanceladoNoEjecuta(t *testing.T) {
	c := Nueva()
	ejecutada := false
	m, _ := c.Encolar("doc", "tarea", []byte("x"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.DrenarContext(ctx, func(ctx context.Context, m *Mision) (string, error) {
		ejecutada = true
		return "no debió", nil
	})
	if ejecutada {
		t.Fatal("ejecutó tras el cierre declarado")
	}
	got, _ := c.Buscar(m.ID)
	if got.Estado != Cancelada {
		t.Fatalf("debió cerrar cancelada: %+v", got)
	}
}

// Cota dura de huérfanos: al llegar, Drenar deja de arrancar
// misiones nuevas (quedan Pendiente, declaradas en Resumen) en
// vez de apilar huérfanos sin cota.
func TestCotaDuraDeHuerfanos(t *testing.T) {
	c := Nueva()
	c.Plazo = 30 * time.Millisecond
	release := make(chan struct{})
	defer close(release)
	for i := 0; i < maxHuerfanos+2; i++ {
		c.Encolar("doc", "tarea", []byte{byte(i)})
	}
	c.DrenarContext(context.Background(), func(ctx context.Context, m *Mision) (string, error) {
		<-release
		return "tarde", nil
	})
	if c.Huerfanos() != maxHuerfanos {
		t.Fatalf("huérfanos=%d, cota=%d", c.Huerfanos(), maxHuerfanos)
	}
	if !strings.Contains(c.Resumen(), "pendientes 2") || !strings.Contains(c.Resumen(), "huérfanos") {
		t.Fatalf("resumen no declara pendientes/huérfanos: %s", c.Resumen())
	}
}

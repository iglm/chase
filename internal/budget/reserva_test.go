package budget

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestReserveCommitIdempotent(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 1000, Calls: 2})
	if err := l.Reserve("a", ReservaCost{Tokens: 400, Calls: 1}); err != nil {
		t.Fatal(err)
	}
	if err := l.Reserve("a", ReservaCost{Tokens: 400, Calls: 1}); err != nil {
		t.Fatal("reserva repetida debe ser idempotente:", err)
	}
	if err := l.Commit("a", ReservaCost{Tokens: 350, Calls: 1}); err != nil {
		t.Fatal(err)
	}
	if err := l.Commit("a", ReservaCost{Tokens: 350, Calls: 1}); err != nil {
		t.Fatal(err)
	}
	spent, reserved, remaining := l.Snapshot()
	if spent.Tokens != 350 || reserved.Tokens != 0 || remaining.Tokens != 650 {
		t.Fatalf("spent=%+v reserved=%+v remaining=%+v", spent, reserved, remaining)
	}
}

func TestFailClosed(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 100})
	if err := l.Reserve("x", ReservaCost{Tokens: 101}); !errors.Is(err, ErrReservaExceeded) {
		t.Fatalf("esperaba ErrReservaExceeded, got %v", err)
	}
	// La reserva fallida no aparta nada: una que sí cabe debe entrar.
	if err := l.Reserve("y", ReservaCost{Tokens: 100}); err != nil {
		t.Fatal(err)
	}
	if err := l.Reserve("z", ReservaCost{Tokens: 1}); !errors.Is(err, ErrReservaExceeded) {
		t.Fatalf("con todo reservado debe fallar cerrado, got %v", err)
	}
}

func TestReleaseOnCancelAndRun(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 500, Time: time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := l.Run(ctx, "r1", ReservaCost{Tokens: 100}, func(ctx context.Context) (ReservaCost, error) {
		return ReservaCost{}, ctx.Err()
	})
	if err == nil {
		t.Fatal("debió devolver error de contexto")
	}
	spent, reserved, _ := l.Snapshot()
	if spent.Tokens != 0 || reserved.Tokens != 0 {
		t.Fatalf("cancelación no debe cobrar ni dejar reserva: %+v %+v", spent, reserved)
	}
	// Release tras Commit no deshace el cobro.
	_ = l.Reserve("r2", ReservaCost{Tokens: 10})
	_ = l.Commit("r2", ReservaCost{Tokens: 10})
	l.Release("r2")
	spent, _, _ = l.Snapshot()
	if spent.Tokens != 10 {
		t.Fatalf("Release post-commit alteró el gasto: %+v", spent)
	}
}

func TestCacheHashVersion(t *testing.T) {
	c := NewReservaCache()
	c.Put([]byte("pregunta"), "v1", []byte("respuesta"))
	if v, ok := c.Get([]byte("pregunta"), "v1"); !ok || string(v) != "respuesta" {
		t.Fatal("caché debió acertar")
	}
	if _, ok := c.Get([]byte("pregunta"), "v2"); ok {
		t.Fatal("otra versión no debe servir la entrada vieja")
	}
	if _, ok := c.Get([]byte("otra"), "v1"); ok {
		t.Fatal("otra entrada no debe acertar")
	}
	c.InvalidateVersion("v1")
	if _, ok := c.Get([]byte("pregunta"), "v1"); ok {
		t.Fatal("invalidación por versión falló")
	}
}

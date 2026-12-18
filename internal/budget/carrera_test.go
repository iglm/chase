package budget

// Tests de carrera del frente P2: 50 goroutines sobre Reserve /
// Commit / Release con el mismo id y con ids distintos, tope exacto
// que las reservas nunca superan, doble commit que no cobra doble y
// cancelación que cuadra. Deben correr con -race.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sync"
	"testing"
)

const goroutines = 50

// enParalelo lanza n goroutines tras una barrera común para que la
// contienda sea real, y recoge sus errores.
func enParalelo(n int, fn func(i int) error) []error {
	start := make(chan struct{})
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = fn(i)
		}(i)
	}
	close(start)
	wg.Wait()
	return errs
}

func TestCarreraMismoIDReservaCommitRelease(t *testing.T) {
	l, err := NewReserva(ReservaCost{Tokens: 1000, Calls: 10})
	if err != nil {
		t.Fatal(err)
	}
	est := ReservaCost{Tokens: 400, Calls: 1}
	// 50 reservas del mismo id: idempotente, aparta una sola vez.
	for i, err := range enParalelo(goroutines, func(int) error {
		return l.Reserve("turno-x", est)
	}) {
		if err != nil {
			t.Fatalf("reserva %d del mismo id debió ser idempotente: %v", i, err)
		}
	}
	if _, reserved, _ := l.Snapshot(); reserved != est {
		t.Fatalf("reserved=%+v, esperaba una sola reserva %+v", reserved, est)
	}
	// 50 commits del mismo id y costo: cobra una sola vez.
	actual := ReservaCost{Tokens: 350, Calls: 1}
	for i, err := range enParalelo(goroutines, func(int) error {
		return l.Commit("turno-x", actual)
	}) {
		if err != nil {
			t.Fatalf("commit %d repetido debió ser idempotente: %v", i, err)
		}
	}
	// 50 releases tras el commit: ninguno deshace el cobro.
	enParalelo(goroutines, func(int) error { l.Release("turno-x"); return nil })
	spent, reserved, remaining := l.Snapshot()
	if spent != actual || reserved.Tokens != 0 || remaining.Tokens != 650 {
		t.Fatalf("spent=%+v reserved=%+v remaining=%+v", spent, reserved, remaining)
	}
}

func TestCarreraDistintoIDTopeExactoNoSeSupera(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 1000, Calls: 100})
	// 50 reservas distintas de 100 contra un tope de 1000: entran
	// exactamente 10, el resto falla cerrado y no aparta nada.
	errs := enParalelo(goroutines, func(i int) error {
		return l.Reserve(fmt.Sprintf("id-%d", i), ReservaCost{Tokens: 100, Calls: 1})
	})
	ok := 0
	for i, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrReservaExceeded):
		default:
			t.Fatalf("reserva %d: error inesperado %v", i, err)
		}
	}
	if ok != 10 {
		t.Fatalf("entraron %d reservas, esperaba exactamente 10 (tope 1000/100)", ok)
	}
	spent, reserved, remaining := l.Snapshot()
	if spent.Tokens != 0 || reserved.Tokens != 1000 || remaining.Tokens != 0 {
		t.Fatalf("spent=%+v reserved=%+v remaining=%+v", spent, reserved, remaining)
	}
	// Liquidar en paralelo las que entraron: gasto exacto = tope.
	enParalelo(goroutines, func(i int) error {
		if errs[i] == nil {
			return l.Commit(fmt.Sprintf("id-%d", i), ReservaCost{Tokens: 100, Calls: 1})
		}
		return nil
	})
	spent, reserved, remaining = l.Snapshot()
	if spent.Tokens != 1000 || reserved.Tokens != 0 || remaining.Tokens != 0 {
		t.Fatalf("tras liquidar: spent=%+v reserved=%+v remaining=%+v", spent, reserved, remaining)
	}
	// Con el tope agotado, 1 token más falla cerrado pero el trabajo
	// local de 0 tokens sigue pasando.
	if err := l.Reserve("extra", ReservaCost{Tokens: 1}); !errors.Is(err, ErrReservaExceeded) {
		t.Fatalf("1 token sobre el tope debió fallar cerrado: %v", err)
	}
	if err := l.Reserve("local", ReservaCost{}); err != nil {
		t.Fatalf("reserva local de 0 tokens no debe bloquearse: %v", err)
	}
	if err := l.Commit("local", ReservaCost{}); err != nil {
		t.Fatal(err)
	}
}

func TestCarreraDobleCommitNoCobraDoble(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 500})
	if err := l.Reserve("a", ReservaCost{Tokens: 200}); err != nil {
		t.Fatal(err)
	}
	enParalelo(goroutines, func(int) error {
		return l.Commit("a", ReservaCost{Tokens: 180})
	})
	if spent, _, _ := l.Snapshot(); spent.Tokens != 180 {
		t.Fatalf("doble commit cobró de más: spent=%+v", spent)
	}
	// Un segundo costo distinto se declara y tampoco cobra.
	if err := l.Commit("a", ReservaCost{Tokens: 999}); err == nil {
		t.Fatal("commit con otro costo debió declararse como discrepancia")
	}
	if spent, _, _ := l.Snapshot(); spent.Tokens != 180 {
		t.Fatalf("la discrepancia alteró el gasto: spent=%+v", spent)
	}
}

func TestCarreraCancelacionCuadra(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 10000, Calls: 100})
	// Mitad cancelada (error), mitad con éxito, todo en paralelo:
	// solo cobra la mitad exitosa y no queda reserva colgada.
	errs := enParalelo(goroutines, func(i int) error {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if i%2 == 0 {
			cancel()
		}
		return l.Run(ctx, fmt.Sprintf("run-%d", i), ReservaCost{Tokens: 100, Calls: 1},
			func(ctx context.Context) (ReservaCost, error) {
				if err := ctx.Err(); err != nil {
					return ReservaCost{}, err
				}
				return ReservaCost{Tokens: 90, Calls: 1}, nil
			})
	})
	for i, err := range errs {
		if i%2 == 0 && err == nil {
			t.Fatalf("run %d cancelado debió devolver error", i)
		}
		if i%2 == 1 && err != nil {
			t.Fatalf("run %d debió salir bien: %v", i, err)
		}
	}
	spent, reserved, _ := l.Snapshot()
	if spent.Tokens != 25*90 || spent.Calls != 25 || reserved.Tokens != 0 || reserved.Calls != 0 {
		t.Fatalf("cancelación no cuadra: spent=%+v reserved=%+v", spent, reserved)
	}
	// Un panic libera la reserva y se re-lanza.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("el panic debió re-lanzarse")
			}
		}()
		_ = l.Run(context.Background(), "panico", ReservaCost{Tokens: 100},
			func(context.Context) (ReservaCost, error) { panic("boom") })
	}()
	if _, reserved, _ := l.Snapshot(); reserved.Tokens != 0 {
		t.Fatalf("el panic dejó reserva colgada: %+v", reserved)
	}
}

func TestReservaOverflowNoSaltaElTope(t *testing.T) {
	l, _ := NewReserva(ReservaCost{Tokens: 1000})
	if err := l.Reserve("gigante", ReservaCost{Tokens: math.MaxInt64}); !errors.Is(err, ErrReservaExceeded) {
		t.Fatalf("una estimación gigante no debe envolver y saltarse el tope: %v", err)
	}
	if err := l.Reserve("a", ReservaCost{Tokens: 10}); err != nil {
		t.Fatal(err)
	}
	if err := l.Commit("a", ReservaCost{Tokens: math.MaxInt64}); err != nil {
		t.Fatal(err)
	}
	spent, _, remaining := l.Snapshot()
	if spent.Tokens != math.MaxInt64 || remaining.Tokens >= 0 {
		t.Fatalf("el gasto gigante debe saturar, no envolver: spent=%+v remaining=%+v", spent, remaining)
	}
	if err := l.Reserve("b", ReservaCost{Tokens: 1}); !errors.Is(err, ErrReservaExceeded) {
		t.Fatalf("tras el gasto gigante todo debe fallar cerrado: %v", err)
	}
}

// El ledger de archivo entre "procesos" (instancias distintas sobre
// el mismo archivo): tope exacto en reservas paralelas y liberación
// que no crea crédito espurio ni doble.
func TestCarreraLedgerArchivoTopeExactoYRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	lim := Limits{MaxInputPerTurn: 16000, MaxOutputPerTurn: 4000, MaxPerDay: 1000}
	errs := enParalelo(goroutines, func(i int) error {
		return NewLedger(path).Reserve(lim, 100, "carrera")
	})
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		}
	}
	if ok != 10 {
		t.Fatalf("entraron %d reservas de archivo, esperaba exactamente 10", ok)
	}
	if total, err := NewLedger(path).TodayTotal(); err != nil || total != 1000 {
		t.Fatalf("TodayTotal=%d err=%v, esperaba el tope exacto 1000", total, err)
	}
	// Liberar en paralelo las 10 que entraron cuadra a 0; una
	// liberación de más (doble/espuria) se rechaza sin crédito.
	enParalelo(10, func(int) error { return NewLedger(path).Release(100, "carrera") })
	if total, _ := NewLedger(path).TodayTotal(); total != 0 {
		t.Fatalf("tras liberar todo TodayTotal=%d, esperaba 0", total)
	}
	if err := NewLedger(path).Release(100, "carrera"); err == nil {
		t.Fatal("la doble liberación debió rechazarse: crearía crédito espurio")
	}
	if total, _ := NewLedger(path).TodayTotal(); total != 0 {
		t.Fatalf("la liberación espuria creó crédito: TodayTotal=%d", total)
	}
}

func TestCarreraLedgerArchivoIDIdempotente(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	lim := Limits{MaxPerDay: 1000}
	// 50 ReserveID del mismo id: aparta una vez.
	for i, err := range enParalelo(goroutines, func(int) error {
		return NewLedger(path).ReserveID(lim, 300, "carrera", "turno-1")
	}) {
		if err != nil {
			t.Fatalf("ReserveID %d repetido debió ser idempotente: %v", i, err)
		}
	}
	if total, _ := NewLedger(path).TodayTotal(); total != 300 {
		t.Fatalf("el mismo id apartó más de una vez: TodayTotal=%d", total)
	}
	// 50 ReleaseID del mismo id: libera una vez, sin doble crédito.
	for i, err := range enParalelo(goroutines, func(int) error {
		return NewLedger(path).ReleaseID(300, "carrera", "turno-1")
	}) {
		if err != nil {
			t.Fatalf("ReleaseID %d repetido debió ser idempotente: %v", i, err)
		}
	}
	if total, _ := NewLedger(path).TodayTotal(); total != 0 {
		t.Fatalf("el mismo id liberó más de una vez: TodayTotal=%d", total)
	}
	if err := NewLedger(path).ReleaseID(300, "carrera", "inexistente"); err == nil {
		t.Fatal("liberar un id sin reserva debió fallar")
	}
	if err := NewLedger(path).ReserveID(lim, 300, "carrera", "turno-1"); err == nil {
		t.Fatal("re-reservar un id ya liberado debió fallar, no re-apartar en silencio")
	}
}

// El tope por defecto está declarado (constante con procedencia en
// budget.go) y el dueño lo puede levantar: env explícito, y 0 =
// sin tope declarado en esa dimensión, nunca un cero silencioso.
func TestTopeDeclaradoYLevantablePorElDueno(t *testing.T) {
	t.Setenv("CHASE_BUDGET_DAY", "")
	t.Setenv("CHASE_BUDGET_INPUT", "")
	t.Setenv("CHASE_BUDGET_OUTPUT", "")
	if DefaultMaxPerDay != 50000000 {
		t.Fatalf("la constante declarada cambió sin actualizar este marcador: %d", DefaultMaxPerDay)
	}
	if d := Default(); d.MaxPerDay != DefaultMaxPerDay {
		t.Fatalf("el default diario debe ser la constante declarada: %+v", d)
	}
	t.Setenv("CHASE_BUDGET_DAY", "123456")
	if got := Default().MaxPerDay; got != 123456 {
		t.Fatalf("CHASE_BUDGET_DAY no manda: %d", got)
	}
	t.Setenv("CHASE_BUDGET_DAY", "0")
	if got := Default().MaxPerDay; got != 0 {
		t.Fatalf("0 explícito debe declarar sin tope: %d", got)
	}
	t.Setenv("CHASE_BUDGET_DAY", "99999999999999999999999")
	if got := Default().MaxPerDay; got != DefaultMaxPerDay {
		t.Fatalf("un env que desborda debe ignorarse, no envolver a un tope chico: %d", got)
	}
	// Sin tope declarado (0) Check/CheckSpend/Reserve no bloquean.
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	sinTope := Limits{}
	if err := l.Check(sinTope, 10_000_000); err != nil {
		t.Fatalf("sin tope declarado Check no debe bloquear: %v", err)
	}
	if err := l.Reserve(sinTope, 10_000_000, "x"); err != nil {
		t.Fatalf("sin tope declarado Reserve no debe bloquear: %v", err)
	}
	if err := l.Release(10_000_000, "x"); err != nil {
		t.Fatal(err)
	}
}

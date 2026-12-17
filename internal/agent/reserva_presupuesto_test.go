package agent

// Enganche de presupuesto: clasificar antes de reservar, holder
// compartido entre clones, siembra desde el ledger de archivo,
// rotación diaria, mapa de ids acotado y longtext sin liberar una
// reserva que nunca apartó.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
)

// agenteReserva: modelo falso contando llamadas y ledger de archivo
// con gasto de hoy ya registrado (semilla de la reserva).
func agenteReserva(t *testing.T, maxPerDay, gastoHoy int) (*Agent, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Respuesta del modelo falso, completa y natural."}}],"usage":{"prompt_tokens":50,"completion_tokens":10}}`)
	}))
	t.Cleanup(srv.Close)
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	ledger := budget.NewLedger(filepath.Join(dir, "ledger.jsonl"))
	if gastoHoy > 0 {
		if err := ledger.Record(budget.Entry{Model: "previo", Input: gastoHoy, Route: "cheap", Source: budget.SourceProvider}); err != nil {
			t.Fatal(err)
		}
	}
	lim := budget.Default()
	lim.MaxPerDay = maxPerDay
	return &Agent{
		Store: store, Ledger: ledger, LedgerPath: filepath.Join(dir, "ledger.jsonl"),
		Limits: lim, Router: &router.Router{Store: store}, Cerebro: dir,
		Client: &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "modelo-barato", Strong: "modelo-fuerte"},
	}, &hits
}

func TestReservaLocalNoApartaNiSeBloqueaConTopeAgotado(t *testing.T) {
	a, hits := agenteReserva(t, 5000, 5000) // tope ya agotado hoy
	// Durante el turno local no hay nada apartado.
	_, err := a.reservaTurno("festivos de Colombia 2026", func() (Reply, error) {
		if _, reserved, _ := a.reserva.Snapshot(); reserved.Tokens != 0 || reserved.Calls != 0 {
			t.Errorf("turno local apartó %+v, quiero 0", reserved)
		}
		return Reply{Text: "Festivos", Route: "deterministic"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Y la ruta real responde local con el tope agotado, sin modelo.
	rep, err := a.Answer("festivos de Colombia 2026", false)
	if err != nil || !strings.Contains(rep.Text, "Festivos") || rep.Route == "budget-reserva" {
		t.Fatalf("local bloqueado con tope agotado: %+v err=%v", rep, err)
	}
	if hits.Load() != 0 {
		t.Fatalf("turno local llamó al modelo %d veces", hits.Load())
	}
	spent, reserved, _ := a.reserva.Snapshot()
	if spent.Tokens != 5000 || reserved.Tokens != 0 {
		t.Fatalf("snapshot gastado=%+v reservado=%+v, quiero semilla 5000 y 0 reservado", spent, reserved)
	}
}

func TestReservaModeloBloqueadoConTopeAgotado(t *testing.T) {
	a, hits := agenteReserva(t, 5000, 5000)
	rep, err := a.Answer("¿qué opinas de la poesía de León de Greiff?", false)
	if err != nil || rep.Route != "budget-reserva" {
		t.Fatalf("modelo sin reserva: %+v err=%v", rep, err)
	}
	if hits.Load() != 0 {
		t.Fatalf("gastó sin reserva previa: %d llamadas", hits.Load())
	}
}

func TestReservaClasificacionLocalVsModelo(t *testing.T) {
	a, _ := agenteReserva(t, 100000, 0)
	locales := []string{
		"festivos de Colombia 2026", "¿cuánto es 2+2?", "/status", "hola",
		"herramientas", "aplica fertilizante en 2 ha a 300 kg/ha, ¿cuánto compro?",
		"convierte 37,5 arrobas a kilos", "muestra tu razonamiento",
	}
	for _, msg := range locales {
		if !a.turnoLocalDeterminista(msg) {
			t.Errorf("%q clasificado como gasto de modelo, es local", msg)
		}
	}
	modelo := []string{
		"¿qué opinas de la poesía de León de Greiff?",
		"busca quién es el ministro de agricultura hoy",
		"analiza el documento /tmp/informe.pdf y dime los riesgos",
		"en paralelo: resume el café; resume el cacao",
		"web: precio del café hoy",
	}
	for _, msg := range modelo {
		if a.turnoLocalDeterminista(msg) {
			t.Errorf("%q clasificado local, puede gastar modelo", msg)
		}
	}
}

func TestReservaSiembraDesdeLedgerYRotacionDiaria(t *testing.T) {
	a, _ := agenteReserva(t, 10000, 3000)
	clon := a.CloneForParallelChat()
	if clon.reserva == nil || clon.reserva != a.reserva {
		t.Fatal("el clon no comparte el holder de reserva del base")
	}
	spent, _, remaining := a.reserva.Snapshot()
	if spent.Tokens != 3000 || remaining.Tokens != 7000 {
		t.Fatalf("siembra: gastado=%+v restante=%+v, quiero 3000/7000 desde TodayTotal", spent, remaining)
	}
	if remaining.Calls != -1 {
		t.Fatalf("Calls restante=%d, quiero -1 (0 = sin tope declarado, sin tope inventado)", remaining.Calls)
	}
	// Gasto en memoria no registrado en archivo: la rotación lo
	// descarta y re-siembra desde el ledger del día nuevo.
	a.reserva.contabilizar(nextReservaID(), budget.ReservaCost{Tokens: 100, Calls: 1})
	if spent, _, _ := a.reserva.Snapshot(); spent.Tokens != 3100 {
		t.Fatalf("pre-rotación gastado=%d, quiero 3100", spent.Tokens)
	}
	manana := time.Now().Add(48 * time.Hour)
	a.reserva.ahora = func() time.Time { return manana }
	if _, err := a.reservaTurno("festivos de Colombia 2026", func() (Reply, error) {
		return Reply{Text: "Festivos", Route: "deterministic"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	spent, reserved, _ := a.reserva.Snapshot()
	if spent.Tokens != 3000 || reserved.Tokens != 0 {
		t.Fatalf("tras rotar: gastado=%+v reservado=%+v, quiero re-siembra 3000 y 0", spent, reserved)
	}
	if clon.reserva != a.reserva {
		t.Fatal("la rotación dejó al clon con un holder distinto")
	}
	if s2, _, _ := clon.reserva.Snapshot(); s2.Tokens != 3000 {
		t.Fatalf("el clon ve gastado=%d tras rotar, quiero 3000", s2.Tokens)
	}
}

func TestReservaCloneComparteHolderConcurrente(t *testing.T) {
	a, _ := agenteReserva(t, 100000000, 0)
	const n = 50
	var wg sync.WaitGroup
	start := make(chan struct{})
	holders := make([]*reservaCompartida, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			clon := a.CloneForParallelChat()
			holders[i] = clon.reserva
			_, _ = clon.reservaTurno("festivos de Colombia 2026", func() (Reply, error) {
				return Reply{Text: "Festivos", Route: "deterministic"}, nil
			})
		}(i)
	}
	close(start)
	wg.Wait()
	if a.reserva == nil {
		t.Fatal("base sin holder tras clones concurrentes")
	}
	for i, h := range holders {
		if h != a.reserva {
			t.Fatalf("clon %d con holder distinto: presupuestos multiplicados", i)
		}
	}
	spent, reserved, _ := a.reserva.Snapshot()
	if spent.Calls != n || spent.Tokens != 0 || reserved.Calls != 0 || reserved.Tokens != 0 {
		t.Fatalf("snapshot gastado=%+v reservado=%+v, quiero %d llamadas locales y 0 tokens", spent, reserved, n)
	}
}

func TestReservaMapaIDsAcotadoYPoda(t *testing.T) {
	a, _ := agenteReserva(t, 100000000, 0)
	a.ensureShared()
	total := maxReservaIDs + 25
	for i := 0; i < total; i++ {
		a.reserva.contabilizar(nextReservaID(), budget.ReservaCost{Tokens: 1, Calls: 1})
	}
	a.reserva.mu.Lock()
	ids := len(a.reserva.ids)
	a.reserva.mu.Unlock()
	if ids > maxReservaIDs {
		t.Fatalf("registro de ids=%d supera el acotado %d", ids, maxReservaIDs)
	}
	spent, reserved, _ := a.reserva.Snapshot()
	if spent.Tokens != int64(total) || spent.Calls != int64(total) || reserved.Tokens != 0 {
		t.Fatalf("la poda perdió contabilidad: gastado=%+v reservado=%+v, quiero %d/%d", spent, reserved, total, total)
	}
}

func TestLongtextOwnerAuthorizedNoLiberaReservaInexistente(t *testing.T) {
	a, hits := agenteReserva(t, 1000, 1000) // día agotado: reserva longtext falla
	para := strings.Repeat("El café pergamino seco se vende por carga de 125 kilos en Colombia y el precio depende de la calidad. ", 30)
	long := "Ejecuta este plan completo y entrégame el resultado final:\n\n" + para + "\n\n" + para + "\n\n" + para
	rep, err := a.Answer(long, false)
	if err != nil {
		t.Fatal(err)
	}
	if hits.Load() == 0 {
		t.Fatalf("la orden del dueño de comerlo completo no ejecutó: %+v", rep)
	}
	if strings.Contains(rep.Text, "no pude liberar la reserva") {
		t.Fatalf("liberó una reserva que nunca apartó (reserved debía quedar en 0): %s", rep.Text)
	}
	if !strings.HasPrefix(rep.Route, "longtext") {
		t.Fatalf("ruta=%s, quiero longtext*", rep.Route)
	}
}

package agent

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iglm/chase/internal/model"
)

// servidorModeloFalso cuenta llamadas reales al modelo: es el
// testigo del caso exacto del Frente A (2026-12-21).
func servidorModeloFalso(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"respuesta del modelo falso"}}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func agenteConModeloFalso(t *testing.T, hits *atomic.Int32) *Agent {
	t.Helper()
	srv := servidorModeloFalso(t, hits)
	a := testAgent(t, nil)
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "clave-de-prueba", Cheap: "modelo-falso", HTTP: srv.Client()}
	return a
}

// Caso exacto exigido: una misión de la filita que vence su plazo
// no llama al modelo ni a herramientas tras el cierre declarado,
// entrega el final una sola vez, su cupo no se recicla hasta que
// la goroutine sale de verdad (huérfano contado) y al salir no
// queda fuga de goroutines.
func TestFrenteAFilitaPlazoNoLlamaModeloNiHerramientaTrasCierre(t *testing.T) {
	t.Setenv("CHASE_FILITA_PARALLEL", "1")
	t.Setenv("CHASE_FILITA_TIMEOUT_SECONDS", "1")
	var hits atomic.Int32
	a := agenteConModeloFalso(t, &hits)
	sink := newFilitaSink()
	f := NewFilita(a, "", sink.deliver)
	release := make(chan struct{})
	segundaArranco := make(chan struct{}, 1)
	var herramientaTrasCierre atomic.Value
	f.runText = func(ctx context.Context, cl *Agent, session, msg string, strong bool) (Reply, error) {
		if strings.Contains(msg, "segunda") {
			segundaArranco <- struct{}{}
			return Reply{Text: "segunda lista", Route: "test"}, nil
		}
		<-ctx.Done() // la misión vence su plazo
		// Tras el cierre declarado intenta modelo y herramienta:
		// ninguno de los dos puede ejecutarse.
		_, _ = cl.AnswerContext(ctx, "explícame la fotosíntesis en detalle", false)
		cl.turnCtx = ctx
		_, clase := cl.execTool(toolCall{Tool: "calcular", Args: map[string]any{"expresion": "2+2"}})
		herramientaTrasCierre.Store(clase)
		<-release // ignora la cancelación: queda huérfana contada
		return Reply{Text: "resultado tardío que se descarta", Route: "test"}, nil
	}
	antes := runtime.NumGoroutine()
	f.Submit("c", "c", "misión que vence", false)
	final := sink.next(t)
	if !strings.Contains(final.Text, "venció su plazo") || final.Route != "filita-final" {
		t.Fatalf("sin cierre declarado por plazo: %+v", final)
	}
	if hits.Load() != 0 {
		t.Fatalf("llamó al modelo %d veces tras el cierre declarado", hits.Load())
	}
	// La goroutine sigue viva tras el cierre: huérfana contada y
	// cupo retenido (la segunda no arranca).
	deadline := time.Now().Add(2 * time.Second)
	for f.Huerfanos() != 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if f.Huerfanos() != 1 {
		t.Fatalf("huérfana no contada: %d", f.Huerfanos())
	}
	f.Submit("c", "c", "segunda petición", false)
	_ = sink.next(t) // acuse de filita
	select {
	case <-segundaArranco:
		t.Fatal("el cupo se recicló con la huérfana aún viva")
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	// Al salir la huérfana, la segunda arranca y entrega; el
	// resultado tardío de la primera jamás se entrega.
	vistos := map[string]int{}
	for {
		rep := sink.next(t)
		vistos[rep.Text]++
		if strings.Contains(rep.Text, "segunda lista") {
			break
		}
		if strings.Contains(rep.Text, "resultado tardío") {
			t.Fatalf("doble entrega: llegó el resultado tardío: %+v", rep)
		}
	}
	if !f.WaitIdle("c", 3*time.Second) {
		t.Fatalf("la filita no drenó: %s", f.Status("c"))
	}
	if clase, _ := herramientaTrasCierre.Load().(string); !strings.Contains(clase, "CANCELLED") {
		t.Fatalf("la herramienta tras el cierre no fue rechazada declarada: %q", clase)
	}
	if hits.Load() != 0 {
		t.Fatalf("el modelo recibió %d llamadas en total", hits.Load())
	}
	deadline = time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > antes+1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > antes+1 {
		t.Fatalf("fuga de goroutines: antes=%d después=%d", antes, got)
	}
}

// AnswerContext con el contexto ya cancelado no llama al modelo.
func TestFrenteAAnswerContextCanceladoNoLlamaModelo(t *testing.T) {
	var hits atomic.Int32
	a := agenteConModeloFalso(t, &hits)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _ = a.AnswerContext(ctx, "explícame la fotosíntesis en detalle", false)
	if hits.Load() != 0 {
		t.Fatalf("modelo llamado %d veces con el turno cancelado", hits.Load())
	}
}

// boundedModelCallCtx: padre cancelado no llama, el pánico se
// recupera declarado y timeout=0 cae al plazo por defecto.
func TestFrenteABoundedModelCallPadreRecoverYPlazoDefecto(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	llamada := false
	_, _, _, err := boundedModelCallCtx(ctx, time.Minute, func(ctx context.Context) (string, int, int, error) {
		llamada = true
		return "no debió", 0, 0, nil
	})
	if llamada || err == nil || !strings.Contains(err.Error(), "ya cerrado") {
		t.Fatalf("padre cancelado: llamada=%v err=%v", llamada, err)
	}

	_, _, _, err = boundedModelCallCtx(context.Background(), time.Minute, func(ctx context.Context) (string, int, int, error) {
		panic("boom del proveedor")
	})
	if err == nil || !strings.Contains(err.Error(), "recuperado") {
		t.Fatalf("pánico no recuperado declarado: %v", err)
	}

	t.Setenv("CHASE_TURN_TIMEOUT_SEC", "1")
	start := time.Now()
	_, _, _, err = boundedModelCallCtx(context.Background(), 0, func(ctx context.Context) (string, int, int, error) {
		<-ctx.Done()
		return "", 0, 0, ctx.Err()
	})
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("sin plazo por defecto: err=%v tardó %s", err, time.Since(start))
	}

	// Cancelar el padre a mitad de llamada corta de verdad.
	ctx2, cancel2 := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel2()
	}()
	start = time.Now()
	_, _, _, err = boundedModelCallCtx(ctx2, time.Minute, func(ctx context.Context) (string, int, int, error) {
		<-ctx.Done()
		return "", 0, 0, ctx.Err()
	})
	if err == nil || !strings.Contains(err.Error(), "cancelado") || time.Since(start) > 2*time.Second {
		t.Fatalf("cancelación del padre no cortó: err=%v tardó %s", err, time.Since(start))
	}
}

// Herramienta paralelo: clones por sub-herramienta (sin Agent
// compartido en carrera), recover por sub-herramienta, guarda de
// anidamiento y turno cerrado que no ejecuta nada.
func TestFrenteAParaleloClonesRecoverAnidamientoYCierre(t *testing.T) {
	a := testAgent(t, nil)
	out, clase := a.execTool(toolCall{Tool: "paralelo", Herramientas: []toolCall{
		{Tool: "calcular", Args: map[string]any{"expresion": "2+2"}},
		{Tool: "calcular", Args: map[string]any{"expresion": "3+3"}},
		{Tool: "paralelo", Herramientas: []toolCall{
			{Tool: "calcular", Args: map[string]any{"expresion": "5+5"}},
		}},
	}})
	if clase != "" || !strings.Contains(out, "4") || !strings.Contains(out, "6") || !strings.Contains(out, "10") {
		t.Fatalf("paralelo/anidado mal: clase=%q out=%q", clase, out)
	}

	// Pánico de una sub-herramienta aislado y declarado.
	if _, clase := execSubSeguro(func() (string, string) { panic("boom") }); !strings.Contains(clase, "aislada") {
		t.Fatalf("recover por sub-herramienta mal: %q", clase)
	}

	// Turno cerrado: ni la herramienta suelta ni el lote corren.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a.turnCtx = ctx
	if _, clase := a.execTool(toolCall{Tool: "calcular", Args: map[string]any{"expresion": "2+2"}}); !strings.Contains(clase, "CANCELLED") {
		t.Fatalf("herramienta tras cierre no rechazada: %q", clase)
	}
	if _, clase := a.execTool(toolCall{Tool: "paralelo", Herramientas: []toolCall{
		{Tool: "calcular", Args: map[string]any{"expresion": "2+2"}},
	}}); !strings.Contains(clase, "CANCELLED") {
		t.Fatalf("paralelo tras cierre no rechazado: %q", clase)
	}
	a.turnCtx = nil
}

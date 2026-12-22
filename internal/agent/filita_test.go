package agent

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type filitaSink struct {
	mu   sync.Mutex
	reps []Reply
	ch   chan Reply
}

func newFilitaSink() *filitaSink { return &filitaSink{ch: make(chan Reply, 64)} }

func (s *filitaSink) deliver(chat string, rep Reply) {
	s.mu.Lock()
	s.reps = append(s.reps, rep)
	s.mu.Unlock()
	s.ch <- rep
}

func (s *filitaSink) next(t *testing.T) Reply {
	t.Helper()
	select {
	case rep := <-s.ch:
		return rep
	case <-time.After(5 * time.Second):
		t.Fatal("timeout esperando respuesta de la filita")
		return Reply{}
	}
}

func (s *filitaSink) texts() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var parts []string
	for _, r := range s.reps {
		parts = append(parts, r.Text)
	}
	return strings.Join(parts, "\n---\n")
}

// Lucas 2026-12-16: tarea en curso + otra petición = acuse inmediato
// tipo persona, filita FIFO, lo rápido/local de una sin parar.
func TestFilitaAckQueueQuickLocalAndFIFO(t *testing.T) {
	t.Setenv("CHASE_FILITA_PARALLEL", "1") // orden de arranque con 1 cupo; paralelo por defecto en TestFilitaParaleloNoSecuestra
	sink := newFilitaSink()
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, "", sink.deliver)
	release := make(chan struct{})
	started := make(chan string, 8)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- msg
		if strings.Contains(msg, "misión larga") {
			<-release
		}
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}

	f.Submit("telegram:1", "telegram:1", "misión larga de revisar todo", false)
	if got := <-started; !strings.Contains(got, "misión larga") {
		t.Fatalf("primera misión no arrancó: %q", got)
	}
	// Segunda petición mientras trabaja: acuse inmediato, no silencio.
	f.Submit("telegram:1", "telegram:1", "revisa el costo del abono", false)
	ack := sink.next(t)
	if ack.Route != "filita" || !strings.Contains(ack.Text, "Ando terminando esta misión") ||
		!strings.Contains(ack.Text, "puesto 1") || !strings.Contains(ack.Text, "misión larga") {
		t.Fatalf("acuse filita inesperado: %+v", ack)
	}
	// Rápido/local: se resuelve de una sin parar el proceso ni encolar.
	f.Submit("telegram:1", "telegram:1", "cuánto es 2+2", false)
	quick := sink.next(t)
	if !strings.Contains(quick.Text, "de una") || !strings.Contains(quick.Text, "4") {
		t.Fatalf("rápido local no resuelto de una: %+v", quick)
	}
	if f.Pending("telegram:1") != 1 {
		t.Fatalf("lo rápido no debe encolarse; pendientes=%d", f.Pending("telegram:1"))
	}
	// Determinista del router (hora) también de una, sin acuse de fila.
	f.Submit("telegram:1", "telegram:1", "¿qué hora es?", false)
	if hora := sink.next(t); !strings.Contains(hora.Text, "Son las") || f.Pending("telegram:1") != 1 {
		t.Fatalf("hora no resuelta de una: %+v pendientes=%d", hora, f.Pending("telegram:1"))
	}
	// Tercera petición: puesto 2, orden FIFO.
	f.Submit("telegram:1", "telegram:1", "propón la salida más barata", false)
	ack2 := sink.next(t)
	if !strings.Contains(ack2.Text, "puesto 2") {
		t.Fatalf("segundo acuse sin puesto 2: %+v", ack2)
	}
	// Estado a demanda sin encolarse.
	f.Submit("telegram:1", "telegram:1", "filita", false)
	st := sink.next(t)
	if !strings.Contains(st.Text, "1. revisa el costo") || !strings.Contains(st.Text, "2. propón la salida") {
		t.Fatalf("estado filita inesperado: %+v", st)
	}
	close(release)
	// Termina la larga, avisa y sigue en orden, sin perder ninguna.
	first := sink.next(t)
	if !strings.Contains(first.Text, "hecho: misión larga") {
		t.Fatalf("cierre misión larga inesperado: %+v", first)
	}
	notice := sink.next(t)
	if !strings.Contains(notice.Text, "arranca de tu filita") {
		t.Fatalf("aviso de avance inesperado: %+v", notice)
	}
	if got := sink.next(t); !strings.Contains(got.Text, "hecho: revisa el costo") {
		t.Fatalf("FIFO 1 roto: %+v", got)
	}
	sink.next(t) // aviso siguiente
	if got := sink.next(t); !strings.Contains(got.Text, "hecho: propón la salida") {
		t.Fatalf("FIFO 2 roto: %+v", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	for f.Pending("telegram:1") != 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(f.Status("telegram:1"), "libre") {
		t.Fatalf("al acabar debe quedar libre: %s", f.Status("telegram:1"))
	}
}

func TestFilitaCancelPendingKeepsRunning(t *testing.T) {
	t.Setenv("CHASE_FILITA_PARALLEL", "1") // orden de arranque con 1 cupo; paralelo por defecto en TestFilitaParaleloNoSecuestra
	sink := newFilitaSink()
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, "", sink.deliver)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- struct{}{}
		<-release
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}
	f.Submit("c", "c", "misión larga", false)
	<-started
	f.Submit("c", "c", "otra petición que no es local", false)
	sink.next(t) // acuse
	f.Submit("c", "c", "cancela la filita", false)
	cancel := sink.next(t)
	if !strings.Contains(cancel.Text, "Cancelé 1") || f.Pending("c") != 0 {
		t.Fatalf("cancelación inesperada: %+v pendientes=%d", cancel, f.Pending("c"))
	}
	close(release)
	if got := sink.next(t); !strings.Contains(got.Text, "hecho: misión larga") {
		t.Fatalf("la misión en curso debe terminar: %+v", got)
	}
}

func TestFilitaPanicAndErrorDoNotKillQueue(t *testing.T) {
	sink := newFilitaSink()
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, "", sink.deliver)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		if strings.Contains(msg, "explota") {
			panic("boom")
		}
		if strings.Contains(msg, "falla") {
			return Reply{}, errors.New("sin red")
		}
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}
	f.Submit("c", "c", "esto explota feo", false)
	if got := sink.next(t); !strings.Contains(got.Text, "fallo interno recuperado") {
		t.Fatalf("panic no declarado: %+v", got)
	}
	f.Submit("c", "c", "esto falla feo", false)
	if got := sink.next(t); !strings.Contains(got.Text, "sin red") {
		t.Fatalf("error no declarado: %+v", got)
	}
	f.Submit("c", "c", "esto sí sale bien", false)
	if got := sink.next(t); !strings.Contains(got.Text, "hecho: esto sí sale bien") {
		t.Fatalf("la filita murió tras fallo: %+v", got)
	}
}

func TestFilitaPersistsAndResumesAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "telegram-filita.json")
	sink := newFilitaSink()
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, path, sink.deliver)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- struct{}{}
		<-release
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}
	f.Submit("telegram:9", "telegram:9", "misión larga en curso", false)
	<-started
	f.Submit("telegram:9", "telegram:9", "petición que debe sobrevivir al reinicio", false)
	<-started // arranca en paralelo y queda persistida en curso

	// Reinicio: nueva Filita sobre el mismo archivo retoma y resuelve
	// con el flujo real del agente (sin modelo: respuesta local).
	sink2 := newFilitaSink()
	f2 := NewFilita(testAgent(t, nil), path, sink2.deliver)
	notice := sink2.next(t)
	if !strings.Contains(notice.Text, "Retomo tu filita") {
		t.Fatalf("sin aviso de retoma: %+v", notice)
	}
	got := sink2.next(t)
	if got.Text == "" {
		t.Fatal("petición persistida perdida tras reinicio")
	}
	close(release)
	// La goroutine vieja debe terminar de persistir antes de que
	// t.TempDir limpie; si no, recrea el archivo durante RemoveAll
	// (fallo solo-CI por paralelismo/velocidad).
	if !f.WaitIdle("telegram:9", 5*time.Second) {
		t.Fatalf("la filita vieja no drenó; estado: %s", f.Status("telegram:9"))
	}
	// La filita nueva también debe drenar: retoma las dos misiones y
	// solo se leyó la primera respuesta; sin esperarla, su goroutine
	// sigue escribiendo (sesión/persistencia) mientras t.TempDir
	// limpia y RemoveAll falla con «directory not empty» (CI
	// 50083070658).
	if !f2.WaitIdle("telegram:9", 5*time.Second) {
		t.Fatalf("la filita nueva no drenó; estado: %s", f2.Status("telegram:9"))
	}
	_ = sink.texts()
}

package telegram

import (
	"context"
	"io"
	"log"
	"sync"
	"testing"
	"time"
)

// Poda: el carril desaparece del mapa al vaciarse (antes cada
// chat dejaba su mutex para siempre).
func TestCarrilSePodaAlVaciarse(t *testing.T) {
	b := &Bot{log: log.New(io.Discard, "", 0)}
	if !b.dispatchLane(7, func() {}) {
		t.Fatal("dispatch rechazado")
	}
	b.waitLanes()
	b.lanesMu.Lock()
	n := len(b.lanes)
	b.lanesMu.Unlock()
	if n != 0 {
		t.Fatalf("carriles tras vaciar = %d, esperado 0", n)
	}
}

// Recover por mensaje: un panic no mata el carril ni el canal;
// el siguiente mensaje del mismo chat se atiende.
func TestPanicEnMensajeNoMataCarril(t *testing.T) {
	b := &Bot{log: log.New(io.Discard, "", 0)}
	b.dispatchLane(1, func() { panic("boom") })
	done := make(chan struct{})
	b.dispatchLane(1, func() { close(done) })
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("el mensaje tras el panic no se atendió")
	}
	b.waitLanes()
}

// Backpressure: con el cupo de pendientes lleno, dispatch espera
// (no lanza goroutine) y al cancelar el contexto devuelve false
// para que el offset no avance y el mensaje se re-entregue.
func TestBackpressureYCancela(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bot{log: log.New(io.Discard, "", 0), laneCap: 1, laneSemCap: 1}
	b.setCtx(ctx)
	started := make(chan struct{})
	release := make(chan struct{})
	b.dispatchLane(1, func() { close(started); <-release })
	<-started
	result := make(chan bool, 1)
	go func() { result <- b.dispatchLane(2, func() {}) }()
	select {
	case <-result:
		t.Fatal("dispatch no aplicó backpressure con el cupo lleno")
	case <-time.After(150 * time.Millisecond):
	}
	cancel()
	select {
	case ok := <-result:
		if ok {
			t.Fatal("dispatch debió devolver false al cancelar")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("dispatch no salió al cancelar el contexto")
	}
	close(release)
	b.waitLanes()
}

// Orden estricto del mismo chat aun con muchos mensajes.
func TestOrdenEstrictoMismoChat(t *testing.T) {
	b := &Bot{log: log.New(io.Discard, "", 0)}
	var mu sync.Mutex
	var order []int
	for i := 0; i < 50; i++ {
		i := i
		b.dispatchLane(9, func() {
			mu.Lock()
			order = append(order, i)
			mu.Unlock()
		})
	}
	b.waitLanes()
	for i, v := range order {
		if v != i {
			t.Fatalf("orden[%d]=%d, esperado %d (%v)", i, v, i, order)
		}
	}
}

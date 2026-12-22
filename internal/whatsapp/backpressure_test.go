package whatsapp

import (
	"context"
	"io"
	"log"
	"testing"
	"time"
)

// Recover por mensaje: un panic atendiendo un número no tumba el
// canal; handleOne lo contiene y devuelve true.
func TestHandleOneRecover(t *testing.T) {
	ch := &Channel{
		cfg: Config{AllowedNumbers: map[string]bool{"573001234567": true}},
		log: log.New(io.Discard, "", 0),
		Now: func() time.Time { panic("boom") },
	}
	m := Message{ID: "1", From: "573001234567", Text: "hola", Timestamp: time.Now().Unix()}
	if !ch.handleOne(context.Background(), m) {
		t.Fatal("handleOne debió contener el panic y devolver true")
	}
}

// Backpressure: con el cupo lleno handleOne espera y al cancelar
// el contexto devuelve false (el webhook responde 503).
func TestHandleOneBackpressure(t *testing.T) {
	ch := &Channel{log: log.New(io.Discard, "", 0), handleCap: 1}
	sem := ch.sem()
	sem <- struct{}{} // cupo ocupado
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan bool, 1)
	go func() {
		result <- ch.handleOne(ctx, Message{ID: "1", From: "57000", Text: "hola"})
	}()
	select {
	case <-result:
		t.Fatal("handleOne no aplicó backpressure")
	case <-time.After(150 * time.Millisecond):
	}
	cancel()
	select {
	case ok := <-result:
		if ok {
			t.Fatal("handleOne debió devolver false al cancelar")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("handleOne no salió al cancelar")
	}
	<-sem
}

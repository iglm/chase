package agent

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Avalancha de 3 pedidos seguidos con prioridades en lenguaje
// natural: urgente adelanta a normal y baja sin parar la misión en
// curso, dentro de cada prioridad manda la llegada y ninguna se
// pierde.
func TestFilitaAvalanchaPrioridades(t *testing.T) {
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
	f.Submit("c", "c", "misión larga de revisar todo el archivo", false)
	<-started
	// Avalancha: baja, normal, urgente, otra urgente.
	f.Submit("c", "c", "sin prisa ordena las fotos del lote", false)
	sink.next(t)
	f.Submit("c", "c", "revisa el costo del abono del lote", false)
	sink.next(t)
	f.Submit("c", "c", "esto es urgente: el dato del camión", false)
	ack := sink.next(t)
	if !strings.Contains(ack.Text, "puesto 1") || !strings.Contains(ack.Text, "urgente") {
		t.Fatalf("urgente debe quedar primera de la filita: %+v", ack)
	}
	f.Submit("c", "c", "ya mismo el precio del café de hoy", false)
	ack2 := sink.next(t)
	if !strings.Contains(ack2.Text, "puesto 2") {
		t.Fatalf("segunda urgente estable tras la primera: %+v", ack2)
	}
	st := f.Status("c")
	for _, want := range []string{"1. esto es urgente", "2. ya mismo", "3. revisa el costo", "4. sin prisa"} {
		if !strings.Contains(st, want) {
			t.Fatalf("estado sin %q:\n%s", want, st)
		}
	}
	close(release)
	var done []string
	deadline := time.Now().Add(5 * time.Second)
	for len(done) < 5 && time.Now().Before(deadline) {
		rep := sink.next(t)
		if strings.HasPrefix(rep.Text, "hecho: ") {
			done = append(done, rep.Text)
		}
	}
	wantOrder := []string{"misión larga", "esto es urgente", "ya mismo", "revisa el costo", "sin prisa"}
	if len(done) != len(wantOrder) {
		t.Fatalf("avalancha incompleta: %v", done)
	}
	for i, w := range wantOrder {
		if !strings.Contains(done[i], w) {
			t.Fatalf("orden %d=%q, quiero %q (todo: %v)", i, done[i], w, done)
		}
	}
	if !f.WaitIdle("c", 2*time.Second) {
		t.Fatal("la filita no quedó libre tras la avalancha")
	}
}

// Reinicio con avalancha en curso: la misión interrumpida y la fila
// con prioridades se retoman sin perder ninguna.
func TestFilitaReinicioAvalanchaSinPerdida(t *testing.T) {
	path := filepath.Join(t.TempDir(), "filita.json")
	sink := newFilitaSink()
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, path, sink.deliver)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- struct{}{}
		<-release
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}
	f.Submit("telegram:7", "telegram:7", "misión larga interrumpida por reinicio", false)
	<-started
	f.Submit("telegram:7", "telegram:7", "sin prisa ordena las fotos", false)
	<-started
	f.Submit("telegram:7", "telegram:7", "urgente el dato del camión", false)
	<-started
	f.Submit("telegram:7", "telegram:7", "revisa el costo del abono", false)
	<-started

	// Reinicio: nueva Filita, mismo archivo, ejecutor que no bloquea.
	sink2 := newFilitaSink()
	f2 := NewFilita(testAgent(t, nil), path, sink2.deliver)
	if !f2.WaitIdle("telegram:7", 5*time.Second) {
		t.Fatalf("tras reinicio no drenó; estado: %s", f2.Status("telegram:7"))
	}
	texts := sink2.texts()
	for _, want := range []string{"Retomo tu filita", "4 petición"} {
		if !strings.Contains(texts, want) {
			t.Fatalf("retoma sin %q:\n%s", want, texts)
		}
	}
	close(release)
	if !f.WaitIdle("telegram:7", 5*time.Second) {
		t.Fatalf("la filita vieja no drenó; estado: %s", f.Status("telegram:7"))
	}
}

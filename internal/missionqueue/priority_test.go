package missionqueue

import (
	"path/filepath"
	"testing"
)

func TestDetectPriorityNatural(t *testing.T) {
	cases := map[string]Priority{
		"esto es urgente, revísalo":           Urgente,
		"necesito el dato ya mismo":           Urgente,
		"cuanto antes puedas, el informe":     Urgente,
		"es para hoy el envío":                Urgente,
		"revisa el costo del abono":           Normal,
		"sin prisa, cuando puedas el resumen": Baja,
		"no es urgente, para luego":           Baja,
		"puede esperar a mañana":              Baja,
		"prioridad baja: ordena las fotos":    Baja,
		"sin urgencia pero importante":        Baja,
		"urgentísimo lo del camión":           Urgente,
		"":                                    Normal,
	}
	for text, want := range cases {
		if got := DetectPriority(text); got != want {
			t.Errorf("DetectPriority(%q)=%s, quiero %s", text, got, want)
		}
	}
}

// Avalancha en la cola de misiones: urgente adelanta, baja espera y
// dentro de cada prioridad el orden de llegada es estable.
func TestQueuePriorityStableOrder(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	normal1, _ := q.Enqueue("revisa el abono", M)
	baja, _ := q.Enqueue("sin prisa ordena las fotos", S)
	urgente1, _ := q.Enqueue("urgente el dato del camión", L)
	normal2, _ := q.Enqueue("propón la salida barata", M)
	urgente2, _ := q.Enqueue("ya mismo el precio del café", M)
	if urgente1.Priority != Urgente || baja.Priority != Baja || normal1.Priority != Normal {
		t.Fatalf("prioridades mal detectadas: %+v %+v %+v", urgente1, baja, normal1)
	}
	list, err := q.List(Pendiente)
	if err != nil {
		t.Fatal(err)
	}
	// Dentro de urgente el tamaño desempata (M antes que L, regla de
	// la casa); normal1/normal2 misma prioridad y tamaño: FIFO.
	want := []string{urgente2.ID, urgente1.ID, normal1.ID, normal2.ID, baja.ID}
	for i, id := range want {
		if list[i].ID != id {
			t.Fatalf("puesto %d=%s, quiero %s (lista %+v)", i, list[i].ID, id, list)
		}
	}
	next, ok, _ := q.Next()
	if !ok || next.ID != urgente2.ID {
		t.Fatalf("Next=%+v, quiero la urgente", next)
	}
}

// Poda automática cada 50 completadas: quedan las 10 recientes, lo
// pendiente y lo que otros necesitan no se toca, Seq no se reusa.
func TestPruneEvery50Completed(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	pendiente, _ := q.Enqueue("queda pendiente sin prisa", S)
	var lastID string
	for i := 0; i < 50; i++ {
		m, err := q.Enqueue("misión de prueba", S)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := q.ClaimNext("test"); err != nil {
			// La pendiente baja puede salir reclamada una vez; se
			// completa igual y se registra otra al final.
			t.Fatal(err)
		}
		claimed, _ := q.List(EnProgreso)
		if len(claimed) != 1 {
			t.Fatalf("en progreso=%d", len(claimed))
		}
		done, err := q.Transition(claimed[0].ID, Completada, "test", "hecha",
			Evidence{Kind: "test", Ref: "evidencia"})
		if err != nil {
			t.Fatal(err)
		}
		lastID = done.ID
		_ = m
	}
	counts, err := q.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts[Completada] > PruneKeep {
		t.Fatalf("poda no corrió: completadas=%d, quiero <=%d", counts[Completada], PruneKeep)
	}
	if _, ok, _ := q.Get(lastID); !ok {
		t.Fatal("la completada reciente debe quedar para auditoría")
	}
	// Seq nunca se reusa tras podar.
	nueva, _ := q.Enqueue("después de la poda", S)
	if nueva.Seq <= 51 {
		t.Fatalf("Seq reusado tras poda: %d", nueva.Seq)
	}
	_ = pendiente
}

// Reinicio: una Queue nueva sobre el mismo archivo ve prioridades,
// orden y conteos tal cual quedaron.
func TestQueueRestartKeepsPriority(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cola.json")
	q := &Queue{Path: path}
	q.Enqueue("sin prisa lo de las fotos", S)
	urg, _ := q.Enqueue("urgente el camión", L)
	q2 := &Queue{Path: path}
	next, ok, err := q2.Next()
	if err != nil || !ok || next.ID != urg.ID || next.EffectivePriority() != Urgente {
		t.Fatalf("tras reinicio Next=%+v ok=%v err=%v", next, ok, err)
	}
}

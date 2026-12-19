package meeting

import (
	"strings"
	"testing"
	"time"
)

func TestMeetingConsentActaAndSearch(t *testing.T) {
	store := NewStore(t.TempDir())
	if _, err := store.Start("Café", false, time.Now()); err == nil {
		t.Fatal("recording without consent must fail")
	}
	sess, err := store.Start("Café", true, time.Date(2026, 12, 18, 10, 0, 0, 0, time.Local))
	if err != nil || !sess.Recording {
		t.Fatalf("start: %+v %v", sess, err)
	}
	_, err = store.AddChunk("Acordamos renovar el lote el lunes. Responsable: Lucas Mateo. Tarea: hay que medir el área mañana.")
	if err != nil {
		t.Fatal(err)
	}
	closed, acta, err := store.Close()
	if err != nil || closed.Recording || !closed.Closed {
		t.Fatalf("close: %+v %v", closed, err)
	}
	for _, want := range []string{"## Resumen", "## Acuerdos", "Lucas Mateo", "## Fechas", "## Tareas", "sin nube"} {
		if !strings.Contains(acta, want) {
			t.Fatalf("acta missing %q:\n%s", want, acta)
		}
	}
	hits, err := store.Search("renovar lote")
	if err != nil || len(hits) != 1 {
		t.Fatalf("search hits=%v err=%v", hits, err)
	}
	if !strings.Contains(Transparency(), "no prometo transcripción en vivo") {
		t.Fatal("transparency must not promise live phone transcription")
	}
}

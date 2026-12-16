package session

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCoalesceAndUndo(t *testing.T) {
	now := time.Now()
	merged := CoalesceBurst([]BufferedMessage{{"calcula tir", now}, {"flujos -100, 120", now.Add(2 * time.Second)}}, 4*time.Second)
	if merged != "calcula tir flujos -100, 120" {
		t.Fatalf("%q", merged)
	}
	merged = CoalesceBurst([]BufferedMessage{{"viejo", now}, {"nuevo", now.Add(time.Hour)}}, 4*time.Second)
	if merged != "nuevo" {
		t.Fatalf("%q", merged)
	}
	path := filepath.Join(t.TempDir(), "undo.json")
	u := LoadUndoStack(path, 2)
	_ = u.Push("a", []byte(`{"step":1}`))
	_ = u.Push("b", []byte(`{"step":2}`))
	_ = u.Push("c", []byte(`{"step":3}`))
	if len(u.Items) != 2 {
		t.Fatal("tope")
	}
	snap, err := LoadUndoStack(path, 2).Pop()
	if err != nil || string(snap.PayloadJSON) != `{"step":3}` {
		t.Fatalf("%v %s", err, snap.PayloadJSON)
	}
	if !IsUndoCommand("me equivoqué, vuelve atrás") && !IsUndoCommand("deshacer") {
		t.Fatal("undo cmd")
	}
}

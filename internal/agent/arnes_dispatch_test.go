package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/session"
)

func TestArnesRecursivoCicloRealEnCuarentena(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_ARNES_DIR", dir)
	a := &Agent{}
	rep, ok := a.automejoraAnswer("ejecuta ciclo de arnes recursivo", &session.Session{})
	if !ok || !strings.Contains(rep.Text, "cuarentena") || !strings.Contains(rep.Text, "Nada quedó activo") {
		t.Fatalf("%+v %v", rep, ok)
	}
	if _, err := os.Stat(filepath.Join(dir, "lecciones.ndjson")); err != nil {
		t.Fatalf("lección no persistida: %v", err)
	}
	rep, ok = a.automejoraAnswer("arnes recursivo", &session.Session{})
	if !ok || !strings.Contains(rep.Text, "Lecciones guardadas: 1") {
		t.Fatalf("estado: %+v %v", rep, ok)
	}
	if rep, ok := a.automejoraAnswer("hola, ¿cómo va el café?", &session.Session{}); ok {
		t.Fatalf("secuestró conversación: %+v", rep)
	}
}

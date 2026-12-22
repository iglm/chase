package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/localhands"
)

// C3: las rutas de Fase A/B pasan por hands.Resolve (raíces +
// sensibles) y «vigila url» rechaza la red interna.
func TestLocalToolsRutasConCerca(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "tabla.csv"), []byte("a,b\n1,2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &Agent{LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}

	rep, ok := a.localToolsAnswer("revisa tabla " + filepath.Join(home, ".ssh", "id_rsa"))
	if !ok || !strings.Contains(rep.Text, "sensible") {
		t.Fatalf("ruta sensible debió frenar: %q", rep.Text)
	}
	rep, ok = a.localToolsAnswer("duplicados en /")
	if !ok || !strings.Contains(rep.Text, "fuera de tus carpetas") {
		t.Fatalf("fuera de raíces debió frenar: %q", rep.Text)
	}
	rep, ok = a.localToolsAnswer("revisa tabla " + filepath.Join(home, "tabla.csv"))
	if !ok || !strings.Contains(rep.Text, "2 filas") {
		t.Fatalf("ruta válida dentro de raíces: %q", rep.Text)
	}
}

func TestVigilaURLAntiSSRF(t *testing.T) {
	t.Setenv("CHASE_WEB_ALLOW_PRIVATE", "")
	for _, raw := range []string{
		"http://127.0.0.1:8765/",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]/",
		"https://usuario:clave@example.com/",
		"file:///etc/passwd",
	} {
		if err := validateWatchURL(context.Background(), raw); err == nil {
			t.Fatalf("%s debió rechazarse", raw)
		}
	}
	a := &Agent{}
	rep, ok := a.localToolsAnswer("vigila url http://127.0.0.1:8765/")
	if !ok || !strings.Contains(rep.Text, "red interna") {
		t.Fatalf("vigila loopback: %q", rep.Text)
	}
}

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Frente 6 en el chat: «prepárame para offline» declara
// manifiesto verificable (modelo/RAM/espacio) y autoprueba
// simulada 5/5 real con herramientas locales antes de bajar.
func TestOfflinePrepManifestAndSelfTest(t *testing.T) {
	a := fakeLocalModel(t, 8)
	dir := t.TempDir()
	t.Setenv("CHASE_LOCAL_MODEL_DIR", dir)
	t.Setenv("CHASE_OFFLINE_BASE_URL", "")
	a.Cerebro = dir

	rep, err := a.Answer("prepárame para offline", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Manifiesto offline", "Qwen2.5 1.5B", "RAM: 8.0 GB",
		"Espacio:", "Autoprueba modo avión simulado: 5/5", "Huella del manifiesto:",
		"¿Lo descargo ahora?"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("oferta offline sin %q:\n%s", want, rep.Text)
		}
	}
	if !a.pendingOffline {
		t.Fatal("la oferta sigue esperando sí/no")
	}

	rep, err = a.Answer("autoprueba offline", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "5/5") || !strings.Contains(rep.Text, "Manifiesto guardado en") {
		t.Fatalf("autoprueba 5/5 con manifiesto guardado:\n%s", rep.Text)
	}
	if _, err := os.Stat(filepath.Join(dir, "offline-manifiesto.json")); err != nil {
		t.Fatalf("manifiesto en disco: %v", err)
	}
}

// Cola idempotente y sensor por el chat, a 0 tokens.
func TestOfflineQueueAndSensorChat(t *testing.T) {
	a := fakeLocalModel(t, 8)
	dir := t.TempDir()
	t.Setenv("CHASE_LOCAL_MODEL_DIR", dir)
	a.Cerebro = dir

	for i := 0; i < 3; i++ {
		rep, err := a.Answer("registra offline: registrar 40 bultos", false)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && !strings.Contains(rep.Text, "Registrado en la cola offline") {
			t.Fatalf("primer registro: %s", rep.Text)
		}
		if i > 0 && !strings.Contains(rep.Text, "no lo duplico") {
			t.Fatalf("reintento %d debe declarar no duplicar: %s", i, rep.Text)
		}
	}
	rep, err := a.Answer("cola offline", false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(rep.Text, "registrar 40 bultos") != 1 {
		t.Fatalf("un solo registro en la cola:\n%s", rep.Text)
	}

	rep, err = a.Answer("sensor humedad: 40, 41, 200, 42", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "mediana 41%") || !strings.Contains(rep.Text, "1 rechazada") {
		t.Fatalf("sensor mediana/rechazo: %s", rep.Text)
	}
}

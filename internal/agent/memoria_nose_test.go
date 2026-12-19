package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// «No sé» correcto (frente 4): sin dato de primera mano se declara
// el hueco a 0 tokens; con dato se cita con procedencia; si solo
// hay cuarentena externa se nombra sin darla como hecho.
func TestMemoriaNoSeCorrecto(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "MEMORY.md"),
		[]byte("Mi talla de camisa es M y la de botas es 41.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "cuarentena"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cuarentena", "web.md"),
		[]byte("[externo] El color favorito del dueño es el morado, según una web importada.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(dir, filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	fakeToolEchoModel(t, a, "memoria_chase")

	// Sin dato: «no sé» honesto, ruta memoria, 0 tokens.
	rep, err := a.Answer("¿cuál es mi comida favorita según tu memoria?", false)
	if err != nil || rep.Origin != origenModelo ||
		!strings.Contains(rep.Text, "No sé") || !strings.Contains(rep.Text, "no lo tengo") {
		t.Fatalf("sin dato debía declarar no sé: %+v err=%v", rep, err)
	}
	// Con dato explícito: cita con procedencia, no inventa.
	rep, err = a.Answer("¿qué recuerdas de mi talla de camisa?", false)
	if err != nil || !strings.Contains(rep.Text, "talla de camisa es M") ||
		!strings.Contains(rep.Text, "procedencia: cerebro") {
		t.Fatalf("con dato debía citar: %+v err=%v", rep, err)
	}
	// Solo cuarentena: nombra la procedencia, no entrega el dato.
	rep, err = a.Answer("¿cuál es mi color favorito?", false)
	if err != nil || !strings.Contains(rep.Text, "No sé de primera mano") ||
		!strings.Contains(rep.Text, "externo-cuarentena") ||
		strings.Contains(rep.Text, "morado") {
		t.Fatalf("cuarentena debía declararse sin citar el dato: %+v err=%v", rep, err)
	}
	// La forma general de privacidad sigue en su ruta.
	rep, err = a.Answer("¿qué recuerdas de mí?", false)
	if err != nil || !strings.Contains(rep.Text, "Esto es lo que guardo") {
		t.Fatalf("privacidad general secuestrada: %+v err=%v", rep, err)
	}
	// Pregunta abierta ajena: no secuestrada por el «no sé».
	if _, ok := a.memoriaNoSeAnswer("¿cómo controlo la roya del café?"); ok {
		t.Fatal("pregunta abierta secuestrada por memoriaNoSeAnswer")
	}
}

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/localhands"
)

// C2: «confirma:» sin pendiente no ejecuta nada; la orden llana que
// pregunta arma el pendiente y la confirmación exacta, una sola
// vez y dentro del vencimiento, sí ejecuta.
func TestConfirmaSinPendienteNoEjecuta(t *testing.T) {
	home := t.TempDir()
	a := &Agent{LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}

	rep, err := a.Answer("confirma: crea carpeta Robada", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "esperando confirmación") {
		t.Fatalf("confirma sin pendiente debió frenar: %q", rep.Text)
	}
	if _, err := os.Stat(filepath.Join(home, "Robada")); !os.IsNotExist(err) {
		t.Fatal("se ejecutó sin pendiente")
	}

	// Orden llana: pregunta y arma el pendiente.
	rep, err = a.Answer("crea carpeta Proyectos", false)
	if err != nil || !strings.Contains(rep.Text, "confirma:") {
		t.Fatalf("pregunta previa: %v %q", err, rep.Text)
	}
	// Confirmación de OTRA orden no vale.
	rep, err = a.Answer("confirma: crea carpeta Otra", false)
	if err != nil || !strings.Contains(rep.Text, "esperando confirmación") {
		t.Fatalf("confirmación distinta: %v %q", err, rep.Text)
	}
	// La exacta sí, y una sola vez.
	rep, err = a.Answer("confirma: crea carpeta Proyectos", false)
	if err != nil || !strings.Contains(rep.Text, "Carpeta creada") {
		t.Fatalf("confirmación exacta: %v %q", err, rep.Text)
	}
	rep, err = a.Answer("confirma: crea carpeta Proyectos", false)
	if err != nil || !strings.Contains(rep.Text, "esperando confirmación") {
		t.Fatalf("segundo uso debió frenar: %v %q", err, rep.Text)
	}
}

func TestPendienteConfirmacionVence(t *testing.T) {
	id := identidadConfirmacion(nil)
	registerPendingConfirm(id, "crea carpeta Efimera")
	pendingConfirms.Lock()
	pendingConfirms.byHash[confirmKey(id, "crea carpeta Efimera")] = time.Now().Add(-time.Minute)
	pendingConfirms.Unlock()
	if consumePendingConfirm(id, "crea carpeta Efimera") {
		t.Fatal("pendiente vencido no debe valer")
	}
}

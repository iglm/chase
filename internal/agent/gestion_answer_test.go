package agent

import (
	"path/filepath"
	"strings"
	"testing"
)

func gestionTestAgent(t *testing.T) *Agent {
	t.Helper()
	return &Agent{LedgerPath: filepath.Join(t.TempDir(), ".ledger.jsonl")}
}

func TestGestionFincaYNegocio(t *testing.T) {
	a := gestionTestAgent(t)
	for _, msg := range []string{
		"crea la finca El Venado",
		"vendí café por 2 millones en el lote 3",
		"compré fertilizante por 250 mil",
		"me deben 500 mil de la cosecha",
		"cobré 200 mil de la cosecha",
		"agrega caficultor Héctor Enríquez, vereda Cumbarco",
	} {
		rep, ok := a.gestionAnswer(msg)
		if !ok {
			t.Fatalf("gestion no reclamó %q", msg)
		}
		if rep.Text == "" {
			t.Fatalf("respuesta vacía para %q", msg)
		}
	}
	rep, ok := a.gestionAnswer("balance de este mes")
	if !ok || !strings.Contains(rep.Text, "2.000.000") {
		t.Fatalf("balance finca inesperado ok=%v texto=%q", ok, rep.Text)
	}
	rep, ok = a.gestionAnswer("mis caficultores")
	if !ok || !strings.Contains(rep.Text, "Héctor") {
		t.Fatalf("caficultores inesperado ok=%v texto=%q", ok, rep.Text)
	}
	// Negocio distinto, otro usuario: aislamiento por principal.
	b := gestionTestAgent(t)
	b.Gestion = a.Gestion
	b.confirmID = confirmIdentity{principal: "otro", canal: "telegram"}
	if rep, ok := b.gestionAnswer("crea la panadería La Espiga"); !ok {
		t.Fatalf("panadería no reclamada: %+v", rep)
	}
	if rep, ok := b.gestionAnswer("vendí pan por 300 mil"); !ok {
		t.Fatalf("venta panadería no reclamada: %+v", rep)
	}
	rep, ok = b.gestionAnswer("balance de este mes")
	if !ok || !strings.Contains(rep.Text, "300.000") || strings.Contains(rep.Text, "2.000.000") {
		t.Fatalf("aislamiento/balance panadería inesperado ok=%v texto=%q", ok, rep.Text)
	}
}

func TestGestionNoSecuestra(t *testing.T) {
	a := gestionTestAgent(t)
	for _, msg := range []string{
		"qué opinas de la contabilidad de la finca",
		"anota que mañana llueve",
		"recuérdame mañana a las 7 regar",
		"reporte del clima de mañana",
		"hola, ¿cómo estás?",
	} {
		if rep, ok := a.gestionAnswer(msg); ok {
			t.Fatalf("gestion secuestró %q -> %q", msg, rep.Text)
		}
	}
}

func TestGestionToolRespaldoYError(t *testing.T) {
	a := gestionTestAgent(t)
	if _, errStr := a.gestionTool("crea la finca El Venado"); errStr != "" {
		t.Fatalf("tool crear finca: %s", errStr)
	}
	out, errStr := a.gestionTool("respaldo")
	if errStr != "" || !strings.Contains(out, "sha256") {
		t.Fatalf("tool respaldo out=%q err=%q", out, errStr)
	}
	if _, errStr := a.gestionTool("cuéntame un chiste"); !strings.HasPrefix(errStr, "INVALID_ARGS") {
		t.Fatalf("tool sin verbo debió dar INVALID_ARGS, dio %q", errStr)
	}
}

// Regresión por la puerta completa sin modelo (fallo vivo al
// probar el binario 0.31: la rama sin modelo degradaba antes de
// llegar a la cascada donde vive gestionAnswer).
func TestGestionSinModeloPuertaCompleta(t *testing.T) {
	a := gestionTestAgent(t)
	a.Store = nil
	for _, msg := range []string{"crea la finca El Venado", "vendí café por 2 millones en el lote 3", "balance de este mes"} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("Answer %q: %v", msg, err)
		}
		if strings.Contains(rep.Text, "Modo degradado") {
			t.Fatalf("sin modelo degradó en vez de registrar %q: %q", msg, rep.Text)
		}
	}
}

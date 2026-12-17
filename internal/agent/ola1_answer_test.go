package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Datos 100% sintéticos: ningún caso real entra en estas pruebas.
func TestOla1CaseworkSynthetic(t *testing.T) {
	dir := t.TempDir()
	due := time.Now().AddDate(0, 0, 10).Format("2006-01-02")
	os.WriteFile(filepath.Join(dir, "hechos.md"), []byte(
		"# Expediente sintético\n"+
			"2026-01-05 se radicó la solicitud de ejemplo\n"+
			"Estado: abierto\n"), 0600)
	os.WriteFile(filepath.Join(dir, "plazos.md"), []byte(
		"Plazo de entrega vence "+due+"\n"+
			"Estado: cerrado\n"), 0600)
	a := &Agent{}
	for msg, want := range map[string]string{
		"expediente en " + dir:                     "2 documentos",
		"cronología del expediente en " + dir:      "2026-01-05",
		"plazos del expediente en " + dir:          due,
		"evidencias de radicó en " + dir:           "hechos.md:2",
		"contradicciones del expediente en " + dir: "estado",
	} {
		rep, ok := a.ola1Answer(msg)
		if !ok || !strings.Contains(rep.Text, want) {
			t.Fatalf("%q -> ok=%v text=%q, want %q", msg, ok, rep.Text, want)
		}
	}
	rep, ok := a.ola1Answer("expediente")
	if !ok || !strings.Contains(rep.Text, "carpeta autorizada") {
		t.Fatalf("sin ruta debe explicar uso: ok=%v %q", ok, rep.Text)
	}
}

func TestOla1QueueResearchRecoveryHash(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_MISSION_QUEUE", filepath.Join(dir, "cola.json"))
	t.Setenv("CHASE_MEMORY_DIR", dir)
	os.WriteFile(filepath.Join(dir, "letter_to_future.md"), []byte("sintético"), 0600)
	a := &Agent{}
	rep, ok := a.ola1Answer("agrega misión S tarea sintética de prueba")
	if !ok || !strings.Contains(rep.Text, "registrada") {
		t.Fatalf("enqueue: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.ola1Answer("cola de misiones")
	if !ok || !strings.Contains(rep.Text, "tarea sintética") {
		t.Fatalf("cola: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.ola1Answer("siguiente misión")
	if !ok || !strings.Contains(rep.Text, "Siguiente misión") {
		t.Fatalf("siguiente: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.ola1Answer("verifica doi 10.1234/ejemplo.2026")
	if !ok || !strings.Contains(rep.Text, "10.1234/ejemplo.2026") ||
		!strings.Contains(rep.Text, "sin verificar") {
		t.Fatalf("doi: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.ola1Answer("estado de continuidad")
	if !ok || !strings.Contains(rep.Text, "letter_to_future.md: presente") ||
		strings.Contains(rep.Text, "sintético") {
		t.Fatalf("continuidad sin volcar contenido: ok=%v %q", ok, rep.Text)
	}
	f := filepath.Join(dir, "evidencia.txt")
	os.WriteFile(f, []byte("evidencia sintética"), 0600)
	rep, ok = a.ola1Answer("hash de " + f)
	if !ok || !strings.Contains(rep.Text, "SHA-256") {
		t.Fatalf("hash: ok=%v %q", ok, rep.Text)
	}
}

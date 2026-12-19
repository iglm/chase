package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandsNaturalZeroTokens(t *testing.T) {
	dir := t.TempDir()
	cerebro := filepath.Join(dir, "cerebro")
	if err := os.MkdirAll(cerebro, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cerebro, "MEMORY.md"), []byte("# Memoria\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(cerebro, filepath.Join(dir, "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	fakeNaturalModel(t, a)
	steps := []struct{ in, want string }{
		{"crea el proyecto libro objetivo publicar 2026", "Proyecto activo"},
		{"agrega la tarea revisar capítulo 3", "Tarea t1"},
		{"en qué va el proyecto", "libro"},
		{"crea una carta alcaldía: pido visita técnica", "Documento creado"},
		{"qué documentos tengo", "alcaldia"},
		{"crea evento visita finca mañana a las 7", "Evento creado"},
		{"agenda semana", "visita finca"},
		{"crea borrador asunto: visita cuerpo: confirmo mañana", "No se envió nada"},
		{"borradores", "visita"},
		{"crea automatización diaria a las 7 clima", "Automatización creada"},
		{"automatizaciones", "clima"},
		{"primera carpeta", "Primera carpeta"},
	}
	for _, s := range steps {
		rep, err := a.Answer(s.in, false)
		if err != nil {
			t.Fatalf("%q: %v", s.in, err)
		}
		if rep.Origin != origenModelo {
			t.Fatalf("%q ruta/tokens: %+v", s.in, rep)
		}
		if !strings.Contains(strings.ToLower(rep.Text), strings.ToLower(s.want)) {
			t.Fatalf("%q esperaba %q, vino %q", s.in, s.want, rep.Text)
		}
	}
}

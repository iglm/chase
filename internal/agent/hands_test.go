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
		{"exporta la carta alcaldia a word", "Exportado a Word"},
		{"crea evento visita finca hoy a las 23", "Evento creado"},
		{"agenda semana", "visita finca"},
		{"crea borrador asunto: visita cuerpo: confirmo mañana", "No se envió nada"},
		{"borradores", "visita"},
		{"crea automatización diaria a las 7 clima", "Automatización creada"},
		{"automatizaciones", "clima"},
		{"primera carpeta", "Primera carpeta"},
	}
	var exportedDocx string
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
		if s.want == "Exportado a Word" {
			if len(a.pendingFiles) == 0 {
				t.Fatalf("exportación Word sin archivo adjunto: %q", rep.Text)
			}
			exportedDocx = a.pendingFiles[len(a.pendingFiles)-1].Path
		}
	}
	if !strings.HasSuffix(exportedDocx, ".docx") {
		t.Fatalf("adjunto Word inesperado: %q", exportedDocx)
	}
	if st, err := os.Stat(exportedDocx); err != nil || st.Size() == 0 {
		t.Fatalf("docx exportado no existe o está vacío: %v %+v", err, st)
	}
}

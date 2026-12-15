package session

import (
	"strings"
	"testing"
)

func TestCompactionAndReferences(t *testing.T) {
	s := New(t.TempDir() + "/sessions.json")
	for i := 0; i < 10; i++ {
		s.Record("telegram:1", "pregunta sobre café número "+string(rune('a'+i))+" https://example.com/cafe",
			"respuesta detallada sobre café y pergamino seco", "cheap")
	}
	sess := s.Get("telegram:1")
	if sess == nil || len(sess.Turns) != MaxTurnsVerbatim {
		t.Fatalf("turnos verbatim mal: %+v", sess)
	}
	if sess.Summary == "" || !strings.Contains(sess.Summary, "café") {
		t.Fatalf("resumen compactado vacío: %q", sess.Summary)
	}
	if sess.LastURL != "https://example.com/cafe" {
		t.Fatalf("último enlace mal: %s", sess.LastURL)
	}
	if len([]rune(sess.Context())) > MaxContextChars+10 {
		t.Fatal("contexto supera el tope")
	}
	if !EsReferencia("¿y eso cuánto era?") || !EsReferencia("resúmelo") || EsReferencia("explícame la fotosíntesis del café en detalle") {
		t.Fatal("detección de referencias mal")
	}
	if got := sess.Expand("¿y ese enlace?"); !strings.Contains(got, "example.com/cafe") {
		t.Fatalf("expand enlace mal: %s", got)
	}
	// Persistence + isolation + clear.
	s2 := New(s.path)
	if s2.Get("telegram:1") == nil || s2.Get("telegram:2") != nil {
		t.Fatal("persistencia/aislamiento mal")
	}
	s2.Clear("telegram:1")
	if s2.Get("telegram:1") != nil {
		t.Fatal("clear mal")
	}
}

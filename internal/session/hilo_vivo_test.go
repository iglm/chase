package session

import (
	"strings"
	"testing"
)

// Fallo real de Lucas (2026-12-18): cada mensaje se trató como
// el primero. Referencias como «síguele» o «el mismo» deben
// resolverse contra el hilo, una referencia no pisa el tema, el
// hilo sobrevive al reabrir el almacén y los secretos pegados
// en el chat no quedan guardados tal cual.
func TestHiloVivoReferenciasYSecreto(t *testing.T) {
	path := t.TempDir() + "/sessions.json"
	s := New(path)
	s.Record("terminal:local", "explícame la roya del café y su manejo", "La roya es un hongo…", "model")
	s.Record("terminal:local", "síguele con eso, pero en corto", "En corto: …", "model")
	sess := s.Get("terminal:local")
	if !strings.Contains(sess.LastTopic, "roya") {
		t.Fatalf("la referencia pisó el tema: %q", sess.LastTopic)
	}
	for _, ref := range []string{"síguele", "busca lo mismo de antes", "¿y el mismo para plátano?", "lo anterior, resumido"} {
		if !EsReferencia(ref) {
			t.Fatalf("%q debe ser referencia al hilo", ref)
		}
		if !strings.Contains(sess.Expand(ref), "roya") {
			t.Fatalf("%q no se expandió contra el hilo: %q", ref, sess.Expand(ref))
		}
	}
	s.Record("terminal:local", "mi clave es sk-1234567890abcdef no la guardes", "listo", "model")
	// Reabrir = otra sesión del programa: el hilo sigue ahí.
	s2 := New(path)
	sess2 := s2.Get("terminal:local")
	if sess2 == nil || len(sess2.Turns) != 3 {
		t.Fatalf("el hilo no sobrevivió entre sesiones: %+v", sess2)
	}
	if strings.Contains(sess2.Context(), "sk-1234567890abcdef") {
		t.Fatal("el secreto quedó guardado en el hilo")
	}
	if !strings.Contains(sess2.Context(), "roya") {
		t.Fatal("el contexto reabierto perdió el tema")
	}
}

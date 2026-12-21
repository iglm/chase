package agent

import (
	"strings"
	"testing"
)

func TestTermuxAnswerFrenosYDegradado(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	// Estado siempre responde con catálogo y guía fuera de Termux.
	rep, ok := a.termuxAnswer("termux estado")
	if !ok || !strings.Contains(rep.Text, "Termux:API") {
		t.Fatalf("estado: ok=%v %q", ok, rep.Text)
	}
	// Freno SMS: no ejecuta, pide confirmación exacta.
	rep, ok = a.termuxAnswer("manda un sms a +573104739889: lote listo")
	if !ok || !strings.Contains(rep.Text, "confirma enviar sms a +573104739889: lote listo") {
		t.Fatalf("freno sms: %q", rep.Text)
	}
	rep, ok = a.termuxAnswer("llama a 3104739889")
	if !ok || !strings.Contains(rep.Text, "confirma llamar a 3104739889") {
		t.Fatalf("freno llamada: %q", rep.Text)
	}
	// Fuera de Android degrada honesto con guía, no finge.
	rep, ok = a.termuxAnswer("toma una foto")
	if !ok || !strings.Contains(rep.Text, "F-Droid") {
		t.Fatalf("foto degradada: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.termuxAnswer("¿dónde estoy?")
	if !ok || !strings.Contains(rep.Text, "Termux") {
		t.Fatalf("gps degradado: %q", rep.Text)
	}
	// Conversación y opinión no reclaman.
	for _, msg := range []string{"qué opinas de mi celular", "cuéntame de las fotos del lote", "hola chase"} {
		if _, ok := a.termuxAnswer(msg); ok {
			t.Fatalf("secuestró conversación: %q", msg)
		}
	}
	// Herramienta del modelo misma ruta.
	out, errStr := a.termuxTool("termux estado")
	if errStr != "" || !strings.Contains(out, "Termux:API") {
		t.Fatalf("tool: %q %q", out, errStr)
	}
}

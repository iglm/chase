package agent

import "testing"

func TestCosechaAnswerIntenciones(t *testing.T) {
	a := &Agent{}
	for _, msg := range []string{
		"qué mejoras de la cosecha tiene chase",
		"licencias",
		"mapas offline",
		"cola offline",
		"lora",
		"gpx",
		"investiga a fondo el café",
		"ayuda offline",
		"qué modelo cabe en mi computador",
	} {
		rep, ok := a.cosechaAnswer(msg)
		if !ok || rep.Text == "" {
			t.Fatalf("%q no reclamada: ok=%v rep=%+v", msg, ok, rep)
		}
	}
	if _, ok := a.cosechaAnswer("cuéntame un chiste"); ok {
		t.Fatal("pregunta abierta secuestrada")
	}
}

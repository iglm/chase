package agent

import (
	"strings"
	"testing"
)

func TestWorkstyleTriggers(t *testing.T) {
	a := &Agent{}
	cases := map[string]string{
		"comportamientos de trabajo":                                                            "6 roles",
		"plan por roles para vender jornales":                                                   "Oposición",
		"oposición a vender un chatbot de café":                                                 "sin acuerdo complaciente",
		"validación 7 días para paquete de costos":                                              "Día 7",
		"clasifica mi flujo: decidir precio; recordatorio de seguimiento; responder publicidad": "Eliminar",
		"hechos supuestos desconocidos":                                                         "Hechos verificados",
	}
	for msg, want := range cases {
		rep, ok := a.workstyleAnswer(msg)
		if !ok || !strings.Contains(rep.Text, want) {
			t.Fatalf("%q -> ok=%v texto=%q, falta %q", msg, ok, rep.Text, want)
		}
		if rep.Route != "tool" {
			t.Fatalf("%q ruta %q, debe ser tool (0 tokens)", msg, rep.Route)
		}
	}
}

func TestWorkstyleNoSecuestraNormal(t *testing.T) {
	a := &Agent{}
	for _, msg := range []string{"hola", "qué puedes hacer", "busca café",
		"critica literaria del siglo XIX es un tema", "precio del dólar hoy",
		"plan de fertilización del lote 3"} {
		if _, ok := a.workstyleAnswer(msg); ok {
			t.Fatalf("%q secuestrado por workstyle", msg)
		}
	}
	if workstyleComplexHint("hola, ¿cómo estás?") != "" {
		t.Fatal("hint en chat normal: rompe el prompt previo")
	}
	if workstyleComplexHint("haz un plan completo para generar ingresos") == "" {
		t.Fatal("hint ausente en pedido complejo explícito")
	}
}

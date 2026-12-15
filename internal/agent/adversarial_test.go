package agent

import (
	"testing"

	"github.com/iglm/chase/internal/web"
)

func TestAdversarialIntentVariants(t *testing.T) {
	webCases := []string{
		"lucas mateo tabares buscalo enlaweb",
		"precio del cafe buskalo porfa",
		"dime quien es lucas mateo tabares",
		"quien es lucas mateo tabares",
		"en internet busca lucas mateo tabares",
		"por favor busca precio del cafe",
		"cuanto vale el dolar hoy",
		"precio del cafe hoy",
	}
	for _, c := range webCases {
		if _, _, ok := naturalWebIntent(c); !ok {
			t.Errorf("debio ir a web: %q", c)
		}
	}
}

func TestSynthesisProblemGate(t *testing.T) {
	results := []web.Result{{Title: "Lucas Mateo Tabares Franco", URL: "https://lucasmateo.cloud/", Snippet: "ingeniero agronomo autor"}}
	if synthesisProblem("No es una figura publica [https://lucasmateo.cloud/]", "Lucas Mateo Tabares", results) == "" {
		t.Fatal("denial debio bloquearse")
	}
	if synthesisProblem("Es autor [https://inventado.example/x]", "Lucas Mateo Tabares", results) == "" {
		t.Fatal("cita inventada debio bloquearse")
	}
	if synthesisProblem("Es autor [https://lucasmateo.cloud/]", "Lucas Mateo Tabares", results) != "" {
		t.Fatal("sintesis valida bloqueada")
	}
}

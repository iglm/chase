package semsearch

import (
	"strings"
	"testing"
)

func TestRerankHybridMMRPrefersRelevanceAndDiversity(t *testing.T) {
	docs := []string{
		"fertilización con nitrógeno para café en ladera",
		"fertilización con nitrógeno para café en ladera húmeda",
		"riego por goteo y balance hídrico en cultivo de café",
		"receta de pastel de chocolate con fresas",
	}
	res := RerankHybridMMR("abonado y riego en café", docs, 3, 0.70)
	if len(res) != 3 {
		t.Fatalf("expected 3 results, got %d", len(res))
	}
	if strings.Contains(res[0].Text, "pastel") {
		t.Fatalf("irrelevant doc ranked first: %+v", res[0])
	}
	// MMR should pull in riego alongside fertilización inside top 3.
	foundRiego := false
	for _, r := range res {
		if strings.Contains(r.Text, "riego") {
			foundRiego = true
		}
	}
	if !foundRiego {
		t.Fatalf("expected diversity doc 'riego' in top 3: %+v", res)
	}
}

func TestDecideVerdicts(t *testing.T) {
	res := Decide("desplegar backend en servidor económico", []DecisionCandidate{
		{Name: "binario-go", Description: "binario único Go liviano en servidor económico", HasEvidence: true, FreshnessDays: 5, Risk: "bajo"},
		{Name: "cluster-pesado", Description: "cluster grande con alto costo y riesgo", HasEvidence: false, Risk: "alto"},
	})
	if res.Verdict != "elegir" || res.Winner != "binario-go" {
		t.Fatalf("expected elegir binario-go, got %+v", res)
	}

	risky := Decide("borrar base de datos producción", []DecisionCandidate{
		{Name: "drop-db", Description: "borrar base de datos producción ahora", HasEvidence: true, Risk: "alto"},
		{Name: "backup-first", Description: "respaldo previo antes de tocar datos", HasEvidence: true, Risk: "bajo"},
	})
	if risky.Verdict != "elegir" && risky.Verdict != "confirmar" {
		t.Fatalf("unexpected verdict for risky decision: %+v", risky)
	}
	if risky.Winner == "drop-db" && risky.Verdict != "confirmar" {
		t.Fatalf("high risk winner must require confirmation: %+v", risky)
	}

	empty := Decide("algo", nil)
	if empty.Verdict != "abstenerse" {
		t.Fatalf("expected abstenerse for empty candidates, got %+v", empty)
	}
}

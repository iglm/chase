package workstyle

import (
	"errors"
	"strings"
	"testing"
)

const complexReq = "Hazme un plan y una estrategia con presupuesto y riesgos para vender el curso, paso a paso"
const goodDraft = "Hechos verificados: el curso tiene 10 módulos. Supuestos: precio inicial bajo. " +
	"Desconocido: demanda real. Riesgo mayor: publicar sin validar. Siguiente paso: preventa a 5 productores " +
	"con alternativa de bajar el precio si no hay respuesta, y recomendación de medir antes de escalar el gasto."

func TestWorkstyleCritiqueSimpleNoRoundsNoNoise(t *testing.T) {
	c := SelfCritique(CritiqueInput{Request: "hola, ¿qué hora es?", Draft: "Son las 3."})
	if c.Complex || len(c.Rondas) != 0 || c.InformeMejoras() != "" || c.PensamientosLine() != "" {
		t.Fatalf("pedido simple con ruido: %+v", c)
	}
}

func TestWorkstyleCritiqueComplexTwoRoundsVisibleOnlyInforme(t *testing.T) {
	c := SelfCritique(CritiqueInput{Request: complexReq, Draft: goodDraft})
	if !c.Complex || len(c.Rondas) != 2 {
		t.Fatalf("complejo sin 2 rondas: %+v", c)
	}
	inf := c.InformeMejoras()
	if !strings.Contains(inf, "Informe de Mejoras") || !strings.Contains(inf, "/100") {
		t.Fatalf("informe incompleto: %q", inf)
	}
	// Role notes are internal: their job text must not leak visible.
	for _, r := range Roles() {
		if strings.Contains(inf, r.Job) || strings.Contains(c.PensamientosLine(), r.Job) {
			t.Fatalf("nota interna del rol %s visible", r.Name)
		}
	}
	if err := c.Score.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestWorkstyleCritiqueDefectsLowerPrecision(t *testing.T) {
	c := SelfCritique(CritiqueInput{Request: complexReq, Draft: goodDraft,
		Defects: []string{"cita_no_verificada: [vault:99]"}})
	if c.Score.Precision >= 100 || c.Score.Descuentos["precisión"] == "" {
		t.Fatalf("defecto sin descuento explicado: %+v", c.Score)
	}
}

func TestWorkstyleCritiqueBudgetBoundsModelRounds(t *testing.T) {
	calls := 0
	improve := func(draft string, findings []string) (string, float64, error) {
		calls++
		return draft + " Siguiente paso medido con riesgo declarado y supuesto explícito.", 0.01, nil
	}
	// Budget covers exactly one of the two rounds.
	c := SelfCritique(CritiqueInput{Request: complexReq, Draft: "En conclusión, es importante destacar todo.",
		BudgetRemainingUSD: 0.015, CostPerRoundUSD: 0.01, Improve: improve})
	if calls != 1 || c.BudgetNote == "" || c.SpentUSD != 0.01 {
		t.Fatalf("presupuesto no acotó: calls=%d spent=%v note=%q", calls, c.SpentUSD, c.BudgetNote)
	}
	if !strings.Contains(c.InformeMejoras(), "presupuesto") {
		t.Fatal("el informe debe declarar el corte por presupuesto")
	}
	// Zero budget: improver never called, rounds deterministic.
	calls = 0
	c = SelfCritique(CritiqueInput{Request: complexReq, Draft: goodDraft,
		BudgetRemainingUSD: 0, CostPerRoundUSD: 0.01, Improve: improve})
	if calls != 0 || len(c.Rondas) != 2 {
		t.Fatalf("sin presupuesto se llamó al modelo: calls=%d rondas=%d", calls, len(c.Rondas))
	}
}

func TestWorkstyleCritiqueWorseImprovementDiscarded(t *testing.T) {
	improve := func(draft string, findings []string) (string, float64, error) {
		return "ok", 0.01, nil
	}
	c := SelfCritique(CritiqueInput{Request: complexReq, Draft: goodDraft,
		BudgetRemainingUSD: 1, CostPerRoundUSD: 0.01, Improve: improve})
	if c.Final != goodDraft {
		t.Fatalf("mejora peor aceptada: %q", c.Final)
	}
	fail := func(string, []string) (string, float64, error) { return "", 0, errors.New("red") }
	c = SelfCritique(CritiqueInput{Request: complexReq, Draft: goodDraft,
		BudgetRemainingUSD: 1, CostPerRoundUSD: 0.01, Improve: fail})
	if c.Final != goodDraft || len(c.Rondas) != 2 {
		t.Fatal("fallo de ronda debe conservar el borrador")
	}
}

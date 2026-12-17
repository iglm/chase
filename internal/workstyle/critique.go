package workstyle

// Autocrítica interna (Fase 3): los 6 roles trabajan por dentro y
// no hacen ruido. Lo único visible para el dueño es una línea en el
// bloque «🧠 Pensamientos» y, en pedidos complejos, el «Informe de
// Mejoras» con la puntuación 0-100 y las rondas aplicadas. Las
// notas internas de cada rol nunca se renderizan.
//
// Las dos rondas de mejora corren solo en pedidos complejos y
// acotadas por el presupuesto restante: si el presupuesto no da
// para una ronda con modelo, la ronda es determinista a 0 tokens
// (hallazgos concretos) y el informe lo declara. Nada se inventa:
// la puntuación sale de defectos comprobables del borrador.

import (
	"fmt"
	"strings"
)

// IsComplexRequest is the deterministic, 0-token gate for the
// six-role self-critique. Simple chat never pays for it.
func IsComplexRequest(msg string) bool {
	m := strings.ToLower(strings.TrimSpace(msg))
	if len([]rune(m)) >= 280 {
		return true
	}
	strong := []string{"plan", "estrategia", "analiza", "análisis", "analisis",
		"compara", "comparación", "diseña", "disena", "arquitectura",
		"presupuesto", "inversión", "inversion", "financiero", "código",
		"codigo", "programa", "informe", "propuesta", "decisión", "decision",
		"paso a paso", "ventajas y desventajas", "riesgos"}
	hits := 0
	for _, k := range strong {
		if strings.Contains(m, k) {
			hits++
		}
	}
	if hits >= 2 {
		return true
	}
	// Enumerated multi-part asks are complex even when short.
	return hits >= 1 && (strings.Count(m, "?") >= 2 || strings.Count(m, ";") >= 2)
}

// Improver is one model-backed improvement round. It returns the
// improved draft and its real cost; the critique only calls it
// when the remaining budget covers CostPerRoundUSD.
type Improver func(draft string, findings []string) (string, float64, error)

// CritiqueInput carries everything the internal roles may look at.
type CritiqueInput struct {
	Request string
	Draft   string
	// Defects are typed findings from the deterministic verifier
	// (citations, figures, format, secrets), already proven.
	Defects []string
	// BudgetRemainingUSD and CostPerRoundUSD bound model rounds.
	// CostPerRoundUSD <= 0 means deterministic rounds only.
	BudgetRemainingUSD float64
	CostPerRoundUSD    float64
	Improve            Improver
}

// Critique is the internal result. RoleNotes stay internal by
// design: only PensamientosLine and InformeMejoras are visible.
type Critique struct {
	Complex   bool
	Score     Score
	Rondas    []ImprovementRound
	Final     string
	RoleNotes map[string]string
	// BudgetNote declares honestly when budget cut the rounds.
	BudgetNote string
	SpentUSD   float64
}

var genericPhrases = []string{"en conclusión", "es importante destacar",
	"en el mundo actual", "cabe mencionar", "sin lugar a dudas",
	"en resumen, es fundamental"}

var actionHints = []string{"siguiente paso", "recomiendo", "haz ", "debes ",
	"conviene", "opción", "opcion", "alternativa", "riesgo"}

// scoreDraft grades the draft from checkable signals only.
func scoreDraft(in CritiqueInput, draft string) (Score, []string) {
	descuentos := map[string]string{}
	var findings []string
	precision, utilidad, originalidad, exhaustividad := 100, 100, 100, 100

	if n := len(in.Defects); n > 0 {
		precision -= min(60, 15*n)
		descuentos["precisión"] = fmt.Sprintf("%d defecto(s) del verificador: %s", n, strings.Join(in.Defects, "; "))
		findings = append(findings, "corregir defectos verificados: "+strings.Join(in.Defects, "; "))
	}
	low := strings.ToLower(draft)
	generic := 0
	for _, g := range genericPhrases {
		if strings.Contains(low, g) {
			generic++
		}
	}
	if generic > 0 {
		originalidad -= min(30, 10*generic)
		descuentos["originalidad"] = fmt.Sprintf("%d frase(s) genérica(s) sin dato propio", generic)
		findings = append(findings, "quitar frases genéricas y poner el dato concreto")
	}
	hasAction := false
	for _, h := range actionHints {
		if strings.Contains(low, h) {
			hasAction = true
			break
		}
	}
	if !hasAction {
		utilidad -= 25
		descuentos["utilidad"] = "no deja siguiente paso, recomendación ni alternativa accionable"
		findings = append(findings, "cerrar con siguiente paso concreto y alternativa")
	}
	reqRunes, draftRunes := len([]rune(in.Request)), len([]rune(draft))
	if draftRunes < 200 {
		exhaustividad -= 30
		descuentos["exhaustividad"] = "respuesta demasiado corta para un pedido complejo"
		findings = append(findings, "desarrollar las partes del pedido sin rellenar")
	} else if reqRunes > 0 && draftRunes < reqRunes {
		exhaustividad -= 15
		descuentos["exhaustividad"] = "la respuesta es más corta que el propio pedido"
		findings = append(findings, "cubrir cada parte pedida, declarando lo desconocido")
	}
	if !strings.Contains(low, "riesgo") && !strings.Contains(low, "supuesto") &&
		!strings.Contains(low, "desconocido") && !strings.Contains(low, "no sé") &&
		!strings.Contains(low, "no se sabe") {
		precision -= 10
		if descuentos["precisión"] == "" {
			descuentos["precisión"] = "no separa hechos, supuestos y desconocidos ni declara riesgos"
		}
		findings = append(findings, "separar hechos, supuestos y desconocidos; declarar el riesgo mayor")
	}
	return Score{Precision: precision, Utilidad: utilidad,
		Originalidad: originalidad, Exhaustividad: exhaustividad,
		Descuentos: descuentos}, findings
}

// SelfCritique runs the internal six-role pass. Simple requests get
// a score and no rounds, no visible report. Complex requests get
// up to two improvement rounds, budget permitting; a round only
// replaces the draft when the improved score is not worse.
func SelfCritique(in CritiqueInput) Critique {
	c := Critique{Complex: IsComplexRequest(in.Request), Final: in.Draft,
		RoleNotes: map[string]string{}}
	c.Score, _ = scoreDraft(in, in.Draft)
	if !c.Complex {
		return c
	}
	// Internal role notes: working material, never rendered.
	for _, r := range Roles() {
		c.RoleNotes[r.Name] = r.Job
	}
	remaining := in.BudgetRemainingUSD
	for round := 1; round <= 2; round++ {
		_, findings := scoreDraft(in, c.Final)
		if len(findings) == 0 {
			c.Rondas = append(c.Rondas, ImprovementRound{
				Cambios: []string{"sin hallazgos: el borrador ya cumple la lista de los 6 roles"}})
			continue
		}
		if in.Improve != nil && in.CostPerRoundUSD > 0 {
			if remaining < in.CostPerRoundUSD {
				c.BudgetNote = fmt.Sprintf("presupuesto restante (US$%.4f) no cubre otra ronda con modelo (US$%.4f); ronda %d determinista a 0 tokens",
					remaining, in.CostPerRoundUSD, round)
				c.Rondas = append(c.Rondas, ImprovementRound{Cambios: findings})
				continue
			}
			improved, cost, err := in.Improve(c.Final, findings)
			if err != nil || strings.TrimSpace(improved) == "" {
				c.Rondas = append(c.Rondas, ImprovementRound{
					Cambios: append(findings, "la ronda con modelo falló; se conserva el borrador anterior")})
				continue
			}
			remaining -= cost
			c.SpentUSD += cost
			newScore, _ := scoreDraft(in, improved)
			if newScore.Average() >= c.Score.Average() {
				c.Final, c.Score = improved, newScore
				c.Rondas = append(c.Rondas, ImprovementRound{Cambios: findings})
			} else {
				c.Rondas = append(c.Rondas, ImprovementRound{
					Cambios: append(findings, "la mejora bajó la puntuación; se descarta y queda la versión anterior")})
			}
			continue
		}
		// Deterministic round at 0 tokens: findings are the changes
		// the roles demand; the draft is not silently rewritten.
		c.Rondas = append(c.Rondas, ImprovementRound{Cambios: findings})
	}
	c.Score, _ = scoreDraft(in, c.Final)
	return c
}

// PensamientosLine is the only critique trace allowed inside the
// visible «🧠 Pensamientos» block: one short line, no role noise.
func (c Critique) PensamientosLine() string {
	if !c.Complex {
		return ""
	}
	return fmt.Sprintf("• Autocrítica interna (6 roles): %.0f/100 tras %d ronda(s) de mejora.",
		c.Score.Average(), len(c.Rondas))
}

// InformeMejoras is the visible improvement report for complex
// requests. Empty for simple ones: no noise where it adds nothing.
func (c Critique) InformeMejoras() string {
	if !c.Complex {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n📋 Informe de Mejoras\n")
	b.WriteString(c.Score.Render())
	for i, r := range c.Rondas {
		fmt.Fprintf(&b, "- ronda %d: %s\n", i+1, strings.Join(r.Cambios, "; "))
	}
	if c.BudgetNote != "" {
		b.WriteString("- presupuesto: " + c.BudgetNote + "\n")
	}
	if c.SpentUSD > 0 {
		fmt.Fprintf(&b, "- coste de la autocrítica: US$%.4f\n", c.SpentUSD)
	}
	return strings.TrimRight(b.String(), "\n")
}

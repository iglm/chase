package model

// Escalación por dificultad (Fase 2): clasificador determinista a
// 0 tokens que elige tier micro/estándar/fuerte por señales del
// pedido, respetando el presupuesto duro: si el costo estimado no
// cabe en lo que queda del día, el tier baja; sin presupuesto no se
// llama. El chat simple nunca activa el tier fuerte.

import (
	"context"
	"strings"
)

// Tier es el nivel de modelo elegido por dificultad.
type Tier string

const (
	TierMicro    Tier = "micro"
	TierEstandar Tier = "estandar"
	TierFuerte   Tier = "fuerte"
)

// DifficultySignals son las señales deterministas del turno. El
// llamador las llena sin gastar tokens: texto, pasos del plan,
// fallo de verificación previo y presupuesto restante/estimado.
type DifficultySignals struct {
	Text            string
	Steps           int  // pasos del plan o sub-tareas declaradas
	VerifyFailed    bool // el verificador rechazó la respuesta previa
	BudgetRemaining int  // tokens que quedan hoy; <0 = sin dato
	EstimatedCost   int  // costo estimado del turno en el tier elegido
	ExplicitStrong  bool // el dueño pidió el tier fuerte en llano
}

// TierDecision es la elección con su motivo auditable.
type TierDecision struct {
	Tier            Tier
	Strong          bool   // true solo en tier fuerte
	ReasoningEffort string // low | medium | high
	Score           int
	Reasons         []string
	Downgraded      bool // bajó de tier por presupuesto
	Allowed         bool // false = sin presupuesto, no llamar
}

var (
	codeSignals    = []string{"código", "codigo", "función", "funcion", "bug", "error de compilación", "refactor", "algoritmo", "sql", "regex", "api ", "endpoint", "goroutine", "concurrencia"}
	financeSignals = []string{"vpn", "tir", "inversión", "inversion", "crédito", "credito", "tasa de interés", "flujo de caja", "amortización", "amortizacion", "rentabilidad", "presupuesto de obra"}
	hardSignals    = []string{"demuestra", "demostrar", "optimiza", "optimizar", "compara y decide", "estrategia", "diagnóstico diferencial", "diagnostico diferencial", "causa raíz", "causa raiz", "plan completo", "audita", "auditoría", "auditoria"}
)

// ClassifyDifficulty puntúa señales y elige tier. Umbrales:
// score >= 6 fuerte, >= 3 estándar, resto micro. Presupuesto duro:
// costo estimado mayor que lo restante baja un tier por vez; sin
// resto (0) no se permite llamada alguna.
func ClassifyDifficulty(sig DifficultySignals) TierDecision {
	text := strings.ToLower(sig.Text)
	score := 0
	var reasons []string
	runes := len([]rune(sig.Text))
	switch {
	case runes > 4000:
		score += 3
		reasons = append(reasons, "texto muy largo")
	case runes > 1200:
		score += 2
		reasons = append(reasons, "texto largo")
	case runes > 400:
		score += 1
		reasons = append(reasons, "texto medio")
	}
	switch {
	case sig.Steps >= 6:
		score += 3
		reasons = append(reasons, "muchos pasos")
	case sig.Steps >= 3:
		score += 2
		reasons = append(reasons, "varios pasos")
	case sig.Steps == 2:
		score++
		reasons = append(reasons, "dos pasos")
	}
	for _, group := range []struct {
		name  string
		words []string
		pts   int
	}{
		{"código", codeSignals, 2},
		{"finanzas", financeSignals, 2},
		{"razonamiento duro", hardSignals, 2},
	} {
		for _, w := range group.words {
			if strings.Contains(text, w) {
				score += group.pts
				reasons = append(reasons, group.name)
				break
			}
		}
	}
	if sig.VerifyFailed {
		score += 3
		reasons = append(reasons, "fallo de verificación previo")
	}
	if sig.ExplicitStrong {
		score += 6
		reasons = append(reasons, "tier fuerte pedido por el dueño")
	}

	tier := TierMicro
	switch {
	case score >= 6:
		tier = TierFuerte
	case score >= 3:
		tier = TierEstandar
	}

	dec := TierDecision{Score: score, Reasons: reasons, Allowed: true}
	// Presupuesto duro: degradar tier hasta que el estimado quepa.
	// El estimado se reescala por tier (fuerte=1, estándar=1/2,
	// micro=1/4) como aproximación determinista y conservadora.
	if sig.BudgetRemaining == 0 {
		dec.Allowed = false
		dec.Reasons = append(dec.Reasons, "sin presupuesto: no se llama")
	} else if sig.BudgetRemaining > 0 && sig.EstimatedCost > 0 {
		cost := sig.EstimatedCost
		for cost > sig.BudgetRemaining && tier != TierMicro {
			if tier == TierFuerte {
				tier = TierEstandar
			} else {
				tier = TierMicro
			}
			cost /= 2
			dec.Downgraded = true
		}
		if cost > sig.BudgetRemaining {
			dec.Allowed = false
			dec.Reasons = append(dec.Reasons, "ni el tier micro cabe en el presupuesto")
		} else if dec.Downgraded {
			dec.Reasons = append(dec.Reasons, "tier degradado por presupuesto duro")
		}
	}
	dec.Tier = tier
	dec.Strong = tier == TierFuerte
	switch tier {
	case TierFuerte:
		dec.ReasoningEffort = "high"
	case TierEstandar:
		dec.ReasoningEffort = "medium"
	default:
		dec.ReasoningEffort = "low"
	}
	return dec
}

// AskMessagesTier clasifica, respeta el presupuesto y llama con el
// tier y el reasoning_effort elegidos. Sin presupuesto devuelve
// error declarado sin tocar la red.
func (c *Client) AskMessagesTier(system, user string, sig DifficultySignals, maxOutput int) (string, int, int, TierDecision, error) {
	return c.AskMessagesTierContext(context.Background(), system, user, sig, maxOutput)
}

// AskMessagesTierContext es AskMessagesTier con cancelación
// propagada hasta la petición HTTP.
func (c *Client) AskMessagesTierContext(ctx context.Context, system, user string, sig DifficultySignals, maxOutput int) (string, int, int, TierDecision, error) {
	if sig.Text == "" {
		sig.Text = user
	}
	dec := ClassifyDifficulty(sig)
	if !dec.Allowed {
		return "", 0, 0, dec, errNoBudget
	}
	// Perfil tiny: la escalación también pagina a la ventana
	// real; ir directo con max_tokens grande era otro 400 de
	// contexto del motor local.
	if c.ProfileFor(dec.Strong) == ProfileTiny {
		ans, in, out, err := c.ManagedAskMessagesContext(ctx, system, user, dec.Strong, maxOutput)
		return ans, in, out, dec, err
	}
	ans, in, out, err := c.askMessagesEffort(ctx, system, user, dec.Strong, maxOutput, dec.ReasoningEffort)
	return ans, in, out, dec, err
}

var errNoBudget = &budgetError{}

type budgetError struct{}

func (*budgetError) Error() string {
	return "presupuesto duro: el turno no cabe en lo que queda hoy; lo local sigue a 0 tokens"
}

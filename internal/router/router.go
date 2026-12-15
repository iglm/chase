// Package router answers frequent intents deterministically, with
// zero model tokens: time, date, budget status, memory search and
// help. The model is the last resort, not the first step. This is
// the single biggest token saver versus a history-stuffing agent.
package router

import (
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/memory"
)

// Result of routing one message.
type Result struct {
	Handled bool // true = answered without the model (0 tokens)
	Answer  string
	Route   string // deterministic | memory | model
}

// Router holds the dependencies deterministic answers need.
type Router struct {
	Store       *memory.Store
	BudgetToday func() (used, limit int)
	Now         func() time.Time
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")

func norm(s string) string {
	return accents.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// Route tries deterministic intents first, then memory search.
// Only when both miss does the caller spend tokens on a model.
func (r *Router) Route(msg string) Result {
	q := norm(msg)
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}
	switch {
	case q == "ayuda" || q == "help" || q == "/help":
		return Result{true, "Puedo responder sin gastar tokens: hora, fecha, presupuesto, " +
			"buscar en memoria (\"busca: <tema>\") y GemBridge opcional (\"gembridge: estado\"). Lo demás va al modelo con presupuesto cerrado.", "deterministic"}
	case strings.Contains(q, "que hora") || q == "hora" || strings.Contains(q, "what time"):
		return Result{true, "Son las " + now().Format("15:04") + ".", "deterministic"}
	case strings.Contains(q, "que dia") || strings.Contains(q, "fecha") || strings.Contains(q, "what day"):
		return Result{true, "Hoy es " + now().Format("2006-01-02") + ".", "deterministic"}
	case strings.Contains(q, "presupuesto") || strings.Contains(q, "tokens") || strings.Contains(q, "budget"):
		if r.BudgetToday != nil {
			used, limit := r.BudgetToday()
			return Result{true, fmt.Sprintf("Tokens hoy: %d de %d (%.0f%%).", used, limit,
				100*float64(used)/float64(limit)), "deterministic"}
		}
	case strings.HasPrefix(q, "busca:") || strings.HasPrefix(q, "search:"):
		topic := strings.TrimSpace(msg[strings.Index(msg, ":")+1:])
		if r.Store != nil {
			snips := r.Store.Search(topic, 4000)
			if len(snips) == 0 {
				return Result{true, "Sin resultados en memoria para: " + topic, "memory"}
			}
			var b strings.Builder
			for _, s := range snips {
				fmt.Fprintf(&b, "[%s] %s\n\n", s.Path, s.Text)
			}
			return Result{true, strings.TrimSpace(b.String()), "memory"}
		}
	}
	return Result{Handled: false, Route: "model"}
}

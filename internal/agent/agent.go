// Package agent is the shared core behind every channel (CLI,
// Telegram): deterministic router first (0 tokens), then memory
// snippets packed under a hard budget, then the cheap model tier.
// Channels never reimplement this flow.
package agent

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/router"
)

// Agent answers one message at a time. It keeps no conversation
// history: history is exactly what makes heavy agents burn tokens.
type Agent struct {
	Store  *memory.Store
	Ledger *budget.Ledger
	Limits budget.Limits
	Client *model.Client
	Router *router.Router
}

// New wires an agent over a cerebro directory and a ledger path.
func New(cerebro, ledgerPath string) (*Agent, error) {
	store, err := memory.Load(cerebro)
	if err != nil {
		return nil, fmt.Errorf("memoria: %w", err)
	}
	lim := budget.Default()
	ledger := budget.NewLedger(ledgerPath)
	a := &Agent{Store: store, Ledger: ledger, Limits: lim, Client: model.FromEnv()}
	a.Router = &router.Router{Store: store, BudgetToday: func() (int, int) {
		used, _ := ledger.TodayTotal()
		return used, lim.MaxPerDay
	}}
	return a, nil
}

// Reply is one answer plus its accounting.
type Reply struct {
	Text   string
	Route  string // deterministic | memory | cheap | strong
	Input  int
	Output int
}

// Answer runs the full flow for one message.
func (a *Agent) Answer(msg string, strong bool) (Reply, error) {
	if res := a.Router.Route(msg); res.Handled {
		return Reply{Text: res.Answer, Route: res.Route}, nil
	}
	snips := a.Store.Search(msg, 6000)
	prompt, est := packer.Pack(msg, snips, a.Limits.MaxInputPerTurn)
	if err := a.Ledger.Check(a.Limits, est); err != nil {
		return Reply{Route: "budget"}, fmt.Errorf("presupuesto: %w", err)
	}
	if !a.Client.Available() {
		var b strings.Builder
		b.WriteString("Sin modelo configurado (SEVENAPI_API_KEY en el entorno). Memoria encontrada:")
		for _, s := range snips {
			fmt.Fprintf(&b, "\n\n[%s] %s", s.Path, s.Text)
		}
		return Reply{Text: b.String(), Route: "memory"}, nil
	}
	answer, inTok, outTok, err := a.Client.Ask(prompt, strong, a.Limits.MaxOutputPerTurn)
	if err != nil {
		return Reply{Route: "model"}, fmt.Errorf("modelo: %w", err)
	}
	route := "cheap"
	if strong {
		route = "strong"
	}
	_ = a.Ledger.Record(budget.Entry{Model: route, Input: inTok, Output: outTok, Route: route, Question: msg})
	return Reply{Text: answer, Route: route, Input: inTok, Output: outTok}, nil
}

// Dry shows the packed prompt and estimate without calling anything.
func (a *Agent) Dry(msg string) (prompt string, estTokens, snippets int) {
	snips := a.Store.Search(msg, 6000)
	prompt, estTokens = packer.Pack(msg, snips, a.Limits.MaxInputPerTurn)
	return prompt, estTokens, len(snips)
}

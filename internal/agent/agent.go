// Package agent is the shared core behind every channel (CLI,
// Telegram, WhatsApp): deterministic router first (0 tokens), then
// the OPTIONAL GemBridge hands on the owner's server when explicitly
// asked, then memory snippets packed under a hard budget, then the
// cheap model tier. GemBridge is never a dependency: disabled, down
// or slow all fall back to the local deterministic/memory path.
// Channels never reimplement this flow.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/gembridge"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/router"
)

// Bridge is the optional GemBridge surface the agent needs. Tests
// inject fakes; production uses gembridge.Client from the env.
type Bridge interface {
	Enabled() bool
	ListTools(ctx context.Context) ([]string, error)
	CallTool(ctx context.Context, name string, args map[string]any) (string, error)
}

// Agent answers one message at a time. It keeps no conversation
// history: history is exactly what makes heavy agents burn tokens.
type Agent struct {
	Store  *memory.Store
	Ledger *budget.Ledger
	Limits budget.Limits
	Client *model.Client
	Router *router.Router
	Bridge Bridge // optional; nil/disabled = fully local
}

// New wires an agent over a cerebro directory and a ledger path.
func New(cerebro, ledgerPath string) (*Agent, error) {
	store, err := memory.Load(cerebro)
	if err != nil {
		return nil, fmt.Errorf("memoria: %w", err)
	}
	lim := budget.Default()
	ledger := budget.NewLedger(ledgerPath)
	a := &Agent{Store: store, Ledger: ledger, Limits: lim, Client: model.FromEnv(),
		Bridge: gembridge.FromEnvClient()}
	a.Router = &router.Router{Store: store, BudgetToday: func() (int, int) {
		used, _ := ledger.TodayTotal()
		return used, lim.MaxPerDay
	}}
	return a, nil
}

// Reply is one answer plus its accounting.
type Reply struct {
	Text   string
	Route  string // deterministic | memory | gembridge | gembridge-fallback | cheap | strong
	Input  int
	Output int
}

// localFallback answers from cerebro memory only (0 model tokens)
// when GemBridge is absent or unreachable. Chase never goes silent
// just because the server did.
func (a *Agent) localFallback(topic, note string) Reply {
	var b strings.Builder
	b.WriteString(note)
	snips := a.Store.Search(topic, 4000)
	if len(snips) == 0 {
		b.WriteString("\n\nSin resultados en la memoria local para: " + topic +
			" / No local memory hits for: " + topic)
	}
	for _, s := range snips {
		fmt.Fprintf(&b, "\n\n[%s] %s", s.Path, s.Text)
	}
	return Reply{Text: b.String(), Route: "gembridge-fallback"}
}

// bridgeAnswer handles explicit "gembridge: ..." intents only.
// Ordinary questions never touch the server, so token cost and
// availability stay exactly as local as before.
//
//	gembridge:                  -> tool names (read-only marked)
//	gembridge: estado           -> same
//	gembridge: <tool> {json}    -> one allowlisted read-only call
func (a *Agent) bridgeAnswer(rest string) (Reply, bool) {
	rest = strings.TrimSpace(rest)
	if a.Bridge == nil || !a.Bridge.Enabled() {
		topic := rest
		if topic == "" || topic == "estado" || topic == "status" ||
			topic == "herramientas" || topic == "tools" {
			topic = "gembridge servidor"
		}
		return a.localFallback(topic,
			"GemBridge no está configurado (CHASE_GEMBRIDGE_URL); sigo en local, sin depender del servidor."+
				" / GemBridge is not configured; answering locally."), true
	}
	ctx := context.Background()
	if rest == "" || rest == "estado" || rest == "status" ||
		rest == "herramientas" || rest == "tools" {
		tools, err := a.Bridge.ListTools(ctx)
		if err != nil {
			return a.localFallback("gembridge servidor",
				"GemBridge no respondió ("+shortErr(err)+"); sigo en local."+
					" / GemBridge did not answer; answering locally."), true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "GemBridge OK · %d herramientas (solo lectura invocable por defecto):", len(tools))
		for i, t := range tools {
			if i >= 50 {
				b.WriteString("\n…")
				break
			}
			b.WriteString("\n- " + t)
		}
		return Reply{Text: b.String(), Route: "gembridge"}, true
	}
	tool, argText, _ := strings.Cut(rest, " ")
	args := map[string]any{}
	if argText = strings.TrimSpace(argText); argText != "" {
		if err := json.Unmarshal([]byte(argText), &args); err != nil {
			return Reply{Text: "Argumentos inválidos: usa JSON, ej. gembridge: " + tool +
				` {"limit":5}`, Route: "gembridge"}, true
		}
	}
	out, err := a.Bridge.CallTool(ctx, tool, args)
	if err != nil {
		return a.localFallback(tool+" "+argText,
			"GemBridge no pudo ("+shortErr(err)+"); sigo en local."+
				" / GemBridge call failed; answering locally."), true
	}
	if strings.TrimSpace(out) == "" {
		out = "(sin salida / no output)"
	}
	return Reply{Text: out, Route: "gembridge"}, true
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 160 {
		s = s[:160] + "…"
	}
	return s
}

// Answer runs the full flow for one message.
func (a *Agent) Answer(msg string, strong bool) (Reply, error) {
	if res := a.Router.Route(msg); res.Handled {
		return Reply{Text: res.Answer, Route: res.Route}, nil
	}
	if rest, ok := strings.CutPrefix(strings.TrimSpace(msg), "gembridge:"); ok {
		rep, _ := a.bridgeAnswer(rest)
		return rep, nil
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

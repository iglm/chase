// agente-liviano: token-light personal agent over a cerebro memory.
//
// Flow per message: deterministic router (0 tokens) -> memory search
// (0 tokens) -> packed prompt under a hard budget -> cheap model ->
// ledger. The model never sees history, skill bodies or tool dumps.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/iglm/agente-liviano-go/internal/budget"
	"github.com/iglm/agente-liviano-go/internal/memory"
	"github.com/iglm/agente-liviano-go/internal/model"
	"github.com/iglm/agente-liviano-go/internal/packer"
	"github.com/iglm/agente-liviano-go/internal/router"
)

func main() {
	cerebro := flag.String("cerebro", "examples/cerebro", "cerebro memory directory")
	ledgerPath := flag.String("ledger", "", "token ledger JSONL (default <cerebro>/.ledger.jsonl)")
	strong := flag.Bool("strong", false, "use the strong model tier")
	dry := flag.Bool("dry", false, "show the packed prompt and token estimate, call nothing")
	flag.Parse()
	msg := strings.Join(flag.Args(), " ")
	if msg == "" {
		fmt.Fprintln(os.Stderr, "uso: agente [-cerebro DIR] [-dry] [-strong] <mensaje>")
		os.Exit(2)
	}
	if *ledgerPath == "" {
		*ledgerPath = filepath.Join(*cerebro, ".ledger.jsonl")
	}
	lim := budget.Default()
	ledger := budget.NewLedger(*ledgerPath)
	store, err := memory.Load(*cerebro)
	if err != nil {
		fmt.Fprintln(os.Stderr, "memoria:", err)
		os.Exit(1)
	}
	r := &router.Router{Store: store, BudgetToday: func() (int, int) {
		used, _ := ledger.TodayTotal()
		return used, lim.MaxPerDay
	}}
	if res := r.Route(msg); res.Handled {
		fmt.Println(res.Answer)
		fmt.Fprintf(os.Stderr, "[ruta %s · 0 tokens]\n", res.Route)
		return
	}
	snips := store.Search(msg, 6000)
	prompt, est := packer.Pack(msg, snips, lim.MaxInputPerTurn)
	if *dry {
		fmt.Println(prompt)
		fmt.Fprintf(os.Stderr, "[dry · ~%d tokens de entrada · %d fragmentos]\n", est, len(snips))
		return
	}
	if err := ledger.Check(lim, est); err != nil {
		fmt.Fprintln(os.Stderr, "presupuesto:", err)
		os.Exit(1)
	}
	client := model.FromEnv()
	if !client.Available() {
		fmt.Println("Sin modelo configurado (AGENTE_API_KEY / AGENTE_MODEL_CHEAP). " +
			"Memoria encontrada:")
		for _, s := range snips {
			fmt.Printf("[%s] %s\n\n", s.Path, s.Text)
		}
		return
	}
	answer, inTok, outTok, err := client.Ask(prompt, *strong, lim.MaxOutputPerTurn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "modelo:", err)
		os.Exit(1)
	}
	route := "cheap"
	if *strong {
		route = "strong"
	}
	_ = ledger.Record(budget.Entry{Model: route, Input: inTok, Output: outTok, Route: route, Question: msg})
	fmt.Println(answer)
	fmt.Fprintf(os.Stderr, "[ruta %s · %d+%d tokens]\n", route, inTok, outTok)
}

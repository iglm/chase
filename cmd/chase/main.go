// Chase: token-light personal agent over a cerebro memory.
//
// Channels: one-shot CLI and Telegram long polling (-telegram).
// Flow per message: deterministic router (0 tokens) -> memory search
// (0 tokens) -> packed prompt under a hard budget -> cheap model ->
// ledger. The model never sees history, skill bodies or tool dumps.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/telegram"
	"github.com/iglm/chase/internal/whatsapp"
)

func main() {
	cerebro := flag.String("cerebro", "examples/cerebro", "cerebro memory directory")
	ledgerPath := flag.String("ledger", "", "token ledger JSONL (default <cerebro>/.ledger.jsonl)")
	strong := flag.Bool("strong", false, "use the strong model tier")
	dry := flag.Bool("dry", false, "show the packed prompt and token estimate, call nothing")
	wa := flag.Bool("whatsapp", false, "run the WhatsApp webhook channel (CHASE_WHATSAPP_*)")
	tg := flag.Bool("telegram", false, "run the Telegram channel (CHASE_TELEGRAM_BOT_TOKEN + CHASE_TELEGRAM_ALLOWED_IDS)")
	flag.Parse()
	if *ledgerPath == "" {
		*ledgerPath = filepath.Join(*cerebro, ".ledger.jsonl")
	}
	a, err := agent.New(*cerebro, *ledgerPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *wa {
		ch := whatsapp.New(whatsapp.FromEnv(), a)
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := ch.Run(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "whatsapp:", err)
			os.Exit(2)
		}
		return
	}
	if *tg {
		offset := filepath.Join(filepath.Dir(*ledgerPath), ".telegram-offset")
		bot := telegram.New(telegram.FromEnv(offset), a)
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := bot.Run(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "telegram:", err)
			os.Exit(2)
		}
		return
	}
	msg := strings.Join(flag.Args(), " ")
	if msg == "" {
		fmt.Fprintln(os.Stderr, "uso: chase [-cerebro DIR] [-dry] [-strong] <mensaje> | chase -telegram | chase -whatsapp")
		os.Exit(2)
	}
	if *dry {
		prompt, est, n := a.Dry(msg)
		fmt.Println(prompt)
		fmt.Fprintf(os.Stderr, "[dry · ~%d tokens de entrada · %d fragmentos]\n", est, n)
		return
	}
	rep, err := a.Answer(msg, *strong)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(rep.Text)
	fmt.Fprintf(os.Stderr, "[ruta %s · %d+%d tokens]\n", rep.Route, rep.Input, rep.Output)
}

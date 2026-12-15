// Chase: token-light personal agent over a cerebro memory.
//
// Channels: one-shot CLI and Telegram long polling (-telegram).
// Flow per message: deterministic router (0 tokens) -> memory search
// (0 tokens) -> packed prompt under a hard budget -> cheap model ->
// ledger. The model never sees history, skill bodies or tool dumps.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/setup"
	"github.com/iglm/chase/internal/telegram"
	"github.com/iglm/chase/internal/whatsapp"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// `chase setup` is the guided installer (Hermes-style wizard):
	// API key, Telegram/WhatsApp channels, owner, optional GemBridge.
	setupMode := false
	if len(os.Args) > 1 && os.Args[1] == "setup" {
		setupMode = true
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}
	cerebro := flag.String("cerebro", envOr("CHASE_CEREBRO", "examples/cerebro"), "cerebro memory directory")
	ledgerPath := flag.String("ledger", os.Getenv("CHASE_LEDGER"), "token ledger JSONL (default <cerebro>/.ledger.jsonl)")
	setupFlag := flag.Bool("setup", false, "run the guided installer wizard")
	setupOut := flag.String("setup-out", "chase.env", "env file the installer writes (0600)")
	setupLang := flag.String("setup-lang", "", "installer language: es or en (default: ask)")
	setupForce := flag.Bool("setup-force", false, "installer overwrites the env file without asking (backup kept)")
	strong := flag.Bool("strong", false, "use the strong model tier")
	dry := flag.Bool("dry", false, "show the packed prompt and token estimate, call nothing")
	wa := flag.Bool("whatsapp", false, "run the WhatsApp webhook channel (CHASE_WHATSAPP_*)")
	tg := flag.Bool("telegram", false, "run the Telegram channel (CHASE_TELEGRAM_BOT_TOKEN; access by owner pairing)")
	tgApprove := flag.String("telegram-approve", "", "approve a Telegram pairing code or user ID, then exit")
	tgDeny := flag.String("telegram-deny", "", "deny a Telegram pairing code or user ID, then exit")
	tgRevoke := flag.Int64("telegram-revoke", 0, "revoke an approved Telegram user ID, then exit")
	tgOwner := flag.Int64("telegram-owner", 0, "enroll a Telegram user ID as owner (bootstrap), then exit")
	tgUsers := flag.Bool("telegram-users", false, "list Telegram owners/approved/pending, then exit")
	version := flag.Bool("version", false, "print Chase version and exit")
	sched := flag.Bool("scheduler", false, "run the safe cron daemon (allowlisted actions, budget, JSONL log)")
	usageDays := flag.Int("usage-days", 0, "print the real savings measurement for the last N days (14 = standard) and exit; 0 tokens")
	usageJSON := flag.Bool("usage-json", false, "with -usage-days, print the measurement as JSON instead of text")
	usageLang := flag.String("usage-lang", "es", "language of the usage report: es or en")
	flag.Parse()
	if *version {
		fmt.Println("Chase", buildinfo.Version)
		return
	}
	if setupMode || *setupFlag {
		if _, err := setup.Run(setup.Config{
			Lang: *setupLang, OutPath: *setupOut, Force: *setupForce,
			ReadSecret: readSecret,
		}); err != nil {
			fmt.Fprintln(os.Stderr, "setup:", err)
			os.Exit(1)
		}
		return
	}
	if *ledgerPath == "" {
		*ledgerPath = filepath.Join(*cerebro, ".ledger.jsonl")
	}
	// Access management from the server shell: the owner approves
	// pairing codes/IDs without Muse and without restarting the bot
	// (it reloads the access file on every message).
	if *tgApprove != "" || *tgDeny != "" || *tgRevoke != 0 || *tgOwner != 0 || *tgUsers {
		offset := filepath.Join(filepath.Dir(*ledgerPath), ".telegram-offset")
		store := &telegram.AccessStore{Path: telegram.DefaultStorePath(offset)}
		var err error
		switch {
		case *tgApprove != "":
			var uid int64
			uid, _, err = store.Approve(*tgApprove)
			if err == nil {
				fmt.Printf("aprobado ID %d\n", uid)
			}
		case *tgDeny != "":
			var uid int64
			uid, _, err = store.Deny(*tgDeny)
			if err == nil {
				fmt.Printf("negado ID %d\n", uid)
			}
		case *tgRevoke != 0:
			err = store.Revoke(*tgRevoke)
			if err == nil {
				fmt.Printf("revocado ID %d\n", *tgRevoke)
			}
		case *tgOwner != 0:
			err = store.AddOwner(*tgOwner)
			if err == nil {
				fmt.Printf("dueño enrolado ID %d\n", *tgOwner)
			}
		case *tgUsers:
			var st telegram.AccessState
			st, err = store.Load()
			if err == nil {
				fmt.Printf("dueños: %v\naprobados: %v\npendientes: %d\n", st.Owners, st.Approved, len(st.Pending))
				for _, p := range st.Pending {
					fmt.Printf("  pendiente ID %d vence %s\n", p.UserID, p.ExpiresAt.Format("15:04"))
				}
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "telegram-access:", err)
			os.Exit(1)
		}
		return
	}
	a, err := agent.New(*cerebro, *ledgerPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *usageDays > 0 {
		rep, err := a.Ledger.Report(*usageDays, time.Now(), budget.BaselineFromEnv())
		if err != nil {
			fmt.Fprintln(os.Stderr, "usage:", err)
			os.Exit(1)
		}
		if *usageJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fmt.Fprintln(os.Stderr, "usage:", err)
				os.Exit(1)
			}
			return
		}
		fmt.Println(agent.FormatUsageReport(rep, *usageLang))
		return
	}
	if *sched {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		fmt.Println("chase scheduler: trabajos allowlist, sin shell, presupuesto y log activos")
		tick := time.NewTicker(30 * time.Second)
		defer tick.Stop()
		for {
			for _, line := range a.RunDue(ctx, time.Now()) {
				fmt.Println(line)
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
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
		fmt.Fprintln(os.Stderr, "uso: chase setup | chase [-cerebro DIR] [-dry] [-strong] <mensaje> | chase -usage-days 14 [-usage-json] | chase -telegram | chase -whatsapp | chase -scheduler")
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

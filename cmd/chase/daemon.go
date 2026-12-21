package main

// Modo daemon (0.38, adopción RAM de jcode): UN proceso residente
// multiplexa telegram + scheduler + whatsapp + api/desktop como
// goroutines sobre UN agente y UN cerebro compartidos, en vez de
// un proceso completo por canal (tres copias del índice, skills y
// sesiones, y hasta tres motores locales). Los modos viejos
// (-telegram, -scheduler, -whatsapp, api, desktop) quedan intactos.
//
//	chase daemon [-daemon-channels telegram,scheduler,whatsapp,api,desktop]
//
// Sin lista explícita (ni CHASE_DAEMON_CHANNELS) arranca todos los
// canales configurados: telegram sin token y whatsapp sin
// configuración se saltan declarados, no tumban el daemon. Con
// lista explícita, un canal pedido sin configurar es error claro
// antes de arrancar nada. api+desktop comparten un solo servidor
// HTTP (la API ya sirve la UI desktop en / y /v1): una goroutine,
// no dos. El motor local sigue perezoso: arranca en la primera
// llamada real al modelo, venga del canal que venga.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/desktop"
	"github.com/iglm/chase/internal/telegram"
	"github.com/iglm/chase/internal/whatsapp"
)

var daemonChannelAliases = map[string]string{
	"telegram": "telegram", "tg": "telegram",
	"scheduler": "scheduler", "cron": "scheduler", "programador": "scheduler",
	"whatsapp": "whatsapp", "wa": "whatsapp",
	"api":     "api",
	"desktop": "desktop", "escritorio": "desktop",
}

// parseDaemonChannels normaliza la lista pedida; spec vacío =
// automático (todos los configurados).
func parseDaemonChannels(spec string) ([]string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return []string{"telegram", "scheduler", "whatsapp", "api", "desktop"}, nil
	}
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.FieldsFunc(spec, func(r rune) bool {
		return r == ',' || r == ' ' || r == ';'
	}) {
		name, ok := daemonChannelAliases[strings.ToLower(strings.TrimSpace(part))]
		if !ok {
			return nil, fmt.Errorf("canal de daemon desconocido %q (válidos: telegram, scheduler, whatsapp, api, desktop)", part)
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("daemon sin canales: pide al menos uno de telegram, scheduler, whatsapp, api, desktop")
	}
	return out, nil
}

func whatsappConfigured(cfg whatsapp.Config) bool {
	return len(cfg.AllowedNumbers) > 0 || cfg.VerifyToken != "" ||
		cfg.AppSecret != "" || cfg.WebhookSecret != "" ||
		cfg.AccessToken != "" || cfg.EvolutionURL != ""
}

// runScheduler es el bucle cron seguro compartido por -scheduler
// y por el daemon (antes vivía inline en main).
func runScheduler(ctx context.Context, a *agent.Agent) error {
	fmt.Println("chase scheduler: trabajos allowlist, sin shell, presupuesto y log activos")
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		for _, line := range a.RunDue(ctx, time.Now()) {
			fmt.Println(line)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

// runDaemon corre los canales pedidos como goroutines sobre el
// mismo agente. El primer error de un canal cancela a los demás
// y se devuelve; ctx cancelado (señal) cierra limpio.
func runDaemon(ctx context.Context, a *agent.Agent, ledgerPath, spec string) error {
	explicit := strings.TrimSpace(spec) != ""
	if !explicit {
		spec = os.Getenv("CHASE_DAEMON_CHANNELS")
		explicit = strings.TrimSpace(spec) != ""
	}
	channels, err := parseDaemonChannels(spec)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	for _, c := range channels {
		want[c] = true
	}
	// Validación previa: canal explícito sin configurar = error
	// antes de arrancar nada (fail closed, declarado).
	offset := filepath.Join(filepath.Dir(ledgerPath), ".telegram-offset")
	tgCfg := telegram.FromEnv(offset)
	waCfg := whatsapp.FromEnv()
	if want["telegram"] && tgCfg.Token == "" && explicit {
		return fmt.Errorf("daemon: pediste telegram pero falta CHASE_TELEGRAM_BOT_TOKEN")
	}
	if want["whatsapp"] && !whatsappConfigured(waCfg) && explicit {
		return fmt.Errorf("daemon: pediste whatsapp pero no hay configuración CHASE_WHATSAPP_* (allowlist o secretos)")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	errCh := make(chan error, len(channels)+1)
	launch := func(name string, fn func(context.Context) error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fn(ctx); err != nil && ctx.Err() == nil {
				errCh <- fmt.Errorf("%s: %w", name, err)
				cancel()
			}
		}()
	}

	var activos []string
	if want["telegram"] {
		if tgCfg.Token == "" {
			fmt.Println("chase daemon: telegram sin token, se salta (configura CHASE_TELEGRAM_BOT_TOKEN para incluirlo)")
		} else {
			activos = append(activos, "telegram")
			bot := telegram.New(tgCfg, a)
			launch("telegram", bot.Run)
		}
	}
	if want["scheduler"] {
		activos = append(activos, "scheduler")
		launch("scheduler", func(ctx context.Context) error { return runScheduler(ctx, a) })
	}
	if want["whatsapp"] {
		if !whatsappConfigured(waCfg) {
			fmt.Println("chase daemon: whatsapp sin configuración, se salta (CHASE_WHATSAPP_*)")
		} else {
			activos = append(activos, "whatsapp")
			ch := whatsapp.New(waCfg, a)
			launch("whatsapp", ch.Run)
		}
	}
	// api y desktop son el mismo servidor (UI en / + /v1): una
	// sola goroutine aunque se pidan los dos.
	switch {
	case want["api"] && want["desktop"]:
		activos = append(activos, "api+desktop")
		srv := desktop.New(a)
		if explicit {
			// Desktop pedido a propósito: su URL con token, como
			// en `chase desktop`. En automático no se imprime:
			// el token no debe quedar en el journal del servicio.
			addr := os.Getenv("CHASE_API_ADDR")
			if addr == "" {
				addr = "127.0.0.1:8765"
			}
			fmt.Printf("chase daemon: desktop en http://%s/?token=%s\n", addr, srv.Token)
		}
		launch("api+desktop", func(ctx context.Context) error { return srv.RunAPIContext(ctx, "") })
	case want["api"]:
		activos = append(activos, "api")
		srv := desktop.New(a)
		launch("api", func(ctx context.Context) error { return srv.RunAPIContext(ctx, "") })
	case want["desktop"]:
		activos = append(activos, "desktop")
		srv := desktop.New(a)
		launch("desktop", func(ctx context.Context) error { return srv.RunContext(ctx, false) })
	}
	if len(activos) == 0 {
		return fmt.Errorf("daemon sin canales activos: ninguno configurado")
	}
	// Hibernación idle compartida: sin turnos en ningún canal,
	// las cachés derivadas se sueltan y el heap vuelve al sistema.
	wg.Add(1)
	go func() {
		defer wg.Done()
		a.WatchIdle(ctx)
	}()
	fmt.Printf("chase daemon: un proceso, un agente y un cerebro compartidos; canales: %s\n",
		strings.Join(activos, ", "))
	wg.Wait()
	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}

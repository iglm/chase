package envfile

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Instance describes where this Chase process is running so the same
// agent can be wired universally (USB portable, Termux, server or
// desktop) without guessing which copy owns Telegram.
type Instance struct {
	Name         string // CHASE_INSTANCE_NAME or detected host kind
	Kind         string // usb | termux | server | desktop
	TelegramRole string // active | standby | off
	PortableRoot string
	Cerebro      string
	ConfigPath   string
}

// TelegramRole normalizes CHASE_TELEGRAM_ROLE. Default active keeps
// existing installs working; standby/off let USB/Termux copies share
// a cerebro without stealing getUpdates from the server bot (Telegram
// allows exactly one poller per bot token, others get HTTP 409).
func TelegramRole() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CHASE_TELEGRAM_ROLE"))) {
	case "standby", "espera", "reserva":
		return "standby"
	case "off", "no", "false", "0", "apagado":
		return "off"
	default:
		return "active"
	}
}

func detectKind(portable string) string {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("CHASE_INSTANCE_KIND"))); v != "" {
		return v
	}
	if portable != "" {
		return "usb"
	}
	if os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux") {
		return "termux"
	}
	if os.Getenv("INVOCATION_ID") != "" || os.Getenv("CHASE_SERVER") == "1" {
		return "server"
	}
	if exe, err := os.Executable(); err == nil {
		p := filepath.ToSlash(exe)
		if strings.HasPrefix(p, "/opt/chase/") || strings.HasPrefix(p, "/usr/local/bin/chase") {
			return "server"
		}
	}
	return "desktop"
}

// CurrentInstance resolves identity without printing any secret.
func CurrentInstance() Instance {
	portable := PortableRoot()
	kind := detectKind(portable)
	name := strings.TrimSpace(os.Getenv("CHASE_INSTANCE_NAME"))
	if name == "" {
		name = kind
		if h, err := os.Hostname(); err == nil && h != "" && kind != "usb" {
			name = kind + "-" + h
		}
	}
	cfg := ""
	for _, c := range Candidates() {
		if _, err := os.Stat(c); err == nil {
			cfg = c
			break
		}
	}
	if cfg == "" {
		cfg = DefaultSetupPath()
	}
	return Instance{
		Name: name, Kind: kind, TelegramRole: TelegramRole(),
		PortableRoot: portable, Cerebro: DefaultCerebro(), ConfigPath: cfg,
	}
}

// Describe renders the universal wiring in plain language (es/en).
func (i Instance) Describe(lang string) string {
	en := strings.HasPrefix(strings.ToLower(lang), "en")
	role := i.TelegramRole
	if en {
		return "Chase instance 🐶\n" +
			"• Name: " + i.Name + "\n• Where: " + i.Kind + " (" + runtime.GOOS + "/" + runtime.GOARCH + ")\n" +
			"• Telegram role: " + role + " (exactly one active poller per bot; standby copies never steal updates)\n" +
			"• Cerebro: " + i.Cerebro + "\n• Config: " + i.ConfigPath + "\n" +
			"• Universal wiring: same cerebro/config on USB, Termux or server; set CHASE_TELEGRAM_ROLE=standby on copies that must not poll."
	}
	return "Instancia de Chase 🐶\n" +
		"• Nombre: " + i.Name + "\n• Dónde corre: " + i.Kind + " (" + runtime.GOOS + "/" + runtime.GOARCH + ")\n" +
		"• Rol Telegram: " + role + " (solo una instancia activa por bot; las de espera nunca roban mensajes)\n" +
		"• Cerebro: " + i.Cerebro + "\n• Configuración: " + i.ConfigPath + "\n" +
		"• Cableado universal: mismo cerebro/config en USB, Termux o servidor; pon CHASE_TELEGRAM_ROLE=standby en las copias que no deben escuchar Telegram."
}

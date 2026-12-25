package config

import (
	"reflect"
	"testing"
)

func TestLoadValidAndTypos(t *testing.T) {
	cfg := Load([]string{
		"CHASE_DESKTOP_PORT=9090",
		"CHASE_DESKTOP_NO_OPEN=1",
		"CHASE_DESKTOP_ALLOW_HOSTS=a.ts.net, b.ts.net",
		"CHASE_AGENT_API_TOKEN=super-secret-value",
		"CHASE_LOCAL_ROOTS=/home/u/docs;/home/u/notas",
		"CHASE_MAX_INPUT_MIB=32",
		"CHASE_TELEGRAM_TOKEN=ignored-known-prefix",
		"CHASE_DESKTP_PORT=1234",
	})
	if cfg.DesktopPort != 9090 || !cfg.DesktopNoOpen || cfg.MaxInputMiB != 32 || !cfg.AgentAPITokenSet {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.DesktopAllowHosts, []string{"a.ts.net", "b.ts.net"}) {
		t.Fatalf("hosts: %+v", cfg.DesktopAllowHosts)
	}
	if !reflect.DeepEqual(cfg.UnknownVars, []string{"CHASE_DESKTP_PORT"}) {
		t.Fatalf("unknown vars: %+v", cfg.UnknownVars)
	}
}

func TestLoadInvalidRangeWarns(t *testing.T) {
	cfg := Load([]string{
		"CHASE_DESKTOP_PORT=99999",
		"CHASE_MAX_INPUT_MIB=0",
	})
	if cfg.DesktopPort != 8765 || cfg.MaxInputMiB != 16 || len(cfg.Warnings) != 2 {
		t.Fatalf("expected defaults + 2 warnings, got %+v", cfg)
	}
}

func TestSuggestVar(t *testing.T) {
	if got := SuggestVar("CHASE_DESKTP_PORT"); got != "CHASE_DESKTOP_PORT" {
		t.Fatalf("SuggestVar typo=%q want CHASE_DESKTOP_PORT", got)
	}
	if got := SuggestVar("COMPLETELY_UNRELATED_VAR"); got != "" {
		t.Fatalf("SuggestVar unrelated=%q want empty", got)
	}
}

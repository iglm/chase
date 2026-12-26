package modulos

import (
	"strings"
	"testing"
)

func TestRunSafeBlocksDangerousModules(t *testing.T) {
	blocked := []string{
		"wasm-ejecutar",
		"storage-gc",
		"red-http-get",
		"red-rest-get",
		"red-graphql",
		"ws-eco",
		"red-ping-tcp",
		"red-dns",
		"red-velocidad-lat",
		"pdf-texto",
		"zip-listar",
		"ics-leer",
		"eml-leer",
		"android-audit",
		"respaldo-probar",
	}
	for _, cmd := range blocked {
		if _, err := RunSafe([]string{cmd, "arg"}); err == nil || !strings.Contains(err.Error(), "PERMISSION_DENIED") {
			t.Errorf("expected PERMISSION_DENIED for %q, got %v", cmd, err)
		}
	}
	out, err := RunSafe([]string{"riego-vol", "10", "2"})
	if err != nil || !strings.Contains(out, "200.00 m3") {
		t.Fatalf("expected riego-vol allowed, got out=%q err=%v", out, err)
	}
	help, err := RunSafe([]string{"help"})
	if err != nil || !strings.Contains(help, "allowlist") && !strings.Contains(help, "Módulos seguros") {
		t.Fatalf("unexpected help: %q err=%v", help, err)
	}
}

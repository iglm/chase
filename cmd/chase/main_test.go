package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/iglm/chase/internal/envfile"
)

// Termux/Android: the launcher inserted the binary path as argv[1],
// so `chase setup` reached the router as a message starting with
// /data/data/com.termux/... and answered "comando no lo conozco".
func TestNormalizeArgsTermux(t *testing.T) {
	self := "/data/data/com.termux/files/usr/bin/chase"
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"chase", self, "setup"}, []string{"chase", "setup"}},
		{[]string{"chase", self}, []string{"chase"}},
		{[]string{"chase", self, "-version"}, []string{"chase", "-version"}},
		{[]string{"chase", "setup"}, []string{"chase", "setup"}},
		{[]string{"chase"}, []string{"chase"}},
		// A user message mentioning a chase path is not argv shift.
		{[]string{"chase", self, "hola"}, []string{"chase", self, "hola"}},
		{[]string{"chase", "cuanto es 2+2"}, []string{"chase", "cuanto es 2+2"}},
	}
	for _, c := range cases {
		got := normalizeArgs(append([]string{}, c.in...), self)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("normalizeArgs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// APK: [libchase.so -cerebro dir -ledger file desktop] debe abrir el
// desktop, no tratar "desktop" como mensaje (degradado sin modelo).
func TestReorderModeAfterFlagsAPK(t *testing.T) {
	in := []string{"libchase.so", "-cerebro", "/data/cerebro", "-ledger", "/data/ledger.jsonl", "desktop"}
	want := []string{"libchase.so", "desktop", "-cerebro", "/data/cerebro", "-ledger", "/data/ledger.jsonl"}
	if got := reorderModeAfterFlags(append([]string{}, in...)); !reflect.DeepEqual(got, want) {
		t.Errorf("reorder = %q, want %q", got, want)
	}
	msg := []string{"chase", "-cerebro", "/data/cerebro", "hola chase"}
	if got := reorderModeAfterFlags(append([]string{}, msg...)); !reflect.DeepEqual(got, msg) {
		t.Errorf("mensaje movido: %q", got)
	}
}

// Lucas configuró Gemini en Termux y la APK lo descartaba porque la
// exportación solo traía OpenRouter/CHASE/7API.
func TestClavesExportablesAPKTraeTodoElCatalogo(t *testing.T) {
	keys := map[string]bool{}
	for _, k := range clavesExportablesAPK() {
		keys[k] = true
	}
	for _, want := range []string{"GEMINI_API_KEY", "OPENAI_API_KEY", "GROQ_API_KEY",
		"OPENROUTER_API_KEY", "SEVENAPI_API_KEY", "CHASE_FALLBACKS", "CHASE_PROVIDER"} {
		if !keys[want] {
			t.Errorf("falta %s en la exportación a la APK", want)
		}
	}
}

// Sin allow-external-apps=true Termux ignora el intent RUN_COMMAND y
// la APK nunca agarra Termux: Chase lo repara solo, idempotente.
func TestAsegurarPuenteTermuxIdempotente(t *testing.T) {
	home := t.TempDir()
	if !asegurarPuenteTermux(home) {
		t.Fatal("primera vez debe reparar")
	}
	if asegurarPuenteTermux(home) {
		t.Fatal("segunda vez no debe tocar nada")
	}
}

// Caso exacto Lucas (0.42, Reno7): chase setup guardó Gemini en el
// chase.env de Termux; la exportación a la APK debe traerla con su
// proveedor y modelo tras cargar ese archivo, no solo del entorno
// del proceso que lanza RUN_COMMAND (que no trae ninguna clave).
func TestExportarConfigAPKDesdeChaseEnvGemini(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "chase.env")
	contenido := "CHASE_PROVIDER='google'\n" +
		"GEMINI_API_KEY='clave-de-prueba'\n" +
		"CHASE_GEMINI_MODEL='gemini-3.1-flash-lite'\n" +
		"CHASE_API_BASE='https://generativelanguage.googleapis.com/v1beta/openai'\n" +
		"CHASE_MODEL_CHEAP='gemini-3.1-flash-lite'\n"
	if err := os.WriteFile(envPath, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, k := range clavesExportablesAPK() {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	t.Setenv("CHASE_ENV_FILE", envPath)
	if got := envfile.LoadDefault(); got != envPath {
		t.Fatalf("LoadDefault = %q, quiero %q", got, envPath)
	}
	out := exportarConfigAPKMap()
	if out["GEMINI_API_KEY"] != "clave-de-prueba" ||
		out["CHASE_PROVIDER"] != "google" ||
		out["CHASE_GEMINI_MODEL"] != "gemini-3.1-flash-lite" {
		t.Fatalf("exportación sin Gemini completa: %v", out)
	}
}

// chase emparejar|pair es subcomando (SecondPhone M-371), también
// tras banderas de la APK y tras el argv duplicado de Termux: nunca
// debe caer como mensaje de chat.
func TestEmparejarEsSubcomando(t *testing.T) {
	self := "/data/data/com.termux/files/usr/bin/chase"
	got := normalizeArgs([]string{"chase", self, "emparejar", "estado"}, self)
	if !reflect.DeepEqual(got, []string{"chase", "emparejar", "estado"}) {
		t.Errorf("normalizeArgs emparejar = %q", got)
	}
	got = reorderModeAfterFlags([]string{"libchase.so", "-cerebro", "/data/cerebro", "pair", "status"})
	if !reflect.DeepEqual(got, []string{"libchase.so", "pair", "-cerebro", "/data/cerebro", "status"}) {
		t.Errorf("reorder pair = %q", got)
	}
}

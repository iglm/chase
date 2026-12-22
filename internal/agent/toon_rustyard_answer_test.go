package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func agentePruebaTOON(t *testing.T) *Agent {
	t.Helper()
	dir := t.TempDir()
	return &Agent{Cerebro: dir, LedgerPath: filepath.Join(dir, ".ledger.jsonl")}
}

func TestFrasesTOONRustyardGain(t *testing.T) {
	a := agentePruebaTOON(t)
	rep, ok := a.toonRustyardAnswer(`/toon {"precios":[{"producto":"cafe","precio":185000},{"producto":"cacao","precio":24500}]}`)
	if !ok || !strings.Contains(rep.Text, "precios[2]{producto,precio}:") || !strings.Contains(rep.Text, "medido") {
		t.Fatalf("/toon: ok=%v texto=%s", ok, rep.Text)
	}
	rep, ok = a.toonRustyardAnswer("ahorro de tokens")
	if !ok || !strings.Contains(rep.Text, "gain") {
		t.Fatalf("gain: ok=%v texto=%s", ok, rep.Text)
	}
	rep, ok = a.toonRustyardAnswer("rustyard estado")
	if !ok || !strings.Contains(rep.Text, "Rustyard") {
		t.Fatalf("rustyard estado: ok=%v texto=%s", ok, rep.Text)
	}
	// La conversación abierta no se secuestra.
	if _, ok := a.toonRustyardAnswer("¿qué opinas de TOON y de Rustyard para el campo?"); ok {
		t.Error("conversación abierta reclamada por frases cerradas")
	}
}

func TestHerramientaRustyardNoInstala(t *testing.T) {
	a := agentePruebaTOON(t)
	if _, classErr := a.herramientaRustyard("instalar ripgrep"); !strings.Contains(classErr, "PERMISSION_DENIED") {
		t.Fatalf("instalar por herramienta debe denegarse: %s", classErr)
	}
	if out, classErr := a.herramientaTOON(`json: {"a":[{"x":1},{"x":2}]}`); classErr != "" || !strings.Contains(out, "a[2]{x}:") {
		t.Fatalf("herramienta_toon: out=%s err=%s", out, classErr)
	}
	if out, classErr := a.herramientaTOON("toon: a[2]{x}:\n  1\n  2"); classErr != "" || out != `{"a":[{"x":1},{"x":2}]}` {
		t.Fatalf("herramienta_toon inversa: out=%s err=%s", out, classErr)
	}
	if out, classErr := a.herramientaCompresion("gain"); classErr != "" || !strings.Contains(out, "gain") {
		t.Fatalf("herramienta_compresion gain: out=%s err=%s", out, classErr)
	}
}

func TestInstalarRustyardFraseExactaConBinarioFalso(t *testing.T) {
	dir := t.TempDir()
	contador := filepath.Join(dir, "llamadas.txt")
	bin := filepath.Join(dir, "rustyard")
	script := "#!/bin/sh\necho \"$@\" >> \"" + contador + "\"\necho \"instalado $2 (checksum verificado)\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_RUSTYARD_BIN", bin)
	t.Setenv("CHASE_EFECTOS_DIR", filepath.Join(dir, "efectos"))
	a := agentePruebaTOON(t)
	// Sin la frase exacta no corre nada.
	if _, ok := a.toonRustyardAnswer("instala ripgrep con rustyard"); ok {
		t.Error("«instala…» sin confirmación exacta no debe reclamar instalación")
	}
	if _, err := os.Stat(contador); !os.IsNotExist(err) {
		t.Fatal("corrió la CLI sin frase exacta")
	}
	rep, ok := a.toonRustyardAnswer("confirmo instalar ripgrep con rustyard")
	if !ok || !strings.Contains(rep.Text, "quedó instalada") {
		t.Fatalf("con frase exacta: ok=%v texto=%s", ok, rep.Text)
	}
	data, _ := os.ReadFile(contador)
	if strings.TrimSpace(string(data)) != "install ripgrep" {
		t.Fatalf("llamadas al binario falso: %q", data)
	}
}

func TestComprimirObservacionGrande(t *testing.T) {
	a := agentePruebaTOON(t)
	var b strings.Builder
	for i := 0; i < 150; i++ {
		b.WriteString("=== RUN   TestCaso\n--- PASS: TestCaso (0.00s)\n")
	}
	b.WriteString("--- FAIL: TestPrecios (0.01s)\n    precios_test.go:42: esperado 185000\nFAIL\n")
	obs := a.comprimirObservacion(b.String())
	if len(obs) >= b.Len() || !strings.Contains(obs, "--- FAIL: TestPrecios") || !strings.Contains(obs, "recuperar ") {
		t.Fatalf("observación grande no comprimida con evidencia y puntero: %d->%d\n%s", b.Len(), len(obs), obs)
	}
	if corta := a.comprimirObservacion("salida corta"); corta != "salida corta" {
		t.Errorf("lo corto no se toca: %q", corta)
	}
}

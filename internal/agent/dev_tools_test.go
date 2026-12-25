package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDevToolsAndParallelEvidence(t *testing.T) {
	ws := t.TempDir()
	src := "package sample\n\nfunc CalculateFee(x int) int {\n\treturn x * 2\n}\n"
	if err := os.WriteFile(filepath.Join(ws, "fee.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	cerebro := t.TempDir()
	if err := os.WriteFile(filepath.Join(cerebro, "notas.md"), []byte("Fee calculation guide for coffee sales"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(cerebro, filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}

	// buscar_codigo
	obs, errStr := a.buscarCodigoTool(`{"root":"` + filepath.ToSlash(ws) + `","pattern":"CalculateFee"}`)
	if errStr != "" || !strings.Contains(obs, "fee.go:3") {
		t.Fatalf("buscar_codigo failed: obs=%q err=%q", obs, errStr)
	}
	// buscar_simbolo_go
	sObs, sErr := a.buscarSimboloGoTool(`{"root":"` + filepath.ToSlash(ws) + `","name":"CalculateFee"}`)
	if sErr != "" || !strings.Contains(sObs, "CalculateFee") {
		t.Fatalf("buscar_simbolo_go failed: obs=%q err=%q", sObs, sErr)
	}
	// planear_renombre_go (read-only)
	pObs, pErr := a.planearRenombreGoTool(`{"root":"` + filepath.ToSlash(ws) + `","old":"CalculateFee","new":"ComputeFee"}`)
	if pErr != "" || !strings.Contains(pObs, "fee.go") {
		t.Fatalf("planear_renombre_go failed: obs=%q err=%q", pObs, pErr)
	}
	// verificar_codigo fail-closed when CHASE_DEV_VERIFY_ROOT unset
	t.Setenv("CHASE_DEV_VERIFY_ROOT", "")
	if _, vErr := a.verificarCodigoTool("go vet ./..."); !strings.Contains(vErr, "PERMISSION_DENIED") {
		t.Fatalf("verificar_codigo should fail closed without CHASE_DEV_VERIFY_ROOT: %q", vErr)
	}
	// buscar_memoria_hibrida (RRF)
	hObs, hErr := a.buscarMemoriaHibridaTool("coffee fee")
	if hErr != "" || !strings.Contains(hObs, "notas.md") {
		t.Fatalf("buscar_memoria_hibrida failed: obs=%q err=%q", hObs, hErr)
	}
	// inspeccionar_git blocks flag injection
	if _, gErr := a.inspeccionarGitTool("diff --output=/tmp/x"); !strings.Contains(gErr, "PERMISSION_DENIED") {
		t.Fatalf("inspeccionar_git should block flag injection: %q", gErr)
	}
	// urlTTLCache
	c := newURLTTLCache(time.Minute, 2)
	c.set("https://a.test", "hello")
	if got, ok := c.get("https://a.test"); !ok || got != "hello" {
		t.Fatalf("cache miss: %q %v", got, ok)
	}
	// GatherEvidenceParallel
	ev := a.GatherEvidenceParallel(context.Background(), "coffee fee", true)
	if len(ev.MemoryHits) == 0 || ev.MemoryHits[0] != "notas.md" {
		t.Fatalf("expected notas.md in parallel evidence, got %+v", ev)
	}
}

package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/wasmplasmid"
)

func TestWasmAnswerRunsDemoPlasmid(t *testing.T) {
	a := &Agent{}
	rep, ok := a.wasmAnswer("plásmido wasm")
	if !ok || !strings.Contains(rep.Text, "add(19, 23) = 42") {
		t.Fatalf("ok=%v text=%q", ok, rep.Text)
	}
	if _, ok := a.wasmAnswer("hola chase"); ok {
		t.Fatal("no debe secuestrar mensajes normales")
	}
}

func TestWasmRegistryNaturalDiscovery(t *testing.T) {
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.json"}
	rep, ok := a.wasmRegistryAnswer("qué plásmidos instalados tengo")
	if !ok || !strings.Contains(rep.Text, "No tienes plásmidos") {
		t.Fatalf("lista vacía: ok=%v text=%q", ok, rep.Text)
	}
	origen := t.TempDir()
	m := wasmplasmid.EchoManifest()
	b, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(origen, "manifest.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(origen, "module.wasm"), wasmplasmid.EchoModule, 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok = a.wasmRegistryAnswer("instala el plásmido de " + origen)
	if !ok || !strings.Contains(rep.Text, "eco-demo@1.0.0 instalado") {
		t.Fatalf("instala: ok=%v text=%q", ok, rep.Text)
	}
	rep, ok = a.wasmRegistryAnswer("corre el plásmido eco-demo con lote El Roble")
	if !ok || !strings.Contains(rep.Text, "lote El Roble") || !strings.Contains(rep.Text, "0 tokens") {
		t.Fatalf("corre: ok=%v text=%q", ok, rep.Text)
	}
	if _, ok := a.wasmRegistryAnswer("hola chase"); ok {
		t.Fatal("no debe secuestrar mensajes normales")
	}
}

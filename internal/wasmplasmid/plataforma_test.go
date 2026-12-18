package wasmplasmid

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunBytesEcoConCacheYAuditoria(t *testing.T) {
	dir := t.TempDir()
	op := Opciones{CacheCompilado: filepath.Join(dir, "compilado"), CacheResultado: filepath.Join(dir, "resultado"),
		Auditoria: filepath.Join(dir, "auditoria.jsonl")}
	in := []byte("lote El Roble: 9500 kilos")
	out, met, err := RunBytes(context.Background(), EchoManifest(), EchoModule, "procesar", in, op)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(in) || met.TokensEvitados != len(in)/4 || met.DesdeCache {
		t.Fatalf("out=%q met=%+v", out, met)
	}
	out2, met2, err := RunBytes(context.Background(), EchoManifest(), EchoModule, "procesar", in, op)
	if err != nil || string(out2) != string(in) || !met2.DesdeCache {
		t.Fatalf("cache: out=%q met=%+v err=%v", out2, met2, err)
	}
	audit, err := os.ReadFile(op.Auditoria)
	if err != nil || strings.Count(string(audit), "\n") != 2 || !strings.Contains(string(audit), "eco-demo") {
		t.Fatalf("auditoria=%q err=%v", audit, err)
	}
}

func TestFirmaYLimites(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	m := Firmar(EchoManifest(), priv)
	if err := VerificarFirma(m, true); err != nil {
		t.Fatal(err)
	}
	m.Version = "9.9.9"
	if err := VerificarFirma(m, true); err == nil {
		t.Fatal("manifest tampered after signing must be cut")
	}
	if err := VerificarFirma(EchoManifest(), true); err == nil {
		t.Fatal("unsigned must be cut when host requires signature")
	}
	lim := EchoManifest()
	lim.Limites.SalidaBytes = 4
	if _, _, err := RunBytes(context.Background(), lim, EchoModule, "procesar", []byte("12345678"), Opciones{}); err == nil {
		t.Fatal("output over declared cap must be withheld")
	}
	lim.Limites = Limites{EntradaBytes: 4}
	if _, _, err := RunBytes(context.Background(), lim, EchoModule, "procesar", []byte("12345678"), Opciones{}); err == nil {
		t.Fatal("input over declared cap must be cut")
	}
}

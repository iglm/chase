package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuxiliaryLocalCatalogAndDispatch(t *testing.T) {
	want := []string{"preparador-texto-chunks", "inspector-media-local", "filtro-candidatos-local", "preparador-guion-voz", "auditor-transcripcion-local", "presupuesto-auxiliares"}
	cat := map[string]bool{}
	for _, tool := range Catalog() {
		cat[tool.Name] = true
		if tool.CostTokens != 0 || tool.NeedsNetwork {
			t.Fatalf("herramienta local con costo/red: %+v", tool)
		}
	}
	for _, name := range want {
		if !cat[name] {
			t.Fatalf("falta %s en Catalog()", name)
		}
	}
	cases := []string{
		"preparador-texto-chunks: tamano=60 solape=10 | " + strings.Repeat("café pergamino seco. ", 8),
		"filtro-candidatos-local: café pergamino | té verde\ncafé pergamino seco\ncafé pergamino seco",
		"preparador-guion-voz: **Hola** [café](https://example.com). Hoy hablamos.",
		"auditor-transcripcion-local: [00:01] hola hola eh café [inaudible] [01:01] fin",
		"presupuesto-auxiliares: text=4000,2 embeddings=8000,0.1 local=3",
	}
	for _, in := range cases {
		out, ok := Try(in)
		if !ok || !strings.Contains(out, "0 tokens") {
			t.Fatalf("%q -> ok=%v out=%q", in, ok, out)
		}
	}
	if out, ok := Try("presupuesto-auxiliares: text=4000,2 local=3"); !ok || !strings.Contains(out, "1000 tokens") {
		t.Fatalf("presupuesto: %q", out)
	}
}

func TestInspectorMediaLocalSafePath(t *testing.T) {
	root := t.TempDir()
	png := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, make([]byte, 40)...)
	if err := os.WriteFile(filepath.Join(root, "foto.png"), png, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := InspectMediaLocal(root, "foto.png")
	if err != nil || !strings.Contains(out, "imagen PNG") {
		t.Fatalf("media: %q %v", out, err)
	}
	outside := filepath.Join(t.TempDir(), "fuera.png")
	_ = os.WriteFile(outside, png, 0o600)
	_ = os.Symlink(outside, filepath.Join(root, "escape.png"))
	if _, err := InspectMediaLocal(root, "escape.png"); err == nil {
		t.Fatal("symlink fuera de raíz debió rechazarse")
	}
	if _, err := InspectMediaLocal(root, "../fuera.png"); err == nil {
		t.Fatal("../ debió rechazarse")
	}
	if _, err := InspectMediaLocal(root, ".env"); err == nil {
		t.Fatal("sensible debió rechazarse")
	}
	if _, err := InspectMediaLocal("", "foto.png"); err == nil {
		t.Fatal("sin raíz debió denegarse")
	}
}

func TestAuxiliaryLocalInputCap(t *testing.T) {
	out, ok := TryAuxiliaryLocal("preparador-texto-chunks: "+strings.Repeat("a", MaxUniversalInputRunes+1), "")
	if !ok || !strings.Contains(out, "8000") {
		t.Fatalf("tope 8000: ok=%v %q", ok, out)
	}
}

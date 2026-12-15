package transfer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRenderSeisPuntosLiterales(t *testing.T) {
	b := Build(Input{
		Objetivo:    "Vender el libro sin gastar tokens",
		Hechas:      []string{"Plan creado PLAN-20261215T180000"},
		Pendientes:  []string{"Paso 2: publicar ficha"},
		Personas:    []string{"Lucas (dueño, decide)", "Chase (ejecuta local, 0 tokens)"},
		Decisiones:  []string{"Chase no depende de GemBridge: autonomía primero"},
		Referencias: []string{"https://github.com/iglm/chase", "docs/contrato-chase-gembridge.md", "sha256: " + strings.Repeat("a", 64) + "  informes/x.txt"},
		Siguiente:   "ejecuta el plan",
	})
	out := b.Render()
	for _, want := range []string{
		"## 1) Objetivo principal y metas", "## 2) Tareas hechas y pendientes",
		"## 3) Personas / agentes y su rol", "## 4) Decisiones tomadas y por qué",
		"## 5) Links y archivos mencionados (literales)", "## 6) Siguiente paso exacto",
		"https://github.com/iglm/chase", "docs/contrato-chase-gembridge.md",
		strings.Repeat("a", 64), "ejecuta el plan",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en:\n%s", want, out)
		}
	}
}

func TestSinInventarPendientesMarcados(t *testing.T) {
	out := Build(Input{}).Render()
	if strings.Count(out, Pendiente) < 6 {
		t.Fatalf("bloque vacío debe marcar pendientes en los 6 puntos:\n%s", out)
	}
}

func TestSecretosEnmascarados(t *testing.T) {
	out := Build(Input{
		Decisiones: []string{"token=abc123secreto", "Authorization: Bearer xyz789"},
	}).Render()
	if strings.Contains(out, "abc123secreto") || strings.Contains(out, "xyz789") {
		t.Fatalf("secreto filtrado:\n%s", out)
	}
	if !strings.Contains(out, "[enmascarado]") {
		t.Fatalf("debe declarar enmascarado:\n%s", out)
	}
}

func TestTruncamientoSeguroConservaPunto6(t *testing.T) {
	big := strings.Repeat("dato literal muy largo. ", 1000)
	out := Build(Input{Objetivo: big, Siguiente: "paso exacto final"}).Render()
	if utf8.RuneCountInString(out) > MaxRunes {
		t.Fatalf("excede tope: %d runas", utf8.RuneCountInString(out))
	}
	if !strings.Contains(out, "[truncado a 8000 runas") || !strings.HasSuffix(strings.TrimSpace(out), "- paso exacto final") {
		t.Fatalf("truncamiento debe declararse y conservar punto 6:\n%s", out[len(out)-300:])
	}
}

func TestValidatePathPerimetro(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "informes")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidatePath(root, "informes/x.txt"); err != nil {
		t.Fatalf("ruta interna denegada: %v", err)
	}
	if _, err := ValidatePath(root, "../fuera.txt"); err == nil {
		t.Fatal("path traversal debe denegarse")
	}
	if _, err := ValidatePath("", "informes/x.txt"); err == nil {
		t.Fatal("sin raíz debe fallar cerrado")
	}
	// Symlink que escapa: denegado.
	outside := t.TempDir()
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err == nil {
		if _, err := ValidatePath(root, "escape/secreto.txt"); err == nil {
			t.Fatal("symlink que escapa debe denegarse")
		}
	}
}

package tools

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustAdvanced(t *testing.T, in, root string, wants ...string) string {
	t.Helper()
	out, ok := TryAdvancedSuite(in, root)
	if !ok {
		t.Fatalf("no despachó %q", in)
	}
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Fatalf("%q: falta %q en:\n%s", in, w, out)
		}
	}
	return out
}

func TestAdvancedCatalogAndNoHijack(t *testing.T) {
	if len(AdvancedCatalog()) != 14 {
		t.Fatalf("catálogo avanzado = %d, quiero 14", len(AdvancedCatalog()))
	}
	names := map[string]bool{}
	for _, tool := range Catalog() {
		names[tool.Name] = true
	}
	for _, a := range AdvancedCatalog() {
		if !names[a.Name] {
			t.Fatalf("%s no está en Catalog()", a.Name)
		}
	}
	for _, chat := range []string{"hola, ¿cómo estás?", "mi mapa del repo mental es un caos", "herramientas", "quiero un pdf bonito"} {
		if out, ok := TryAdvancedSuite(chat, ""); ok {
			t.Fatalf("secuestró conversación %q -> %s", chat, out)
		}
	}
	mustAdvanced(t, "suite avanzada", "", "auditor-hojas-calculo", "selector-stack-ubuntu")
}

func TestAdvancedTablesColombianAndUSNumbers(t *testing.T) {
	mustAdvanced(t, "auditor-hojas-calculo:\nproducto;cantidad;precio;precio\ncafé;2;1.234,56;#DIV/0!\nplátano;3;1,234.56;=SUMA(A1:A2)", "",
		"encabezado duplicado", "#DIV/0!", "suma 2469.12")
	mustAdvanced(t, "diff-planillas: clave=id\nid;precio\n1;1.234,56\n2;50\n---\nid;precio\n1;1.300,00\n3;70", "",
		"Agregadas en B (1): 3", "Retiradas de A (1): 2", "Δ 65.44")
	mustAdvanced(t, "consolidador-tablas:\nid;precio\n1;100\n---\nid;cantidad\n1;100\n2;5", "",
		"3 filas únicas", "id,precio,cantidad")
	mustAdvanced(t, "costos-desde-tabla: iva=19%\nproducto;cantidad;precio\ncafé;2;1.234,56\ncafé;1;100", "",
		"subtotal 2569.12", "café: 2569.12", "Total con IVA: 3057.25")
	if out, _ := TryAdvancedSuite("costos-desde-tabla:\nproducto;cantidad\ncafé;2", ""); !strings.Contains(out, "no encontré columna de precio") {
		t.Fatalf("error de precio no declarado: %s", out)
	}
}

func buildTestPDF(lines ...string) []byte {
	content := "BT /F1 12 Tf 72 720 Td"
	for i, l := range lines {
		if i > 0 {
			content += " T*"
		}
		content += fmt.Sprintf(" (%s) Tj", l)
	}
	content += " ET"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [5 0 R] /Count 1 >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Title (Cafe de prueba) >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 6 0 R /Resources << /Font << /F1 3 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs)+1)
	for i, body := range objs {
		offsets[i+1] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for n := 1; n <= len(objs); n++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[n])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info 4 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

func TestAdvancedPDFAndPathSafety(t *testing.T) {
	root := t.TempDir()
	pdf := buildTestPDF("La fertilizacion del cafe es clave", "lote  1200  340  56", "otro  900  210  40")
	if err := os.WriteFile(filepath.Join(root, "cafe.pdf"), pdf, 0o644); err != nil {
		t.Fatal(err)
	}
	mustAdvanced(t, "diagnostico-pdf: cafe.pdf", root, "Diagnóstico PDF", "Texto extraíble: sí")
	mustAdvanced(t, "buscar-en-pdf: fertilizacion | cafe.pdf", root, "p. 1", "fertilizacion")
	mustAdvanced(t, "buscar-en-pdf: roya | cafe.pdf", root, "No encontré")
	mustAdvanced(t, "tablas-pdf: cafe.pdf", root, "heurísticas", "1200")
	out, _ := TryAdvancedSuite("diagnostico-pdf: ../fuera.pdf", root)
	if !strings.Contains(out, "fuera del directorio autorizado") {
		t.Fatalf("path traversal no bloqueado: %s", out)
	}
	out, _ = TryAdvancedSuite("diagnostico-pdf: cafe.pdf", "")
	if !strings.Contains(out, "no hay carpeta autorizada") {
		t.Fatalf("sin raíz debe denegar: %s", out)
	}
}

func TestAdvancedRepoTools(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "# Demo\n## Instalación\n## Uso\nLicencia MIT\nNunca subas secretos al repo.\n")
	write("README.en.md", "# Demo\n## Install\n## Usage\nMIT License\n")
	write("AGENTS.md", "Siempre corre las pruebas antes de entregar.\n")
	write("docs/guia.md", "# Guía\n")
	write("docs/guia.en.md", "# Guide\n")
	write("docs/suelta.md", "# Sin par\n")
	write("main.go", "package main\nvar api_key = \"valor-que-no-debe-salir-123\"\n")
	write("go.mod", "module demo\n")

	mustAdvanced(t, "mapa-repo: .", root, "Mapa de repo", "README.md", ".go: 1")
	mustAdvanced(t, "extraer-reglas-repo: .", root, "Nunca subas secretos", "Siempre corre las pruebas")
	out := mustAdvanced(t, "auditor-readme-secretos: .", root, "par bilingüe: sí", "posibles secretos: 1", "valor oculto")
	if strings.Contains(out, "valor-que-no-debe-salir") {
		t.Fatalf("el secreto se mostró: %s", out)
	}
	mustAdvanced(t, "auditor-cerebros-sync: docs", root, "pares ES/EN completos", "suelta.md")
	mustAdvanced(t, "idea-a-plan-repo: agregar exportar CSV a la tabla de costos", "", "tamaño M", "Objetivo verificable")
	mustAdvanced(t, "impacto-aplicacion:\ninternal/tools/tools.go\ndocs/x.md", "", "riesgo medio", "herramientas locales")
	mustAdvanced(t, "selector-stack-ubuntu: binario único offline, Android y CLI rápida", "", "1. Go")
}

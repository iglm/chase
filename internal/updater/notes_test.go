package updater

import (
	"strings"
	"testing"
)

// Regresión Lucas 2026-12-15: al actualizar, Chase muestra qué
// cosas se actualizaron (informe pequeño de mejoras), no solo el
// número de versión.
func TestImprovementsInforme(t *testing.T) {
	rel := Release{
		Tag:     "v0.19.2",
		Version: "0.19.2",
		URL:     "https://github.com/iglm/chase/releases/tag/v0.19.2",
		Notes: "# Chase 0.19.2 — auditoría profunda de errores\n\n" +
			"[English](version-0.19.2.en.md)\n\n" +
			"Autor: Lucas Mateo Tabares Franco · Licencia MIT\n\n" +
			"## Corregido\n\n" +
			"- **/update solo**: se actualiza sin «aplicar» y muestra\n" +
			"  el informe de mejoras.\n" +
			"- **Carita Shih Tzu** en código al iniciar.\n\n" +
			"## Pruebas\n\n- go test verde, esto no es una mejora.\n",
	}
	got := Improvements(rel)
	for _, want := range []string{
		"Informe de mejoras de v0.19.2",
		"Chase 0.19.2 — auditoría profunda de errores",
		"• /update solo: se actualiza sin «aplicar» y muestra el informe de mejoras.",
		"• Carita Shih Tzu en código al iniciar.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("informe sin %q:\n%s", want, got)
		}
	}
	for _, banned := range []string{"Autor:", "go test verde", "**", "[English]", "English /update", "Español ·"} {
		if strings.Contains(got, banned) {
			t.Errorf("informe con ruido %q:\n%s", banned, got)
		}
	}
}

func TestImprovementsSinNotasYTope(t *testing.T) {
	if got := Improvements(Release{Tag: "v1.0.0"}); got != "" {
		t.Fatalf("sin notas debió dar vacío: %q", got)
	}
	var b strings.Builder
	b.WriteString("# Chase 1.0.0\n")
	for i := 0; i < 12; i++ {
		b.WriteString("- mejora número con texto suficiente para contar\n")
	}
	got := Improvements(Release{Tag: "v1.0.0", Notes: b.String()})
	if !strings.Contains(got, "…y 4 mejoras más") {
		t.Fatalf("sin tope de viñetas:\n%s", got)
	}
	if n := strings.Count(got, "\n• "); n != maxImprovementBullets+1 {
		t.Fatalf("viñetas=%d, esperaba %d+1:\n%s", n, maxImprovementBullets, got)
	}
}

// Sin API (403) las notas vienen vacías: el informe sale del
// documento de versión del tag.
func TestVersionDocURL(t *testing.T) {
	rel := Release{Tag: "v0.19.2", Version: "0.19.2",
		URL: "https://github.com/iglm/chase/releases/tag/v0.19.2"}
	want := "https://raw.githubusercontent.com/iglm/chase/v0.19.2/docs/version-0.19.2.md"
	if got := versionDocURL(rel); got != want {
		t.Fatalf("versionDocURL=%q, esperaba %q", got, want)
	}
	for _, bad := range []Release{
		{Version: "0.19.2", URL: "http://127.0.0.1:1234/release/v0.19.2"},
		{Version: "", URL: "https://github.com/iglm/chase/releases/tag/v0.19.2"},
		{Version: "0.19.2", URL: "https://example.com/iglm/chase/releases/tag/v0.19.2"},
	} {
		if got := versionDocURL(bad); got != "" {
			t.Errorf("versionDocURL(%+v)=%q, esperaba vacío", bad, got)
		}
	}
}

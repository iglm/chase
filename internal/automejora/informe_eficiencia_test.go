package automejora

import (
	"strings"
	"testing"
)

func TestFormatEfficiencyReport(t *testing.T) {
	t.Run("nil tracker", func(t *testing.T) {
		got := FormatEfficiencyReport(nil)
		if !strings.Contains(got, "## Informe de eficiencia") {
			t.Fatalf("missing report heading:\n%s", got)
		}
		if !strings.Contains(got, "Total de llamadas: **0**") {
			t.Fatalf("expected 0 total calls:\n%s", got)
		}
		if !strings.Contains(got, "Sin datos de uso registrados.") {
			t.Fatalf("expected empty notice:\n%s", got)
		}
	})

	t.Run("empty tracker", func(t *testing.T) {
		ut, err := OpenUsage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		got := FormatEfficiencyReport(ut)
		for _, want := range []string{
			"## Informe de eficiencia",
			"Total de llamadas: **0**",
			"### Tasa de éxito por ruta",
			"Sin rutas registradas.",
			"### Candidatas a promoción (0 tokens)",
			"Sin candidatas por ahora.",
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("expected %q in report:\n%s", want, got)
			}
		}
	})

	t.Run("populated tracker with routes and candidates", func(t *testing.T) {
		ut, err := OpenUsage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}

		// 3 ok, 1 fail -> 4 calls, 75.0%
		for i := 0; i < 3; i++ {
			if err := ut.ObserveTurn("resumen-pdf", true, ""); err != nil {
				t.Fatal(err)
			}
		}
		if err := ut.ObserveTurn("resumen-pdf", false, "timeout api_key=SECRET123"); err != nil {
			t.Fatal(err)
		}

		// Repeated LLM route -> 2 calls, 100.0%, becomes 0-token candidate
		for i := 0; i < 2; i++ {
			if err := ut.ObserveLLMRoute("estado del servicio docker", "docker", true, ""); err != nil {
				t.Fatal(err)
			}
		}

		// Single LLM query -> 1 call, 0.0%, must NOT appear as candidate
		if err := ut.ObserveLLMRoute("consulta aislada unica", "clima", false, "sin red"); err != nil {
			t.Fatal(err)
		}

		got := FormatEfficiencyReport(ut)
		for _, want := range []string{
			"Total de llamadas: **7**",
			"| Ruta | OK | Fallos | Total | Éxito |",
			"| `resumen-pdf` | 3 | 1 | 4 | 75.0% |",
			"| `docker` | 2 | 0 | 2 | 100.0% |",
			"| `clima` | 0 | 1 | 1 | 0.0% |",
			"`estado del servicio docker` (ruta: `docker`, 2 veces):",
			"0 tokens",
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("expected %q in report:\n%s", want, got)
			}
		}
		if strings.Contains(got, "consulta aislada unica") {
			t.Fatalf("single-use query must not be listed as candidate:\n%s", got)
		}
		if strings.Contains(got, "SECRET123") {
			t.Fatalf("secret leaked into report:\n%s", got)
		}
		if idxFirst, idxSecond := strings.Index(got, "`resumen-pdf`"), strings.Index(got, "`docker`"); idxFirst < 0 || idxSecond < 0 || idxFirst > idxSecond {
			t.Fatalf("expected routes ordered by total desc:\n%s", got)
		}
	})

	t.Run("candidate without route", func(t *testing.T) {
		ut, err := OpenUsage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			if err := ut.ObserveLLMRoute("ayuda rapida", "", true, ""); err != nil {
				t.Fatal(err)
			}
		}
		got := FormatEfficiencyReport(ut)
		if !strings.Contains(got, "- `ayuda rapida` (2 veces):") {
			t.Fatalf("expected candidate line without route:\n%s", got)
		}
	})
}

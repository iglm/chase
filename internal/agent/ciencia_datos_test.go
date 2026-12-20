package agent

import (
	"os"
	"strings"
	"testing"
)

// Las cinco herramientas ejecutan en Go y resumen, sin volcado.
func TestCienciaDatosHerramientas(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	casos := []struct{ tool, consulta, want string }{
		{"prueba_estadistica", "prueba t: A: 10 12 11 13; B: 14 15 13 16", "p bilateral"},
		{"prueba_estadistica", "anova: A: 10 12 11; B: 14 15 13; C: 9 10 11", "ANOVA"},
		{"prueba_estadistica", "chi-cuadrado: 10 20; 30 40", "Chi-cuadrado"},
		{"prueba_estadistica", "intervalo de confianza: 10 12 11 13 12", "IC 95%"},
		{"prueba_estadistica", "regresión múltiple: y: 3 5 7 9 11; x1: 1 2 3 4 5; x2: 2 1 2 1 2", "R²"},
		{"serie_tiempo", "serie: 2026-01-01=10 2026-02-01=12 2026-03-01=11 2026-04-01=14 pronostica 2 mensual", "Pronóstico"},
		{"geo_finca", "área del lote: 4.6000,-75.7000 4.6010,-75.7000 4.6010,-75.6990 4.6000,-75.6990", "ha"},
		{"graficar_datos", "gráfico de caja: A: 10 12 11 13; B: 14 15 13 16", "caja"},
		{"graficar_datos", "gráfico png de barras: Café: 120; Plátano: 80", "PNG"},
		{"analizar_tabla", "analiza la tabla:\nlote;kilos\nA;10\nB;\nC;30", "Faltantes"},
	}
	for _, c := range casos {
		out, classErr := a.cienciaDatosTool(c.tool, c.consulta)
		if classErr != "" || !strings.Contains(out, c.want) {
			t.Fatalf("%s %q -> %q / %q", c.tool, c.consulta, out, classErr)
		}
		if len([]rune(out)) > toolObsMaxRunes {
			t.Fatalf("%s volcó %d runas", c.tool, len([]rune(out)))
		}
	}
	// Adjuntos reales en disco (caja SVG, barras PNG).
	if len(a.pendingFiles) < 2 {
		t.Fatalf("adjuntos: %+v", a.pendingFiles)
	}
	for _, f := range a.pendingFiles {
		if _, err := os.Stat(f.Path); err != nil {
			t.Fatalf("adjunto %s: %v", f.Path, err)
		}
	}
}

// Respaldo estrecho: verbo explícito + datos completos reclama;
// charla, opinión y seguimiento no se secuestran.
func TestCienciaDatosNoSecuestra(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	for _, msg := range []string{
		"qué opinas de la estadística en la agronomía",
		"háblame de la prueba t y del ANOVA",
		"la estacionalidad del café me tiene pensando",
		"y eso del chi-cuadrado, ¿cómo lo ves?",
		"prueba t",                         // verbo sin datos
		"hazme una prueba t con mis datos", // sin datos completos
		"pronostica la cosecha del año que viene",
		"el área del lote de mi vecino es grande",
	} {
		if rep, ok := a.cienciaDatosAnswer(msg); ok {
			t.Fatalf("secuestró %q -> %s", msg, rep.Text)
		}
	}
	rep, ok := a.cienciaDatosAnswer("haz una prueba t: A: 10 12 11 13; B: 14 15 13 16")
	if !ok || !strings.Contains(rep.Text, "p bilateral") {
		t.Fatalf("explícito con datos no reclamó: ok=%v %s", ok, rep.Text)
	}
}

// Toolloop con modelo falso: el modelo invoca prueba_estadistica
// y sintetiza la observación; Go ejecuta a 0 tokens.
func TestCienciaDatosToolloopModeloFalso(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if call == 1 {
			return 200, `{"herramienta":"prueba_estadistica","args":{"consulta":"prueba t: A: 10 12 11 13; B: 14 15 13 16"}}`
		}
		if !strings.Contains(prompt, "p bilateral") {
			return 200, "sin evidencia"
		}
		return 200, "Con la prueba t local, la diferencia entre lotes quedó medida con su p bilateral."
	}, searchHit)
	rep, err := a.Answer("¿qué opinas de comparar estos dos lotes con una prueba t?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 2 || !strings.Contains(rep.Text, "prueba t local") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
	// descubrir_herramientas anuncia las cinco.
	desc, classErr := a.execTool(toolCall{Tool: "descubrir_herramientas", Args: map[string]any{"consulta": "ciencia de datos"}})
	if classErr != "" {
		t.Fatal(classErr)
	}
	for _, name := range []string{"analizar_tabla", "prueba_estadistica", "serie_tiempo", "geo_finca", "graficar_datos"} {
		if !strings.Contains(desc, name) {
			t.Fatalf("descubrir sin %s", name)
		}
	}
	if hint := toolCatalogHint(); !strings.Contains(hint, "analizar_tabla") || !strings.Contains(hint, "máximo 12 candidatas") {
		t.Fatalf("hint sin cláusula de ciencia de datos: %s", hint)
	}
}

// Regresión 0.29 (fallo vivo 2026-12-20): sin modelo, la rama
// degradada de answerInner cortaba antes de la cascada y la
// frase exacta degradaba a 0 tokens pese a que el respaldo
// determinista reclama verbo explícito + datos completos. La
// prueba va por la puerta completa (Answer), no solo por
// cienciaDatosAnswer, que ya pasaba en unitario.
func TestCienciaDatosSinModeloNoDegrada(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()} // sin Client: sin modelo
	rep, err := a.Answer("haz una prueba t: A: 10 12 11 13; B: 14 15 13 16", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "ciencia-datos" || !strings.Contains(rep.Text, "p bilateral") ||
		strings.Contains(rep.Text, "Modo degradado") {
		t.Fatalf("sin modelo no reclamó: ruta=%q texto=%s", rep.Route, rep.Text)
	}
	if rep.Input+rep.Output != 0 {
		t.Fatalf("gastó tokens: %d+%d", rep.Input, rep.Output)
	}
	// Negativos: charla, opinión y verbo sin datos completos no
	// se secuestran; sin modelo degradan declarado, como antes.
	for _, msg := range []string{
		"qué opinas de la estadística en la agronomía",
		"háblame de la prueba t y del ANOVA",
		"hazme una prueba t con mis datos",
		"prueba t",
		"y eso del chi-cuadrado, ¿cómo lo ves?",
	} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatal(err)
		}
		if rep.Route == "ciencia-datos" {
			t.Fatalf("secuestró %q -> %s", msg, rep.Text)
		}
	}
}

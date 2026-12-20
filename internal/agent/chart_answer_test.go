package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChartAnswerBarsSavesSVG(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	rep, ok := a.chartAnswer("grafica de barras: Café=120, Plátano=80, Maíz=1.234,5")
	if !ok || rep.Route != "chart" {
		t.Fatalf("not handled: %+v", rep)
	}
	if !strings.Contains(rep.Text, "Café") || !strings.Contains(rep.Text, "promedio") || !strings.Contains(rep.Text, ".svg") {
		t.Fatalf("reply missing chart summary:\n%s", rep.Text)
	}
	files, _ := filepath.Glob(filepath.Join(a.Cerebro, "graficos", "*.svg"))
	if len(files) != 1 {
		t.Fatalf("svg files = %v", files)
	}
	raw, _ := os.ReadFile(files[0])
	if !strings.HasPrefix(string(raw), "<svg ") || strings.Count(string(raw), "<rect") < 3 {
		t.Fatalf("saved file is not the bar chart:\n%s", raw)
	}
}

func TestChartAnswerKindsAndHelp(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	for _, msg := range []string{
		"histograma: 1, 2, 2, 3, 4, 5, 6, 9",
		"grafica de torta: Café=60, Plátano=40",
		"grafica de dispersión: (1,2) (2,4) (3,6)",
		"grafica de líneas: ene=10, feb=14, mar=12",
	} {
		rep, ok := a.chartAnswer(msg)
		if !ok || !strings.Contains(rep.Text, "0 tokens") {
			t.Fatalf("%q -> ok=%v\n%s", msg, ok, rep.Text)
		}
	}
	rep, ok := a.chartAnswer("¿sabes hacer gráficos estadísticos?")
	if !ok || !strings.Contains(rep.Text, "histograma") || !strings.Contains(rep.Text, "Caja y bigotes") {
		t.Fatalf("capability answer:\n%s", rep.Text)
	}
	if _, ok := a.chartAnswer("el gráfico del clima de mañana"); ok {
		t.Fatal("hijacked general conversation mentioning a chart")
	}
}

func TestChartAnswerCSV(t *testing.T) {
	dir := t.TempDir()
	csv := filepath.Join(dir, "datos.csv")
	if err := os.WriteFile(csv, []byte("cultivo,cargas\nCafé,120\nPlátano,80\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &Agent{Cerebro: dir}
	rep, ok := a.chartAnswer("grafica de barras desde " + csv)
	if !ok || !strings.Contains(rep.Text, "Café") || !strings.Contains(rep.Text, "suma 200") {
		t.Fatalf("csv chart:\n%s", rep.Text)
	}
}

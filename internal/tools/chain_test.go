package tools

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// normalizeNumbers mirrors the benchmark's own evaluation rule:
// thousands separators are normalized before checking espera[],
// and a Spanish decimal comma counts as a decimal point.
var thousandsSepRe = regexp.MustCompile(`(\d)\.(\d{3})(\D|$)`)

func normalizeNumbers(s string) string {
	for thousandsSepRe.MatchString(s) {
		s = thousandsSepRe.ReplaceAllString(s, "$1$2$3")
	}
	return strings.ReplaceAll(s, ",", ".")
}

// The professional benchmark's 25 serious multi-step tasks
// (finance, regression/statistics, dose/coffee) scored 0/25
// offline before chaining existed: each needed a chain of
// dependent computations no single-step tool could claim. This
// test runs every benchmark prompt verbatim through Try and
// requires every expected value chain (espera[]) to appear, plus
// numbered steps and a verification line — the audit trail is
// part of the contract, not decoration.
func TestChainBenchmarkSeriousTasks(t *testing.T) {
	raw, err := os.ReadFile("../../benchmarks/benchmark-profesional-2026-12-15/tareas-serias-matematicas.json")
	if err != nil {
		t.Skipf("benchmark no disponible: %v", err)
	}
	var bench struct {
		Tareas []struct {
			ID     string   `json:"id"`
			Prompt string   `json:"prompt"`
			Espera []string `json:"espera"`
		} `json:"tareas"`
	}
	if err := json.Unmarshal(raw, &bench); err != nil {
		t.Fatalf("benchmark ilegible: %v", err)
	}
	if len(bench.Tareas) != 25 {
		t.Fatalf("esperaba 25 tareas serias, hay %d", len(bench.Tareas))
	}
	for _, task := range bench.Tareas {
		out, ok := Try(task.Prompt)
		if !ok {
			t.Errorf("%s: no reclamó el problema multi-paso", task.ID)
			continue
		}
		normalized := normalizeNumbers(out)
		for _, want := range task.Espera {
			if !strings.Contains(normalized, want) {
				t.Errorf("%s: falta %q en la respuesta:\n%s", task.ID, want, out)
			}
		}
		if !strings.Contains(out, "1. ") || !strings.Contains(out, "Verificación:") {
			t.Errorf("%s: respuesta sin pasos numerados o sin verificación:\n%s", task.ID, out)
		}
		if !strings.Contains(out, "0 tokens") {
			t.Errorf("%s: debe declarar que es cálculo local a 0 tokens:\n%s", task.ID, out)
		}
	}
}

// Same chains, different numbers: proves the solvers compute from
// the labeled inputs instead of recognizing benchmark prompts.
// Expected values were calculated independently of the Go code.
func TestChainVariantsCompute(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{ // Loan: 10,000,000, 12 payments, 2% monthly.
			"Un crédito de 10000000 COP se paga en 12 cuotas mensuales iguales con interés de 2% mensual vencido. Calcula cuota mensual, total pagado e intereses totales. Resultados con 2 decimales y punto decimal.",
			[]string{"945595.97", "11347151.59", "1347151.59"},
		},
		{ // Regression: perfect line y = 1 + 2x, predict at 10.
			"x=[0, 1, 2, 3], y=[1, 3, 5, 7]. Ajusta por mínimos cuadrados y = a + b·x. Calcula pendiente, intercepto, correlación r y producción predicha a 10. Resultados con 4 decimales y punto decimal, excepto la predicción con 2 decimales.",
			[]string{"2.0000", "1.0000", "21.00", "no prueba causalidad"},
		},
		{ // Density/mortality: 1 ha at 2x2 m, 10% mortality.
			"Un lote de café de 1 hectáreas se siembra a 2 m entre plantas por 2 m entre surcos. La mortalidad del primer año es 10%. Calcula densidad teórica, plantas sembradas, plantas vivas y plantas a resembrar. Resultados con 2 decimales y punto decimal.",
			[]string{"2500.00", "2250.00", "250.00"},
		},
		{ // Cherry chain: 5100 kg, factor 5.1, 125 kg/carga, 2,000,000/carga.
			"Se cosecharon 5100 kg de café cereza. El factor de rendimiento es 5.1 kg de cereza por 1 kg de café pergamino seco. Una carga equivale a 125 kg de pergamino seco y se vende a 2000000 COP por carga. Calcula kg de pergamino seco, número de cargas e ingreso bruto. Resultados con 2 decimales y punto decimal.",
			[]string{"1000.00", "8.00", "16000000.00", "16000.00"},
		},
		{ // NPV: cost 100, flows [60, 60], 10% discount.
			"Renovar cuesta hoy 100 COP. Los flujos netos serán [60, 60] COP. La tasa de descuento es 10% anual. Calcula valor presente de los flujos, VPN y si conviene. Resultados con 2 decimales y punto decimal.",
			[]string{"104.13", "4.13", "sí conviene"},
		},
		{ // Nutrient chain, one nutrient: 1 ha, 46 kg N, urea 46%, 100000/bulto 50 kg.
			"Para 1 ha de café se recomiendan por hectárea 46 kg de N. Fuentes: urea al 46% de N (100000 COP/bulto de 50 kg). Calcula kg/ha y kg totales de cada fuente, bultos enteros a comprar y costo total. Resultados con 2 decimales y punto decimal.",
			[]string{"100.00", "2 bultos", "200000"},
		},
		{ // Spanish formatting when no decimal point is requested.
			"Un crédito de 10000000 COP se paga en 12 cuotas mensuales iguales con interés de 2% mensual vencido. Calcula la cuota mensual.",
			[]string{"945.595,97"},
		},
	}
	for _, tc := range cases {
		out, ok := Try(tc.in)
		if !ok {
			t.Errorf("Try(%q): no reclamó", tc.in)
			continue
		}
		for _, want := range tc.want {
			if !strings.Contains(out, want) {
				t.Errorf("Try(%q) = %q, falta %q", tc.in, out, want)
			}
		}
	}
}

// Incomplete or advice-seeking phrasing must fall through to the
// model: chaining claims only complete, computable problems.
func TestChainFallsThroughWhenIncomplete(t *testing.T) {
	for _, in := range []string{
		"¿qué fertilizante me recomiendas para café en 2 hectáreas?",
		"¿cuál dosis recomiendas en 2 hectáreas?",
		"¿conviene pedir un crédito cafetero este año?",
		"calcula el VPN de renovar el cafetal",
		"¿qué densidad de siembra conviene para café?",
		"explícame qué es la regresión lineal con un ejemplo de finca",
		"¿cómo ahorro tokens con Chase?",
		"hola, ¿cómo estás?",
	} {
		if out, ok := Try(in); ok {
			// Single-step tools may legitimately claim some of
			// these; the chain header must never appear.
			if strings.Contains(out, "cálculo encadenado local") {
				t.Errorf("Try(%q) = %q, el encadenamiento no debía reclamarlo", in, out)
			}
		}
	}
	// Fully open questions are not claimed by any tool.
	mustNotTry(t, "¿conviene pedir un crédito cafetero este año?")
	mustNotTry(t, "explícame qué es la regresión lineal con un ejemplo de finca")
}

// Complete inputs that are mathematically impossible get a plain
// declared error at 0 tokens, never an improvised number.
func TestChainImpossibleInputs(t *testing.T) {
	cases := []struct{ in, want string }{
		{
			"x=[5, 5, 5], y=[1, 2, 3]. Ajusta por mínimos cuadrados. Calcula la pendiente. Resultados con 2 decimales y punto decimal.",
			"varianza cero",
		},
		{
			"Si la infestación es 5% y se toman 20 frutos al azar, calcula con la distribución binomial la probabilidad de exactamente 25 brocados.",
			"imposible",
		},
		{
			"Se quieren preparar 200 L de solución al 20% a partir de un concentrado al 12%, usando C1V1=C2V2. Calcula litros de concentrado y de agua.",
			"diluir nunca concentra",
		},
		{
			"Una finca de 2 ha tiene costos fijos anuales de 1000000 COP, costo variable de 2000000 COP por carga de 125 kg y precio de venta de 1500000 COP por carga. Calcula el margen de contribución y las cargas de equilibrio.",
			"No hay punto de equilibrio",
		},
	}
	for _, tc := range cases {
		mustTry(t, tc.in, tc.want)
	}
}

// Insurance in a loan must never be silently ignored: fixed monthly
// amount and monthly % on the balance both enter the totals, while
// "sin seguros" keeps the plain annuity.
func TestChainLoanInsurance(t *testing.T) {
	out, ok := Try("Crédito de 18000000 COP en 36 cuotas mensuales iguales con interés de 1.4% mensual vencido y seguro de vida de 15000 COP mensual. Calcula cuota, total pagado con seguro e intereses, con 2 decimales y punto decimal.")
	if !ok {
		t.Fatal("no reclamó crédito con seguro fijo")
	}
	for _, want := range []string{"Seguro total", "540000.00", "Cuota mensual con seguro", "Total pagado con seguro"} {
		if !strings.Contains(out, want) {
			t.Errorf("seguro fijo: falta %q en:\n%s", want, out)
		}
	}
	out, ok = Try("Préstamo de 10000000 en 12 cuotas mensuales con interés de 1% mensual y seguro de 0.05% mensual sobre el saldo. Cuota y total con seguro, con 2 decimales y punto decimal.")
	if !ok {
		t.Fatal("no reclamó crédito con seguro %")
	}
	// First insurance = 10,000,000 * 0.05% = 5,000; interest stays 1%.
	for _, want := range []string{"Seguro primera cuota", "5000.00", "Seguro total", "Total pagado con seguro"} {
		if !strings.Contains(out, want) {
			t.Errorf("seguro %%: falta %q en:\n%s", want, out)
		}
	}
	out, ok = Try("Crédito de 18000000 COP en 36 cuotas mensuales iguales con interés de 1.4% mensual vencido, sin seguros ni comisiones. Calcula cuota y total, con 2 decimales y punto decimal.")
	if !ok || strings.Contains(out, "con seguro") {
		t.Errorf("sin seguros no debe inventar seguro:\n%s", out)
	}
}

// Spanish totals must not print binary float noise:
// 23.038.519,1 never 23.038.519,1000000015.
func TestSpanishTotalsNoFloatNoise(t *testing.T) {
	out, ok := Try("Calcula: crédito de 18000000 COP en 36 cuotas mensuales con interés de 1,4% mensual y seguro de vida de 15000 COP mensual, cuota y total con seguro")
	if !ok {
		t.Fatal("no reclamó")
	}
	for _, bad := range []string{"1000000015", "0999999996", ",1000000"} {
		if strings.Contains(out, bad) {
			t.Errorf("ruido flotante %q en totales ES:\n%s", bad, out)
		}
	}
	for _, want := range []string{"23.038.519,1 COP", "23.578.519,1 COP", "654.958,86 COP"} {
		if !strings.Contains(out, want) {
			t.Errorf("falta total ES %q en:\n%s", want, out)
		}
	}
	if got := formatNumber(23038519.10); got != "23.038.519,1" {
		t.Errorf("formatNumber = %q", got)
	}
}

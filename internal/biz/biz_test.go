package biz

import (
	"math"
	"strings"
	"testing"
	"time"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestCriticalPath(t *testing.T) {
	// A(3) -> C(2) -> D(1); B(5) -> D. Ruta crítica B-D = 6.
	res, err := CriticalPath([]Task{
		{ID: "A", Duration: 3},
		{ID: "B", Duration: 5},
		{ID: "C", Duration: 2, Deps: []string{"A"}},
		{ID: "D", Duration: 1, Deps: []string{"C", "B"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !approx(res.Duration, 6) {
		t.Errorf("duración = %v, quiero 6", res.Duration)
	}
	// A-C-D y B-D empatan en 6: las cuatro son críticas.
	if strings.Join(res.Critical, ",") != "A,B,C,D" {
		t.Errorf("crítica = %v, quiero [A B C D]", res.Critical)
	}
	if !approx(res.Float["A"], 0) || !approx(res.Float["C"], 0) {
		// A-C-D = 3+2+1 = 6 también es crítica: holgura 0.
		t.Errorf("holguras A=%v C=%v, quiero 0 y 0 (también críticas)", res.Float["A"], res.Float["C"])
	}
	if !approx(res.ES["D"], 5) || !approx(res.LS["B"], 0) {
		t.Errorf("ES[D]=%v LS[B]=%v", res.ES["D"], res.LS["B"])
	}
}

func TestCriticalPathFloatAndErrors(t *testing.T) {
	res, err := CriticalPath([]Task{
		{ID: "A", Duration: 2},
		{ID: "B", Duration: 10},
		{ID: "C", Duration: 1, Deps: []string{"A", "B"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !approx(res.Float["A"], 8) {
		t.Errorf("holgura A = %v, quiero 8", res.Float["A"])
	}
	if _, err := CriticalPath(nil); err == nil {
		t.Error("sin tareas debe fallar")
	}
	if _, err := CriticalPath([]Task{{ID: "A", Duration: 1, Deps: []string{"B"}}, {ID: "B", Duration: 1, Deps: []string{"A"}}}); err == nil || !strings.Contains(err.Error(), "ciclo") {
		t.Errorf("ciclo debe fallar nombrándolo, err=%v", err)
	}
	if _, err := CriticalPath([]Task{{ID: "A", Duration: 1, Deps: []string{"ZZ"}}}); err == nil {
		t.Error("dependencia desconocida debe fallar")
	}
	if _, err := CriticalPath([]Task{{ID: "A", Duration: -1}}); err == nil {
		t.Error("duración negativa debe fallar")
	}
	if _, err := CriticalPath([]Task{{ID: "A", Duration: 1}, {ID: "A", Duration: 2}}); err == nil {
		t.Error("ID duplicado debe fallar")
	}
	// Hito de duración 0 es válido.
	if _, err := CriticalPath([]Task{{ID: "H", Duration: 0}}); err != nil {
		t.Errorf("hito duración 0: %v", err)
	}
}

func TestPERT(t *testing.T) {
	e, sd, err := PERT(PERTInput{Optimistic: 2, MostLikely: 5, Pessimistic: 14})
	if err != nil || !approx(e, 6) || !approx(sd, 2) {
		t.Errorf("PERT = %v, %v, %v; quiero 6, 2", e, sd, err)
	}
	if _, _, err := PERT(PERTInput{Optimistic: 5, MostLikely: 3, Pessimistic: 9}); err == nil {
		t.Error("O>M debe fallar")
	}
	e, sd, err = PERTProject([]PERTInput{{2, 5, 14}, {1, 1, 1}})
	if err != nil || !approx(e, 7) || !approx(sd, 2) {
		t.Errorf("PERTProject = %v, %v, %v; quiero 7, 2", e, sd, err)
	}
	if _, _, err := PERTProject(nil); err == nil {
		t.Error("sin tareas debe fallar")
	}
}

func TestEarnedValue(t *testing.T) {
	r, err := EarnedValue(EVMInput{BAC: 100, PV: 50, EV: 40, AC: 50})
	if err != nil {
		t.Fatal(err)
	}
	if !approx(r.CPI, 0.8) || !approx(r.SPI, 0.8) || !approx(r.EAC, 125) || !approx(r.VAC, -25) {
		t.Errorf("CPI=%v SPI=%v EAC=%v VAC=%v", r.CPI, r.SPI, r.EAC, r.VAC)
	}
	if !approx(r.EACAlt, 110) || !approx(r.PctDone, 40) {
		t.Errorf("EACAlt=%v PctDone=%v", r.EACAlt, r.PctDone)
	}
	// División por cero: sin dato declarado, no cero inventado.
	r, err = EarnedValue(EVMInput{BAC: 100, PV: 0, EV: 0, AC: 0})
	if err != nil {
		t.Fatal(err)
	}
	if r.HasCPI || r.HasSPI || r.HasEAC || len(r.Notes) == 0 {
		t.Errorf("con PV=AC=0 todo debe ser sin_dato con notas: %+v", r)
	}
	if _, err := EarnedValue(EVMInput{BAC: -1}); err == nil {
		t.Error("BAC negativo debe fallar")
	}
}

func TestProjectHealth(t *testing.T) {
	if h := ProjectHealth(HealthInput{}); h.Level != "sin_dato" {
		t.Errorf("sin señales = %v, quiero sin_dato", h.Level)
	}
	if h := ProjectHealth(HealthInput{SPI: 0.78, HasSPI: true, CPI: 1.04, HasCPI: true}); h.Level != "rojo" {
		t.Errorf("SPI 0,78 = %v, quiero rojo", h.Level)
	}
	if h := ProjectHealth(HealthInput{SPI: 0.92, HasSPI: true}); h.Level != "amarillo" {
		t.Errorf("SPI 0,92 = %v, quiero amarillo", h.Level)
	}
	if h := ProjectHealth(HealthInput{SPI: 1.0, HasSPI: true, CPI: 1.0, HasCPI: true}); h.Level != "verde" || len(h.Rules) == 0 {
		t.Errorf("sano = %v reglas=%v", h.Level, h.Rules)
	}
	if h := ProjectHealth(HealthInput{OverdueMilestones: 1}); h.Level != "rojo" {
		t.Errorf("hito vencido = %v, quiero rojo", h.Level)
	}
}

func TestKPIFormulaAndSemaforo(t *testing.T) {
	vars := map[string]float64{"ingreso": 1000, "costo": 700}
	v, err := EvalFormula("(ingreso - costo) / ingreso * 100", vars, nil)
	if err != nil || !approx(v, 30) {
		t.Errorf("margen = %v, %v; quiero 30", v, err)
	}
	v, err = EvalFormula("sum(ventas) / count(ventas)", nil, map[string][]float64{"ventas": {10, 20, 30}})
	if err != nil || !approx(v, 20) {
		t.Errorf("promedio por fórmula = %v, %v", v, err)
	}
	if _, err := EvalFormula("ingreso / ordenes", map[string]float64{"ingreso": 10, "ordenes": 0}, nil); err == nil || !strings.Contains(err.Error(), "sin_dato") {
		t.Errorf("división por cero debe ser sin_dato, err=%v", err)
	}
	if _, err := EvalFormula("ingreso / ordenes", map[string]float64{"ingreso": 10}, nil); err == nil {
		t.Error("variable ausente debe fallar")
	}
	if _, err := EvalFormula("exec(ingreso)", vars, nil); err == nil {
		t.Error("función no permitida debe fallar")
	}
	if _, err := EvalFormula("1 +", nil, nil); err == nil {
		t.Error("fórmula truncada debe fallar")
	}
	k := KPI{Target: 30, HigherBetter: true, YellowBand: 0.15}
	if KPISemaforo(k, 31) != "verde" || KPISemaforo(k, 27) != "amarillo" || KPISemaforo(k, 20) != "rojo" {
		t.Error("semáforo mayor-mejor mal")
	}
	k2 := KPI{Target: 30, HigherBetter: false, YellowBand: 0.20}
	if KPISemaforo(k2, 28) != "verde" || KPISemaforo(k2, 34) != "amarillo" || KPISemaforo(k2, 40) != "rojo" {
		t.Error("semáforo menor-mejor mal")
	}
	if len(KPICatalog()) < 8 {
		t.Error("catálogo KPI demasiado pequeño")
	}
	// Cada fórmula del catálogo debe parsear con variables dummy.
	for _, kpi := range KPICatalog() {
		dummy := map[string]float64{}
		for _, w := range strings.FieldsFunc(kpi.Formula, func(r rune) bool {
			return !(r == '_' || r >= 'a' && r <= 'z')
		}) {
			dummy[w] = 10
		}
		if _, err := EvalFormula(kpi.Formula, dummy, nil); err != nil {
			t.Errorf("fórmula de %s no evalúa: %v", kpi.Key, err)
		}
	}
}

func TestBreakEvenAndMargin(t *testing.T) {
	r, err := BreakEven(BreakEvenInput{FixedCosts: 1000, Price: 50, VariableCost: 30})
	if err != nil || !approx(r.Units, 50) || !approx(r.Revenue, 2500) || !approx(r.MarginPct, 40) {
		t.Errorf("equilibrio = %+v, %v", r, err)
	}
	if _, err := BreakEven(BreakEvenInput{FixedCosts: 1000, Price: 30, VariableCost: 30}); err == nil {
		t.Error("precio == costo variable: no existe equilibrio, debe fallar")
	}
	amount, pct, err := GrossMargin(1000, 700)
	if err != nil || !approx(amount, 300) || !approx(pct, 30) {
		t.Errorf("margen = %v %v %v", amount, pct, err)
	}
	if _, _, err := GrossMargin(0, 10); err == nil {
		t.Error("ingreso 0 debe fallar")
	}
}

func TestPareto(t *testing.T) {
	rows, err := Pareto([]NamedAmount{{"a", 80}, {"b", 15}, {"c", 5}})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Class != "A" || rows[1].Class != "B" || rows[2].Class != "C" {
		t.Errorf("clases = %v %v %v, quiero A B C", rows[0].Class, rows[1].Class, rows[2].Class)
	}
	if !approx(rows[2].CumPct, 100) {
		t.Errorf("acumulado final = %v", rows[2].CumPct)
	}
	if _, err := Pareto(nil); err == nil {
		t.Error("vacío debe fallar")
	}
	if _, err := Pareto([]NamedAmount{{"a", 0}}); err == nil {
		t.Error("total 0 debe fallar")
	}
	if _, err := Pareto([]NamedAmount{{"a", -5}}); err == nil {
		t.Error("negativo debe fallar")
	}
}

func TestParetoCSV(t *testing.T) {
	items, skipped, err := ParseNamedAmountsCSV(strings.NewReader("producto;monto\ncafe;1.234,56\ncafe;100\nroto;xyz\npanela;50\n"))
	if err != nil {
		t.Fatal(err)
	}
	if skipped != 1 || len(items) != 2 {
		t.Errorf("items=%v skipped=%d", items, skipped)
	}
	for _, it := range items {
		if it.Name == "cafe" && !approx(it.Amount, 1334.56) {
			t.Errorf("cafe agregado = %v, quiero 1334.56", it.Amount)
		}
	}
}

func TestRFM(t *testing.T) {
	asOf := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	var txs []Transaction
	// Cliente fiel: compra seguido y reciente. Dormido: una vez, hace mucho.
	for i := 0; i < 6; i++ {
		txs = append(txs, Transaction{Customer: "fiel", Date: asOf.AddDate(0, 0, -i*7), Amount: 100})
	}
	txs = append(txs, Transaction{Customer: "dormido", Date: asOf.AddDate(0, 0, -300), Amount: 10})
	for i := 0; i < 4; i++ {
		txs = append(txs, Transaction{Customer: "medio", Date: asOf.AddDate(0, 0, -30-i*10), Amount: 50})
	}
	rows, err := RFM(txs, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Customer != "fiel" || rows[0].Frequency != 6 || rows[0].RecencyDays != 0 {
		t.Errorf("primero = %+v", rows[0])
	}
	for _, r := range rows {
		if r.R < 1 || r.R > 5 || r.F < 1 || r.F > 5 || r.M < 1 || r.M > 5 || r.Segment == "" {
			t.Errorf("puntajes fuera de rango: %+v", r)
		}
		if r.Customer == "dormido" && r.Segment != "dormidos" {
			t.Errorf("dormido segmento = %v", r.Segment)
		}
	}
	if _, err := RFM(nil, asOf); err == nil {
		t.Error("sin transacciones debe fallar")
	}
	txs2, skipped, err := ParseTransactionsCSV(strings.NewReader("cliente,fecha,monto\nAna,2026-12-01,100\nAna,01/12/2026,50\nmal,fecha,10\n"))
	if err != nil || len(txs2) != 2 || skipped != 1 {
		t.Errorf("csv rfm: %v skipped=%d err=%v", txs2, skipped, err)
	}
}

func TestParseNumberMilesColombianos(t *testing.T) {
	cases := map[string]float64{
		"9.500":     9500,
		"2.000":     2000,
		"$9.500":    9500,
		"1.234.567": 1234567,
		"1.234,56":  1234.56,
		"9500":      9500,
		"2,5":       2.5,
		"0.500":     0.5,
		"1234.56":   1234.56,
	}
	for in, want := range cases {
		got, err := parseNumber(in)
		if err != nil || got != want {
			t.Errorf("parseNumber(%q) = %v,%v; esperaba %v", in, got, err, want)
		}
	}
	kilos, err := parseNumber("2.100")
	if err != nil {
		t.Fatal(err)
	}
	precio, err := parseNumber("9.500")
	if err != nil {
		t.Fatal(err)
	}
	if total := kilos * precio; total != 19950000 {
		t.Errorf("2.100 kg x 9.500 = %v; esperaba 19950000", total)
	}
}

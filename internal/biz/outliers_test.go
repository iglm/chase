package biz

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRFMTiesAndSmallSampleWarning(t *testing.T) {
	asOf := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	t.Run("todos empatados obtienen el mismo puntaje", func(t *testing.T) {
		var txs []Transaction
		for _, c := range []string{"a", "b", "c", "d", "e"} {
			txs = append(txs, Transaction{Customer: c, Date: asOf.AddDate(0, 0, -10), Amount: 100})
		}
		rows, err := RFM(txs, asOf)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 5 {
			t.Fatalf("len(rows) = %d, quiero 5", len(rows))
		}
		for _, r := range rows {
			if r.R != 3 || r.F != 3 || r.M != 3 {
				t.Errorf("cliente %s: puntajes (%d,%d,%d), quiero (3,3,3)", r.Customer, r.R, r.F, r.M)
			}
			if r.Warning != "" {
				t.Errorf("con 5 clientes no debe haber advertencia, obtuve %q", r.Warning)
			}
		}
	})

	t.Run("empates parciales comparten rango promedio", func(t *testing.T) {
		txs := []Transaction{
			{Customer: "c1", Date: asOf.AddDate(0, 0, -50), Amount: 10},
			{Customer: "c2", Date: asOf.AddDate(0, 0, -50), Amount: 20},
			{Customer: "c3", Date: asOf.AddDate(0, 0, -20), Amount: 20},
			{Customer: "c4", Date: asOf.AddDate(0, 0, -10), Amount: 50},
			{Customer: "c5", Date: asOf.AddDate(0, 0, -1), Amount: 100},
		}
		rows, err := RFM(txs, asOf)
		if err != nil {
			t.Fatal(err)
		}
		byName := map[string]RFMRow{}
		for _, r := range rows {
			byName[r.Customer] = r
			if r.Warning != "" {
				t.Errorf("con 5 clientes no debe haber advertencia: %+v", r)
			}
		}
		// c1 y c2 empatan en RecencyDays=50 (peor) -> mismo R y menor que c3.
		if byName["c1"].R != byName["c2"].R {
			t.Errorf("empate en recencia: c1.R=%d != c2.R=%d", byName["c1"].R, byName["c2"].R)
		}
		if byName["c1"].R >= byName["c3"].R {
			t.Errorf("c1.R=%d debe ser < c3.R=%d", byName["c1"].R, byName["c3"].R)
		}
		// c2 y c3 empatan en Monetary=20 -> mismo M.
		if byName["c2"].M != byName["c3"].M {
			t.Errorf("empate en monto: c2.M=%d != c3.M=%d", byName["c2"].M, byName["c3"].M)
		}
		if byName["c1"].M >= byName["c2"].M || byName["c3"].M >= byName["c4"].M {
			t.Errorf("orden M incorrecto: c1=%d c2=%d c3=%d c4=%d", byName["c1"].M, byName["c2"].M, byName["c3"].M, byName["c4"].M)
		}
		// Todos tienen Frequency=1 -> mismo F=3.
		for _, r := range rows {
			if r.F != 3 {
				t.Errorf("empate total en F: %s tiene F=%d, quiero 3", r.Customer, r.F)
			}
		}
	})

	t.Run("advertencia cuando hay menos de 5 clientes", func(t *testing.T) {
		for _, n := range []int{1, 2, 4} {
			var txs []Transaction
			for i := 0; i < n; i++ {
				txs = append(txs, Transaction{
					Customer: string(rune('a' + i)),
					Date:     asOf.AddDate(0, 0, -i*5),
					Amount:   float64(10 * (i + 1)),
				})
			}
			rows, err := RFM(txs, asOf)
			if err != nil {
				t.Fatalf("n=%d: %v", n, err)
			}
			for _, r := range rows {
				if !strings.Contains(strings.ToLower(r.Warning), "menos de 5") {
					t.Errorf("n=%d cliente=%s: Warning=%q no advierte sobre muestra pequeña", n, r.Customer, r.Warning)
				}
			}
		}
	})
}

func TestOutliersIQR(t *testing.T) {
	t.Run("detecta atipicos bajos y altos sin mutar entrada", func(t *testing.T) {
		input := []float64{10, 12, 11, 13, 100, 12, 11, -50, 13, 12}
		orig := slices.Clone(input)
		res, err := OutliersIQR(input, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(input, orig) {
			t.Fatalf("OutliersIQR mutó el slice de entrada")
		}
		if !slices.Equal(res.Indices, []int{4, 7}) {
			t.Errorf("Indices = %v, quiero [4 7]", res.Indices)
		}
		if !slices.Equal(res.Values, []float64{100, -50}) {
			t.Errorf("Values = %v, quiero [100 -50]", res.Values)
		}
		if !(res.Lower < res.Upper) {
			t.Errorf("límites inválidos: [%v, %v]", res.Lower, res.Upper)
		}
	})

	t.Run("factor k mas amplio filtra menos", func(t *testing.T) {
		input := []float64{10, 10, 11, 12, 12, 13, 13, 25}
		r15, err := OutliersIQR(input, 1.5)
		if err != nil {
			t.Fatal(err)
		}
		r10, err := OutliersIQR(input, 10.0)
		if err != nil {
			t.Fatal(err)
		}
		if len(r15.Indices) != 1 || r15.Indices[0] != 7 {
			t.Errorf("k=1.5 Indices = %v, quiero [7]", r15.Indices)
		}
		if len(r10.Indices) != 0 {
			t.Errorf("k=10 Indices = %v, quiero []", r10.Indices)
		}
	})

	t.Run("serie constante y un elemento", func(t *testing.T) {
		for _, in := range [][]float64{{5, 5, 5, 5}, {42}} {
			res, err := OutliersIQR(in, 1.5)
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Indices) != 0 {
				t.Errorf("input=%v: esperaba 0 atípicos, obtuve %v", in, res.Indices)
			}
		}
	})

	t.Run("errores", func(t *testing.T) {
		if _, err := OutliersIQR(nil, 1.5); err == nil {
			t.Error("vacío debe fallar")
		}
		if _, err := OutliersIQR([]float64{1, 2, 3}, -1); err == nil {
			t.Error("k negativo debe fallar")
		}
		if _, err := OutliersIQR([]float64{1, 2, 3}, math.NaN()); err == nil {
			t.Error("k NaN debe fallar")
		}
		if _, err := OutliersIQR([]float64{1, math.Inf(1), 3}, 1.5); err == nil {
			t.Error("Inf en datos debe fallar")
		}
		if _, err := OutliersIQR([]float64{1, math.NaN(), 3}, 1.5); err == nil {
			t.Error("NaN en datos debe fallar")
		}
	})
}

func TestOutliersMAD(t *testing.T) {
	t.Run("detecta atipicos extremos sin mutar entrada", func(t *testing.T) {
		input := []float64{10, 11, 10, 12, 9, 1000, 11, 10, -500}
		orig := slices.Clone(input)
		res, err := OutliersMAD(input, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(input, orig) {
			t.Fatalf("OutliersMAD mutó el slice de entrada")
		}
		if !slices.Equal(res.Indices, []int{5, 8}) {
			t.Errorf("Indices = %v, quiero [5 8]", res.Indices)
		}
		if !slices.Equal(res.Values, []float64{1000, -500}) {
			t.Errorf("Values = %v, quiero [1000 -500]", res.Values)
		}
	})

	t.Run("MAD cero no divide por cero ni reporta falsos positivos", func(t *testing.T) {
		input := []float64{5, 5, 5, 5, 5, 100}
		res, err := OutliersMAD(input, 3.5)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Indices) != 0 {
			t.Errorf("Indices = %v, quiero [] cuando MAD=0", res.Indices)
		}
		if res.Lower != 5 || res.Upper != 5 {
			t.Errorf("límites = [%v, %v], quiero [5, 5]", res.Lower, res.Upper)
		}
	})

	t.Run("umbral personalizado", func(t *testing.T) {
		input := []float64{10, 11, 12, 13, 14, 25}
		strict, err := OutliersMAD(input, 2.0)
		if err != nil {
			t.Fatal(err)
		}
		loose, err := OutliersMAD(input, 10.0)
		if err != nil {
			t.Fatal(err)
		}
		if len(strict.Indices) != 1 || strict.Indices[0] != 5 {
			t.Errorf("strict Indices = %v, quiero [5]", strict.Indices)
		}
		if len(loose.Indices) != 0 {
			t.Errorf("loose Indices = %v, quiero []", loose.Indices)
		}
	})

	t.Run("errores", func(t *testing.T) {
		if _, err := OutliersMAD(nil, 3.5); err == nil {
			t.Error("vacío debe fallar")
		}
		if _, err := OutliersMAD([]float64{1, 2, 3}, -0.5); err == nil {
			t.Error("umbral negativo debe fallar")
		}
		if _, err := OutliersMAD([]float64{1, 2, 3}, math.Inf(1)); err == nil {
			t.Error("umbral Inf debe fallar")
		}
		if _, err := OutliersMAD([]float64{1, math.NaN(), 3}, 3.5); err == nil {
			t.Error("NaN en datos debe fallar")
		}
	})
}

func TestWinsorize(t *testing.T) {
	t.Run("acota colas y no muta entrada", func(t *testing.T) {
		input := []float64{100, 10, 20, 30, 40, 50, 60, 70, 80, 90, 0}
		orig := slices.Clone(input)
		out, err := Winsorize(input, 0.1, 0.9)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(input, orig) {
			t.Fatalf("Winsorize mutó el slice de entrada")
		}
		// sorted: 0,10,20,30,40,50,60,70,80,90,100 (len=11) -> p10=10, p90=90
		want := []float64{90, 10, 20, 30, 40, 50, 60, 70, 80, 90, 10}
		if !slices.Equal(out, want) {
			t.Errorf("out = %v, quiero %v", out, want)
		}
	})

	t.Run("identidad en [0,1]", func(t *testing.T) {
		input := []float64{3, 1, 2}
		out, err := Winsorize(input, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(out, input) {
			t.Errorf("out = %v, quiero %v", out, input)
		}
	})

	t.Run("mismo percentil acota todo a ese valor", func(t *testing.T) {
		out, err := Winsorize([]float64{1, 10, 100}, 0.5, 0.5)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(out, []float64{10, 10, 10}) {
			t.Errorf("out = %v, quiero [10 10 10]", out)
		}
	})

	t.Run("un elemento", func(t *testing.T) {
		out, err := Winsorize([]float64{7}, 0.05, 0.95)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(out, []float64{7}) {
			t.Errorf("out = %v, quiero [7]", out)
		}
	})

	t.Run("errores", func(t *testing.T) {
		if _, err := Winsorize(nil, 0.1, 0.9); err == nil {
			t.Error("vacío debe fallar")
		}
		if _, err := Winsorize([]float64{1, 2, 3}, -0.1, 0.9); err == nil {
			t.Error("lowerPct < 0 debe fallar")
		}
		if _, err := Winsorize([]float64{1, 2, 3}, 0.1, 1.1); err == nil {
			t.Error("upperPct > 1 debe fallar")
		}
		if _, err := Winsorize([]float64{1, 2, 3}, 0.8, 0.2); err == nil {
			t.Error("lowerPct > upperPct debe fallar")
		}
		if _, err := Winsorize([]float64{1, math.NaN(), 3}, 0.1, 0.9); err == nil {
			t.Error("NaN en datos debe fallar")
		}
		if _, err := Winsorize([]float64{1, 2, 3}, math.NaN(), 0.9); err == nil {
			t.Error("NaN en lowerPct debe fallar")
		}
	})
}

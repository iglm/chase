package estadistica

import (
	"errors"
	"math"
	"testing"
)

func TestMDEAbsolutoABRoundTrip(t *testing.T) {
	casos := []struct {
		nombre                         string
		baseRate, mdeAbs, alpha, power float64
	}{
		{"clasico 10% +2pp", 0.10, 0.02, 0.05, 0.80},
		{"tasa baja 1% +0.2pp", 0.01, 0.002, 0.05, 0.80},
		{"tasa media 50% +5pp", 0.50, 0.05, 0.05, 0.80},
		{"potencia alta 90%", 0.10, 0.02, 0.05, 0.90},
		{"alpha estricto 1%", 0.20, 0.03, 0.01, 0.85},
		{"tasa alta 80% +5pp", 0.80, 0.05, 0.05, 0.80},
		{"efecto grande 20% +30pp", 0.20, 0.30, 0.05, 0.80},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			n, err := TamanoMuestraAB(c.baseRate, c.mdeAbs, c.alpha, c.power)
			if err != nil {
				t.Fatalf("TamanoMuestraAB error inesperado: %v", err)
			}

			mde, err := MDEAbsolutoAB(c.baseRate, n, c.alpha, c.power)
			if err != nil {
				t.Fatalf("MDEAbsolutoAB error inesperado: %v", err)
			}

			// n = ceil(n_cont(mdeAbs)) >= n_cont(mdeAbs), así que el MDE detectable con n
			// debe ser menor o igual que mdeAbs y muy cercano.
			if mde > c.mdeAbs+1e-12 {
				t.Fatalf("esperado mde=%v <= mdeAbs=%v", mde, c.mdeAbs)
			}
			if c.baseRate+mde >= 1 {
				t.Fatalf("baseRate+mde=%v fuera de (0,1)", c.baseRate+mde)
			}

			nRound, err := TamanoMuestraAB(c.baseRate, mde, c.alpha, c.power)
			if err != nil {
				t.Fatalf("TamanoMuestraAB(round-trip) error inesperado: %v", err)
			}
			if nRound != n {
				t.Fatalf("round-trip n=%d, esperado %d (mde=%v, mdeAbs=%v)", nRound, n, mde, c.mdeAbs)
			}
		})
	}
}

func TestMDEAbsolutoABPropiedades(t *testing.T) {
	// Más muestra -> menor MDE.
	mde1000, err := MDEAbsolutoAB(0.10, 1000, 0.05, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	mde5000, err := MDEAbsolutoAB(0.10, 5000, 0.05, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if mde5000 >= mde1000 {
		t.Fatalf("esperado mde(5000)=%v < mde(1000)=%v", mde5000, mde1000)
	}

	// Mayor potencia -> mayor MDE para el mismo n.
	mdeP90, err := MDEAbsolutoAB(0.10, 1000, 0.05, 0.90)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if mdeP90 <= mde1000 {
		t.Fatalf("esperado mde(power=0.90)=%v > mde(power=0.80)=%v", mdeP90, mde1000)
	}

	// Menor alpha -> mayor MDE para el mismo n.
	mdeA01, err := MDEAbsolutoAB(0.10, 1000, 0.01, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if mdeA01 <= mde1000 {
		t.Fatalf("esperado mde(alpha=0.01)=%v > mde(alpha=0.05)=%v", mdeA01, mde1000)
	}

	// Caso conocido de ab_test.go: TamanoMuestraAB(0.10, 0.02, 0.05, 0.80) == 3841.
	mdeClasico, err := MDEAbsolutoAB(0.10, 3841, 0.05, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	cerca(t, "MDE clásico", mdeClasico, 0.02, 1e-4)
}

func TestMDEAbsolutoABErrores(t *testing.T) {
	casosParam := []struct {
		nombre       string
		baseRate     float64
		nPerVariant  int
		alpha, power float64
	}{
		{"baseRate cero", 0, 1000, 0.05, 0.80},
		{"baseRate uno", 1, 1000, 0.05, 0.80},
		{"baseRate negativo", -0.1, 1000, 0.05, 0.80},
		{"nPerVariant cero", 0.10, 0, 0.05, 0.80},
		{"nPerVariant negativo", 0.10, -100, 0.05, 0.80},
		{"alpha cero", 0.10, 1000, 0, 0.80},
		{"alpha uno", 0.10, 1000, 1, 0.80},
		{"power cero", 0.10, 1000, 0.05, 0},
		{"power uno", 0.10, 1000, 0.05, 1},
		{"power <= alpha/2", 0.10, 1000, 0.10, 0.05},
		{"NaN baseRate", math.NaN(), 1000, 0.05, 0.80},
		{"Inf alpha", 0.10, 1000, math.Inf(1), 0.80},
	}

	for _, c := range casosParam {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := MDEAbsolutoAB(c.baseRate, c.nPerVariant, c.alpha, c.power); !errors.Is(err, ErrParametro) {
				t.Fatalf("esperado ErrParametro, obtenido %v", err)
			}
		})
	}

	// Muestra demasiado pequeña para detectar cualquier efecto con p2 < 1.
	if _, err := MDEAbsolutoAB(0.50, 1, 0.05, 0.80); !errors.Is(err, ErrInsuficiente) {
		t.Fatalf("n=1 con baseRate=0.50: esperado ErrInsuficiente, obtenido %v", err)
	}
}

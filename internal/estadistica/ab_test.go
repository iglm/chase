package estadistica

import (
	"errors"
	"math"
	"testing"
)

func TestPruebaZDosProporcionesAnalitico(t *testing.T) {
	r, err := PruebaZDosProporciones(100, 1000, 120, 1000)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	cerca(t, "ProporcionA", r.ProporcionA, 0.10, 1e-12)
	cerca(t, "ProporcionB", r.ProporcionB, 0.12, 1e-12)
	cerca(t, "Diferencia", r.Diferencia, 0.02, 1e-12)

	pPool := 220.0 / 2000.0
	sePool := math.Sqrt(pPool * (1 - pPool) * (1.0/1000 + 1.0/1000))
	zEsp := 0.02 / sePool
	cerca(t, "EstadisticoZ", r.EstadisticoZ, zEsp, 1e-10)

	pEsp := 2 * CDFNormal(-math.Abs(zEsp))
	cerca(t, "ValorP", r.ValorP, pEsp, 1e-12)

	seWald := math.Sqrt(0.10*0.90/1000 + 0.12*0.88/1000)
	cerca(t, "ErrorEstandar", r.ErrorEstandar, seWald, 1e-12)
	zCrit, err := CuantilNormal(0.975)
	if err != nil {
		t.Fatalf("CuantilNormal: %v", err)
	}
	cerca(t, "IC95[0]", r.IntervaloConf95[0], 0.02-zCrit*seWald, 1e-10)
	cerca(t, "IC95[1]", r.IntervaloConf95[1], 0.02+zCrit*seWald, 1e-10)
}

func TestPruebaZDosProporcionesPropiedades(t *testing.T) {
	// Sin diferencia: z=0, p=1, IC simétrico alrededor de 0.
	rEq, err := PruebaZDosProporciones(50, 100, 50, 100)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if rEq.EstadisticoZ != 0 || rEq.Diferencia != 0 {
		t.Fatalf("esperado z=0 diff=0, obtenido z=%v diff=%v", rEq.EstadisticoZ, rEq.Diferencia)
	}
	cerca(t, "ValorP sin diferencia", rEq.ValorP, 1.0, 1e-12)
	cerca(t, "IC simétrico", rEq.IntervaloConf95[0], -rEq.IntervaloConf95[1], 1e-12)

	// Simetría al intercambiar A y B.
	rAB, err := PruebaZDosProporciones(100, 1000, 120, 1000)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	rBA, err := PruebaZDosProporciones(120, 1000, 100, 1000)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	cerca(t, "simetría z", rAB.EstadisticoZ, -rBA.EstadisticoZ, 1e-12)
	cerca(t, "simetría p", rAB.ValorP, rBA.ValorP, 1e-12)
	cerca(t, "simetría IC", rAB.IntervaloConf95[0], -rBA.IntervaloConf95[1], 1e-12)

	// Diferencia grande: p pequeño e IC95 estrictamente positivo.
	rSig, err := PruebaZDosProporciones(100, 1000, 150, 1000)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if rSig.ValorP >= 0.001 {
		t.Fatalf("esperado p < 0.001, obtenido %v", rSig.ValorP)
	}
	if rSig.IntervaloConf95[0] <= 0 {
		t.Fatalf("esperado IC inferior > 0, obtenido %v", rSig.IntervaloConf95)
	}
}

func TestPruebaZDosProporcionesErrores(t *testing.T) {
	casosParam := []struct {
		nombre               string
		convA, nA, convB, nB int
	}{
		{"nA cero", 0, 0, 1, 10},
		{"nB negativo", 1, 10, 0, -5},
		{"convA negativa", -1, 10, 1, 10},
		{"convA mayor que nA", 11, 10, 1, 10},
		{"convB negativa", 1, 10, -2, 10},
		{"convB mayor que nB", 1, 10, 12, 10},
	}
	for _, c := range casosParam {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := PruebaZDosProporciones(c.convA, c.nA, c.convB, c.nB); !errors.Is(err, ErrParametro) {
				t.Fatalf("esperado ErrParametro, obtenido %v", err)
			}
		})
	}

	if _, err := PruebaZDosProporciones(0, 100, 0, 100); !errors.Is(err, ErrSingular) {
		t.Fatalf("0/100 vs 0/100: esperado ErrSingular, obtenido %v", err)
	}
	if _, err := PruebaZDosProporciones(100, 100, 100, 100); !errors.Is(err, ErrSingular) {
		t.Fatalf("100/100 vs 100/100: esperado ErrSingular, obtenido %v", err)
	}
}

func TestTamanoMuestraAB(t *testing.T) {
	n, err := TamanoMuestraAB(0.10, 0.02, 0.05, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if n != 3841 {
		t.Fatalf("TamanoMuestraAB(0.10, 0.02, 0.05, 0.80)=%d, esperado 3841", n)
	}

	// Mayor potencia requiere más muestra.
	n90, err := TamanoMuestraAB(0.10, 0.02, 0.05, 0.90)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if n90 <= n {
		t.Fatalf("esperado n(power=0.90)=%d > n(power=0.80)=%d", n90, n)
	}

	// Efecto más grande requiere menos muestra.
	nMdeGrande, err := TamanoMuestraAB(0.10, 0.05, 0.05, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if nMdeGrande >= n {
		t.Fatalf("esperado n(mde=0.05)=%d < n(mde=0.02)=%d", nMdeGrande, n)
	}

	// Un efecto menor requiere más muestra.
	nMdePeq, err := TamanoMuestraAB(0.10, 0.01, 0.05, 0.80)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if nMdePeq <= n {
		t.Fatalf("esperado n(mde=0.01)=%d > n(mde=0.02)=%d", nMdePeq, n)
	}
}

func TestTamanoMuestraABErrores(t *testing.T) {
	casos := []struct {
		nombre                         string
		baseRate, mdeAbs, alpha, power float64
	}{
		{"baseRate cero", 0, 0.02, 0.05, 0.80},
		{"baseRate uno", 1, 0.02, 0.05, 0.80},
		{"baseRate negativo", -0.1, 0.02, 0.05, 0.80},
		{"mdeAbs cero", 0.10, 0, 0.05, 0.80},
		{"mdeAbs negativo", 0.10, -0.02, 0.05, 0.80},
		{"p2 >= 1", 0.95, 0.05, 0.05, 0.80},
		{"p2 > 1", 0.95, 0.10, 0.05, 0.80},
		{"alpha cero", 0.10, 0.02, 0, 0.80},
		{"alpha uno", 0.10, 0.02, 1, 0.80},
		{"power cero", 0.10, 0.02, 0.05, 0},
		{"power uno", 0.10, 0.02, 0.05, 1},
		{"NaN", math.NaN(), 0.02, 0.05, 0.80},
		{"Inf", 0.10, math.Inf(1), 0.05, 0.80},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := TamanoMuestraAB(c.baseRate, c.mdeAbs, c.alpha, c.power); !errors.Is(err, ErrParametro) {
				t.Fatalf("esperado ErrParametro, obtenido %v", err)
			}
		})
	}
}

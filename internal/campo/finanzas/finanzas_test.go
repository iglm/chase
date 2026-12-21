package finanzas

import (
	"math"
	"testing"
	"time"
)

func cerca(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("got %v want %v (tol %v)", got, want, tol)
	}
}

func TestVPNyTIR(t *testing.T) {
	v, err := VPN(0.10, []float64{-1000, 500, 500, 500})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, v, 243.4259954921111, 1e-9)
	tir, err := TIR([]float64{-1000, 500, 500, 500})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, tir, 0.23375192852313967, 1e-9)
	// TIR exacta conocida: -100, 110 -> 10 %
	tir2, _ := TIR([]float64{-100, 110})
	cerca(t, tir2, 0.10, 1e-10)
	if _, err := TIR([]float64{100, 100}); err == nil {
		t.Error("sin cambio de signo debió fallar")
	}
}

func TestXTIR(t *testing.T) {
	flujos := []FlujoFechado{
		{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), -1000},
		{time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), 1100},
	}
	r, err := XTIR(flujos)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, r, 0.10, 1e-9)
	v, _ := XVPN(0.10, flujos)
	cerca(t, v, 0, 1e-9)
}

func TestAmortizacion(t *testing.T) {
	cuota, err := CuotaFrancesa(1000000, 0.01, 12)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, cuota, 88848.78867834171, 1e-6)
	tabla, err := AmortizacionFrancesa(1000000, 0.01, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(tabla) != 12 {
		t.Fatalf("filas %d", len(tabla))
	}
	cerca(t, tabla[11].Saldo, 0, 1e-6)
	sumaCapital := 0.0
	for _, f := range tabla {
		sumaCapital += f.Capital
	}
	cerca(t, sumaCapital, 1000000, 1e-6)
	c0, _ := CuotaFrancesa(1200, 0, 12)
	cerca(t, c0, 100, 1e-12)
}

func TestTasasYAnualidades(t *testing.T) {
	ea, _ := TasaEfectivaAnual(0.12, 12)
	cerca(t, ea, 0.12682503013196977, 1e-12)
	nom, _ := TasaNominalAnual(ea, 12)
	cerca(t, nom, 0.12, 1e-12)
	tp, _ := TasaPeriodoDesdeEfectivaAnual(ea, 12)
	cerca(t, tp, 0.01, 1e-12)
	vp, _ := ValorPresenteAnualidad(100, 0.01, 12)
	cerca(t, vp, 1125.5077473484645, 1e-9)
	vf, _ := ValorFuturoAnualidad(100, 0.01, 12)
	cerca(t, vf, 1268.2503013196977, 1e-9)
}

func TestPaybackYEquilibrio(t *testing.T) {
	p, err := PaybackDescontado(0, []float64{-1000, 400, 400, 400})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, p, 2.5, 1e-12)
	p2, _ := PaybackDescontado(0.10, []float64{-1000, 100, 100})
	cerca(t, p2, -1, 0)
	rbc, _ := RelacionBeneficioCosto(0, []float64{0, 1200}, []float64{1000, 0})
	cerca(t, rbc, 1.2, 1e-12)
	pe, _ := PuntoEquilibrioUnidades(1000000, 5000, 3000)
	cerca(t, pe, 500, 1e-12)
	if _, err := PuntoEquilibrioUnidades(1, 3000, 3000); err == nil {
		t.Error("margen cero debió fallar")
	}
}

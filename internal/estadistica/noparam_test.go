package estadistica

import (
	"errors"
	"math"
	"testing"
)

func TestMannWhitneyU(t *testing.T) {
	t.Run("sin empates separacion completa", func(t *testing.T) {
		a := []float64{1, 2, 3}
		b := []float64{4, 5, 6}
		u, z, p, err := MannWhitneyU(a, b)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		wantU := 0.0
		wantZ := -4.5 / math.Sqrt(5.25)
		wantP := 2 * CDFNormal(-math.Abs(wantZ))
		if math.Abs(u-wantU) > 1e-12 {
			t.Errorf("u = %.12f, want %.12f", u, wantU)
		}
		if math.Abs(z-wantZ) > 1e-12 {
			t.Errorf("z = %.12f, want %.12f", z, wantZ)
		}
		if math.Abs(p-wantP) > 1e-12 {
			t.Errorf("p = %.12f, want %.12f", p, wantP)
		}

		// Simetría al intercambiar muestras.
		u2, z2, p2, err := MannWhitneyU(b, a)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if math.Abs((u+u2)-float64(len(a)*len(b))) > 1e-12 {
			t.Errorf("u+u2 = %.12f, want %d", u+u2, len(a)*len(b))
		}
		if math.Abs(z+z2) > 1e-12 {
			t.Errorf("z+z2 = %.12f, want 0", z+z2)
		}
		if math.Abs(p-p2) > 1e-12 {
			t.Errorf("p = %.12f, p2 = %.12f", p, p2)
		}
	})

	t.Run("con empates", func(t *testing.T) {
		a := []float64{1, 2, 2, 3}
		b := []float64{2, 3, 4, 5}
		u, z, p, err := MannWhitneyU(a, b)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		// R1 = 1 + 3 + 3 + 5.5 = 12.5 => U1 = 12.5 - 10 = 2.5
		// tieSum = (3^3-3) + (2^3-2) = 30 => var = 16*(9 - 30/56)/12 = 79/7
		wantU := 2.5
		wantZ := -5.5 / math.Sqrt(79.0/7.0)
		wantP := 2 * CDFNormal(-math.Abs(wantZ))
		if math.Abs(u-wantU) > 1e-12 {
			t.Errorf("u = %.12f, want %.12f", u, wantU)
		}
		if math.Abs(z-wantZ) > 1e-12 {
			t.Errorf("z = %.12f, want %.12f", z, wantZ)
		}
		if math.Abs(p-wantP) > 1e-12 {
			t.Errorf("p = %.12f, want %.12f", p, wantP)
		}
	})

	t.Run("todos iguales", func(t *testing.T) {
		a := []float64{5, 5, 5}
		b := []float64{5, 5}
		u, z, p, err := MannWhitneyU(a, b)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if math.Abs(u-3.0) > 1e-12 || z != 0 || p != 1 {
			t.Errorf("got (u=%v, z=%v, p=%v), want (3, 0, 1)", u, z, p)
		}
	})

	t.Run("errores de validacion", func(t *testing.T) {
		if _, _, _, err := MannWhitneyU(nil, []float64{1}); !errors.Is(err, ErrVacio) {
			t.Errorf("esperaba ErrVacio para a vacía, obtuve %v", err)
		}
		if _, _, _, err := MannWhitneyU([]float64{1}, []float64{}); !errors.Is(err, ErrVacio) {
			t.Errorf("esperaba ErrVacio para b vacía, obtuve %v", err)
		}
		if _, _, _, err := MannWhitneyU([]float64{math.NaN()}, []float64{1}); !errors.Is(err, ErrParametro) {
			t.Errorf("esperaba ErrParametro para NaN, obtuve %v", err)
		}
		if _, _, _, err := MannWhitneyU([]float64{1}, []float64{math.Inf(1)}); !errors.Is(err, ErrParametro) {
			t.Errorf("esperaba ErrParametro para Inf, obtuve %v", err)
		}
	})
}

func TestFisherExact(t *testing.T) {
	t.Run("tablas exactas conocidas", func(t *testing.T) {
		casos := []struct {
			nombre     string
			a, b, c, d int
			want       float64
			tol        float64
		}{
			{"lady tasting tea 4x4", 4, 0, 0, 4, 2.0 / 70.0, 1e-12},
			{"equilibrada 1x1", 1, 1, 1, 1, 1.0, 1e-12},
			{"clasica 1-9-11-3", 1, 9, 11, 3, 0.002759456185220083, 1e-12},
			{"marginal cero", 0, 0, 5, 5, 1.0, 1e-12},
			{"conteos grandes equilibrada", 100, 100, 100, 100, 1.0, 1e-12},
		}
		for _, tc := range casos {
			t.Run(tc.nombre, func(t *testing.T) {
				got, err := FisherExact(tc.a, tc.b, tc.c, tc.d)
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				if math.Abs(got-tc.want) > tc.tol {
					t.Errorf("FisherExact(%d,%d,%d,%d) = %.15f, want %.15f", tc.a, tc.b, tc.c, tc.d, got, tc.want)
				}
			})
		}
	})

	t.Run("simetrias", func(t *testing.T) {
		p0, err := FisherExact(1, 9, 11, 3)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		perm := [][4]int{
			{9, 1, 3, 11},
			{11, 3, 1, 9},
			{1, 11, 9, 3},
		}
		for _, tbl := range perm {
			p, err := FisherExact(tbl[0], tbl[1], tbl[2], tbl[3])
			if err != nil {
				t.Fatalf("error inesperado para %v: %v", tbl, err)
			}
			if math.Abs(p-p0) > 1e-12 {
				t.Errorf("FisherExact%v = %.15f, want %.15f", tbl, p, p0)
			}
		}
	})

	t.Run("conteos grandes significativa", func(t *testing.T) {
		p, err := FisherExact(120, 80, 80, 120)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if !(p > 0 && p < 0.001) {
			t.Errorf("esperaba 0 < p < 0.001, obtuve %.12f", p)
		}
	})

	t.Run("errores de validacion", func(t *testing.T) {
		if _, err := FisherExact(-1, 2, 3, 4); !errors.Is(err, ErrParametro) {
			t.Errorf("esperaba ErrParametro para celda negativa, obtuve %v", err)
		}
		if _, err := FisherExact(0, 0, 0, 0); !errors.Is(err, ErrParametro) {
			t.Errorf("esperaba ErrParametro para tabla vacía, obtuve %v", err)
		}
	})
}

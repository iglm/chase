package estadistica

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func cerca(t *testing.T, nombre string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: obtenido %.12g, esperado %.12g (tol %g)", nombre, got, want, tol)
	}
}

func TestDescriptivaConocida(t *testing.T) {
	x := []float64{2, 4, 4, 4, 5, 5, 7, 9} // ejemplo clásico: media 5, var pob 4
	media, _ := Media(x)
	cerca(t, "media", media, 5, 1e-12)
	vp, _ := VarianzaPoblacional(x)
	cerca(t, "var pob", vp, 4, 1e-12)
	vm, _ := VarianzaMuestral(x)
	cerca(t, "var muestral", vm, 32.0/7, 1e-12)
	med, _ := Mediana(x)
	cerca(t, "mediana", med, 4.5, 1e-12)
	modas, _ := Moda(x)
	if len(modas) != 1 || modas[0] != 4 {
		t.Errorf("moda = %v, esperado [4]", modas)
	}
	q1, q2, q3, err := Cuartiles(x)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "Q1", q1, 4, 1e-12)
	cerca(t, "Q2", q2, 4.5, 1e-12)
	cerca(t, "Q3", q3, 5.5, 1e-12)
	p0, _ := Percentil(x, 0)
	p100, _ := Percentil(x, 100)
	cerca(t, "p0", p0, 2, 1e-12)
	cerca(t, "p100", p100, 9, 1e-12)
	// Entrada no se muta al ordenar.
	desordenado := []float64{9, 1, 5}
	if _, err := Mediana(desordenado); err != nil {
		t.Fatal(err)
	}
	if desordenado[0] != 9 {
		t.Error("Mediana mutó la entrada")
	}
	r, err := Describir(x)
	if err != nil || r.N != 8 || r.Minimo != 2 || r.Maximo != 9 {
		t.Errorf("Describir = %+v, err %v", r, err)
	}
}

func TestCorrelaciones(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	r, _ := CorrelacionPearson(x, []float64{2, 4, 6, 8})
	cerca(t, "pearson perfecto", r, 1, 1e-12)
	r, _ = CorrelacionPearson(x, []float64{8, 6, 4, 2})
	cerca(t, "pearson -1", r, -1, 1e-12)
	// Spearman con empates y relación monótona no lineal.
	rho, err := CorrelacionSpearman([]float64{1, 2, 2, 4}, []float64{1, 4, 4, 16})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "spearman monótona", rho, 1, 1e-12)
	if _, err := CorrelacionPearson([]float64{1, 1}, []float64{1, 2}); !errors.Is(err, ErrSingular) {
		t.Errorf("pearson constante: err = %v", err)
	}
}

func TestDistribucionesValoresDeTabla(t *testing.T) {
	// Valores críticos clásicos de tablas.
	casos := []struct {
		nombre string
		got    float64
		err    error
		want   float64
	}{
		{"t0.975,10", must(CuantilT(0.975, 10)), nil, 2.2281388519649385},
		{"t0.975,5", must(CuantilT(0.975, 5)), nil, 2.5705818366147395},
		{"F0.95(3,20)", must(CuantilF(0.95, 3, 20)), nil, 3.0983912121407795},
		{"chi2 0.95,5", must(CuantilChiCuadrado(0.95, 5)), nil, 11.070497693516351},
		{"chi2 0.95,1", must(CuantilChiCuadrado(0.95, 1)), nil, 3.841458820694124},
		{"z0.975", must(CuantilNormal(0.975)), nil, 1.959963984540054},
		{"Phi(0)", CDFNormal(0), nil, 0.5},
		{"CDF t(0)", must(CDFT(0, 7)), nil, 0.5},
	}
	for _, c := range casos {
		cerca(t, c.nombre, c.got, c.want, 1e-9)
	}
	// Ida y vuelta CDF-cuantil y complementos.
	for _, gl := range []float64{1, 3, 30} {
		q, _ := CuantilT(0.9, gl)
		cdf, _ := CDFT(q, gl)
		cerca(t, "CDF(CuantilT)", cdf, 0.9, 1e-10)
	}
	cdfF, _ := CDFF(2.5, 4, 15)
	supF, _ := SupervivenciaF(2.5, 4, 15)
	cerca(t, "CDF+sup F", cdfF+supF, 1, 1e-12)
	cdfC, _ := CDFChiCuadrado(7, 6)
	supC, _ := SupervivenciaChiCuadrado(7, 6)
	cerca(t, "CDF+sup chi", cdfC+supC, 1, 1e-12)
	p, _ := GammaIncompletaRegularizadaP(2.5, 3.1)
	q, _ := GammaIncompletaRegularizadaQ(2.5, 3.1)
	cerca(t, "P+Q gamma", p+q, 1, 1e-12)
}

func must(v float64, err error) float64 {
	if err != nil {
		panic(err)
	}
	return v
}

func TestRegresionPerfectaYSingular(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{3, 5, 7, 9, 11} // y = 1 + 2x exacto
	r, err := RegresionLinealSimple(x, y)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "intercepto", r.Coeficientes[0], 1, 1e-10)
	cerca(t, "pendiente", r.Coeficientes[1], 2, 1e-10)
	cerca(t, "R2", r.R2, 1, 1e-12)
	// Colinealidad exacta: segunda columna = 2*primera.
	X := [][]float64{{1, 2}, {2, 4}, {3, 6}, {4, 8}, {5, 10}}
	if _, err := RegresionLinealMultiple(X, y); !errors.Is(err, ErrSingular) {
		t.Errorf("colineal: err = %v, esperado ErrSingular", err)
	}
	// Informe contiene las piezas statsmodels.
	r2, err := RegresionLinealSimple([]float64{1, 2, 3, 4, 5, 6}, []float64{2.1, 3.9, 6.2, 7.8, 10.1, 11.9})
	if err != nil {
		t.Fatal(err)
	}
	inf := r2.Informe()
	for _, fragmento := range []string{"R²", "R² ajustado", "Prob(F)", "const", "coef", "err.est.", "P>|t|"} {
		if !strings.Contains(inf, fragmento) {
			t.Errorf("informe sin %q:\n%s", fragmento, inf)
		}
	}
	if !(r2.R2 > 0.99 && r2.ValorPF < 0.001 && r2.ValoresP[1] < 0.001) {
		t.Errorf("regresión fuerte inesperada: %+v", r2)
	}
	// Sin intercepto.
	rs, err := RegresionLinealMultipleConOpciones(
		[][]float64{{1}, {2}, {3}, {4}}, []float64{2, 4.1, 5.9, 8.2},
		OpcionesRegresion{SinIntercepto: true, Nombres: []string{"x"}})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "sin intercepto coef", rs.Coeficientes[0], 2.03, 0.05)
	if rs.ConIntercepto || len(rs.Nombres) != 1 {
		t.Errorf("sin intercepto: %+v", rs.Nombres)
	}
}

func TestPruebasYAnovaYChiConocidos(t *testing.T) {
	// Chi-cuadrado 2x2 clásico: [[10,20],[20,10]] -> 6.666..., p≈0.009823.
	chi, err := ChiCuadradoIndependencia([][]float64{{10, 20}, {20, 10}})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "chi2", chi.Estadistico, 20.0/3, 1e-12)
	if chi.GradosLibertad != 1 {
		t.Errorf("gl chi = %d", chi.GradosLibertad)
	}
	cerca(t, "p chi", chi.ValorP, 0.009823274507519245, 1e-9)
	// ANOVA con grupos muy separados -> p pequeño; iguales -> F=0, p=1.
	a, err := ANOVAUnFactor([]float64{1, 2, 1, 2}, []float64{10, 11, 10, 11})
	if err != nil {
		t.Fatal(err)
	}
	if a.ValorP > 0.001 {
		t.Errorf("ANOVA p = %v", a.ValorP)
	}
	a2, err := ANOVAUnFactor([]float64{1, 2, 3}, []float64{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "ANOVA F iguales", a2.F, 0, 1e-12)
	cerca(t, "ANOVA p iguales", a2.ValorP, 1, 1e-12)
	// t una muestra con media = mu0 -> t=0, p=1.
	tt, err := PruebaTUnaMuestra([]float64{1, 2, 3, 4, 5}, 3)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "t=0", tt.Estadistico, 0, 1e-12)
	cerca(t, "p=1", tt.ValorP, 1, 1e-12)
	// IC contiene la media y se estrecha con más datos del mismo patrón.
	inf, sup, err := IntervaloConfianzaMedia([]float64{1, 2, 3, 4, 5}, 0.95)
	if err != nil || !(inf < 3 && 3 < sup) {
		t.Errorf("IC = [%v,%v] err %v", inf, sup, err)
	}
}

func TestErrores(t *testing.T) {
	if _, err := Media(nil); !errors.Is(err, ErrVacio) {
		t.Errorf("media vacía: %v", err)
	}
	if _, err := VarianzaMuestral([]float64{1}); !errors.Is(err, ErrInsuficiente) {
		t.Errorf("varianza n=1: %v", err)
	}
	if _, err := Percentil([]float64{1, 2}, 101); !errors.Is(err, ErrParametro) {
		t.Errorf("percentil 101: %v", err)
	}
	if _, err := CorrelacionPearson([]float64{1, 2}, []float64{1}); !errors.Is(err, ErrLongitudes) {
		t.Errorf("longitudes: %v", err)
	}
	if _, err := Media([]float64{1, math.NaN()}); !errors.Is(err, ErrParametro) {
		t.Errorf("NaN: %v", err)
	}
	if _, err := CuantilT(1.5, 10); !errors.Is(err, ErrParametro) {
		t.Errorf("cuantil p>1: %v", err)
	}
	if _, err := ANOVAUnFactor([]float64{1, 2}); err == nil {
		t.Error("ANOVA un grupo debió fallar")
	}
	if _, err := ChiCuadradoIndependencia([][]float64{{1, -1}, {2, 2}}); !errors.Is(err, ErrParametro) {
		t.Errorf("chi negativo: %v", err)
	}
	if _, err := RegresionLinealSimple([]float64{1, 2}, []float64{1, 2}); !errors.Is(err, ErrInsuficiente) {
		t.Errorf("regresión n=p: %v", err)
	}
}

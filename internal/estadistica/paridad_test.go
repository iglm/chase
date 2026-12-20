package estadistica

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"testing"
)

type fixture struct {
	ToleranciaRelativa float64 `json:"tolerancia_relativa"`
	ToleranciaAbsoluta float64 `json:"tolerancia_absoluta"`
	Datos              struct {
		X         []float64   `json:"x"`
		Y         []float64   `json:"y"`
		A         []float64   `json:"a"`
		B         []float64   `json:"b"`
		YMultiple []float64   `json:"y_multiple"`
		Grupo1    []float64   `json:"grupo1"`
		Grupo2    []float64   `json:"grupo2"`
		Grupo3    []float64   `json:"grupo3"`
		Antes     []float64   `json:"antes"`
		Despues   []float64   `json:"despues"`
		Tabla     [][]float64 `json:"tabla"`
	} `json:"datos"`
	Esperado map[string]float64 `json:"esperado"`
}

// TestParidadPython compara cada valor del oráculo Python stdlib
// (oráculo no embarcado -> fixtures.json) dentro de la tolerancia declarada
// en el propio fixture, y exige conteo idéntico X/Y.
func TestParidadPython(t *testing.T) {
	raw, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	d := fx.Datos
	obtenido := map[string]float64{}
	poner := func(clave string, f func() (float64, error)) {
		v, err := f()
		if err != nil {
			t.Fatalf("%s: %v", clave, err)
		}
		obtenido[clave] = v
	}
	poner("media_x", func() (float64, error) { return Media(d.X) })
	poner("mediana_x", func() (float64, error) { return Mediana(d.X) })
	modas, err := Moda(d.X)
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range modas {
		obtenido[fmt.Sprintf("moda_x_%d", i)] = m
	}
	for _, p := range []float64{10, 25, 75, 90} {
		poner(fmt.Sprintf("percentil%v_x", int(p)), func() (float64, error) { return Percentil(d.X, p) })
	}
	poner("varianza_muestral_x", func() (float64, error) { return VarianzaMuestral(d.X) })
	poner("varianza_poblacional_x", func() (float64, error) { return VarianzaPoblacional(d.X) })
	poner("desviacion_muestral_x", func() (float64, error) { return DesviacionMuestral(d.X) })
	poner("desviacion_poblacional_x", func() (float64, error) { return DesviacionPoblacional(d.X) })
	poner("asimetria_x", func() (float64, error) { return Asimetria(d.X) })
	poner("covarianza_xy", func() (float64, error) { return CovarianzaMuestral(d.X, d.Y) })
	poner("pearson_xy", func() (float64, error) { return CorrelacionPearson(d.X, d.Y) })
	poner("spearman_xy", func() (float64, error) { return CorrelacionSpearman(d.X, d.Y) })

	ponerRegresion := func(pref string, f func() (*ResultadoRegresion, error)) {
		r, err := f()
		if err != nil {
			t.Fatalf("%s: %v", pref, err)
		}
		for i := range r.Coeficientes {
			obtenido[fmt.Sprintf("%s_coef%d", pref, i)] = r.Coeficientes[i]
			obtenido[fmt.Sprintf("%s_se%d", pref, i)] = r.ErroresEstandar[i]
			obtenido[fmt.Sprintf("%s_t%d", pref, i)] = r.EstadisticosT[i]
			obtenido[fmt.Sprintf("%s_p%d", pref, i)] = r.ValoresP[i]
		}
		obtenido[pref+"_r2"] = r.R2
		obtenido[pref+"_r2aj"] = r.R2Ajustado
		obtenido[pref+"_F"] = r.F
		obtenido[pref+"_pF"] = r.ValorPF
		obtenido[pref+"_sigma"] = r.Sigma
	}
	ponerRegresion("reg_simple", func() (*ResultadoRegresion, error) { return RegresionLinealSimple(d.X, d.Y) })
	Xm := make([][]float64, len(d.A))
	for i := range d.A {
		Xm[i] = []float64{d.A[i], d.B[i]}
	}
	ponerRegresion("reg_multiple", func() (*ResultadoRegresion, error) { return RegresionLinealMultiple(Xm, d.YMultiple) })

	anova, err := ANOVAUnFactor(d.Grupo1, d.Grupo2, d.Grupo3)
	if err != nil {
		t.Fatal(err)
	}
	obtenido["anova_F"] = anova.F
	obtenido["anova_p"] = anova.ValorP
	obtenido["anova_sc_entre"] = anova.SumaCuadradosEntre
	obtenido["anova_sc_dentro"] = anova.SumaCuadradosDentro
	obtenido["anova_eta2"] = anova.EtaCuadrado
	obtenido["anova_media_global"] = anova.MediaGlobal

	ponerT := func(pref string, f func() (ResultadoPruebaT, error)) {
		r, err := f()
		if err != nil {
			t.Fatalf("%s: %v", pref, err)
		}
		obtenido[pref+"_t"] = r.Estadistico
		obtenido[pref+"_p"] = r.ValorP
		obtenido[pref+"_gl"] = r.GradosLibertad
		obtenido[pref+"_dif"] = r.Diferencia
		obtenido[pref+"_se"] = r.ErrorEstandar
		obtenido[pref+"_ic_inf"] = r.IntervaloConf95[0]
		obtenido[pref+"_ic_sup"] = r.IntervaloConf95[1]
	}
	ponerT("t_una", func() (ResultadoPruebaT, error) { return PruebaTUnaMuestra(d.X, 4.0) })
	ponerT("t_dos_iguales", func() (ResultadoPruebaT, error) { return PruebaTDosMuestras(d.Grupo1, d.Grupo2, true) })
	ponerT("t_welch", func() (ResultadoPruebaT, error) { return PruebaTDosMuestras(d.Grupo1, d.Grupo2, false) })
	ponerT("t_pareada", func() (ResultadoPruebaT, error) { return PruebaTPareada(d.Antes, d.Despues) })

	inf, sup, err := IntervaloConfianzaMedia(d.X, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	obtenido["ic_media_inf"], obtenido["ic_media_sup"] = inf, sup
	inf, sup, err = IntervaloConfianzaMediaSigma(d.X, 2.0, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	obtenido["ic_media_sigma_inf"], obtenido["ic_media_sigma_sup"] = inf, sup

	chi, err := ChiCuadradoIndependencia(d.Tabla)
	if err != nil {
		t.Fatal(err)
	}
	obtenido["chi_estadistico"] = chi.Estadistico
	obtenido["chi_gl"] = float64(chi.GradosLibertad)
	obtenido["chi_p"] = chi.ValorP
	for i := range chi.Esperados {
		for j := range chi.Esperados[i] {
			obtenido[fmt.Sprintf("chi_esperado_%d%d", i, j)] = chi.Esperados[i][j]
		}
	}

	poner("beta_inc_03_2_5", func() (float64, error) { return BetaIncompletaRegularizada(0.3, 2, 5) })
	poner("gamma_p_3_2", func() (float64, error) { return GammaIncompletaRegularizadaP(3, 2) })
	poner("gamma_q_3_2", func() (float64, error) { return GammaIncompletaRegularizadaQ(3, 2) })
	obtenido["cdf_normal_196"] = CDFNormal(1.96)
	poner("cuantil_normal_975", func() (float64, error) { return CuantilNormal(0.975) })
	poner("cdf_t_15_gl10", func() (float64, error) { return CDFT(1.5, 10) })
	poner("p_bilateral_t_15_gl10", func() (float64, error) { return ValorPBilateralT(1.5, 10) })
	poner("cuantil_t_975_gl10", func() (float64, error) { return CuantilT(0.975, 10) })
	poner("cdf_f_2_3_20", func() (float64, error) { return CDFF(2, 3, 20) })
	poner("supervivencia_f_2_3_20", func() (float64, error) { return SupervivenciaF(2, 3, 20) })
	poner("cuantil_f_95_3_20", func() (float64, error) { return CuantilF(0.95, 3, 20) })
	poner("cdf_chi_5_gl4", func() (float64, error) { return CDFChiCuadrado(5, 4) })
	poner("supervivencia_chi_5_gl4", func() (float64, error) { return SupervivenciaChiCuadrado(5, 4) })
	poner("cuantil_chi_95_gl5", func() (float64, error) { return CuantilChiCuadrado(0.95, 5) })

	// Conteo idéntico X/Y y comparación valor a valor.
	if len(obtenido) != len(fx.Esperado) {
		t.Fatalf("conteo distinto: obtenidos %d, esperados %d", len(obtenido), len(fx.Esperado))
	}
	claves := make([]string, 0, len(fx.Esperado))
	for k := range fx.Esperado {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	identicos := 0
	for _, k := range claves {
		esperado := fx.Esperado[k]
		got, ok := obtenido[k]
		if !ok {
			t.Errorf("%s: falta en obtenidos", k)
			continue
		}
		tol := fx.ToleranciaAbsoluta + fx.ToleranciaRelativa*math.Abs(esperado)
		if math.Abs(got-esperado) <= tol {
			identicos++
		} else {
			t.Errorf("%s: obtenido %.17g esperado %.17g (tol %.3g)", k, got, esperado, tol)
		}
	}
	t.Logf("paridad Python stdlib: %d/%d idénticos dentro de tol rel %g abs %g",
		identicos, len(fx.Esperado), fx.ToleranciaRelativa, fx.ToleranciaAbsoluta)
}

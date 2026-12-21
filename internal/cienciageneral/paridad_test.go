package cienciageneral

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// Paridad contra el oráculo Python stdlib (referencia.py -> fixtures.json).
type fixtures struct {
	DBCA          [][]string `json:"dbca"`
	AUDPC         float64    `json:"audpc"`
	AUDPCRelativo float64    `json:"audpcRelativo"`
	AUDPS         float64    `json:"audps"`
	Diversidad    struct {
		Riqueza    int     `json:"riqueza"`
		Shannon    float64 `json:"shannon"`
		Simpson    float64 `json:"simpson"`
		InvSimpson float64 `json:"invSimpson"`
		Pielou     float64 `json:"pielou"`
		Chao1      float64 `json:"chao1"`
	} `json:"diversidad"`
	Rarefaccion10 float64 `json:"rarefaccion10"`
	BrayCurtis    float64 `json:"brayCurtis"`
	Jaccard       float64 `json:"jaccard"`
	Moran         float64 `json:"moran"`
	Meta          struct {
		Efecto float64 `json:"efecto"`
		EE     float64 `json:"ee"`
		Tau2   float64 `json:"tau2"`
		Q      float64 `json:"q"`
		I2     float64 `json:"i2"`
	} `json:"meta"`
	KM                   [][2]float64 `json:"km"`
	Variograma           [][3]float64 `json:"variograma"`
	PotenciaProporciones float64      `json:"potenciaProporciones"`
	PotenciaCorrelacion  float64      `json:"potenciaCorrelacion"`
	Ridge                struct {
		Intercepto float64   `json:"intercepto"`
		Beta       []float64 `json:"beta"`
	} `json:"ridge"`
	Modularidad          float64 `json:"modularidad"`
	GLMPoissonIntercepto float64 `json:"glmPoissonIntercepto"`
}

func cargarFixtures(t *testing.T) fixtures {
	t.Helper()
	datos, err := os.ReadFile("fixtures.json")
	if err != nil {
		t.Fatalf("fixtures.json: %v (regenerar con python3 referencia.py)", err)
	}
	var f fixtures
	if err := json.Unmarshal(datos, &f); err != nil {
		t.Fatalf("fixtures.json inválido: %v", err)
	}
	return f
}

func cerca(t *testing.T, nombre string, obtenido, esperado, tol float64) {
	t.Helper()
	if math.IsNaN(obtenido) || math.Abs(obtenido-esperado) > tol {
		t.Errorf("%s: obtenido %.12g, esperado %.12g (tol %g)", nombre, obtenido, esperado, tol)
	}
}

func TestParidadDisenoDBCA(t *testing.T) {
	f := cargarFixtures(t)
	d, err := DisenoDBCA([]string{"T1", "T2", "T3", "T4"}, 3, 42, true)
	if err != nil {
		t.Fatal(err)
	}
	for i := range f.DBCA {
		for j := range f.DBCA[i] {
			if d.Croquis[i][j] != f.DBCA[i][j] {
				t.Errorf("croquis[%d][%d]=%s, oráculo %s", i, j, d.Croquis[i][j], f.DBCA[i][j])
			}
		}
	}
}

func TestParidadAUDPC(t *testing.T) {
	f := cargarFixtures(t)
	tiempos := []float64{0, 7, 14, 21, 28}
	sev := []float64{0, 0.05, 0.18, 0.42, 0.65}
	a, err := AUDPC(tiempos, sev)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "AUDPC", a, f.AUDPC, 1e-12)
	rel, _ := AUDPCRelativo(tiempos, sev, 1)
	cerca(t, "AUDPC relativo", rel, f.AUDPCRelativo, 1e-12)
	steps, _ := AUDPS(tiempos, sev)
	cerca(t, "AUDPS", steps, f.AUDPS, 1e-12)
}

func TestParidadDiversidad(t *testing.T) {
	f := cargarFixtures(t)
	conteos := []float64{12, 5, 5, 2, 1, 1, 0, 3}
	div, err := Diversidad(conteos)
	if err != nil {
		t.Fatal(err)
	}
	if div.Riqueza != f.Diversidad.Riqueza {
		t.Errorf("riqueza %d vs %d", div.Riqueza, f.Diversidad.Riqueza)
	}
	cerca(t, "Shannon", div.Shannon, f.Diversidad.Shannon, 1e-12)
	cerca(t, "Simpson", div.Simpson, f.Diversidad.Simpson, 1e-12)
	cerca(t, "InvSimpson", div.InvSimpson, f.Diversidad.InvSimpson, 1e-12)
	cerca(t, "Pielou", div.Pielou, f.Diversidad.Pielou, 1e-12)
	cerca(t, "Chao1", div.Chao1, f.Diversidad.Chao1, 1e-12)
	rar, err := Rarefaccion(conteos, 10)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "rarefacción", rar, f.Rarefaccion10, 1e-12)
	bc, _ := BrayCurtis([]float64{10, 0, 5, 3}, []float64{2, 8, 5, 0})
	cerca(t, "Bray-Curtis", bc, f.BrayCurtis, 1e-12)
	jac, _ := Jaccard([]float64{10, 0, 5, 3}, []float64{2, 8, 5, 0})
	cerca(t, "Jaccard", jac, f.Jaccard, 1e-12)
}

func TestParidadMoran(t *testing.T) {
	f := cargarFixtures(t)
	var coords [][2]float64
	for i := 0; i < 9; i++ {
		coords = append(coords, [2]float64{float64(i % 3), float64(i / 3)})
	}
	W, err := PesosKNN(coords, 2)
	if err != nil {
		t.Fatal(err)
	}
	res, err := MoranI([]float64{1, 2, 3, 2, 3, 4, 3, 4, 5}, W, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "Moran I", res.I, f.Moran, 1e-12)
	cerca(t, "Moran esperado", res.Esperado, -1.0/8, 1e-12)
}

func TestParidadMetaanalisis(t *testing.T) {
	f := cargarFixtures(t)
	res, err := Metaanalisis(
		[]float64{0.85, 0.10, 0.95, 0.25, 0.70, 0.05},
		[]float64{0.04, 0.09, 0.0625, 0.0225, 0.16, 0.05},
		Tau2DL, 0.05, false)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "meta efecto", res.Efecto, f.Meta.Efecto, 1e-12)
	cerca(t, "meta EE", res.ErrorEstandar, f.Meta.EE, 1e-12)
	cerca(t, "meta tau2", res.Tau2, f.Meta.Tau2, 1e-12)
	cerca(t, "meta Q", res.Q, f.Meta.Q, 1e-12)
	cerca(t, "meta I2", res.I2, f.Meta.I2, 1e-10)
}

func TestParidadKaplanMeier(t *testing.T) {
	f := cargarFixtures(t)
	km, err := KaplanMeier(
		[]float64{3, 5, 5, 8, 12, 12, 20, 24},
		[]bool{true, true, false, true, true, false, true, false})
	if err != nil {
		t.Fatal(err)
	}
	if len(km.Puntos) != len(f.KM) {
		t.Fatalf("puntos KM %d vs oráculo %d", len(km.Puntos), len(f.KM))
	}
	for i, p := range km.Puntos {
		cerca(t, "KM tiempo", p.Tiempo, f.KM[i][0], 1e-12)
		cerca(t, "KM S", p.Supervivencia, f.KM[i][1], 1e-12)
	}
}

func TestParidadVariograma(t *testing.T) {
	f := cargarFixtures(t)
	crudos := [][3]float64{
		{0, 0, 10}, {0.7, 0.2, 10.4}, {1.9, 0.1, 11.2}, {3.4, 0.3, 12.1},
		{0.2, 1.3, 10.6}, {1.4, 1.6, 11.8}, {2.8, 1.4, 12.9}, {4.5, 1.2, 13.4},
		{0.4, 2.9, 11.3}, {1.8, 3.2, 12.6}, {3.1, 3.0, 13.8}, {5.0, 3.3, 14.6},
		{6.2, 0.6, 14.9}, {6.0, 2.4, 15.5}, {4.2, 4.6, 15.1}, {1.0, 4.8, 12.9},
	}
	var puntos []PuntoEspacial
	for _, c := range crudos {
		puntos = append(puntos, PuntoEspacial{X: c[0], Y: c[1], Valor: c[2]})
	}
	distancias, gamma, pares, err := VariogramaEmpirico(puntos, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(distancias) != len(f.Variograma) {
		t.Fatalf("clases %d vs oráculo %d", len(distancias), len(f.Variograma))
	}
	for i := range distancias {
		cerca(t, "variograma distancia", distancias[i], f.Variograma[i][0], 1e-12)
		cerca(t, "variograma gamma", gamma[i], f.Variograma[i][1], 1e-12)
		if pares[i] != int(f.Variograma[i][2]) {
			t.Errorf("pares[%d]=%d vs %v", i, pares[i], f.Variograma[i][2])
		}
	}
}

func TestParidadPotencia(t *testing.T) {
	f := cargarFixtures(t)
	p, err := PotenciaProporciones(80, 0.30, 0.45, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "potencia proporciones", p, f.PotenciaProporciones, 1e-9)
	pc, err := PotenciaCorrelacion(50, 0.4, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "potencia correlación", pc, f.PotenciaCorrelacion, 1e-9)
}

func TestParidadRidge(t *testing.T) {
	f := cargarFixtures(t)
	X := [][]float64{{1, 2}, {2, 1}, {3, 4}, {4, 3}, {5, 6}, {6, 5}}
	y := []float64{3.1, 3.9, 8.2, 8.8, 13.1, 13.9}
	res, err := Ridge(X, y, 2.0)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "ridge intercepto", res.Intercepto, f.Ridge.Intercepto, 1e-12)
	for j := range f.Ridge.Beta {
		cerca(t, "ridge beta", res.Beta[j], f.Ridge.Beta[j], 1e-12)
	}
}

func TestParidadModularidadYGLM(t *testing.T) {
	f := cargarFixtures(t)
	aristas := []Arista{
		{0, 1, 1}, {1, 2, 1}, {0, 2, 1},
		{3, 4, 1}, {4, 5, 1}, {3, 5, 1},
		{2, 3, 0.5},
	}
	cerca(t, "modularidad", Modularidad(6, aristas, []int{0, 0, 0, 1, 1, 1}, 1), f.Modularidad, 1e-12)
	conteos := []float64{2, 5, 3, 8, 4, 6, 3, 5}
	X := make([][]float64, len(conteos))
	for i := range X {
		X[i] = []float64{1}
	}
	res, err := GLMConteos(X, conteos, nil, GLMPoisson)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "GLM Poisson intercepto", res.Beta[0], f.GLMPoissonIntercepto, 1e-9)
}

package ml

import (
	"math"
	"testing"
)

var blobs = [][]float64{
	{0.1, 0.2}, {0.3, -0.1}, {-0.2, 0.4}, {0.0, 0.0},
	{5.1, 5.0}, {4.8, 5.3}, {5.4, 4.7}, {5.0, 5.2},
	{0.2, 6.1}, {-0.3, 5.8}, {0.5, 6.4}, {0.1, 5.9},
}
var blobsY = []int{0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2}

func TestDeterminismoSemilla(t *testing.T) {
	a, _ := KMedias(blobs, OpcionesKMedias{K: 3, Semilla: 99, Repeticiones: 5})
	b, _ := KMedias(blobs, OpcionesKMedias{K: 3, Semilla: 99, Repeticiones: 5})
	if a.Inercia != b.Inercia {
		t.Fatalf("k-medias no determinista: %v vs %v", a.Inercia, b.Inercia)
	}
	ba, _ := AjustarBosqueClasificador(blobs, blobsY, OpcionesBosque{NArboles: 30, Semilla: 5})
	bb, _ := AjustarBosqueClasificador(blobs, blobsY, OpcionesBosque{NArboles: 30, Semilla: 5})
	pa, _ := ba.PredecirProbas(blobs)
	pb, _ := bb.PredecirProbas(blobs)
	for i := range pa {
		for j := range pa[i] {
			if pa[i][j] != pb[i][j] {
				t.Fatalf("bosque no determinista en [%d][%d]", i, j)
			}
		}
	}
	if ba.PuntajeOOB < 0.9 {
		t.Fatalf("OOB en blobs separables debería ser alto: %v", ba.PuntajeOOB)
	}
}

func TestModelosSeparables(t *testing.T) {
	arb, err := AjustarArbolClasificador(blobs, blobsY, OpcionesArbol{})
	if err != nil {
		t.Fatal(err)
	}
	pred, _ := arb.Predecir(blobs)
	if acc, _ := Exactitud(blobsY, pred); acc != 1 {
		t.Fatalf("árbol sin límite en datos separables: exactitud %v", acc)
	}
	knn, _ := KNNClasificador(blobs, blobsY, blobs, OpcionesKNN{K: 1})
	if acc, _ := Exactitud(blobsY, knn); acc != 1 {
		t.Fatalf("kNN k=1 sobre sí mismo: %v", acc)
	}
	nb, _ := AjustarBayesGaussiano(blobs, blobsY)
	pred, _ = nb.Predecir(blobs)
	if acc, _ := Exactitud(blobsY, pred); acc != 1 {
		t.Fatalf("Bayes gaussiano en blobs: %v", acc)
	}
	// logística binaria sobre dos blobs
	X2, y2 := blobs[:8], blobsY[:8]
	esc, _ := AjustarEscaladorRobusto(X2)
	X2e, _ := esc.Transformar(X2)
	log, err := AjustarLogisticaBinaria(X2e, y2, OpcionesLogistica{TasaAprendizaje: 0.5, Iteraciones: 500})
	if err != nil {
		t.Fatal(err)
	}
	pred, _ = log.Predecir(X2e)
	if acc, _ := Exactitud(y2, pred); acc != 1 {
		t.Fatalf("logística en blobs: %v", acc)
	}
}

func TestEscaladorInversaYConstante(t *testing.T) {
	X := [][]float64{{1, 7}, {2, 7}, {3, 7}, {10, 7}}
	e, _ := AjustarEscaladorRobusto(X)
	transf, _ := e.Transformar(X)
	for i := range transf {
		if transf[i][1] != 0 {
			t.Fatalf("columna constante debería quedar en 0: %v", transf[i][1])
		}
	}
	inv, _ := e.Invertir(transf)
	for i := range X {
		for j := range X[i] {
			if math.Abs(inv[i][j]-X[i][j]) > 1e-12 {
				t.Fatalf("inversa no recupera [%d][%d]: %v vs %v", i, j, inv[i][j], X[i][j])
			}
		}
	}
}

func TestPCAReconstruccionCompleta(t *testing.T) {
	p, err := AjustarPCA(blobs, 0) // todas las componentes
	if err != nil {
		t.Fatal(err)
	}
	suma := 0.0
	for _, r := range p.RazonVarianzaExplicada {
		suma += r
	}
	if math.Abs(suma-1) > 1e-9 {
		t.Fatalf("razones deberían sumar 1: %v", suma)
	}
	z, _ := p.Transformar(blobs)
	rec, _ := p.Invertir(z)
	for i := range blobs {
		for j := range blobs[i] {
			if math.Abs(rec[i][j]-blobs[i][j]) > 1e-9 {
				t.Fatalf("reconstrucción completa difiere en [%d][%d]", i, j)
			}
		}
	}
}

func TestValidacionCruzadaConModelo(t *testing.T) {
	pliegues, err := KFoldEstratificado(blobsY, 4, true, 3)
	if err != nil {
		t.Fatal(err)
	}
	puntajes, err := ValidacionCruzada(pliegues, func(ent, prueba []int) (float64, error) {
		var Xe [][]float64
		var ye []int
		for _, i := range ent {
			Xe = append(Xe, blobs[i])
			ye = append(ye, blobsY[i])
		}
		var Xp [][]float64
		var yp []int
		for _, i := range prueba {
			Xp = append(Xp, blobs[i])
			yp = append(yp, blobsY[i])
		}
		pred, err := KNNClasificador(Xe, ye, Xp, OpcionesKNN{K: 1})
		if err != nil {
			return 0, err
		}
		return Exactitud(yp, pred)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range puntajes {
		if s != 1 {
			t.Fatalf("CV kNN en blobs debería dar 1: %v", puntajes)
		}
	}
	ent, prueba, err := DivisionEntrenamientoPrueba(12, 0.25, blobsY, 1)
	if err != nil || len(ent)+len(prueba) != 12 || len(prueba) == 0 {
		t.Fatalf("división estratificada: %v %v %v", ent, prueba, err)
	}
}

func TestSVDRecomendacion(t *testing.T) {
	X := [][]float64{
		{5, 3, 0, 1, 0}, {4, 0, 0, 1, 1}, {1, 1, 0, 5, 4},
		{0, 0, 5, 4, 4}, {0, 1, 4, 0, 5}, {5, 4, 0, 0, 1},
	}
	s, err := AjustarSVDTruncada(X, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if s.ValoresSingulares[0] < s.ValoresSingulares[1] {
		t.Fatalf("valores singulares no decrecientes: %v", s.ValoresSingulares)
	}
	valorados := []bool{true, true, false, true, false}
	recs, err := s.Recomendar(0, valorados, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range recs {
		if valorados[r.Item] {
			t.Fatalf("recomendó un ítem ya valorado: %d", r.Item)
		}
	}
	if len(recs) == 2 && recs[0].Puntaje < recs[1].Puntaje {
		t.Fatalf("recomendaciones no ordenadas: %v", recs)
	}
}

func TestErrores(t *testing.T) {
	if _, err := KMedias(blobs, OpcionesKMedias{K: 99}); err == nil {
		t.Fatal("k > n debería fallar")
	}
	if _, err := KNNClasificador(blobs, blobsY, blobs, OpcionesKNN{K: 0}); err == nil {
		t.Fatal("k=0 debería fallar")
	}
	if _, err := AjustarLogisticaBinaria(blobs, blobsY, OpcionesLogistica{}); err == nil {
		t.Fatal("logística binaria con 3 clases debería fallar")
	}
	if _, err := AjustarImputadorSimple([][]float64{{math.NaN()}, {math.NaN()}}, ImputarMedia, 0); err == nil {
		t.Fatal("columna toda faltante debería fallar")
	}
	if _, err := ROCAUC([]int{1, 1}, []float64{0.5, 0.6}, 1); err == nil {
		t.Fatal("AUC con una clase debería fallar")
	}
	if _, _, err := DBSCAN(blobs, 0, 3); err == nil {
		t.Fatal("eps=0 debería fallar")
	}
	if _, err := AjustarPCA([][]float64{{1, 2}}, 1); err == nil {
		t.Fatal("PCA con 1 fila debería fallar")
	}
	if _, err := KFold(5, 6, false, 0); err == nil {
		t.Fatal("k > n en KFold debería fallar")
	}
	// NaN fuera de imputación
	if _, err := KMedias([][]float64{{math.NaN(), 1}, {2, 3}}, OpcionesKMedias{K: 1}); err == nil {
		t.Fatal("NaN en k-medias debería fallar")
	}
}

func TestMetricasCasosBorde(t *testing.T) {
	auc, _ := ROCAUC([]int{0, 0, 1, 1}, []float64{0.1, 0.2, 0.8, 0.9}, 1)
	if auc != 1 {
		t.Fatalf("AUC perfecta: %v", auc)
	}
	auc, _ = ROCAUC([]int{0, 1}, []float64{0.5, 0.5}, 1)
	if auc != 0.5 {
		t.Fatalf("AUC con empate total: %v", auc)
	}
	// MAD=0: mayoría idéntica
	mascara, _ := AtipicosMAD([]float64{5, 5, 5, 5, 9}, 3.5)
	if mascara[0] || !mascara[4] {
		t.Fatalf("MAD=0: %v", mascara)
	}
}

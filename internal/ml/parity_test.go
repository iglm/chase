package ml

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// Paridad contra referencia.py (Python puro, solo stdlib).
// Tolerancias declaradas: 1e-9 en cálculos cerrados y conteos;
// 1e-7 en iterativos (logística, SVD, PCA) por orden de suma flotante.
// Etiquetas, máscaras y pliegues: igualdad exacta.

type fixtures struct {
	Casos map[string]map[string]any `json:"casos"`
}

func cargar(t *testing.T) map[string]map[string]any {
	t.Helper()
	datos, err := os.ReadFile("fixtures.json")
	if err != nil {
		t.Fatalf("fixtures.json: %v (regenere con python3 referencia.py)", err)
	}
	var f fixtures
	if err := json.Unmarshal(datos, &f); err != nil {
		t.Fatal(err)
	}
	return f.Casos
}

func matriz(v any) [][]float64 {
	filas := v.([]any)
	out := make([][]float64, len(filas))
	for i, f := range filas {
		cols := f.([]any)
		out[i] = make([]float64, len(cols))
		for j, c := range cols {
			if c == nil {
				out[i][j] = math.NaN()
			} else {
				out[i][j] = c.(float64)
			}
		}
	}
	return out
}

func vector(v any) []float64 {
	xs := v.([]any)
	out := make([]float64, len(xs))
	for i, x := range xs {
		out[i] = x.(float64)
	}
	return out
}

func enteros(v any) []int {
	xs := v.([]any)
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = int(x.(float64))
	}
	return out
}

func booleanos(v any) []bool {
	xs := v.([]any)
	out := make([]bool, len(xs))
	for i, x := range xs {
		out[i] = x.(bool)
	}
	return out
}

var comparaciones int

func cerca(t *testing.T, nombre string, obtenido, esperado, tol float64) {
	t.Helper()
	comparaciones++
	if math.Abs(obtenido-esperado) > tol {
		t.Errorf("%s: obtenido %v, esperado %v (tol %v)", nombre, obtenido, esperado, tol)
	}
}

func cercaVector(t *testing.T, nombre string, obtenido, esperado []float64, tol float64) {
	t.Helper()
	if len(obtenido) != len(esperado) {
		t.Fatalf("%s: largo %d != %d", nombre, len(obtenido), len(esperado))
	}
	for i := range obtenido {
		cerca(t, nombre, obtenido[i], esperado[i], tol)
	}
}

func cercaMatriz(t *testing.T, nombre string, obtenido, esperado [][]float64, tol float64) {
	t.Helper()
	if len(obtenido) != len(esperado) {
		t.Fatalf("%s: filas %d != %d", nombre, len(obtenido), len(esperado))
	}
	for i := range obtenido {
		cercaVector(t, nombre, obtenido[i], esperado[i], tol)
	}
}

func igualEnteros(t *testing.T, nombre string, obtenido, esperado []int) {
	t.Helper()
	comparaciones++
	if len(obtenido) != len(esperado) {
		t.Fatalf("%s: %v != %v", nombre, obtenido, esperado)
	}
	for i := range obtenido {
		if obtenido[i] != esperado[i] {
			t.Fatalf("%s: %v != %v", nombre, obtenido, esperado)
		}
	}
}

func igualBooleanos(t *testing.T, nombre string, obtenido, esperado []bool) {
	t.Helper()
	comparaciones++
	if len(obtenido) != len(esperado) {
		t.Fatalf("%s: %v != %v", nombre, obtenido, esperado)
	}
	for i := range obtenido {
		if obtenido[i] != esperado[i] {
			t.Fatalf("%s: %v != %v", nombre, obtenido, esperado)
		}
	}
}

const tolCerrada = 1e-9
const tolIterativa = 1e-7

func TestParidadKMedias(t *testing.T) {
	c := cargar(t)["kmedias"]
	res, err := KMedias(matriz(c["x"]), OpcionesKMedias{
		K: int(c["k"].(float64)), Semilla: int64(c["semilla"].(float64)),
		Repeticiones: int(c["repeticiones"].(float64))})
	if err != nil {
		t.Fatal(err)
	}
	igualEnteros(t, "etiquetas", res.Etiquetas, enteros(c["etiquetas"]))
	cercaMatriz(t, "centroides", res.Centroides, matriz(c["centroides"]), tolCerrada)
	cerca(t, "inercia", res.Inercia, c["inercia"].(float64), tolCerrada)
}

func TestParidadKNN(t *testing.T) {
	c := cargar(t)["knn"]
	X, y, q := matriz(c["x"]), enteros(c["y"]), matriz(c["consultas"])
	pred, err := KNNClasificador(X, y, q, OpcionesKNN{K: 3})
	if err != nil {
		t.Fatal(err)
	}
	igualEnteros(t, "clas k3", pred, enteros(c["clas_k3"]))
	pred, err = KNNClasificador(X, y, q, OpcionesKNN{K: 4, Distancia: Manhattan, Ponderado: true})
	if err != nil {
		t.Fatal(err)
	}
	igualEnteros(t, "clas ponderado manhattan", pred, enteros(c["clas_ponderado_manhattan"]))
	reg, err := KNNRegresor(X, vector(c["y_reg"]), q, OpcionesKNN{K: 3, Ponderado: true})
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "reg k3 ponderado", reg, vector(c["reg_k3_ponderado"]), tolCerrada)
}

func TestParidadArbolYBosque(t *testing.T) {
	casos := cargar(t)
	c := casos["arbol"]
	X, y, q := matriz(c["x"]), enteros(c["y"]), matriz(c["consultas"])
	arb, err := AjustarArbolClasificador(X, y, OpcionesArbol{MaxProfundidad: 3})
	if err != nil {
		t.Fatal(err)
	}
	pred, _ := arb.Predecir(q)
	igualEnteros(t, "árbol gini", pred, enteros(c["pred_gini"]))
	probas, _ := arb.PredecirProbas(q)
	cercaMatriz(t, "probas gini", probas, matriz(c["probas_gini"]), tolCerrada)
	cercaVector(t, "importancias gini", arb.Importancias, vector(c["importancias_gini"]), tolCerrada)
	arbEnt, err := AjustarArbolClasificador(X, y, OpcionesArbol{MaxProfundidad: 3, Criterio: Entropia})
	if err != nil {
		t.Fatal(err)
	}
	pred, _ = arbEnt.Predecir(q)
	igualEnteros(t, "árbol entropía", pred, enteros(c["pred_entropia"]))
	arbReg, err := AjustarArbolRegresor(X, vector(c["y_reg"]), OpcionesArbol{MaxProfundidad: 3, MinMuestrasHoja: 2})
	if err != nil {
		t.Fatal(err)
	}
	predReg, _ := arbReg.Predecir(q)
	cercaVector(t, "árbol regresor", predReg, vector(c["pred_reg"]), tolCerrada)
	cercaVector(t, "importancias reg", arbReg.Importancias, vector(c["importancias_reg"]), tolCerrada)

	b := casos["bosque"]
	op := OpcionesBosque{NArboles: int(b["n_arboles"].(float64)), Semilla: int64(b["semilla"].(float64))}
	bosque, err := AjustarBosqueClasificador(X, y, op)
	if err != nil {
		t.Fatal(err)
	}
	probasB, _ := bosque.PredecirProbas(q)
	cercaMatriz(t, "bosque probas", probasB, matriz(b["probas"]), tolCerrada)
	cercaVector(t, "bosque importancias", bosque.Importancias, vector(b["importancias"]), tolCerrada)
	cerca(t, "bosque OOB", bosque.PuntajeOOB, b["oob"].(float64), tolCerrada)
	bosqueReg, err := AjustarBosqueRegresor(X, vector(c["y_reg"]), op)
	if err != nil {
		t.Fatal(err)
	}
	predBR, _ := bosqueReg.Predecir(q)
	cercaVector(t, "bosque regresor", predBR, vector(b["pred_reg"]), tolCerrada)
	cercaVector(t, "bosque reg importancias", bosqueReg.Importancias, vector(b["importancias_reg"]), tolCerrada)
	cerca(t, "bosque R2 OOB", bosqueReg.R2OOB, b["r2_oob"].(float64), tolCerrada)
}

func TestParidadLogistica(t *testing.T) {
	c := cargar(t)["logistica"]
	X, y := matriz(c["x"]), enteros(c["y"])
	op := OpcionesLogistica{TasaAprendizaje: 0.5, Iteraciones: 300, L2: 0.01}
	m, err := AjustarLogisticaBinaria(X, y, op)
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "pesos", m.Pesos, vector(c["pesos"]), tolIterativa)
	cerca(t, "intercepto", m.Intercepto, c["intercepto"].(float64), tolIterativa)
	probas, _ := m.PredecirProbaPositiva(X)
	cercaVector(t, "probas", probas, vector(c["probas"]), tolIterativa)
	multi, err := AjustarLogisticaMulticlase(X, enteros(c["y_multi"]), op)
	if err != nil {
		t.Fatal(err)
	}
	probasMulti, _ := multi.PredecirProbas(X)
	cercaMatriz(t, "probas multiclase", probasMulti, matriz(c["probas_multi"]), tolIterativa)
}

func TestParidadBayes(t *testing.T) {
	c := cargar(t)["bayes"]
	g, err := AjustarBayesGaussiano(matriz(c["x_gauss"]), enteros(c["y_gauss"]))
	if err != nil {
		t.Fatal(err)
	}
	probas, _ := g.PredecirProbas(matriz(c["consultas_gauss"]))
	cercaMatriz(t, "bayes gaussiano", probas, matriz(c["probas_gauss"]), tolCerrada)
	mn, err := AjustarBayesMultinomial(matriz(c["x_multi"]), enteros(c["y_multi"]), 1)
	if err != nil {
		t.Fatal(err)
	}
	probas, _ = mn.PredecirProbas(matriz(c["consultas_multi"]))
	cercaMatriz(t, "bayes multinomial", probas, matriz(c["probas_multi"]), tolCerrada)
}

func TestParidadPCA(t *testing.T) {
	c := cargar(t)["pca"]
	p, err := AjustarPCA(matriz(c["x"]), 2)
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "media", p.Media, vector(c["media"]), tolCerrada)
	cercaMatriz(t, "componentes", p.Componentes, matriz(c["componentes"]), tolIterativa)
	cercaVector(t, "valores propios", p.ValoresPropios, vector(c["valores_propios"]), tolIterativa)
	cercaVector(t, "razón varianza", p.RazonVarianzaExplicada, vector(c["razon"]), tolIterativa)
	transf, _ := p.Transformar(matriz(c["x"]))
	cercaMatriz(t, "transformado", transf, matriz(c["transformado"]), tolIterativa)
}

func TestParidadEscalado(t *testing.T) {
	c := cargar(t)["escalado"]
	e, err := AjustarEscaladorRobusto(matriz(c["x"]))
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "mediana", e.Mediana, vector(c["mediana"]), tolCerrada)
	cercaVector(t, "iqr", e.IQR, vector(c["iqr"]), tolCerrada)
	transf, _ := e.Transformar(matriz(c["x"]))
	cercaMatriz(t, "transformado", transf, matriz(c["transformado"]), tolCerrada)
}

func TestParidadValidacion(t *testing.T) {
	c := cargar(t)["validacion"]
	pliegues, err := KFold(int(c["n"].(float64)), int(c["k"].(float64)), true, int64(c["semilla"].(float64)))
	if err != nil {
		t.Fatal(err)
	}
	esperadas := c["pruebas_kfold"].([]any)
	for i, p := range pliegues {
		igualEnteros(t, "kfold prueba", p.Prueba, enteros(esperadas[i]))
	}
	pliegues, err = KFoldEstratificado(enteros(c["y"]), 3, true, int64(c["semilla"].(float64)))
	if err != nil {
		t.Fatal(err)
	}
	esperadas = c["pruebas_estratificado"].([]any)
	for i, p := range pliegues {
		igualEnteros(t, "estratificado prueba", p.Prueba, enteros(esperadas[i]))
	}
}

func TestParidadMetricas(t *testing.T) {
	c := cargar(t)["metricas"]
	yReal, yPred := enteros(c["y_real"]), enteros(c["y_pred"])
	cs, confusion, err := MatrizConfusion(yReal, yPred)
	if err != nil {
		t.Fatal(err)
	}
	igualEnteros(t, "clases", cs, enteros(c["clases"]))
	for i, fila := range c["confusion"].([]any) {
		igualEnteros(t, "confusión", confusion[i], enteros(fila))
	}
	_, precision, recall, f1, err := PrecisionRecallF1(yReal, yPred)
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "precisión", precision, vector(c["precision"]), tolCerrada)
	cercaVector(t, "recall", recall, vector(c["recall"]), tolCerrada)
	cercaVector(t, "f1", f1, vector(c["f1"]), tolCerrada)
	f1Macro, _ := F1Macro(yReal, yPred)
	cerca(t, "f1 macro", f1Macro, c["f1_macro"].(float64), tolCerrada)
	exact, _ := Exactitud(yReal, yPred)
	cerca(t, "exactitud", exact, c["exactitud"].(float64), tolCerrada)
	auc, err := ROCAUC(enteros(c["y_real_bin"]), vector(c["puntajes"]), 1)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "roc-auc con empates", auc, c["auc"].(float64), tolCerrada)
	rmse, _ := RMSE(vector(c["y_cont"]), vector(c["pred_cont"]))
	cerca(t, "rmse", rmse, c["rmse"].(float64), tolCerrada)
	mae, _ := MAE(vector(c["y_cont"]), vector(c["pred_cont"]))
	cerca(t, "mae", mae, c["mae"].(float64), tolCerrada)
	r2, _ := R2(vector(c["y_cont"]), vector(c["pred_cont"]))
	cerca(t, "r2", r2, c["r2"].(float64), tolCerrada)
	ll, _ := PerdidaLogaritmica(enteros(c["y_real_bin"]), vector(c["puntajes"]), 1)
	cerca(t, "logloss", ll, c["logloss"].(float64), tolCerrada)
}

func TestParidadImputacion(t *testing.T) {
	c := cargar(t)["imputacion"]
	X := matriz(c["x"])
	for nombre, estrategia := range map[string]EstrategiaImputacion{
		"rellenos_media": ImputarMedia, "rellenos_mediana": ImputarMediana, "rellenos_moda": ImputarModa} {
		imp, err := AjustarImputadorSimple(X, estrategia, 0)
		if err != nil {
			t.Fatal(err)
		}
		cercaVector(t, nombre, imp.Rellenos, vector(c[nombre]), tolCerrada)
	}
	rellena, err := ImputarKNN(X, 2)
	if err != nil {
		t.Fatal(err)
	}
	cercaMatriz(t, "imputación knn", rellena, matriz(c["knn_k2"]), tolCerrada)
}

func TestParidadAtipicos(t *testing.T) {
	c := cargar(t)["atipicos"]
	v := vector(c["v"])
	puntajes, err := PuntajesMAD(v)
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "puntajes MAD", puntajes, vector(c["puntajes_mad"]), tolCerrada)
	mascara, _ := AtipicosMAD(v, 3.5)
	igualBooleanos(t, "máscara MAD", mascara, booleanos(c["mascara_mad"]))
	inf, sup, _ := CercasIQR(v, 1.5)
	cercaVector(t, "cercas IQR", []float64{inf, sup}, vector(c["cercas_iqr"]), tolCerrada)
	mascara, _ = AtipicosIQR(v, 1.5)
	igualBooleanos(t, "máscara IQR", mascara, booleanos(c["mascara_iqr"]))
}

func TestParidadJerarquico(t *testing.T) {
	c := cargar(t)["jerarquico"]
	X := matriz(c["x"])
	for nombre, enlace := range map[string]Enlace{
		"promedio": EnlacePromedio, "ward": EnlaceWard} {
		fusiones, err := Jerarquico(X, enlace)
		if err != nil {
			t.Fatal(err)
		}
		esperadas := c["fusiones_"+nombre].([]any)
		if len(fusiones) != len(esperadas) {
			t.Fatalf("%s: %d fusiones != %d", nombre, len(fusiones), len(esperadas))
		}
		for i, f := range fusiones {
			e := esperadas[i].(map[string]any)
			igualEnteros(t, nombre+" fusión ab", []int{f.A, f.B},
				[]int{int(e["a"].(float64)), int(e["b"].(float64))})
			cerca(t, nombre+" distancia", f.Distancia, e["distancia"].(float64), tolCerrada)
			igualEnteros(t, nombre+" tamaño", []int{f.Tamano}, []int{int(e["tamano"].(float64))})
		}
		etiquetas, _ := CortarJerarquico(fusiones, len(X), 3)
		igualEnteros(t, nombre+" k3", etiquetas, enteros(c["etiquetas_"+nombre+"_k3"]))
	}
	for nombre, enlace := range map[string]Enlace{
		"simple": EnlaceSimple, "completo": EnlaceCompleto} {
		etiquetas, _, err := Aglomerativo(X, 2, enlace)
		if err != nil {
			t.Fatal(err)
		}
		igualEnteros(t, nombre+" k2", etiquetas, enteros(c["etiquetas_"+nombre+"_k2"]))
	}
}

func TestParidadDBSCAN(t *testing.T) {
	c := cargar(t)["dbscan"]
	etiquetas, nucleo, err := DBSCAN(matriz(c["x"]), c["eps"].(float64), int(c["min_muestras"].(float64)))
	if err != nil {
		t.Fatal(err)
	}
	igualEnteros(t, "etiquetas", etiquetas, enteros(c["etiquetas"]))
	igualBooleanos(t, "núcleo", nucleo, booleanos(c["nucleo"]))
}

func TestParidadSVD(t *testing.T) {
	c := cargar(t)["svd"]
	s, err := AjustarSVDTruncada(matriz(c["x"]), int(c["n_componentes"].(float64)),
		int64(c["semilla"].(float64)))
	if err != nil {
		t.Fatal(err)
	}
	cercaVector(t, "valores singulares", s.ValoresSingulares, vector(c["valores_singulares"]), tolIterativa)
	cercaMatriz(t, "U", s.U, matriz(c["u"]), tolIterativa)
	cercaMatriz(t, "Vt", s.Vt, matriz(c["vt"]), tolIterativa)
	cercaMatriz(t, "reconstruida", s.Reconstruir(), matriz(c["reconstruida"]), tolIterativa)
	t.Logf("comparaciones de paridad acumuladas: %d", comparaciones)
}

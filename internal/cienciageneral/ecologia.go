package cienciageneral

import (
	"math"
	"sort"
)

// IndicesDiversidad resume una comunidad (conteos por especie).
type IndicesDiversidad struct {
	Riqueza    int // especies con conteo > 0
	Total      float64
	Shannon    float64 // H' en nats
	Simpson    float64 // 1 - sum p^2
	InvSimpson float64 // 1 / sum p^2
	Pielou     float64 // H' / ln(riqueza)
	Chao1      float64 // riqueza estimada
}

// Diversidad calcula índices de diversidad alfa desde conteos.
func Diversidad(conteos []float64) (*IndicesDiversidad, error) {
	if err := validarVector(conteos, "conteos"); err != nil {
		return nil, err
	}
	total := 0.0
	riqueza, f1, f2 := 0, 0, 0
	for _, c := range conteos {
		if c < 0 {
			return nil, errf("conteo negativo")
		}
		total += c
		if c > 0 {
			riqueza++
		}
		if c == 1 {
			f1++
		}
		if c == 2 {
			f2++
		}
	}
	if total <= 0 || riqueza == 0 {
		return nil, errf("comunidad vacía")
	}
	shannon, simpsonD := 0.0, 0.0
	for _, c := range conteos {
		if c <= 0 {
			continue
		}
		p := c / total
		shannon -= p * math.Log(p)
		simpsonD += p * p
	}
	res := &IndicesDiversidad{
		Riqueza: riqueza, Total: total, Shannon: shannon,
		Simpson: 1 - simpsonD, InvSimpson: 1 / simpsonD,
	}
	if riqueza > 1 {
		res.Pielou = shannon / math.Log(float64(riqueza))
	}
	// Chao1 con corrección de sesgo.
	res.Chao1 = float64(riqueza) + float64(f1*(f1-1))/(2*float64(f2+1))
	return res, nil
}

// Rarefaccion: riqueza esperada al muestrear m individuos sin reemplazo
// (Hurlbert): sum_i [1 - C(N-Ni, m)/C(N, m)], en log para estabilidad.
func Rarefaccion(conteos []float64, m int) (float64, error) {
	if m < 0 {
		return 0, errf("m negativo")
	}
	N := 0.0
	for _, c := range conteos {
		if c < 0 || c != math.Trunc(c) {
			return 0, errf("la rarefacción exige conteos enteros")
		}
		N += c
	}
	if float64(m) > N {
		return 0, errf("m mayor que el total de individuos")
	}
	if m == 0 {
		return 0, nil
	}
	logComb := func(n, k float64) float64 {
		if k < 0 || k > n {
			return math.Inf(-1)
		}
		ln, _ := math.Lgamma(n + 1)
		lk, _ := math.Lgamma(k + 1)
		lnk, _ := math.Lgamma(n - k + 1)
		return ln - lk - lnk
	}
	den := logComb(N, float64(m))
	esperada := 0.0
	for _, c := range conteos {
		if c == 0 {
			continue
		}
		if N-c < float64(m) {
			esperada += 1
		} else {
			esperada += 1 - math.Exp(logComb(N-c, float64(m))-den)
		}
	}
	return esperada, nil
}

// BrayCurtis entre dos comunidades (0 idénticas, 1 sin especies comunes).
func BrayCurtis(a, b []float64) (float64, error) {
	if len(a) != len(b) || len(a) == 0 {
		return 0, errf("comunidades de distinto tamaño")
	}
	num, den := 0.0, 0.0
	for i := range a {
		num += math.Abs(a[i] - b[i])
		den += a[i] + b[i]
	}
	if den == 0 {
		return 0, errf("comunidades vacías")
	}
	return num / den, nil
}

// Jaccard disimilitud presencia/ausencia.
func Jaccard(a, b []float64) (float64, error) {
	if len(a) != len(b) || len(a) == 0 {
		return 0, errf("comunidades de distinto tamaño")
	}
	inter, union := 0, 0
	for i := range a {
		pa, pb := a[i] > 0, b[i] > 0
		if pa && pb {
			inter++
		}
		if pa || pb {
			union++
		}
	}
	if union == 0 {
		return 0, errf("comunidades vacías")
	}
	return 1 - float64(inter)/float64(union), nil
}

// MatrizDisimilitud Bray-Curtis entre filas (sitios) de una tabla
// sitio x especie.
func MatrizDisimilitud(tabla [][]float64) ([][]float64, error) {
	n, _, err := validarMatriz(tabla, "tabla")
	if err != nil {
		return nil, err
	}
	D := make([][]float64, n)
	for i := range D {
		D[i] = make([]float64, n)
	}
	for i := range D {
		for j := i + 1; j < n; j++ {
			d, err := BrayCurtis(tabla[i], tabla[j])
			if err != nil {
				return nil, err
			}
			D[i][j], D[j][i] = d, d
		}
	}
	return D, nil
}

// Ordenacion es el resultado de PCA/PCoA/CA/NMDS.
type Ordenacion struct {
	// Puntajes[sitio][eje]
	Puntajes [][]float64
	// PorcentajeVarianza por eje (en NMDS: vacío, ver Estres).
	PorcentajeVarianza []float64
	Estres             float64 // solo NMDS (stress-1 de Kruskal); NaN en otros
}

// PCAOrdenacion: componentes principales de la tabla centrada por columna
// (escalar=true divide por desviación estándar).
func PCAOrdenacion(tabla [][]float64, ejes int, escalar bool) (*Ordenacion, error) {
	n, d, err := validarMatriz(tabla, "tabla")
	if err != nil {
		return nil, err
	}
	if ejes < 1 || ejes > d {
		return nil, errf("ejes fuera de rango")
	}
	X := copiarMatriz(tabla)
	for j := 0; j < d; j++ {
		col := make([]float64, n)
		for i := 0; i < n; i++ {
			col[i] = tabla[i][j]
		}
		m := media(col)
		de := math.Sqrt(varianzaMuestral(col))
		for i := 0; i < n; i++ {
			X[i][j] = tabla[i][j] - m
			if escalar && de > 0 {
				X[i][j] /= de
			}
		}
	}
	U, s, _, err := SVDPropia(X)
	if err != nil {
		return nil, err
	}
	total := 0.0
	for _, v := range s {
		total += v * v
	}
	ord := &Ordenacion{Puntajes: make([][]float64, n), Estres: math.NaN()}
	for i := 0; i < n; i++ {
		ord.Puntajes[i] = make([]float64, ejes)
		for k := 0; k < ejes; k++ {
			ord.Puntajes[i][k] = U[i][k] * s[k]
		}
	}
	for k := 0; k < ejes; k++ {
		pct := 0.0
		if total > 0 {
			pct = 100 * s[k] * s[k] / total
		}
		ord.PorcentajeVarianza = append(ord.PorcentajeVarianza, pct)
	}
	return ord, nil
}

// PCoA: coordenadas principales desde una matriz de disimilitudes
// (doble centrado de -D²/2 y eigen). Ejes con valor propio negativo se
// truncan a puntaje cero y se declaran en el porcentaje como negativos.
func PCoA(D [][]float64, ejes int) (*Ordenacion, error) {
	n, d, err := validarMatriz(D, "D")
	if err != nil {
		return nil, err
	}
	if n != d || ejes < 1 || ejes > n {
		return nil, errf("D debe ser cuadrada y ejes en rango")
	}
	B := make([][]float64, n)
	mediasFila := make([]float64, n)
	mediaTotal := 0.0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			mediasFila[i] += -0.5 * D[i][j] * D[i][j] / float64(n)
		}
		mediaTotal += mediasFila[i] / float64(n)
	}
	for i := 0; i < n; i++ {
		B[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			B[i][j] = -0.5*D[i][j]*D[i][j] - mediasFila[i] - mediasFila[j] + mediaTotal
		}
	}
	valores, vectores, err := EigenSimetrica(B)
	if err != nil {
		return nil, err
	}
	totalPos := 0.0
	for _, v := range valores {
		if v > 0 {
			totalPos += v
		}
	}
	ord := &Ordenacion{Puntajes: make([][]float64, n), Estres: math.NaN()}
	for i := 0; i < n; i++ {
		ord.Puntajes[i] = make([]float64, ejes)
		for k := 0; k < ejes; k++ {
			if valores[k] > 0 {
				ord.Puntajes[i][k] = vectores[i][k] * math.Sqrt(valores[k])
			}
		}
	}
	for k := 0; k < ejes; k++ {
		pct := 0.0
		if totalPos > 0 {
			pct = 100 * valores[k] / totalPos
		}
		ord.PorcentajeVarianza = append(ord.PorcentajeVarianza, pct)
	}
	return ord, nil
}

// Correspondencias: análisis de correspondencias de una tabla de
// contingencia sitio x especie (SVD de residuos estandarizados).
// Devuelve puntajes de sitios y de especies.
func Correspondencias(tabla [][]float64, ejes int) (sitios, especies *Ordenacion, err error) {
	n, d, err := validarMatriz(tabla, "tabla")
	if err != nil {
		return nil, nil, err
	}
	if ejes < 1 || ejes > min(n, d) {
		return nil, nil, errf("ejes fuera de rango")
	}
	total := 0.0
	masaFila := make([]float64, n)
	masaCol := make([]float64, d)
	for i := range tabla {
		for j, v := range tabla[i] {
			if v < 0 {
				return nil, nil, errf("conteo negativo")
			}
			total += v
			masaFila[i] += v
			masaCol[j] += v
		}
	}
	if total <= 0 {
		return nil, nil, errf("tabla vacía")
	}
	for i := range masaFila {
		masaFila[i] /= total
		if masaFila[i] == 0 {
			return nil, nil, errf("sitio %d sin individuos", i)
		}
	}
	for j := range masaCol {
		masaCol[j] /= total
		if masaCol[j] == 0 {
			return nil, nil, errf("especie %d sin individuos", j)
		}
	}
	S := make([][]float64, n)
	for i := range S {
		S[i] = make([]float64, d)
		for j := range S[i] {
			p := tabla[i][j] / total
			S[i][j] = (p - masaFila[i]*masaCol[j]) / math.Sqrt(masaFila[i]*masaCol[j])
		}
	}
	U, s, V, err := SVDPropia(S)
	if err != nil {
		return nil, nil, err
	}
	inercia := 0.0
	for _, v := range s {
		inercia += v * v
	}
	sitios = &Ordenacion{Puntajes: make([][]float64, n), Estres: math.NaN()}
	for i := 0; i < n; i++ {
		sitios.Puntajes[i] = make([]float64, ejes)
		for k := 0; k < ejes; k++ {
			sitios.Puntajes[i][k] = U[i][k] * s[k] / math.Sqrt(masaFila[i])
		}
	}
	especies = &Ordenacion{Puntajes: make([][]float64, d), Estres: math.NaN()}
	for j := 0; j < d; j++ {
		especies.Puntajes[j] = make([]float64, ejes)
		for k := 0; k < ejes; k++ {
			especies.Puntajes[j][k] = V[j][k] * s[k] / math.Sqrt(masaCol[j])
		}
	}
	for k := 0; k < ejes; k++ {
		pct := 0.0
		if inercia > 0 {
			pct = 100 * s[k] * s[k] / inercia
		}
		sitios.PorcentajeVarianza = append(sitios.PorcentajeVarianza, pct)
		especies.PorcentajeVarianza = append(especies.PorcentajeVarianza, pct)
	}
	return sitios, especies, nil
}

// NMDS: escalamiento multidimensional no métrico por SMACOF con regresión
// isotónica (PAVA), inicializado desde PCoA. Devuelve stress-1.
func NMDS(D [][]float64, ejes int, iteraciones int) (*Ordenacion, error) {
	n, d, err := validarMatriz(D, "D")
	if err != nil {
		return nil, err
	}
	if n != d || ejes < 1 || ejes >= n {
		return nil, errf("D cuadrada y ejes < n")
	}
	if iteraciones <= 0 {
		iteraciones = 300
	}
	inicio, err := PCoA(D, ejes)
	if err != nil {
		return nil, err
	}
	X := copiarMatriz(inicio.Puntajes)
	// Pares i<j ordenados por disimilitud para la isotónica.
	type par struct{ i, j int }
	var pares []par
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			pares = append(pares, par{i, j})
		}
	}
	ordenPares := append([]par(nil), pares...)
	sort.SliceStable(ordenPares, func(a, b int) bool { return D[ordenPares[a].i][ordenPares[a].j] < D[ordenPares[b].i][ordenPares[b].j] })
	distancias := func() []float64 {
		ds := make([]float64, len(pares))
		for idx, p := range pares {
			s := 0.0
			for k := 0; k < ejes; k++ {
				dif := X[p.i][k] - X[p.j][k]
				s += dif * dif
			}
			ds[idx] = math.Sqrt(s)
		}
		return ds
	}
	indicePar := map[par]int{}
	for idx, p := range pares {
		indicePar[p] = idx
	}
	estres := math.NaN()
	for iter := 0; iter < iteraciones; iter++ {
		ds := distancias()
		// Disparidades: isotónica de ds ordenada por D.
		vals := make([]float64, len(ordenPares))
		for t, p := range ordenPares {
			vals[t] = ds[indicePar[p]]
		}
		iso := pava(vals)
		dhat := make([]float64, len(pares))
		for t, p := range ordenPares {
			dhat[indicePar[p]] = iso[t]
		}
		// Stress-1.
		num, den := 0.0, 0.0
		for idx := range ds {
			num += (ds[idx] - dhat[idx]) * (ds[idx] - dhat[idx])
			den += ds[idx] * ds[idx]
		}
		if den == 0 {
			return nil, errf("configuración degenerada")
		}
		nuevoEstres := math.Sqrt(num / den)
		// Transformación de Guttman: X+ = B(X) X / n.
		B := make([][]float64, n)
		for i := range B {
			B[i] = make([]float64, n)
		}
		for idx, p := range pares {
			var bij float64
			if ds[idx] > 1e-12 {
				bij = -dhat[idx] / ds[idx]
			}
			B[p.i][p.j] = bij
			B[p.j][p.i] = bij
			B[p.i][p.i] -= bij
			B[p.j][p.j] -= bij
		}
		Xn := multiplicar(B, X)
		for i := range Xn {
			for k := range Xn[i] {
				Xn[i][k] /= float64(n)
			}
		}
		// Centrar.
		for k := 0; k < ejes; k++ {
			m := 0.0
			for i := 0; i < n; i++ {
				m += Xn[i][k] / float64(n)
			}
			for i := 0; i < n; i++ {
				Xn[i][k] -= m
			}
		}
		X = Xn
		if !math.IsNaN(estres) && math.Abs(estres-nuevoEstres) < 1e-9 {
			estres = nuevoEstres
			break
		}
		estres = nuevoEstres
	}
	return &Ordenacion{Puntajes: X, Estres: estres}, nil
}

// pava: regresión isotónica creciente (pool adjacent violators).
func pava(y []float64) []float64 {
	n := len(y)
	valores := append([]float64(nil), y...)
	pesos := make([]float64, n)
	for i := range pesos {
		pesos[i] = 1
	}
	// Bloques con índices de inicio.
	type bloque struct {
		inicio, fin int
		media       float64
		peso        float64
	}
	var bloques []bloque
	for i := 0; i < n; i++ {
		b := bloque{inicio: i, fin: i, media: valores[i], peso: pesos[i]}
		for len(bloques) > 0 && bloques[len(bloques)-1].media > b.media {
			prev := bloques[len(bloques)-1]
			bloques = bloques[:len(bloques)-1]
			b.media = (prev.media*prev.peso + b.media*b.peso) / (prev.peso + b.peso)
			b.peso += prev.peso
			b.inicio = prev.inicio
		}
		bloques = append(bloques, b)
	}
	out := make([]float64, n)
	for _, b := range bloques {
		for i := b.inicio; i <= b.fin; i++ {
			out[i] = b.media
		}
	}
	return out
}

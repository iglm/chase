package ml

import (
	"math"
	"sort"
)

// Métricas (capacidad 40).

func validarPares(yReal, yPred []int) error {
	if len(yReal) == 0 || len(yReal) != len(yPred) {
		return errf("vectores de etiquetas vacíos o de distinto largo")
	}
	return nil
}

// MatrizConfusion devuelve clases ordenadas y matriz [real][predicho].
func MatrizConfusion(yReal, yPred []int) ([]int, [][]int, error) {
	if err := validarPares(yReal, yPred); err != nil {
		return nil, nil, err
	}
	todas := append(append([]int(nil), yReal...), yPred...)
	cs, idx := clases(todas)
	m := make([][]int, len(cs))
	for i := range m {
		m[i] = make([]int, len(cs))
	}
	for i := range yReal {
		m[idx[yReal[i]]][idx[yPred[i]]]++
	}
	return cs, m, nil
}

func Exactitud(yReal, yPred []int) (float64, error) {
	if err := validarPares(yReal, yPred); err != nil {
		return 0, err
	}
	ok := 0
	for i := range yReal {
		if yReal[i] == yPred[i] {
			ok++
		}
	}
	return float64(ok) / float64(len(yReal)), nil
}

// PrecisionRecallF1 por clase (en el orden de clases devuelto).
// Denominador 0 da 0, como zero_division=0 de sklearn.
func PrecisionRecallF1(yReal, yPred []int) (cs []int, precision, recall, f1 []float64, err error) {
	cs, m, err := MatrizConfusion(yReal, yPred)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	k := len(cs)
	precision, recall, f1 = make([]float64, k), make([]float64, k), make([]float64, k)
	for c := 0; c < k; c++ {
		tp := float64(m[c][c])
		fp, fn := 0.0, 0.0
		for o := 0; o < k; o++ {
			if o != c {
				fp += float64(m[o][c])
				fn += float64(m[c][o])
			}
		}
		if tp+fp > 0 {
			precision[c] = tp / (tp + fp)
		}
		if tp+fn > 0 {
			recall[c] = tp / (tp + fn)
		}
		if precision[c]+recall[c] > 0 {
			f1[c] = 2 * precision[c] * recall[c] / (precision[c] + recall[c])
		}
	}
	return cs, precision, recall, f1, nil
}

// F1Macro es la media de F1 por clase.
func F1Macro(yReal, yPred []int) (float64, error) {
	_, _, _, f1, err := PrecisionRecallF1(yReal, yPred)
	if err != nil {
		return 0, err
	}
	return media(f1), nil
}

// F1Binario para la clase positiva indicada.
func F1Binario(yReal, yPred []int, positiva int) (float64, error) {
	cs, _, _, f1, err := PrecisionRecallF1(yReal, yPred)
	if err != nil {
		return 0, err
	}
	for i, c := range cs {
		if c == positiva {
			return f1[i], nil
		}
	}
	return 0, errf("clase positiva %d ausente", positiva)
}

// ROCAUC por rangos (Mann-Whitney) con empates en rango medio.
// yReal binario: positiva contra el resto.
func ROCAUC(yReal []int, puntajes []float64, positiva int) (float64, error) {
	if len(yReal) == 0 || len(yReal) != len(puntajes) {
		return 0, errf("vectores vacíos o de distinto largo")
	}
	type par struct {
		s float64
		y int
	}
	pares := make([]par, len(yReal))
	nPos, nNeg := 0, 0
	for i := range yReal {
		if math.IsNaN(puntajes[i]) || math.IsInf(puntajes[i], 0) {
			return 0, errf("puntaje no finito")
		}
		pares[i] = par{puntajes[i], yReal[i]}
		if yReal[i] == positiva {
			nPos++
		} else {
			nNeg++
		}
	}
	if nPos == 0 || nNeg == 0 {
		return 0, errf("AUC necesita ambas clases")
	}
	sort.Slice(pares, func(a, b int) bool { return pares[a].s < pares[b].s })
	sumaRangosPos := 0.0
	for i := 0; i < len(pares); {
		j := i
		for j < len(pares) && pares[j].s == pares[i].s {
			j++
		}
		rangoMedio := float64(i+1+j) / 2 // rangos i+1..j
		for t := i; t < j; t++ {
			if pares[t].y == positiva {
				sumaRangosPos += rangoMedio
			}
		}
		i = j
	}
	return (sumaRangosPos - float64(nPos*(nPos+1))/2) / float64(nPos*nNeg), nil
}

func validarParesF(yReal, yPred []float64) error {
	if len(yReal) == 0 || len(yReal) != len(yPred) {
		return errf("vectores vacíos o de distinto largo")
	}
	for i := range yReal {
		if math.IsNaN(yReal[i]) || math.IsNaN(yPred[i]) || math.IsInf(yReal[i], 0) || math.IsInf(yPred[i], 0) {
			return errf("valor no finito en %d", i)
		}
	}
	return nil
}

func RMSE(yReal, yPred []float64) (float64, error) {
	if err := validarParesF(yReal, yPred); err != nil {
		return 0, err
	}
	s := 0.0
	for i := range yReal {
		d := yReal[i] - yPred[i]
		s += d * d
	}
	return math.Sqrt(s / float64(len(yReal))), nil
}

func MAE(yReal, yPred []float64) (float64, error) {
	if err := validarParesF(yReal, yPred); err != nil {
		return 0, err
	}
	s := 0.0
	for i := range yReal {
		s += math.Abs(yReal[i] - yPred[i])
	}
	return s / float64(len(yReal)), nil
}

// R2 coeficiente de determinación; varianza total 0 da error.
func R2(yReal, yPred []float64) (float64, error) {
	if err := validarParesF(yReal, yPred); err != nil {
		return 0, err
	}
	m := media(yReal)
	ssRes, ssTot := 0.0, 0.0
	for i := range yReal {
		ssRes += (yReal[i] - yPred[i]) * (yReal[i] - yPred[i])
		ssTot += (yReal[i] - m) * (yReal[i] - m)
	}
	if ssTot == 0 {
		return 0, errf("R2 indefinido: y constante")
	}
	return 1 - ssRes/ssTot, nil
}

// PerdidaLogaritmica binaria con recorte eps=1e-15 (como sklearn).
func PerdidaLogaritmica(yReal []int, probPositiva []float64, positiva int) (float64, error) {
	if len(yReal) == 0 || len(yReal) != len(probPositiva) {
		return 0, errf("vectores vacíos o de distinto largo")
	}
	const eps = 1e-15
	s := 0.0
	for i := range yReal {
		p := math.Min(1-eps, math.Max(eps, probPositiva[i]))
		if yReal[i] == positiva {
			s -= math.Log(p)
		} else {
			s -= math.Log(1 - p)
		}
	}
	return s / float64(len(yReal)), nil
}

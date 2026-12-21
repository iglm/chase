package ml

import (
	"math"
	"sort"
)

// PCA (capacidad 37): covarianza muestral (ddof=1) y autodescomposición
// simétrica por rotaciones cíclicas de Jacobi. Signo canónico por
// componente. Sin escalar: el llamador escala antes si las unidades
// difieren (p. ej. con EscaladorRobusto).
type PCA struct {
	Media                  []float64
	Componentes            [][]float64 // [componente][característica], filas ortonormales
	ValoresPropios         []float64   // varianza explicada por componente retenido
	RazonVarianzaExplicada []float64
	d                      int
}

// JacobiSimetrica devuelve valores y vectores propios (columnas de V)
// de una matriz simétrica, sin ordenar. Exportada para reuso y prueba.
func JacobiSimetrica(A [][]float64) (valores []float64, V [][]float64, err error) {
	n, d, err := validarMatriz(A, false)
	if err != nil {
		return nil, nil, err
	}
	if n != d {
		return nil, nil, errf("matriz no cuadrada")
	}
	a := copiarMatriz(A)
	V = make([][]float64, n)
	for i := range V {
		V[i] = make([]float64, n)
		V[i][i] = 1
	}
	for barrido := 0; barrido < 100; barrido++ {
		fuera := 0.0
		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				fuera += a[p][q] * a[p][q]
			}
		}
		if math.Sqrt(fuera) < 1e-14 {
			break
		}
		for p := 0; p < n-1; p++ {
			for q := p + 1; q < n; q++ {
				if math.Abs(a[p][q]) < 1e-300 {
					continue
				}
				theta := 0.5 * math.Atan2(2*a[p][q], a[q][q]-a[p][p])
				// rotación que anula a[p][q] con la convención de abajo
				c, s := math.Cos(theta), math.Sin(theta)
				// A' = J^T A J con J[p][p]=c, J[q][q]=c, J[p][q]=s, J[q][p]=-s
				for k := 0; k < n; k++ {
					akp, akq := a[k][p], a[k][q]
					a[k][p] = c*akp - s*akq
					a[k][q] = s*akp + c*akq
				}
				for k := 0; k < n; k++ {
					apk, aqk := a[p][k], a[q][k]
					a[p][k] = c*apk - s*aqk
					a[q][k] = s*apk + c*aqk
				}
				for k := 0; k < n; k++ {
					vkp, vkq := V[k][p], V[k][q]
					V[k][p] = c*vkp - s*vkq
					V[k][q] = s*vkp + c*vkq
				}
			}
		}
	}
	valores = make([]float64, n)
	for i := range valores {
		valores[i] = a[i][i]
	}
	return valores, V, nil
}

// AjustarPCA retiene nComponentes (<=0 o >d: todas).
func AjustarPCA(X [][]float64, nComponentes int) (*PCA, error) {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if n < 2 {
		return nil, errf("PCA necesita al menos 2 filas")
	}
	if nComponentes <= 0 || nComponentes > d {
		nComponentes = d
	}
	med := make([]float64, d)
	for j := 0; j < d; j++ {
		med[j] = media(columna(X, j))
	}
	cov := make([][]float64, d)
	for i := range cov {
		cov[i] = make([]float64, d)
	}
	for _, fila := range X {
		for i := 0; i < d; i++ {
			for j := i; j < d; j++ {
				cov[i][j] += (fila[i] - med[i]) * (fila[j] - med[j])
			}
		}
	}
	for i := 0; i < d; i++ {
		for j := i; j < d; j++ {
			cov[i][j] /= float64(n - 1)
			cov[j][i] = cov[i][j]
		}
	}
	valores, V, err := JacobiSimetrica(cov)
	if err != nil {
		return nil, err
	}
	orden := make([]int, d)
	for i := range orden {
		orden[i] = i
	}
	sort.Slice(orden, func(a, b int) bool {
		if valores[orden[a]] != valores[orden[b]] {
			return valores[orden[a]] > valores[orden[b]]
		}
		return orden[a] < orden[b]
	})
	total := 0.0
	for _, v := range valores {
		if v > 0 {
			total += v
		}
	}
	p := &PCA{Media: med, d: d}
	for c := 0; c < nComponentes; c++ {
		oi := orden[c]
		comp := make([]float64, d)
		for j := 0; j < d; j++ {
			comp[j] = V[j][oi]
		}
		signoCanonico(comp)
		p.Componentes = append(p.Componentes, comp)
		vp := valores[oi]
		if vp < 0 && vp > -1e-12 {
			vp = 0
		}
		p.ValoresPropios = append(p.ValoresPropios, vp)
		razon := 0.0
		if total > 0 {
			razon = vp / total
		}
		p.RazonVarianzaExplicada = append(p.RazonVarianzaExplicada, razon)
	}
	return p, nil
}

// Transformar proyecta sobre las componentes retenidas.
func (p *PCA) Transformar(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != p.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range X {
		out[i] = make([]float64, len(p.Componentes))
		for c, comp := range p.Componentes {
			s := 0.0
			for j := 0; j < d; j++ {
				s += (X[i][j] - p.Media[j]) * comp[j]
			}
			out[i][c] = s
		}
	}
	return out, nil
}

// Invertir reconstruye desde la proyección (aproximada si se retuvo menos).
func (p *PCA) Invertir(Z [][]float64) ([][]float64, error) {
	_, dz, err := validarMatriz(Z, false)
	if err != nil {
		return nil, err
	}
	if dz != len(p.Componentes) {
		return nil, errf("dimensión distinta a las componentes")
	}
	out := make([][]float64, len(Z))
	for i := range Z {
		out[i] = append([]float64(nil), p.Media...)
		for c, comp := range p.Componentes {
			for j := 0; j < p.d; j++ {
				out[i][j] += Z[i][c] * comp[j]
			}
		}
	}
	return out, nil
}

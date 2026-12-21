// Package glmm ajusta modelos lineales generalizados mixtos acotados:
// intercepto aleatorio por grupo (finca, bloque, año), familia Poisson o
// binomial, aproximación de Laplace (Newton penalizado conjunto para
// efectos fijos y aleatorios, sigma por actualización tipo EM sobre la
// aproximación de Laplace). Variante cero-inflada Poisson por EM exterior.
//
// Límites declarados: un solo factor de agrupación con intercepto aleatorio
// escalar; sin pendientes aleatorias, sin efectos cruzados, sin covarianzas
// no estructuradas. Eso sigue siendo territorio de glmmTMB/lme4. Aquí se
// cosecha lo acotado de uso diario en todo dominio: infecciones por
// hospital, aprobados por escuela, defectos por planta, broca por finca.
// Chase es para el planeta: el grupo es lo que el usuario declare.
// Solo biblioteca estándar.
package glmm

import (
	"errors"
	"fmt"
	"math"
)

type Familia int

const (
	Poisson Familia = iota
	Binomial
)

// Datos de entrada. Grupo[i] en [0,G). Para Binomial, Ensayos[i] >= Y[i] >= 0.
// Desplazamiento (offset) opcional, p. ej. log(frutos revisados).
type Datos struct {
	Y              []float64
	X              [][]float64 // n x p, incluir columna de intercepto si se quiere
	Grupo          []int
	Ensayos        []float64 // solo Binomial; nil = 1
	Desplazamiento []float64 // opcional
}

type Opciones struct {
	Familia      Familia
	CeroInflado  bool // solo Poisson: mezcla con masa en cero (pi constante)
	MaxIter      int  // 0 => 100
	Tolerancia   float64
	SigmaInicial float64
}

// Resultado del ajuste.
type Resultado struct {
	Beta            []float64
	ErrorEstandar   []float64 // desde la inversa del Hessiano penalizado (aprox. Laplace)
	Sigma           float64   // desviación del intercepto aleatorio
	EfectosGrupo    []float64 // u_g estimados (moda posterior)
	PiCero          float64   // proporción cero-inflada estimada (0 si no aplica)
	LogVerosLaplace float64   // log-verosimilitud marginal aproximada
	AIC             float64
	Convergio       bool
	Iteraciones     int
	Advertencias    []string
}

const (
	maxN      = 20000
	maxP      = 16
	maxGrupos = 500
)

func validar(d Datos, op Opciones) (n, p, g int, err error) {
	n = len(d.Y)
	if n == 0 || len(d.X) != n || len(d.Grupo) != n {
		return 0, 0, 0, errors.New("glmm: longitudes inconsistentes")
	}
	if n > maxN {
		return 0, 0, 0, fmt.Errorf("glmm: n=%d supera el límite acotado %d", n, maxN)
	}
	p = len(d.X[0])
	if p == 0 || p > maxP {
		return 0, 0, 0, fmt.Errorf("glmm: p=%d fuera de [1,%d]", p, maxP)
	}
	for i := range d.X {
		if len(d.X[i]) != p {
			return 0, 0, 0, errors.New("glmm: X irregular")
		}
		if d.Grupo[i] < 0 {
			return 0, 0, 0, errors.New("glmm: grupo negativo")
		}
		if d.Grupo[i]+1 > g {
			g = d.Grupo[i] + 1
		}
		if op.Familia == Poisson && d.Y[i] < 0 {
			return 0, 0, 0, errors.New("glmm: conteo negativo en Poisson")
		}
		if op.Familia == Binomial {
			ens := 1.0
			if d.Ensayos != nil {
				ens = d.Ensayos[i]
			}
			if d.Y[i] < 0 || d.Y[i] > ens {
				return 0, 0, 0, errors.New("glmm: éxitos fuera de [0, ensayos] en binomial")
			}
		}
	}
	if g > maxGrupos {
		return 0, 0, 0, fmt.Errorf("glmm: grupos=%d supera el límite %d", g, maxGrupos)
	}
	if g < 2 {
		return 0, 0, 0, errors.New("glmm: se necesitan al menos 2 grupos; con 1 use un GLM")
	}
	if op.CeroInflado && op.Familia != Poisson {
		return 0, 0, 0, errors.New("glmm: cero-inflado solo implementado para Poisson")
	}
	return n, p, g, nil
}

// resolver lineal A x = b por eliminación gaussiana con pivoteo parcial.
func resolver(A [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	M := make([][]float64, n)
	for i := range M {
		M[i] = append(append([]float64(nil), A[i]...), b[i])
	}
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(M[r][col]) > math.Abs(M[piv][col]) {
				piv = r
			}
		}
		if math.Abs(M[piv][col]) < 1e-12 {
			return nil, errors.New("glmm: sistema singular (colinealidad o separación)")
		}
		M[col], M[piv] = M[piv], M[col]
		for r := col + 1; r < n; r++ {
			f := M[r][col] / M[col][col]
			for c := col; c <= n; c++ {
				M[r][c] -= f * M[col][c]
			}
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := M[i][n]
		for c := i + 1; c < n; c++ {
			s -= M[i][c] * x[c]
		}
		x[i] = s / M[i][i]
	}
	return x, nil
}

func invertir(A [][]float64) ([][]float64, error) {
	n := len(A)
	inv := make([][]float64, n)
	for i := range inv {
		inv[i] = make([]float64, n)
	}
	for j := 0; j < n; j++ {
		e := make([]float64, n)
		e[j] = 1
		col, err := resolver(A, e)
		if err != nil {
			return nil, err
		}
		for i := 0; i < n; i++ {
			inv[i][j] = col[i]
		}
	}
	return inv, nil
}

// estado interno del ajuste penalizado.
type ajuste struct {
	beta  []float64
	u     []float64
	sigma float64
}

// media y peso IRLS según familia; w_i es el peso de observación (EM cero-inflado).
func muPeso(fam Familia, eta, ensayos float64) (mu, dmu, varianza float64) {
	if fam == Poisson {
		if eta > 30 {
			eta = 30
		}
		if eta < -30 {
			eta = -30
		}
		mu = math.Exp(eta)
		return mu, mu, mu
	}
	// binomial logit
	if eta > 35 {
		eta = 35
	}
	if eta < -35 {
		eta = -35
	}
	p := 1 / (1 + math.Exp(-eta))
	mu = ensayos * p
	return mu, ensayos * p * (1 - p), ensayos * p * (1 - p)
}

func logLikObs(fam Familia, y, eta, ensayos float64) float64 {
	if fam == Poisson {
		if eta > 30 {
			eta = 30
		}
		lg, _ := math.Lgamma(y + 1)
		return y*eta - math.Exp(eta) - lg
	}
	// binomial con coeficiente
	lgN, _ := math.Lgamma(ensayos + 1)
	lgY, _ := math.Lgamma(y + 1)
	lgNY, _ := math.Lgamma(ensayos - y + 1)
	// log p y log(1-p) estables
	var lp, lq float64
	if eta >= 0 {
		lp = -math.Log1p(math.Exp(-eta))
		lq = -eta - math.Log1p(math.Exp(-eta))
	} else {
		lp = eta - math.Log1p(math.Exp(eta))
		lq = -math.Log1p(math.Exp(eta))
	}
	return lgN - lgY - lgNY + y*lp + (ensayos-y)*lq
}

// newtonPenalizado maximiza sum w_i ll_i - sum u^2/(2 sigma^2) sobre (beta,u).
// Devuelve también el Hessiano negativo en el óptimo y la log-verosimilitud.
func newtonPenalizado(d Datos, op Opciones, pesos []float64, a *ajuste, n, p, g int) (hess [][]float64, ll float64, err error) {
	dim := p + g
	maxIter := op.MaxIter
	if maxIter <= 0 {
		maxIter = 100
	}
	tol := op.Tolerancia
	if tol <= 0 {
		tol = 1e-8
	}
	ensayo := func(i int) float64 {
		if d.Ensayos != nil {
			return d.Ensayos[i]
		}
		return 1
	}
	desp := func(i int) float64 {
		if d.Desplazamiento != nil {
			return d.Desplazamiento[i]
		}
		return 0
	}
	for iter := 0; iter < maxIter; iter++ {
		grad := make([]float64, dim)
		hess = make([][]float64, dim)
		for i := range hess {
			hess[i] = make([]float64, dim)
		}
		ll = 0
		for i := 0; i < n; i++ {
			eta := desp(i) + a.u[d.Grupo[i]]
			for j := 0; j < p; j++ {
				eta += d.X[i][j] * a.beta[j]
			}
			mu, dmu, varianza := muPeso(op.Familia, eta, ensayo(i))
			w := pesos[i]
			ll += w * logLikObs(op.Familia, d.Y[i], eta, ensayo(i))
			// derivada de ll respecto a eta: (y-mu)/var * dmu ; en canónico = y-mu
			resid := w * (d.Y[i] - mu) / varianza * dmu
			pesoIRLS := w * dmu * dmu / varianza
			gi := p + d.Grupo[i]
			for j := 0; j < p; j++ {
				grad[j] += resid * d.X[i][j]
				for k := 0; k < p; k++ {
					hess[j][k] += pesoIRLS * d.X[i][j] * d.X[i][k]
				}
				hess[j][gi] += pesoIRLS * d.X[i][j]
				hess[gi][j] += pesoIRLS * d.X[i][j]
			}
			grad[gi] += resid
			hess[gi][gi] += pesoIRLS
		}
		invS2 := 1 / (a.sigma * a.sigma)
		for gr := 0; gr < g; gr++ {
			grad[p+gr] -= a.u[gr] * invS2
			hess[p+gr][p+gr] += invS2
		}
		// pequeña cresta para estabilidad numérica
		for i := 0; i < dim; i++ {
			hess[i][i] += 1e-9
		}
		paso, err := resolver(hess, grad)
		if err != nil {
			return nil, 0, err
		}
		// amortiguación: ningún paso mayor que 5 en norma infinito
		maxPaso := 0.0
		for _, s := range paso {
			if math.Abs(s) > maxPaso {
				maxPaso = math.Abs(s)
			}
		}
		escala := 1.0
		if maxPaso > 5 {
			escala = 5 / maxPaso
		}
		for j := 0; j < p; j++ {
			a.beta[j] += escala * paso[j]
		}
		for gr := 0; gr < g; gr++ {
			a.u[gr] += escala * paso[p+gr]
		}
		if maxPaso*escala < tol {
			break
		}
	}
	// log-verosimilitud final
	ll = 0
	for i := 0; i < n; i++ {
		eta := desp(i) + a.u[d.Grupo[i]]
		for j := 0; j < p; j++ {
			eta += d.X[i][j] * a.beta[j]
		}
		ll += pesos[i] * logLikObs(op.Familia, d.Y[i], eta, ensayo(i))
	}
	return hess, ll, nil
}

// Ajustar ejecuta el GLMM acotado con aproximación de Laplace.
func Ajustar(d Datos, op Opciones) (Resultado, error) {
	n, p, g, err := validar(d, op)
	if err != nil {
		return Resultado{}, err
	}
	sigma := op.SigmaInicial
	if sigma <= 0 {
		sigma = 0.5
	}
	a := &ajuste{beta: make([]float64, p), u: make([]float64, g), sigma: sigma}
	// intercepto inicial burdo
	suma := 0.0
	for _, y := range d.Y {
		suma += y
	}
	media := suma / float64(n)
	if op.Familia == Poisson && media > 0 {
		a.beta[0] = math.Log(media)
	}
	if op.Familia == Binomial {
		ens := float64(n)
		if d.Ensayos != nil {
			ens = 0
			for _, e := range d.Ensayos {
				ens += e
			}
		}
		prop := math.Min(0.99, math.Max(0.01, suma/ens))
		a.beta[0] = math.Log(prop / (1 - prop))
	}

	pesos := make([]float64, n)
	for i := range pesos {
		pesos[i] = 1
	}
	piCero := 0.0
	if op.CeroInflado {
		piCero = 0.1
	}

	var hess [][]float64
	var ll float64
	iteraciones := 0
	convergio := false
	// Bucle exterior: sigma (y pi si cero-inflado) con Newton interior.
	for ext := 0; ext < 60; ext++ {
		iteraciones++
		hess, ll, err = newtonPenalizado(d, op, pesos, a, n, p, g)
		if err != nil {
			return Resultado{}, err
		}
		// Actualización de sigma tipo EM sobre Laplace:
		// sigma^2 <- (sum u^2 + sum Var(u_g|y)) / G, Var aprox por diagonal
		// inversa del bloque de grupos (aproximación declarada).
		inv, ierr := invertir(hess)
		if ierr != nil {
			return Resultado{}, ierr
		}
		sumaU2 := 0.0
		for gr := 0; gr < g; gr++ {
			sumaU2 += a.u[gr]*a.u[gr] + math.Max(0, inv[p+gr][p+gr])
		}
		sigmaNuevo := math.Sqrt(math.Max(1e-8, sumaU2/float64(g)))

		piNuevo := piCero
		if op.CeroInflado {
			// Paso E: responsabilidad de cero estructural; paso M: pi y pesos.
			sumaResp := 0.0
			for i := 0; i < n; i++ {
				if d.Y[i] == 0 {
					eta := a.u[d.Grupo[i]]
					if d.Desplazamiento != nil {
						eta += d.Desplazamiento[i]
					}
					for j := 0; j < p; j++ {
						eta += d.X[i][j] * a.beta[j]
					}
					mu := math.Exp(math.Min(30, eta))
					probCeroPoisson := math.Exp(-mu)
					resp := piCero / (piCero + (1-piCero)*probCeroPoisson)
					pesos[i] = 1 - resp
					sumaResp += resp
				} else {
					pesos[i] = 1
				}
			}
			piNuevo = math.Min(0.95, sumaResp/float64(n))
		}
		cambio := math.Abs(sigmaNuevo-a.sigma) + math.Abs(piNuevo-piCero)
		a.sigma = sigmaNuevo
		piCero = piNuevo
		if cambio < 1e-6 {
			convergio = true
			// un Newton final con el sigma convergido
			hess, ll, err = newtonPenalizado(d, op, pesos, a, n, p, g)
			if err != nil {
				return Resultado{}, err
			}
			break
		}
	}

	inv, err := invertir(hess)
	if err != nil {
		return Resultado{}, err
	}
	res := Resultado{
		Beta:          append([]float64(nil), a.beta...),
		Sigma:         a.sigma,
		EfectosGrupo:  append([]float64(nil), a.u...),
		PiCero:        piCero,
		Convergio:     convergio,
		Iteraciones:   iteraciones,
		ErrorEstandar: make([]float64, p),
	}
	for j := 0; j < p; j++ {
		res.ErrorEstandar[j] = math.Sqrt(math.Max(0, inv[j][j]))
	}
	// Log-verosimilitud marginal de Laplace:
	// ll(beta,u) - sum u^2/(2s^2) - (G/2)log(2pi s^2) + (dim/2)log(2pi) - 0.5 log|H|
	// con H el Hessiano penalizado completo (beta,u). Determinante por Cholesky.
	det, derr := logDeterminante(hess)
	if derr != nil {
		res.Advertencias = append(res.Advertencias, "no se pudo calcular el determinante de Laplace: "+derr.Error())
		res.LogVerosLaplace = ll
	} else {
		sumaU2 := 0.0
		for _, u := range a.u {
			sumaU2 += u * u
		}
		dim := float64(p + g)
		res.LogVerosLaplace = ll - sumaU2/(2*a.sigma*a.sigma) -
			float64(g)/2*math.Log(2*math.Pi*a.sigma*a.sigma) +
			dim/2*math.Log(2*math.Pi) - 0.5*det
	}
	k := float64(p + 1)
	if op.CeroInflado {
		k++
	}
	res.AIC = -2*res.LogVerosLaplace + 2*k
	if a.sigma < 0.01 {
		res.Advertencias = append(res.Advertencias, "sigma casi cero: el efecto de grupo es despreciable; un GLM simple basta")
	}
	if g < 5 {
		res.Advertencias = append(res.Advertencias, fmt.Sprintf("solo %d grupos: sigma se estima con mucha incertidumbre", g))
	}
	if !convergio {
		res.Advertencias = append(res.Advertencias, "el bucle exterior no convergió en 60 iteraciones")
	}
	return res, nil
}

func logDeterminante(A [][]float64) (float64, error) {
	n := len(A)
	L := make([][]float64, n)
	for i := range L {
		L[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			s := A[i][j]
			for k := 0; k < j; k++ {
				s -= L[i][k] * L[j][k]
			}
			if i == j {
				if s <= 0 {
					return 0, errors.New("Hessiano no definido positivo")
				}
				L[i][j] = math.Sqrt(s)
			} else {
				L[i][j] = s / L[j][j]
			}
		}
	}
	ld := 0.0
	for i := 0; i < n; i++ {
		ld += 2 * math.Log(L[i][i])
	}
	return ld, nil
}

// Predecir devuelve la media predicha para una fila x en un grupo conocido
// (grupo < 0 = grupo nuevo, u=0, predicción poblacional).
func (r Resultado) Predecir(fam Familia, x []float64, grupo int, desplazamiento, ensayos float64) float64 {
	eta := desplazamiento
	for j := range x {
		eta += x[j] * r.Beta[j]
	}
	if grupo >= 0 && grupo < len(r.EfectosGrupo) {
		eta += r.EfectosGrupo[grupo]
	}
	mu, _, _ := muPeso(fam, eta, ensayos)
	if fam == Poisson {
		mu *= (1 - r.PiCero)
	}
	return mu
}

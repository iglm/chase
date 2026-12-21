package cienciageneral

import "math"

// FuncionODE es dy/dt = f(t, y).
type FuncionODE func(t float64, y []float64) []float64

// OpcionesODE controla el integrador adaptativo.
type OpcionesODE struct {
	ToleranciaAbs float64 // defecto 1e-9
	ToleranciaRel float64 // defecto 1e-7
	PasoInicial   float64 // 0 = automático
	PasoMaximo    float64 // 0 = sin límite
	MaxPasos      int     // defecto 1000000
}

// SolucionODE devuelve la trayectoria en los tiempos pedidos.
type SolucionODE struct {
	Tiempos []float64
	// Y[i] es el estado en Tiempos[i].
	Y          [][]float64
	Pasos      int // pasos aceptados
	Rechazados int
	Metodo     string
}

func prepararODE(f FuncionODE, y0 []float64, tiempos []float64, opciones OpcionesODE) error {
	if f == nil || len(y0) == 0 || len(tiempos) < 2 {
		return errf("ODE necesita f, y0 y >= 2 tiempos")
	}
	for i := 1; i < len(tiempos); i++ {
		if tiempos[i] <= tiempos[i-1] {
			return errf("tiempos no estrictamente crecientes")
		}
	}
	return nil
}

func tolerancias(opciones OpcionesODE) (atol, rtol float64, maxPasos int) {
	atol, rtol, maxPasos = opciones.ToleranciaAbs, opciones.ToleranciaRel, opciones.MaxPasos
	if atol <= 0 {
		atol = 1e-9
	}
	if rtol <= 0 {
		rtol = 1e-7
	}
	if maxPasos <= 0 {
		maxPasos = 1000000
	}
	return atol, rtol, maxPasos
}

func normaError(errVec, y, yNuevo []float64, atol, rtol float64) float64 {
	suma := 0.0
	for i := range errVec {
		escala := atol + rtol*math.Max(math.Abs(y[i]), math.Abs(yNuevo[i]))
		suma += (errVec[i] / escala) * (errVec[i] / escala)
	}
	return math.Sqrt(suma / float64(len(errVec)))
}

// RK45Adaptativo integra con Dormand-Prince 5(4) y control de paso
// (I-controller), interpolando por paso exacto a cada tiempo pedido.
func RK45Adaptativo(f FuncionODE, y0 []float64, tiempos []float64, opciones OpcionesODE) (*SolucionODE, error) {
	if err := prepararODE(f, y0, tiempos, opciones); err != nil {
		return nil, err
	}
	atol, rtol, maxPasos := tolerancias(opciones)
	d := len(y0)
	// Coeficientes Dormand-Prince.
	a := [][]float64{
		{},
		{1.0 / 5},
		{3.0 / 40, 9.0 / 40},
		{44.0 / 45, -56.0 / 15, 32.0 / 9},
		{19372.0 / 6561, -25360.0 / 2187, 64448.0 / 6561, -212.0 / 729},
		{9017.0 / 3168, -355.0 / 33, 46732.0 / 5247, 49.0 / 176, -5103.0 / 18656},
		{35.0 / 384, 0, 500.0 / 1113, 125.0 / 192, -2187.0 / 6784, 11.0 / 84},
	}
	c := []float64{0, 1.0 / 5, 3.0 / 10, 4.0 / 5, 8.0 / 9, 1, 1}
	b5 := []float64{35.0 / 384, 0, 500.0 / 1113, 125.0 / 192, -2187.0 / 6784, 11.0 / 84, 0}
	b4 := []float64{5179.0 / 57600, 0, 7571.0 / 16695, 393.0 / 640, -92097.0 / 339200, 187.0 / 2100, 1.0 / 40}
	pasoRK := func(t float64, y []float64, h float64) (y5, errVec []float64) {
		k := make([][]float64, 7)
		for s := 0; s < 7; s++ {
			ys := append([]float64(nil), y...)
			for j := 0; j < s; j++ {
				for i := 0; i < d; i++ {
					ys[i] += h * a[s][j] * k[j][i]
				}
			}
			k[s] = f(t+c[s]*h, ys)
		}
		y5 = append([]float64(nil), y...)
		errVec = make([]float64, d)
		for s := 0; s < 7; s++ {
			for i := 0; i < d; i++ {
				y5[i] += h * b5[s] * k[s][i]
				errVec[i] += h * (b5[s] - b4[s]) * k[s][i]
			}
		}
		return y5, errVec
	}
	return integrarAdaptativo(pasoRK, 5, y0, tiempos, opciones, atol, rtol, maxPasos, "RK45 Dormand-Prince")
}

type funcionPaso func(t float64, y []float64, h float64) (yNuevo, errVec []float64)

func integrarAdaptativo(paso funcionPaso, orden int, y0 []float64, tiempos []float64, opciones OpcionesODE, atol, rtol float64, maxPasos int, metodo string) (*SolucionODE, error) {
	sol := &SolucionODE{Tiempos: append([]float64(nil), tiempos...), Metodo: metodo}
	y := append([]float64(nil), y0...)
	t := tiempos[0]
	sol.Y = append(sol.Y, append([]float64(nil), y...))
	h := opciones.PasoInicial
	if h <= 0 {
		h = (tiempos[len(tiempos)-1] - tiempos[0]) / 100
	}
	for destino := 1; destino < len(tiempos); destino++ {
		for t < tiempos[destino] {
			if sol.Pasos+sol.Rechazados > maxPasos {
				return nil, errf("ODE superó el máximo de pasos (%d)", maxPasos)
			}
			hh := h
			if t+hh > tiempos[destino] {
				hh = tiempos[destino] - t
			}
			if opciones.PasoMaximo > 0 && hh > opciones.PasoMaximo {
				hh = opciones.PasoMaximo
			}
			yNuevo, errVec := paso(t, y, hh)
			errNorm := normaError(errVec, y, yNuevo, atol, rtol)
			if errNorm <= 1 || hh <= 1e-14 {
				t += hh
				y = yNuevo
				sol.Pasos++
			} else {
				sol.Rechazados++
			}
			// Control I con límites de seguridad.
			factor := 5.0
			if errNorm > 0 {
				factor = 0.9 * math.Pow(errNorm, -1.0/float64(orden))
				factor = math.Min(5, math.Max(0.2, factor))
			}
			h = hh * factor
			if h <= 0 || math.IsNaN(h) {
				return nil, errf("ODE: paso inválido")
			}
		}
		sol.Y = append(sol.Y, append([]float64(nil), y...))
	}
	return sol, nil
}

// jacobianoNumerico de f en (t,y).
func jacobianoNumerico(f FuncionODE, t float64, y []float64) [][]float64 {
	d := len(y)
	J := make([][]float64, d)
	for i := range J {
		J[i] = make([]float64, d)
	}
	for j := 0; j < d; j++ {
		h := 1e-7 * math.Max(1, math.Abs(y[j]))
		yp := append([]float64(nil), y...)
		ym := append([]float64(nil), y...)
		yp[j] += h
		ym[j] -= h
		fp := f(t, yp)
		fm := f(t, ym)
		for i := 0; i < d; i++ {
			J[i][j] = (fp[i] - fm[i]) / (2 * h)
		}
	}
	return J
}

// Rosenbrock integra sistemas rígidos con un método de Rosenbrock-Wanner
// acotado: dos etapas linealmente implícitas tipo SDIRK de Alexander
// (gamma=(2-sqrt2)/2, L-estable, orden 2) con Jacobiano numérico congelado
// por paso, adaptatividad por duplicación de paso y extrapolación local.
// Subconjunto declarado: no es RODAS completo; para rigidez extrema o
// DAE se requiere otro motor.
func Rosenbrock(f FuncionODE, y0 []float64, tiempos []float64, opciones OpcionesODE) (*SolucionODE, error) {
	if err := prepararODE(f, y0, tiempos, opciones); err != nil {
		return nil, err
	}
	atol, rtol, maxPasos := tolerancias(opciones)
	d := len(y0)
	gamma := (2 - math.Sqrt2) / 2
	// Un paso Rosenbrock de tamaño h.
	unPaso := func(t float64, y []float64, h float64) []float64 {
		J := jacobianoNumerico(f, t, y)
		// M = I - gamma h J
		M := identidad(d)
		for i := 0; i < d; i++ {
			for j := 0; j < d; j++ {
				M[i][j] -= gamma * h * J[i][j]
			}
		}
		f0 := f(t, y)
		// Etapa 1: (I-gamma h J) delta1 = gamma h f(y); Y1 = y + delta1
		lado1 := make([]float64, d)
		for i := range lado1 {
			lado1[i] = gamma * h * f0[i]
		}
		delta1, _, _, err := resolver(M, lado1)
		if err != nil {
			return append([]float64(nil), y...)
		}
		Y1 := make([]float64, d)
		for i := range Y1 {
			Y1[i] = y[i] + delta1[i]
		}
		f1 := f(t+gamma*h, Y1)
		// Etapa 2: Y2 = y + h(1-2gamma) f(Y1) + gamma h f(Y2),
		// linealizando f(Y2) ~ f(y) + J (Y2-y).
		lado2 := make([]float64, d)
		for i := range lado2 {
			lado2[i] = h*(1-2*gamma)*f1[i] + gamma*h*f0[i]
		}
		delta2, _, _, err := resolver(M, lado2)
		if err != nil {
			return Y1
		}
		Y2 := make([]float64, d)
		for i := range Y2 {
			Y2[i] = y[i] + delta2[i]
		}
		f2 := f(t+(1-gamma)*h, Y2)
		out := make([]float64, d)
		for i := range out {
			out[i] = y[i] + h*0.5*(f1[i]+f2[i])
		}
		return out
	}
	paso := func(t float64, y []float64, h float64) ([]float64, []float64) {
		completo := unPaso(t, y, h)
		mitad := unPaso(t, y, h/2)
		mitad = unPaso(t+h/2, mitad, h/2)
		// Extrapolación de Richardson (orden 2 -> error ~ (mitad-completo)/3).
		errVec := make([]float64, d)
		extrapolado := make([]float64, d)
		for i := range errVec {
			errVec[i] = (mitad[i] - completo[i]) / 3
			extrapolado[i] = mitad[i] + errVec[i]
		}
		return extrapolado, errVec
	}
	return integrarAdaptativo(paso, 3, y0, tiempos, opciones, atol, rtol, maxPasos, "Rosenbrock-Wanner acotado (SDIRK Alexander + Richardson)")
}

// --- SDE ---

// FuncionSDE: deriva a(t,y) y difusión b(t,y) (ruido diagonal, un Wiener
// independiente por componente).
type FuncionSDE func(t float64, y []float64) (deriva, difusion []float64)

// SolucionSDE: trayectorias simuladas.
type SolucionSDE struct {
	Tiempos []float64
	// Trayectorias[tr][i] estado; Media[i], Desviacion[i] entre trayectorias.
	Trayectorias [][]float64 // solo si se pidió guardar (aplanado por trayectoria mayor)
	Media        [][]float64
	Desviacion   [][]float64
	Metodo       string
}

// SDE simula por Euler-Maruyama (milstein=true aplica Milstein diagonal,
// que exige derivada de la difusión por diferencias finitas).
func SDE(f FuncionSDE, y0 []float64, t0, t1 float64, pasos, trayectorias int, milstein bool, semilla int64) (*SolucionSDE, error) {
	if f == nil || len(y0) == 0 || t1 <= t0 || pasos < 1 || trayectorias < 1 {
		return nil, errf("SDE: parámetros inválidos")
	}
	d := len(y0)
	dt := (t1 - t0) / float64(pasos)
	r := nuevoRNG(semilla)
	sol := &SolucionSDE{Metodo: "Euler-Maruyama"}
	if milstein {
		sol.Metodo = "Milstein diagonal"
	}
	sol.Tiempos = make([]float64, pasos+1)
	for i := range sol.Tiempos {
		sol.Tiempos[i] = t0 + float64(i)*dt
	}
	suma := make([][]float64, pasos+1)
	suma2 := make([][]float64, pasos+1)
	for i := range suma {
		suma[i] = make([]float64, d)
		suma2[i] = make([]float64, d)
	}
	for tr := 0; tr < trayectorias; tr++ {
		y := append([]float64(nil), y0...)
		for paso := 0; paso <= pasos; paso++ {
			for j := 0; j < d; j++ {
				suma[paso][j] += y[j]
				suma2[paso][j] += y[j] * y[j]
			}
			if paso == pasos {
				break
			}
			t := t0 + float64(paso)*dt
			deriva, difusion := f(t, y)
			for j := 0; j < d; j++ {
				dw := r.normal() * math.Sqrt(dt)
				actualizacion := deriva[j]*dt + difusion[j]*dw
				if milstein {
					// db/dy_j por diferencia central.
					h := 1e-6 * math.Max(1, math.Abs(y[j]))
					yp := append([]float64(nil), y...)
					ym := append([]float64(nil), y...)
					yp[j] += h
					ym[j] -= h
					_, bp := f(t, yp)
					_, bm := f(t, ym)
					dbdy := (bp[j] - bm[j]) / (2 * h)
					actualizacion += 0.5 * difusion[j] * dbdy * (dw*dw - dt)
				}
				y[j] += actualizacion
			}
		}
	}
	sol.Media = make([][]float64, pasos+1)
	sol.Desviacion = make([][]float64, pasos+1)
	for i := range sol.Media {
		sol.Media[i] = make([]float64, d)
		sol.Desviacion[i] = make([]float64, d)
		for j := 0; j < d; j++ {
			m := suma[i][j] / float64(trayectorias)
			sol.Media[i][j] = m
			varianza := suma2[i][j]/float64(trayectorias) - m*m
			if varianza < 0 {
				varianza = 0
			}
			sol.Desviacion[i][j] = math.Sqrt(varianza)
		}
	}
	return sol, nil
}

// --- DDE ---

// FuncionDDE: dy/dt = f(t, y, yRetardado) con un retardo constante tau.
type FuncionDDE func(t float64, y, yRetardado []float64) []float64

// DDE integra una ecuación con retardo constante por RK4 de paso fijo con
// historia inicial constante y0 (t<=t0) e interpolación lineal de la
// historia almacenada. Básico declarado: un solo retardo, paso fijo.
func DDE(f FuncionDDE, y0 []float64, t0, t1, tau float64, pasos int) (*SolucionODE, error) {
	if f == nil || len(y0) == 0 || t1 <= t0 || tau <= 0 || pasos < 1 {
		return nil, errf("DDE: parámetros inválidos")
	}
	d := len(y0)
	h := (t1 - t0) / float64(pasos)
	tiempos := make([]float64, pasos+1)
	estados := make([][]float64, pasos+1)
	for i := range tiempos {
		tiempos[i] = t0 + float64(i)*h
	}
	estados[0] = append([]float64(nil), y0...)
	historia := func(t float64) []float64 {
		if t <= t0 {
			return append([]float64(nil), y0...)
		}
		pos := (t - t0) / h
		i := int(math.Floor(pos))
		if i >= pasos {
			return append([]float64(nil), estados[pasos]...)
		}
		if estados[i] == nil || estados[i+1] == nil {
			// Aún no calculado (retardo menor que el paso): último disponible.
			for k := i; k >= 0; k-- {
				if estados[k] != nil {
					return append([]float64(nil), estados[k]...)
				}
			}
			return append([]float64(nil), y0...)
		}
		frac := pos - float64(i)
		out := make([]float64, d)
		for j := 0; j < d; j++ {
			out[j] = estados[i][j]*(1-frac) + estados[i+1][j]*frac
		}
		return out
	}
	for paso := 0; paso < pasos; paso++ {
		t := tiempos[paso]
		y := estados[paso]
		k1 := f(t, y, historia(t-tau))
		y2 := make([]float64, d)
		for j := range y2 {
			y2[j] = y[j] + h/2*k1[j]
		}
		k2 := f(t+h/2, y2, historia(t+h/2-tau))
		y3 := make([]float64, d)
		for j := range y3 {
			y3[j] = y[j] + h/2*k2[j]
		}
		k3 := f(t+h/2, y3, historia(t+h/2-tau))
		y4 := make([]float64, d)
		for j := range y4 {
			y4[j] = y[j] + h*k3[j]
		}
		k4 := f(t+h, y4, historia(t+h-tau))
		siguiente := make([]float64, d)
		for j := range siguiente {
			siguiente[j] = y[j] + h/6*(k1[j]+2*k2[j]+2*k3[j]+k4[j])
		}
		estados[paso+1] = siguiente
	}
	return &SolucionODE{Tiempos: tiempos, Y: estados, Pasos: pasos, Metodo: "DDE RK4 paso fijo, historia lineal"}, nil
}

// TRBDF2Adaptativo integra sistemas rígidos con TR-BDF2 (SDIRK de dos
// etapas: trapezoidal hasta gamma=2-sqrt(2) y BDF2 hasta el final,
// L-estable y de orden 2, rígidamente exacto en la última etapa) con
// Newton simplificado de Jacobiano numérico congelado por paso y
// adaptatividad por duplicación de paso con extrapolación. Es el motor
// recomendado para rigidez con forzamiento, donde el Rosenbrock de dos
// etapas de esta casa sufre reducción de orden (límite declarado).
func TRBDF2Adaptativo(f FuncionODE, y0 []float64, tiempos []float64, opciones OpcionesODE) (*SolucionODE, error) {
	if err := prepararODE(f, y0, tiempos, opciones); err != nil {
		return nil, err
	}
	atol, rtol, maxPasos := tolerancias(opciones)
	d := len(y0)
	gamma := 2 - math.Sqrt2
	dd := gamma / 2
	coefA := 1 / (gamma * (2 - gamma))
	coefB := -((1 - gamma) * (1 - gamma)) / (gamma * (2 - gamma))
	unPaso := func(t float64, y []float64, h float64) []float64 {
		J := jacobianoNumerico(f, t, y)
		M := identidad(d)
		for i := 0; i < d; i++ {
			for j := 0; j < d; j++ {
				M[i][j] -= dd * h * J[i][j]
			}
		}
		// Etapa 1 trapezoidal: Y1 = y + dd*h*(f(y)+f(t+gamma h, Y1)).
		f0 := f(t, y)
		Y1 := append([]float64(nil), y...)
		for iter := 0; iter < 25; iter++ {
			f1 := f(t+gamma*h, Y1)
			G := make([]float64, d)
			for i := range G {
				G[i] = Y1[i] - y[i] - dd*h*(f0[i]+f1[i])
			}
			delta, _, _, err := resolver(M, G)
			if err != nil {
				break
			}
			norma := 0.0
			for i := range Y1 {
				Y1[i] -= delta[i]
				norma = math.Max(norma, math.Abs(delta[i]))
			}
			if norma < 1e-13 {
				break
			}
		}
		// Etapa 2 BDF2: Y2 = A*Y1 + B*y + dd*h*f(t+h, Y2).
		base := make([]float64, d)
		for i := range base {
			base[i] = coefA*Y1[i] + coefB*y[i]
		}
		Y2 := append([]float64(nil), Y1...)
		for iter := 0; iter < 25; iter++ {
			f2 := f(t+h, Y2)
			G := make([]float64, d)
			for i := range G {
				G[i] = Y2[i] - base[i] - dd*h*f2[i]
			}
			delta, _, _, err := resolver(M, G)
			if err != nil {
				break
			}
			norma := 0.0
			for i := range Y2 {
				Y2[i] -= delta[i]
				norma = math.Max(norma, math.Abs(delta[i]))
			}
			if norma < 1e-13 {
				break
			}
		}
		return Y2
	}
	paso := func(t float64, y []float64, h float64) ([]float64, []float64) {
		completo := unPaso(t, y, h)
		mitad := unPaso(t, y, h/2)
		mitad = unPaso(t+h/2, mitad, h/2)
		errVec := make([]float64, d)
		extrapolado := make([]float64, d)
		for i := range errVec {
			errVec[i] = (mitad[i] - completo[i]) / 3
			extrapolado[i] = mitad[i] + errVec[i]
		}
		return extrapolado, errVec
	}
	return integrarAdaptativo(paso, 3, y0, tiempos, opciones, atol, rtol, maxPasos, "TR-BDF2 adaptativo (Newton simplificado)")
}

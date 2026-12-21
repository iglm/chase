package cienciageneral

import (
	"math"
	"sort"
)

// AUDPC calcula el área bajo la curva de progreso de la enfermedad por
// trapecios. tiempos crecientes (días), severidad en proporción o %
// (misma unidad en la salida: severidad·día).
func AUDPC(tiempos, severidad []float64) (float64, error) {
	if len(tiempos) != len(severidad) || len(tiempos) < 2 {
		return 0, errf("tiempos y severidad deben coincidir y ser >= 2")
	}
	area := 0.0
	for i := 1; i < len(tiempos); i++ {
		if tiempos[i] <= tiempos[i-1] {
			return 0, errf("tiempos no estrictamente crecientes en %d", i)
		}
		area += 0.5 * (severidad[i] + severidad[i-1]) * (tiempos[i] - tiempos[i-1])
	}
	return area, nil
}

// AUDPCRelativo divide por el área máxima posible (severidad máxima
// teórica, p. ej. 1 o 100, por la duración total): queda en [0,1] si la
// severidad respeta ese máximo.
func AUDPCRelativo(tiempos, severidad []float64, severidadMaxima float64) (float64, error) {
	if severidadMaxima <= 0 {
		return 0, errf("severidadMaxima debe ser > 0")
	}
	a, err := AUDPC(tiempos, severidad)
	if err != nil {
		return 0, err
	}
	return a / (severidadMaxima * (tiempos[len(tiempos)-1] - tiempos[0])), nil
}

// AUDPS es el área bajo la escalera de progreso (Simko & Piepho): pondera
// la primera y última observación con medio intervalo extra, menos sesgo
// que AUDPC con pocas evaluaciones.
func AUDPS(tiempos, severidad []float64) (float64, error) {
	a, err := AUDPC(tiempos, severidad)
	if err != nil {
		return 0, err
	}
	n := len(tiempos)
	return a + 0.5*(severidad[0]*(tiempos[1]-tiempos[0])+
		severidad[n-1]*(tiempos[n-1]-tiempos[n-2])), nil
}

// TasaAparenteInfeccion estima r de Vanderplank por regresión lineal de
// logit(severidad) contra tiempo (severidad en proporción (0,1); los
// valores 0/1 se recortan a epsilon declarado).
func TasaAparenteInfeccion(tiempos, severidad []float64) (r, intercepto, r2 float64, err error) {
	if len(tiempos) != len(severidad) || len(tiempos) < 3 {
		return 0, 0, 0, errf("se necesitan >= 3 evaluaciones")
	}
	const eps = 1e-4
	logit := make([]float64, len(severidad))
	for i, s := range severidad {
		if s < 0 || s > 1 {
			return 0, 0, 0, errf("severidad fuera de [0,1] en %d (use proporción)", i)
		}
		sc := math.Min(1-eps, math.Max(eps, s))
		logit[i] = math.Log(sc / (1 - sc))
	}
	intercepto, r, r2 = regresionSimple(tiempos, logit)
	return r, intercepto, r2, nil
}

func regresionSimple(x, y []float64) (intercepto, pendiente, r2 float64) {
	mx, my := media(x), media(y)
	sxy, sxx, syy := 0.0, 0.0, 0.0
	for i := range x {
		sxy += (x[i] - mx) * (y[i] - my)
		sxx += (x[i] - mx) * (x[i] - mx)
		syy += (y[i] - my) * (y[i] - my)
	}
	if sxx == 0 {
		return my, 0, 0
	}
	pendiente = sxy / sxx
	intercepto = my - pendiente*mx
	if syy > 0 {
		r2 = sxy * sxy / (sxx * syy)
	}
	return intercepto, pendiente, r2
}

// AjusteLogisticoEpidemia ajusta severidad(t) = K / (1+exp(-r(t-t0))) por
// mínimos cuadrados no lineales (BFGS, gradiente numérico).
type AjusteLogisticoEpidemia struct {
	K, R, T0 float64
	RMSE     float64
}

func AjustarLogisticaEpidemia(tiempos, severidad []float64) (*AjusteLogisticoEpidemia, error) {
	if len(tiempos) != len(severidad) || len(tiempos) < 4 {
		return nil, errf("se necesitan >= 4 evaluaciones")
	}
	maxS := 0.0
	for _, s := range severidad {
		if s > maxS {
			maxS = s
		}
	}
	if maxS <= 0 {
		return nil, errf("severidad máxima nula")
	}
	objetivo := func(p []float64) float64 {
		K, r, t0 := math.Exp(p[0]), math.Exp(p[1]), p[2]
		sse := 0.0
		for i := range tiempos {
			pred := K / (1 + math.Exp(-r*(tiempos[i]-t0)))
			sse += (severidad[i] - pred) * (severidad[i] - pred)
		}
		return sse
	}
	inicio := []float64{math.Log(maxS * 1.05), math.Log(0.1), mediana(tiempos)}
	p, sse, _ := bfgs(objetivo, inicio, 300)
	return &AjusteLogisticoEpidemia{
		K: math.Exp(p[0]), R: math.Exp(p[1]), T0: p[2],
		RMSE: math.Sqrt(sse / float64(len(tiempos))),
	}, nil
}

// Predice la severidad logística en t.
func (a *AjusteLogisticoEpidemia) Predice(t float64) float64 {
	return a.K / (1 + math.Exp(-a.R*(t-a.T0)))
}

// ordenarPares ordena x,y por x (utilidad interna).
func ordenarPares(x, y []float64) {
	idx := make([]int, len(x))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return x[idx[a]] < x[idx[b]] })
	xc := append([]float64(nil), x...)
	yc := append([]float64(nil), y...)
	for i, id := range idx {
		x[i], y[i] = xc[id], yc[id]
	}
}

package optimizacion

import (
	"fmt"
	"math"
	"sort"
)

// --- Capacidad 51: Monte Carlo con semilla ---------------------------------

// RNG es un generador determinista SplitMix64 propio: la misma semilla da
// la misma secuencia en cualquier plataforma y versión de Go, a diferencia
// de depender del algoritmo interno de math/rand. No es criptográfico.
type RNG struct {
	state    uint64
	hasSpare bool
	spare    float64
}

// NewRNG crea un generador con la semilla dada.
func NewRNG(seed uint64) *RNG { return &RNG{state: seed} }

// Uint64 devuelve el siguiente entero de 64 bits (SplitMix64).
func (r *RNG) Uint64() uint64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Float64 devuelve un uniforme en [0,1) con 53 bits de precisión.
func (r *RNG) Float64() float64 {
	return float64(r.Uint64()>>11) * (1.0 / (1 << 53))
}

// Uniform devuelve un uniforme en [a,b).
func (r *RNG) Uniform(a, b float64) float64 { return a + (b-a)*r.Float64() }

// NormFloat64 devuelve una normal estándar por Box–Muller (la segunda
// mitad de cada par se guarda para la llamada siguiente).
func (r *RNG) NormFloat64() float64 {
	if r.hasSpare {
		r.hasSpare = false
		return r.spare
	}
	u1 := 1 - r.Float64() // (0,1], nunca 0
	u2 := r.Float64()
	radius := math.Sqrt(-2 * math.Log(u1))
	theta := 2 * math.Pi * u2
	r.spare = radius * math.Sin(theta)
	r.hasSpare = true
	return radius * math.Cos(theta)
}

// Normal devuelve una muestra N(mean, sd²).
func (r *RNG) Normal(mean, sd float64) float64 { return mean + sd*r.NormFloat64() }

// LogNormal devuelve exp(N(mu, sigma²)): precios e ingresos con cola derecha.
func (r *RNG) LogNormal(mu, sigma float64) float64 {
	return math.Exp(mu + sigma*r.NormFloat64())
}

// Triangular devuelve una muestra triangular en [a,b] con moda mode, la
// distribución de tres puntos típica de estimaciones de campo
// (pesimista, probable, optimista).
func (r *RNG) Triangular(a, mode, b float64) float64 {
	u := r.Float64()
	c := (mode - a) / (b - a)
	if u < c {
		return a + math.Sqrt(u*(b-a)*(mode-a))
	}
	return b - math.Sqrt((1-u)*(b-a)*(b-mode))
}

// Exponential devuelve una muestra exponencial de tasa rate (media 1/rate).
func (r *RNG) Exponential(rate float64) float64 {
	return -math.Log(1-r.Float64()) / rate
}

// Bernoulli devuelve true con probabilidad p.
func (r *RNG) Bernoulli(p float64) bool { return r.Float64() < p }

// Summary resume una muestra de Monte Carlo. SD es la desviación muestral
// (ddof=1; 0 si n==1) y los percentiles usan interpolación lineal tipo 7
// (la de numpy por defecto).
type Summary struct {
	N    int
	Mean float64
	SD   float64
	Min  float64
	Max  float64
	P5   float64
	P25  float64
	P50  float64
	P75  float64
	P95  float64
}

// Summarize resume una muestra ya generada.
func Summarize(samples []float64) (Summary, error) {
	if len(samples) == 0 {
		return Summary{}, errEmpty
	}
	if err := checkFiniteSlice("samples", samples); err != nil {
		return Summary{}, err
	}
	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)
	m := mean(samples)
	sd := 0.0
	if len(samples) > 1 {
		ss := 0.0
		for _, x := range samples {
			ss += (x - m) * (x - m)
		}
		sd = math.Sqrt(ss / float64(len(samples)-1))
	}
	pct := func(q float64) float64 {
		pos := q * float64(len(sorted)-1)
		lo := int(math.Floor(pos))
		hi := int(math.Ceil(pos))
		if lo == hi {
			return sorted[lo]
		}
		return sorted[lo] + (pos-float64(lo))*(sorted[hi]-sorted[lo])
	}
	return Summary{
		N: len(samples), Mean: m, SD: sd,
		Min: sorted[0], Max: sorted[len(sorted)-1],
		P5: pct(0.05), P25: pct(0.25), P50: pct(0.50), P75: pct(0.75), P95: pct(0.95),
	}, nil
}

// Simulate corre n réplicas de sampler con un RNG de la semilla dada y
// resume el resultado: la misma (n, seed, sampler) da siempre el mismo
// resumen. El sampler compone las distribuciones del RNG, p. ej. ingreso =
// precio lognormal × cosecha triangular − costos.
func Simulate(n int, seed uint64, sampler func(*RNG) float64) (Summary, error) {
	if n < 1 {
		return Summary{}, fmt.Errorf("n debe ser >= 1, no %d", n)
	}
	if sampler == nil {
		return Summary{}, fmt.Errorf("sampler nulo")
	}
	rng := NewRNG(seed)
	samples := make([]float64, n)
	for i := range samples {
		samples[i] = sampler(rng)
	}
	return Summarize(samples)
}

// SimulateNormal resume n muestras N(mean, sd²) con semilla.
func SimulateNormal(n int, seed uint64, mean, sd float64) (Summary, error) {
	if sd < 0 || !finite(mean) || !finite(sd) {
		return Summary{}, fmt.Errorf("mean/sd inválidos: %v, %v", mean, sd)
	}
	return Simulate(n, seed, func(r *RNG) float64 { return r.Normal(mean, sd) })
}

// SimulateTriangular resume n muestras triangulares (a, mode, b) con semilla.
func SimulateTriangular(n int, seed uint64, a, mode, b float64) (Summary, error) {
	if !(a <= mode && mode <= b && a < b) || !finite(a) || !finite(b) {
		return Summary{}, fmt.Errorf("triangular inválida: a=%v mode=%v b=%v", a, mode, b)
	}
	return Simulate(n, seed, func(r *RNG) float64 { return r.Triangular(a, mode, b) })
}

// SimulateLogNormal resume n muestras lognormales (mu, sigma) con semilla.
func SimulateLogNormal(n int, seed uint64, mu, sigma float64) (Summary, error) {
	if sigma < 0 || !finite(mu) || !finite(sigma) {
		return Summary{}, fmt.Errorf("mu/sigma inválidos: %v, %v", mu, sigma)
	}
	return Simulate(n, seed, func(r *RNG) float64 { return r.LogNormal(mu, sigma) })
}

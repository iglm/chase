package glmm

import (
	"math"
	"math/rand"
	"testing"
)

// Paridad sintética: datos generados con beta y sigma conocidos.
func TestPoissonRecuperaParametros(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	G, porGrupo := 30, 20
	betaReal := []float64{0.5, 0.8}
	sigmaReal := 0.6
	u := make([]float64, G)
	for g := range u {
		u[g] = rng.NormFloat64() * sigmaReal
	}
	var d Datos
	for g := 0; g < G; g++ {
		for i := 0; i < porGrupo; i++ {
			x := rng.NormFloat64()
			mu := math.Exp(betaReal[0] + betaReal[1]*x + u[g])
			// Poisson por inversión simple (mu moderado)
			L, k, p := math.Exp(-mu), 0, 1.0
			for {
				p *= rng.Float64()
				if p <= L {
					break
				}
				k++
			}
			d.Y = append(d.Y, float64(k))
			d.X = append(d.X, []float64{1, x})
			d.Grupo = append(d.Grupo, g)
		}
	}
	res, err := Ajustar(d, Opciones{Familia: Poisson})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.Beta[1]-betaReal[1]) > 0.2 {
		t.Errorf("beta1=%.3f, real %.3f", res.Beta[1], betaReal[1])
	}
	if math.Abs(res.Beta[0]-betaReal[0]) > 0.25 {
		t.Errorf("beta0=%.3f, real %.3f", res.Beta[0], betaReal[0])
	}
	if res.Sigma < 0.3 || res.Sigma > 1.0 {
		t.Errorf("sigma=%.3f, real %.3f", res.Sigma, sigmaReal)
	}
	if res.ErrorEstandar[1] <= 0 || res.ErrorEstandar[1] > 0.3 {
		t.Errorf("EE implausible: %v", res.ErrorEstandar)
	}
	t.Logf("beta=%v sigma=%.3f AIC=%.1f conv=%v", res.Beta, res.Sigma, res.AIC, res.Convergio)
}

func TestBinomialYCeroInflado(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	G, porGrupo := 20, 15
	var d Datos
	for g := 0; g < G; g++ {
		u := rng.NormFloat64() * 0.5
		for i := 0; i < porGrupo; i++ {
			x := float64(i % 2)
			p := 1 / (1 + math.Exp(-(-0.5 + 1.2*x + u)))
			exitos := 0
			for k := 0; k < 20; k++ {
				if rng.Float64() < p {
					exitos++
				}
			}
			d.Y = append(d.Y, float64(exitos))
			d.X = append(d.X, []float64{1, x})
			d.Grupo = append(d.Grupo, g)
			d.Ensayos = append(d.Ensayos, 20)
		}
	}
	res, err := Ajustar(d, Opciones{Familia: Binomial})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.Beta[1]-1.2) > 0.45 {
		t.Errorf("beta1 binomial=%.3f real 1.2", res.Beta[1])
	}

	// cero-inflado: 40% ceros estructurales
	var dz Datos
	for g := 0; g < 25; g++ {
		u := rng.NormFloat64() * 0.4
		for i := 0; i < 20; i++ {
			y := 0.0
			if rng.Float64() > 0.4 {
				mu := math.Exp(1.0 + u)
				L, k, p := math.Exp(-mu), 0, 1.0
				for {
					p *= rng.Float64()
					if p <= L {
						break
					}
					k++
				}
				y = float64(k)
			}
			dz.Y = append(dz.Y, y)
			dz.X = append(dz.X, []float64{1})
			dz.Grupo = append(dz.Grupo, g)
		}
	}
	rz, err := Ajustar(dz, Opciones{Familia: Poisson, CeroInflado: true})
	if err != nil {
		t.Fatal(err)
	}
	if rz.PiCero < 0.15 || rz.PiCero > 0.65 {
		t.Errorf("pi=%.3f real ~0.4", rz.PiCero)
	}
	t.Logf("binomial beta=%v sigma=%.3f | ZIP pi=%.3f beta0=%.3f", res.Beta, res.Sigma, rz.PiCero, rz.Beta[0])
}

func TestLimites(t *testing.T) {
	d := Datos{Y: []float64{1, 2}, X: [][]float64{{1}, {1}}, Grupo: []int{0, 0}}
	if _, err := Ajustar(d, Opciones{Familia: Poisson}); err == nil {
		t.Fatal("1 grupo debió fallar")
	}
}

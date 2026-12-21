package cienciageneral

import (
	"errors"
	"math"
	"testing"
)

func TestRK45Adaptativo(t *testing.T) {
	// Decaimiento exponencial y oscilador armónico (energía conservada).
	f := func(t float64, y []float64) []float64 { return []float64{-2 * y[0]} }
	sol, err := RK45Adaptativo(f, []float64{3}, []float64{0, 0.5, 1, 2}, OpcionesODE{})
	if err != nil {
		t.Fatal(err)
	}
	for i, tt := range sol.Tiempos {
		cerca(t, "RK45 exponencial", sol.Y[i][0], 3*math.Exp(-2*tt), 1e-6)
	}
	osc := func(t float64, y []float64) []float64 { return []float64{y[1], -y[0]} }
	tiempos := make([]float64, 21)
	for i := range tiempos {
		tiempos[i] = float64(i) * math.Pi / 10
	}
	solOsc, err := RK45Adaptativo(osc, []float64{1, 0}, tiempos, OpcionesODE{ToleranciaAbs: 1e-10, ToleranciaRel: 1e-9})
	if err != nil {
		t.Fatal(err)
	}
	ultimo := solOsc.Y[len(solOsc.Y)-1]
	cerca(t, "oscilador x(2pi)", ultimo[0], 1, 1e-6)
	cerca(t, "oscilador v(2pi)", ultimo[1], 0, 1e-6)
	// Logístico con solución analítica.
	logistico := func(t float64, y []float64) []float64 { return []float64{0.8 * y[0] * (1 - y[0]/100)} }
	solLog, err := RK45Adaptativo(logistico, []float64{5}, []float64{0, 5, 10}, OpcionesODE{})
	if err != nil {
		t.Fatal(err)
	}
	esperado := 100 / (1 + 19*math.Exp(-0.8*10))
	cerca(t, "logístico", solLog.Y[2][0], esperado, 1e-5)
}

func TestRosenbrockRigido(t *testing.T) {
	// Problema rígido lineal: y' = -1000 (y - cos t) - sin t, solución cos t.
	f := func(t float64, y []float64) []float64 {
		return []float64{-1000*(y[0]-math.Cos(t)) - math.Sin(t)}
	}
	sol, err := Rosenbrock(f, []float64{1}, []float64{0, 0.5, 1, 2, 5}, OpcionesODE{ToleranciaAbs: 1e-8, ToleranciaRel: 1e-6})
	if err != nil {
		t.Fatal(err)
	}
	for i, tt := range sol.Tiempos {
		if math.Abs(sol.Y[i][0]-math.Cos(tt)) > 0.01 {
			t.Errorf("Rosenbrock t=%.1f: %.6f vs cos=%.6f", tt, sol.Y[i][0], math.Cos(tt))
		}
	}
	// Límite declarado: el Rosenbrock de dos etapas sufre reducción de
	// orden en rigidez forzada (muchos pasos, precisión correcta); el
	// motor eficiente para ese caso es TR-BDF2, verificado abajo.
	trbdf2, err := TRBDF2Adaptativo(f, []float64{1}, []float64{0, 0.5, 1, 2, 5}, OpcionesODE{ToleranciaAbs: 1e-8, ToleranciaRel: 1e-6})
	if err != nil {
		t.Fatal(err)
	}
	for i, tt := range trbdf2.Tiempos {
		if math.Abs(trbdf2.Y[i][0]-math.Cos(tt)) > 0.001 {
			t.Errorf("TR-BDF2 t=%.1f: %.6f vs cos=%.6f", tt, trbdf2.Y[i][0], math.Cos(tt))
		}
	}
	if trbdf2.Pasos > 500 {
		t.Errorf("TR-BDF2 usó %d pasos en problema rígido forzado", trbdf2.Pasos)
	}
	// Van der Pol moderadamente rígido mu=10: acotado, sin explotar.
	vdp := func(t float64, y []float64) []float64 {
		return []float64{y[1], 10*(1-y[0]*y[0])*y[1] - y[0]}
	}
	solVDP, err := Rosenbrock(vdp, []float64{2, 0}, []float64{0, 5, 10, 20}, OpcionesODE{})
	if err != nil {
		t.Fatal(err)
	}
	for _, estado := range solVDP.Y {
		if math.IsNaN(estado[0]) || math.Abs(estado[0]) > 3 {
			t.Errorf("Van der Pol fuera de rango: %v", estado)
		}
	}
}

func TestSDEOrnsteinUhlenbeck(t *testing.T) {
	// OU: dy = -1.5 y dt + 0.8 dW; varianza estacionaria = 0.64/(2*1.5)=0.213.
	f := func(t float64, y []float64) ([]float64, []float64) {
		return []float64{-1.5 * y[0]}, []float64{0.8}
	}
	sol, err := SDE(f, []float64{2}, 0, 5, 500, 4000, false, 17)
	if err != nil {
		t.Fatal(err)
	}
	mediaFinal := sol.Media[len(sol.Media)-1][0]
	// Media teórica 2 exp(-7.5) ~ 0.001.
	if math.Abs(mediaFinal) > 0.05 {
		t.Errorf("OU media final %.3f", mediaFinal)
	}
	deFinal := sol.Desviacion[len(sol.Desviacion)-1][0]
	if math.Abs(deFinal-math.Sqrt(0.2133)) > 0.06 {
		t.Errorf("OU DE final %.3f (teórica %.3f)", deFinal, math.Sqrt(0.2133))
	}
	// GBM con Milstein: E[y] = y0 exp(mu t).
	gbm := func(t float64, y []float64) ([]float64, []float64) {
		return []float64{0.1 * y[0]}, []float64{0.3 * y[0]}
	}
	solGBM, err := SDE(gbm, []float64{100}, 0, 1, 200, 4000, true, 23)
	if err != nil {
		t.Fatal(err)
	}
	mediaGBM := solGBM.Media[len(solGBM.Media)-1][0]
	esperada := 100 * math.Exp(0.1)
	if math.Abs(mediaGBM-esperada) > 4 {
		t.Errorf("GBM media %.1f (teórica %.1f)", mediaGBM, esperada)
	}
}

func TestDDE(t *testing.T) {
	// y' = -y(t-1), historia 1: solución por tramos, y(1)=0, y(2)=-0.5.
	f := func(t float64, y, yRet []float64) []float64 { return []float64{-yRet[0]} }
	sol, err := DDE(f, []float64{1}, 0, 2, 1, 2000)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "DDE y(1)", sol.Y[1000][0], 0, 0.01)
	cerca(t, "DDE y(2)", sol.Y[2000][0], -0.5, 0.01)
	// Logístico con retardo: converge a K con oscilaciones amortiguadas.
	logRet := func(t float64, y, yRet []float64) []float64 {
		return []float64{0.5 * y[0] * (1 - yRet[0]/100)}
	}
	sol2, err := DDE(logRet, []float64{10}, 0, 60, 2, 6000)
	if err != nil {
		t.Fatal(err)
	}
	ultimo := sol2.Y[len(sol2.Y)-1][0]
	if math.Abs(ultimo-100) > 15 {
		t.Errorf("DDE logístico final %.1f (K=100)", ultimo)
	}
}

func TestMCMCMetropolisYHMC(t *testing.T) {
	// Posterior normal bivariada conocida: media (1,-2), cov [[1,0.6],[0.6,2]].
	mediaV := []float64{1, -2}
	cov := [][]float64{{1, 0.6}, {0.6, 2}}
	inv, err := inversa(cov)
	if err != nil {
		t.Fatal(err)
	}
	logPost := func(theta []float64) float64 {
		d0, d1 := theta[0]-mediaV[0], theta[1]-mediaV[1]
		return -0.5 * (inv[0][0]*d0*d0 + (inv[0][1]+inv[1][0])*d0*d1 + inv[1][1]*d1*d1)
	}
	inicios := [][]float64{{0, 0}, {2, -4}, {-1, 0}, {3, -1}}
	res, err := MetropolisAdaptativo(logPost, inicios, OpcionesMCMC{
		Cadenas: 4, Iteraciones: 3000, Calentamiento: 1500, Semilla: 42,
	})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "MCMC media0", res.Media[0], 1, 0.12)
	cerca(t, "MCMC media1", res.Media[1], -2, 0.18)
	cerca(t, "MCMC DE0", res.Desviacion[0], 1, 0.12)
	cerca(t, "MCMC DE1", res.Desviacion[1], math.Sqrt2, 0.18)
	for j := 0; j < 2; j++ {
		if res.Rhat[j] > 1.05 {
			t.Errorf("R-hat[%d]=%.3f", j, res.Rhat[j])
		}
		if res.ESS[j] < 400 {
			t.Errorf("ESS[%d]=%.0f demasiado bajo", j, res.ESS[j])
		}
		if !(res.Cuantiles[j][0] < res.Cuantiles[j][2] && res.Cuantiles[j][2] < res.Cuantiles[j][4]) {
			t.Errorf("cuantiles desordenados param %d", j)
		}
	}
	if res.TasaAceptacion < 0.1 || res.TasaAceptacion > 0.6 {
		t.Errorf("aceptación Metropolis %.2f", res.TasaAceptacion)
	}
	// HMC sobre la misma posterior.
	resHMC, err := HMC(logPost, nil, inicios, OpcionesMCMC{
		Cadenas: 4, Iteraciones: 2000, Calentamiento: 800, Semilla: 7,
	}, 12, 0.15)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "HMC media0", resHMC.Media[0], 1, 0.12)
	cerca(t, "HMC media1", resHMC.Media[1], -2, 0.18)
	if resHMC.Rhat[0] > 1.05 || resHMC.Rhat[1] > 1.05 {
		t.Errorf("HMC R-hat %v", resHMC.Rhat)
	}
	if resHMC.TasaAceptacion < 0.5 {
		t.Errorf("aceptación HMC %.2f", resHMC.TasaAceptacion)
	}
}

func TestOptimizacionGlobalYMultiobjetivo(t *testing.T) {
	// Rastrigin 3D: mínimo global 0 en el origen.
	rastrigin := func(x []float64) float64 {
		suma := 10 * float64(len(x))
		for _, v := range x {
			suma += v*v - 10*math.Cos(2*math.Pi*v)
		}
		return suma
	}
	lim := Limites{Min: []float64{-5, -5, -5}, Max: []float64{5, 5, 5}}
	res, err := EvolucionDiferencial(rastrigin, lim, 45, 250, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Valor > 0.1 {
		t.Errorf("DE Rastrigin valor %.4f en %v", res.Valor, res.X)
	}
	// Rosenbrock 2D por recocido.
	rosen := func(x []float64) float64 {
		return (1-x[0])*(1-x[0]) + 100*(x[1]-x[0]*x[0])*(x[1]-x[0]*x[0])
	}
	resSA, err := RecocidoSimulado(rosen, Limites{Min: []float64{-2, -2}, Max: []float64{2, 2}}, 30000, 5)
	if err != nil {
		t.Fatal(err)
	}
	if resSA.Valor > 0.05 {
		t.Errorf("recocido Rosenbrock valor %.4f en %v", resSA.Valor, resSA.X)
	}
	// ZDT1: f1=x1, f2=g(1-sqrt(x1/g)), frente f2=1-sqrt(f1).
	zdt1 := func(x []float64) []float64 {
		g := 1.0
		for i := 1; i < len(x); i++ {
			g += 9 * x[i] / float64(len(x)-1)
		}
		return []float64{x[0], g * (1 - math.Sqrt(x[0]/g))}
	}
	limZ := Limites{Min: []float64{0, 0, 0, 0, 0}, Max: []float64{1, 1, 1, 1, 1}}
	frente, err := NSGAII(zdt1, limZ, 60, 150, 9)
	if err != nil {
		t.Fatal(err)
	}
	if len(frente) < 10 {
		t.Fatalf("frente NSGA-II con %d puntos", len(frente))
	}
	// Cercanía al frente verdadero y no dominancia interna.
	for _, p := range frente {
		esperadoF2 := 1 - math.Sqrt(p.Objetivos[0])
		if math.Abs(p.Objetivos[1]-esperadoF2) > 0.08 {
			t.Errorf("punto fuera del frente: f=%v esperado f2=%.3f", p.Objetivos, esperadoF2)
		}
	}
	hv := Hipervolumen2D(frente, [2]float64{1.1, 1.1})
	// HV verdadero aprox integral: ~0.876 con referencia (1.1,1.1)... cota inferior segura.
	if hv < 0.7 {
		t.Errorf("hipervolumen %.3f demasiado bajo", hv)
	}
}

func TestLouvainComunidades(t *testing.T) {
	// Dos triángulos densos unidos por una arista débil + un nodo puente.
	aristas := []Arista{
		{0, 1, 3}, {1, 2, 3}, {0, 2, 3},
		{3, 4, 3}, {4, 5, 3}, {3, 5, 3},
		{2, 3, 0.2},
	}
	res, err := Louvain(6, aristas, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.NumComunidades != 2 {
		t.Fatalf("comunidades %d: %v", res.NumComunidades, res.Comunidad)
	}
	if res.Comunidad[0] != res.Comunidad[1] || res.Comunidad[1] != res.Comunidad[2] ||
		res.Comunidad[3] != res.Comunidad[4] || res.Comunidad[4] != res.Comunidad[5] ||
		res.Comunidad[0] == res.Comunidad[3] {
		t.Errorf("partición Louvain inesperada: %v", res.Comunidad)
	}
	if res.Modularidad < 0.45 {
		t.Errorf("modularidad %.3f", res.Modularidad)
	}
	// Anillo de 4 cliques de 4 nodos.
	var aristas2 []Arista
	for c := 0; c < 4; c++ {
		base := c * 4
		for i := 0; i < 4; i++ {
			for j := i + 1; j < 4; j++ {
				aristas2 = append(aristas2, Arista{base + i, base + j, 2})
			}
		}
		aristas2 = append(aristas2, Arista{base + 3, ((c + 1) % 4) * 4, 0.1})
	}
	res2, err := Louvain(16, aristas2, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if res2.NumComunidades != 4 {
		t.Errorf("comunidades en anillo de cliques: %d (%v)", res2.NumComunidades, res2.Comunidad)
	}
}

func TestMILPFueraDeclarado(t *testing.T) {
	_, _, err := ResolverMILP(ProblemaMILP{C: []float64{1}})
	if err == nil || !errors.Is(err, ErrFuera) {
		t.Fatalf("MILP debe devolver ErrFuera, obtuvo %v", err)
	}
}

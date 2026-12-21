package cienciageneral

import "math"

// ResultadoAMMI resume un análisis AMMI (efectos principales aditivos e
// interacción multiplicativa) o GGE de una tabla genotipo x ambiente
// completa (sin faltantes; límite declarado).
type ResultadoAMMI struct {
	MediaGeneral      float64
	MediasGenotipo    []float64
	MediasAmbiente    []float64
	ValoresSingulares []float64
	// PorcentajeVarianza de cada eje sobre la suma de cuadrados modelada
	// (interacción en AMMI; genotipo+interacción en GGE).
	PorcentajeVarianza []float64
	// PuntajesGenotipo[g][eje], PuntajesAmbiente[a][eje] con escalado
	// simétrico sqrt(singular): el producto reconstruye la matriz modelada.
	PuntajesGenotipo [][]float64
	PuntajesAmbiente [][]float64
	// ASV (AMMI stability value) por genotipo; solo AMMI, NaN en GGE.
	ASV []float64
	// Reconstruida es la tabla ajustada con todos los ejes.
	Reconstruida [][]float64
}

// AMMI descompone la interacción genotipo x ambiente por SVD propia.
func AMMI(tabla [][]float64) (*ResultadoAMMI, error) {
	g, e, err := validarMatriz(tabla, "tabla")
	if err != nil {
		return nil, err
	}
	if g < 2 || e < 2 {
		return nil, errf("se necesitan >= 2 genotipos y >= 2 ambientes")
	}
	res := &ResultadoAMMI{
		MediasGenotipo: make([]float64, g),
		MediasAmbiente: make([]float64, e),
	}
	suma := 0.0
	for i := range tabla {
		for j, v := range tabla[i] {
			res.MediasGenotipo[i] += v / float64(e)
			res.MediasAmbiente[j] += v / float64(g)
			suma += v
		}
	}
	res.MediaGeneral = suma / float64(g*e)
	interaccion := make([][]float64, g)
	for i := range interaccion {
		interaccion[i] = make([]float64, e)
		for j := range interaccion[i] {
			interaccion[i][j] = tabla[i][j] - res.MediasGenotipo[i] - res.MediasAmbiente[j] + res.MediaGeneral
		}
	}
	U, s, V, err := SVDPropia(interaccion)
	if err != nil {
		return nil, err
	}
	res.ValoresSingulares = s
	total := 0.0
	for _, v := range s {
		total += v * v
	}
	res.PorcentajeVarianza = make([]float64, len(s))
	for k, v := range s {
		if total > 0 {
			res.PorcentajeVarianza[k] = 100 * v * v / total
		}
	}
	res.PuntajesGenotipo = puntajesSimetricos(U, s)
	res.PuntajesAmbiente = puntajesSimetricos(V, s)
	// ASV de Purchase: ponderación SS1/SS2 sobre IPC1.
	res.ASV = make([]float64, g)
	for i := 0; i < g; i++ {
		ipc1, ipc2 := 0.0, 0.0
		if len(s) > 0 {
			ipc1 = res.PuntajesGenotipo[i][0]
		}
		if len(s) > 1 {
			ipc2 = res.PuntajesGenotipo[i][1]
		}
		razon := 1.0
		if len(s) > 1 && s[1] > 0 {
			razon = (s[0] * s[0]) / (s[1] * s[1])
		}
		res.ASV[i] = math.Sqrt(math.Pow(razon*ipc1, 2) + ipc2*ipc2)
	}
	res.Reconstruida = reconstruir(tabla, func(i, j int) float64 {
		return res.MediasGenotipo[i] + res.MediasAmbiente[j] - res.MediaGeneral
	}, U, s, V)
	return res, nil
}

// GGE descompone genotipo + interacción centrando por ambiente.
func GGE(tabla [][]float64) (*ResultadoAMMI, error) {
	g, e, err := validarMatriz(tabla, "tabla")
	if err != nil {
		return nil, err
	}
	if g < 2 || e < 2 {
		return nil, errf("se necesitan >= 2 genotipos y >= 2 ambientes")
	}
	res := &ResultadoAMMI{
		MediasGenotipo: make([]float64, g),
		MediasAmbiente: make([]float64, e),
	}
	suma := 0.0
	for i := range tabla {
		for j, v := range tabla[i] {
			res.MediasGenotipo[i] += v / float64(e)
			res.MediasAmbiente[j] += v / float64(g)
			suma += v
		}
	}
	res.MediaGeneral = suma / float64(g*e)
	centrada := make([][]float64, g)
	for i := range centrada {
		centrada[i] = make([]float64, e)
		for j := range centrada[i] {
			centrada[i][j] = tabla[i][j] - res.MediasAmbiente[j]
		}
	}
	U, s, V, err := SVDPropia(centrada)
	if err != nil {
		return nil, err
	}
	res.ValoresSingulares = s
	total := 0.0
	for _, v := range s {
		total += v * v
	}
	res.PorcentajeVarianza = make([]float64, len(s))
	for k, v := range s {
		if total > 0 {
			res.PorcentajeVarianza[k] = 100 * v * v / total
		}
	}
	res.PuntajesGenotipo = puntajesSimetricos(U, s)
	res.PuntajesAmbiente = puntajesSimetricos(V, s)
	res.ASV = make([]float64, g)
	for i := range res.ASV {
		res.ASV[i] = math.NaN()
	}
	res.Reconstruida = reconstruir(tabla, func(i, j int) float64 {
		return res.MediasAmbiente[j]
	}, U, s, V)
	return res, nil
}

func puntajesSimetricos(W [][]float64, s []float64) [][]float64 {
	out := make([][]float64, len(W))
	for i := range W {
		out[i] = make([]float64, len(s))
		for k := range s {
			out[i][k] = W[i][k] * math.Sqrt(s[k])
		}
	}
	return out
}

func reconstruir(tabla [][]float64, base func(i, j int) float64, U [][]float64, s []float64, V [][]float64) [][]float64 {
	g, e := len(tabla), len(tabla[0])
	out := make([][]float64, g)
	for i := 0; i < g; i++ {
		out[i] = make([]float64, e)
		for j := 0; j < e; j++ {
			v := base(i, j)
			for k := range s {
				v += U[i][k] * s[k] * V[j][k]
			}
			out[i][j] = v
		}
	}
	return out
}

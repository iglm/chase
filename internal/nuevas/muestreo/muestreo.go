// Package muestreo dimensiona el muestreo de campo: tamaño de muestra para
// proporción y media con corrección por población finita, error alcanzado y
// asignación estratificada. No estaba contemplado (estadística de la oleada 1
// es descriptiva/regresión; no hay diseño muestral).
// Caso de uso: estimar incidencia de broca en 4.000 árboles con error ±3%
// sin contarlos todos, repartiendo la muestra entre lotes según su tamaño.
package muestreo

import (
	"fmt"
	"math"
	"sort"
)

// Z para niveles usuales.
func Z(confianza float64) (float64, error) {
	switch confianza {
	case 0.90:
		return 1.645, nil
	case 0.95:
		return 1.96, nil
	case 0.99:
		return 2.576, nil
	}
	return 0, fmt.Errorf("confianza soportada: 0.90, 0.95, 0.99")
}

func correccion(n0 float64, poblacion int) int {
	if poblacion <= 0 {
		return int(math.Ceil(n0))
	}
	n := n0 / (1 + (n0-1)/float64(poblacion))
	if n > float64(poblacion) {
		n = float64(poblacion)
	}
	return int(math.Ceil(n))
}

// TamanoProporcion: p anticipada (0.5 = peor caso), error absoluto e.
func TamanoProporcion(p, errorAbs, confianza float64, poblacion int) (int, error) {
	z, err := Z(confianza)
	if err != nil {
		return 0, err
	}
	if p <= 0 || p >= 1 || errorAbs <= 0 || errorAbs >= 1 {
		return 0, fmt.Errorf("p y error en (0,1)")
	}
	return correccion(z*z*p*(1-p)/(errorAbs*errorAbs), poblacion), nil
}

// TamanoMedia: sigma anticipada y error absoluto en las mismas unidades.
func TamanoMedia(sigma, errorAbs, confianza float64, poblacion int) (int, error) {
	z, err := Z(confianza)
	if err != nil {
		return 0, err
	}
	if sigma <= 0 || errorAbs <= 0 {
		return 0, fmt.Errorf("sigma y error > 0")
	}
	return correccion(math.Pow(z*sigma/errorAbs, 2), poblacion), nil
}

// ErrorProporcion alcanzado con n ya tomado.
func ErrorProporcion(p float64, n, poblacion int, confianza float64) (float64, error) {
	z, err := Z(confianza)
	if err != nil || n <= 0 || p <= 0 || p >= 1 {
		return 0, fmt.Errorf("parámetros inválidos")
	}
	e := z * math.Sqrt(p*(1-p)/float64(n))
	if poblacion > n && poblacion > 1 {
		e *= math.Sqrt(float64(poblacion-n) / float64(poblacion-1))
	}
	return e, nil
}

type Estrato struct {
	Nombre string
	N      int
	Sigma  float64 // para asignación de Neyman; 0 = proporcional
}

// Asignar reparte n entre estratos (Neyman si hay sigma, si no proporcional)
// por resto mayor, sin pasar del tamaño de cada estrato.
func Asignar(n int, estratos []Estrato) (map[string]int, error) {
	totalN := 0
	peso := make([]float64, len(estratos))
	sumaPeso := 0.0
	for i, e := range estratos {
		if e.N < 0 {
			return nil, fmt.Errorf("estrato %q negativo", e.Nombre)
		}
		totalN += e.N
		w := float64(e.N)
		if e.Sigma > 0 {
			w *= e.Sigma
		}
		peso[i] = w
		sumaPeso += w
	}
	if n < 0 || n > totalN || sumaPeso == 0 {
		return nil, fmt.Errorf("n fuera de rango")
	}
	type resto struct {
		i int
		r float64
	}
	asig := make([]int, len(estratos))
	var restos []resto
	suma := 0
	for i, e := range estratos {
		exacto := float64(n) * peso[i] / sumaPeso
		base := int(math.Floor(exacto))
		if base > e.N {
			base = e.N
		}
		asig[i] = base
		suma += base
		restos = append(restos, resto{i, exacto - math.Floor(exacto)})
	}
	sort.Slice(restos, func(a, b int) bool { return restos[a].r > restos[b].r })
	for _, r := range restos {
		if suma >= n {
			break
		}
		if asig[r.i] < estratos[r.i].N {
			asig[r.i]++
			suma++
		}
	}
	out := map[string]int{}
	for i, e := range estratos {
		out[e.Nombre] = asig[i]
	}
	return out, nil
}

// IntervaloSistematico: cada cuántos árboles muestrear en un surco/lote.
func IntervaloSistematico(poblacion, n int) (int, error) {
	if poblacion <= 0 || n <= 0 || n > poblacion {
		return 0, fmt.Errorf("población/n inválidos")
	}
	k := poblacion / n
	if k < 1 {
		k = 1
	}
	return k, nil
}

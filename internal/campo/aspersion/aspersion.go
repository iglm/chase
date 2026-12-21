// Package aspersion implementa la capacidad 71: dosis, mezclas y
// calibración de aspersión (fórmulas FAO/TeeJet, solo biblioteca estándar).
//
// Fórmula madre de calibración: caudal por boquilla (L/min) = tasa (L/ha) ·
// velocidad (km/h) · espaciamiento (m) / 600. El 600 sale de pasar ha, km/h
// y min a unidades coherentes; es la fórmula de catálogo TeeJet.
package aspersion

import (
	"errors"
	"math"
)

// CaudalBoquilla L/min para una tasa objetivo.
func CaudalBoquilla(tasaLHa, velocidadKmH, espaciamientoM float64) (float64, error) {
	if tasaLHa <= 0 || velocidadKmH <= 0 || espaciamientoM <= 0 {
		return 0, errors.New("tasa, velocidad y espaciamiento positivos")
	}
	return tasaLHa * velocidadKmH * espaciamientoM / 600, nil
}

// TasaAplicacion L/ha desde caudal medido por boquilla.
func TasaAplicacion(caudalLMin, velocidadKmH, espaciamientoM float64) (float64, error) {
	if caudalLMin < 0 || velocidadKmH <= 0 || espaciamientoM <= 0 {
		return 0, errors.New("caudal no negativo, velocidad y espaciamiento positivos")
	}
	return caudalLMin * 600 / (velocidadKmH * espaciamientoM), nil
}

// VelocidadDesdeTiempo: km/h recorriendo distanciaM en segundos.
func VelocidadDesdeTiempo(distanciaM, segundos float64) (float64, error) {
	if distanciaM <= 0 || segundos <= 0 {
		return 0, errors.New("distancia y tiempo positivos")
	}
	return distanciaM / segundos * 3.6, nil
}

// CaudalMedido L/min desde volumen colectado (ml) en segundos.
func CaudalMedido(ml, segundos float64) (float64, error) {
	if ml < 0 || segundos <= 0 {
		return 0, errors.New("volumen no negativo y tiempo positivo")
	}
	return ml / 1000 / (segundos / 60), nil
}

// ProductoPorTanque: cantidad de producto (misma unidad que la dosis/ha:
// L o kg) para un tanque, dada dosis/ha y tasa de caldo L/ha.
func ProductoPorTanque(dosisHa, tasaLHa, tanqueL float64) (float64, error) {
	if tasaLHa <= 0 || tanqueL <= 0 || dosisHa < 0 {
		return 0, errors.New("tasa y tanque positivos, dosis no negativa")
	}
	return dosisHa * tanqueL / tasaLHa, nil
}

// AreaPorTanque en ha.
func AreaPorTanque(tasaLHa, tanqueL float64) (float64, error) {
	if tasaLHa <= 0 || tanqueL <= 0 {
		return 0, errors.New("tasa y tanque positivos")
	}
	return tanqueL / tasaLHa, nil
}

// TanquesPorHectarea y caldo total para un área.
func CaldoTotal(tasaLHa, areaHa float64) float64 { return tasaLHa * areaHa }

// ConcentracionTanque: producto por litro de caldo (ml/L si dosis en L/ha,
// g/L si dosis en kg/ha) para mezclas por concentración.
func ConcentracionTanque(dosisHa, tasaLHa float64) (float64, error) {
	if tasaLHa <= 0 {
		return 0, errors.New("tasa positiva")
	}
	return dosisHa * 1000 / tasaLHa, nil
}

// Dilucion C1·V1 = C2·V2: volumen de producto concentrado para preparar
// volumenFinal a concentración objetivo (mismas unidades de concentración).
func Dilucion(concConcentrado, concObjetivo, volumenFinal float64) (float64, error) {
	if concConcentrado <= 0 || concObjetivo < 0 || volumenFinal < 0 {
		return 0, errors.New("concentración del concentrado positiva")
	}
	if concObjetivo > concConcentrado {
		return 0, errors.New("la concentración objetivo supera la del concentrado")
	}
	return concObjetivo * volumenFinal / concConcentrado, nil
}

// CaudalAPresion: Q2 = Q1·√(P2/P1) (relación presión-caudal de boquilla).
func CaudalAPresion(q1, p1, p2 float64) (float64, error) {
	if q1 < 0 || p1 <= 0 || p2 < 0 {
		return 0, errors.New("presión inicial positiva")
	}
	return q1 * math.Sqrt(p2/p1), nil
}

// PresionParaCaudal: P2 = P1·(Q2/Q1)².
func PresionParaCaudal(q1, p1, q2 float64) (float64, error) {
	if q1 <= 0 || p1 <= 0 || q2 < 0 {
		return 0, errors.New("caudal y presión iniciales positivos")
	}
	r := q2 / q1
	return p1 * r * r, nil
}

// UniformidadBoquillas: media, desviación y coeficiente de variación % de
// caudales colectados; CV > 10 % suele pedir cambio de boquillas (criterio
// de campo declarado, no norma).
func UniformidadBoquillas(caudales []float64) (media, cvPct float64, err error) {
	if len(caudales) == 0 {
		return 0, 0, errors.New("sin caudales")
	}
	s := 0.0
	for _, q := range caudales {
		s += q
	}
	media = s / float64(len(caudales))
	if media == 0 {
		return 0, 0, errors.New("media cero")
	}
	v := 0.0
	for _, q := range caudales {
		v += (q - media) * (q - media)
	}
	desv := math.Sqrt(v / float64(len(caudales)))
	return media, desv / media * 100, nil
}

// DosisPorPlantaMl: ml de caldo por planta desde tasa L/ha y densidad.
func DosisPorPlantaMl(tasaLHa, plantasHa float64) (float64, error) {
	if plantasHa <= 0 {
		return 0, errors.New("plantas/ha positivo")
	}
	return tasaLHa * 1000 / plantasHa, nil
}

// TiempoPorHectareaHoras según ancho de trabajo y velocidad (sin tiempos
// muertos: eficiencia de campo se aplica aparte si se conoce).
func TiempoPorHectareaHoras(anchoM, velocidadKmH float64) (float64, error) {
	if anchoM <= 0 || velocidadKmH <= 0 {
		return 0, errors.New("ancho y velocidad positivos")
	}
	haPorHora := anchoM * velocidadKmH / 10
	return 1 / haPorHora, nil
}

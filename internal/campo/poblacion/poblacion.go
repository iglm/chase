// Package poblacion implementa la capacidad 73: densidad, población y
// rendimiento con ajuste de humedad y cargas (solo biblioteca estándar).
//
// Supuestos declarados: carga de café pergamino seco = 125 kg y arroba =
// 12,5 kg; los factores cereza→pergamino y pergamino→excelso varían con
// variedad, beneficio y merma, por eso se pasan como parámetros con valores
// de referencia declarados (cereza:pergamino ≈ 5:1 en masa, rendimiento de
// trilla ≈ 80 %) y nunca se esconden en la fórmula.
package poblacion

import (
	"errors"
	"math"
)

// PlantasHaMarco: 10 000 / (distancia entre surcos · entre plantas), en m.
func PlantasHaMarco(entreSurcosM, entrePlantasM float64) (float64, error) {
	if entreSurcosM <= 0 || entrePlantasM <= 0 {
		return 0, errors.New("distancias positivas")
	}
	return 10000 / (entreSurcosM * entrePlantasM), nil
}

// PlantasHaTresbolillo: marco triangular equilátero, factor 2/√3 ≈ 1,1547
// sobre el marco cuadrado de igual distancia.
func PlantasHaTresbolillo(distanciaM float64) (float64, error) {
	if distanciaM <= 0 {
		return 0, errors.New("distancia positiva")
	}
	return 10000 / (distanciaM * distanciaM) * 2 / math.Sqrt(3), nil
}

// DistanciaParaDensidad: distancia cuadrada (m) para una densidad objetivo.
func DistanciaParaDensidad(plantasHa float64) (float64, error) {
	if plantasHa <= 0 {
		return 0, errors.New("densidad positiva")
	}
	return math.Sqrt(10000 / plantasHa), nil
}

// PoblacionTotal de un lote.
func PoblacionTotal(plantasHa, areaHa float64) float64 { return plantasHa * areaHa }

// PlantasEfectivas descuenta mortalidad/fallas en %.
func PlantasEfectivas(plantasHa, fallaPct float64) (float64, error) {
	if fallaPct < 0 || fallaPct > 100 {
		return 0, errors.New("falla en [0,100]")
	}
	return plantasHa * (1 - fallaPct/100), nil
}

// AjusteHumedad: peso a humedad objetivo desde peso a humedad actual
// (base húmeda): P2 = P1·(100-H1)/(100-H2).
func AjusteHumedad(peso, humedadActual, humedadObjetivo float64) (float64, error) {
	if humedadActual < 0 || humedadActual >= 100 || humedadObjetivo < 0 || humedadObjetivo >= 100 {
		return 0, errors.New("humedades en [0,100)")
	}
	return peso * (100 - humedadActual) / (100 - humedadObjetivo), nil
}

// MateriaSeca: peso seco total desde peso húmedo.
func MateriaSeca(peso, humedadPct float64) (float64, error) {
	if humedadPct < 0 || humedadPct > 100 {
		return 0, errors.New("humedad en [0,100]")
	}
	return peso * (1 - humedadPct/100), nil
}

// RendimientoKgHa desde producción total y área.
func RendimientoKgHa(produccionKg, areaHa float64) (float64, error) {
	if areaHa <= 0 {
		return 0, errors.New("área positiva")
	}
	return produccionKg / areaHa, nil
}

// RendimientoDesdePlanta: kg/ha = kg/planta · plantas/ha.
func RendimientoDesdePlanta(kgPlanta, plantasHa float64) float64 {
	return kgPlanta * plantasHa
}

// CargasCafe: kg de pergamino seco a cargas de 125 kg y arrobas de 12,5 kg.
func CargasCafe(kgPergamino float64) (cargas, arrobas float64) {
	return kgPergamino / 125, kgPergamino / 12.5
}

// CerezaAPergamino con factor declarado (kg cereza por kg pergamino seco).
func CerezaAPergamino(kgCereza, factor float64) (float64, error) {
	if factor <= 0 {
		return 0, errors.New("factor positivo")
	}
	return kgCereza / factor, nil
}

// PergaminoAExcelso con rendimiento de trilla en fracción (0..1).
func PergaminoAExcelso(kgPergamino, rendimientoTrilla float64) (float64, error) {
	if rendimientoTrilla <= 0 || rendimientoTrilla > 1 {
		return 0, errors.New("rendimiento de trilla en (0,1]")
	}
	return kgPergamino * rendimientoTrilla, nil
}

// EstimacionMuestreo: media, error estándar e intervalo aproximado 95 %
// (media ± 1,96·EE) de una muestra por planta o por parcela. Con muestras
// pequeñas el intervalo normal es optimista: se declara.
type EstimacionMuestreo struct {
	N                          int
	Media                      float64
	Desviacion                 float64
	ErrorEstandar              float64
	IC95Inferior, IC95Superior float64
}

// EstimarMuestreo calcula la estimación desde observaciones.
func EstimarMuestreo(obs []float64) (EstimacionMuestreo, error) {
	if len(obs) < 2 {
		return EstimacionMuestreo{}, errors.New("se necesitan al menos 2 observaciones")
	}
	s := 0.0
	for _, x := range obs {
		s += x
	}
	media := s / float64(len(obs))
	v := 0.0
	for _, x := range obs {
		v += (x - media) * (x - media)
	}
	desv := math.Sqrt(v / float64(len(obs)-1))
	ee := desv / math.Sqrt(float64(len(obs)))
	return EstimacionMuestreo{N: len(obs), Media: media, Desviacion: desv,
		ErrorEstandar: ee, IC95Inferior: media - 1.96*ee, IC95Superior: media + 1.96*ee}, nil
}

// IndiceCosecha: masa cosechada / biomasa aérea total.
func IndiceCosecha(cosecha, biomasa float64) (float64, error) {
	if biomasa <= 0 {
		return 0, errors.New("biomasa positiva")
	}
	return cosecha / biomasa, nil
}

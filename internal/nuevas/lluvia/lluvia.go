// Package lluvia lleva el registro pluviométrico de la finca: acumulados por
// ventana, rachas secas, días de lluvia y déficit frente a la normal.
// No estaba contemplado: hay balance hídrico (#67) y ET0 (#66) que consumen
// lluvia, pero nadie la registra ni detecta sequía acumulada.
// Caso de uso: "llevamos 23 días sin lluvia efectiva y el acumulado de 30 días
// va 60% por debajo de lo normal: toca regar el almácigo y aplazar siembra".
package lluvia

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type Registro struct {
	Fecha time.Time // día
	Mm    float64
}

// Serie ordenada y sin duplicados (suma si un día viene dos veces).
func Serie(registros []Registro) ([]Registro, error) {
	porDia := map[string]*Registro{}
	var orden []string
	for _, r := range registros {
		if r.Mm < 0 {
			return nil, fmt.Errorf("lluvia negativa")
		}
		clave := r.Fecha.Format("2006-01-02")
		if _, ok := porDia[clave]; !ok {
			copia := Registro{Fecha: time.Date(r.Fecha.Year(), r.Fecha.Month(), r.Fecha.Day(), 0, 0, 0, 0, r.Fecha.Location())}
			porDia[clave] = &copia
			orden = append(orden, clave)
		}
		porDia[clave].Mm += r.Mm
	}
	sort.Strings(orden)
	out := make([]Registro, len(orden))
	for i, c := range orden {
		out[i] = *porDia[c]
	}
	return out, nil
}

// Acumulado de los últimos `dias` días hasta `hasta` inclusive.
func Acumulado(serie []Registro, hasta time.Time, dias int) float64 {
	desde := hasta.AddDate(0, 0, -(dias - 1))
	total := 0.0
	for _, r := range serie {
		if !r.Fecha.Before(desde) && !r.Fecha.After(hasta) {
			total += r.Mm
		}
	}
	return total
}

// RachaSecaActual: días consecutivos hasta `hasta` con lluvia < umbralMm
// (día sin registro cuenta como seco solo si la serie cubre el rango; el
// llamador declara cobertura con `desdeCuando`).
func RachaSecaActual(serie []Registro, hasta time.Time, umbralMm float64) int {
	porDia := map[string]float64{}
	for _, r := range serie {
		porDia[r.Fecha.Format("2006-01-02")] = r.Mm
	}
	racha := 0
	for d := hasta; ; d = d.AddDate(0, 0, -1) {
		mm, ok := porDia[d.Format("2006-01-02")]
		if !ok || mm >= umbralMm {
			break
		}
		racha++
	}
	return racha
}

// DiasLluvia en la ventana y lluvia máxima diaria.
func DiasLluvia(serie []Registro, hasta time.Time, dias int, umbralMm float64) (diasLluvia int, maxMm float64) {
	desde := hasta.AddDate(0, 0, -(dias - 1))
	for _, r := range serie {
		if !r.Fecha.Before(desde) && !r.Fecha.After(hasta) {
			if r.Mm >= umbralMm {
				diasLluvia++
			}
			maxMm = math.Max(maxMm, r.Mm)
		}
	}
	return
}

// DeficitPct frente a la normal del periodo: negativo = sequía.
func DeficitPct(acumulado, normal float64) (float64, error) {
	if normal <= 0 || acumulado < 0 {
		return 0, fmt.Errorf("normal > 0 y acumulado >= 0")
	}
	return (acumulado - normal) / normal * 100, nil
}

// ClasificarSequia combina déficit y racha en una etiqueta accionable.
func ClasificarSequia(deficitPct float64, rachaSecaDias int) string {
	switch {
	case deficitPct <= -50 || rachaSecaDias >= 30:
		return "sequia-severa"
	case deficitPct <= -25 || rachaSecaDias >= 20:
		return "sequia-moderada"
	case deficitPct <= -10 || rachaSecaDias >= 12:
		return "vigilancia"
	default:
		return "normal"
	}
}

// IndiceEstandarizado tipo SPI simplificado: z del acumulado contra media y
// desviación históricas del mismo periodo (sin ajuste gamma; declarar límite).
func IndiceEstandarizado(acumulado, mediaHistorica, desvHistorica float64) (float64, error) {
	if desvHistorica <= 0 {
		return 0, fmt.Errorf("desviación > 0")
	}
	return (acumulado - mediaHistorica) / desvHistorica, nil
}

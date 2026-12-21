// Package fitosanitario decide sobre roya/broca desde un muestreo de
// incidencia con intervalo de Wilson: actuar, vigilar o remuestrear cuando el
// intervalo cruza el umbral (la muestra no alcanza para decidir).
// No estaba contemplado: hay ML genérico (#31-44) pero no la regla de decisión
// fitosanitaria con incertidumbre muestral. Caso de uso: en un lote se cuentan
// 18 hojas con roya de 100; ¿se asperja ya o se cuentan 100 más?
// Los umbrales son configurables por el técnico; los de ejemplo no sustituyen
// la recomendación vigente de Cenicafé/Federación.
package fitosanitario

import (
	"fmt"
	"math"
)

type Decision string

const (
	Actuar      Decision = "actuar"
	Vigilar     Decision = "vigilar"
	Remuestrear Decision = "remuestrear"
)

type Resultado struct {
	Incidencia float64 // k/n
	ICInferior float64
	ICSuperior float64
	Umbral     float64
	Decision   Decision
	Faltan     int // unidades extra sugeridas si toca remuestrear
}

// Wilson: intervalo de score para proporción, válido con k=0 o k=n.
func Wilson(k, n int, z float64) (inf, sup float64, err error) {
	if n <= 0 || k < 0 || k > n || z <= 0 {
		return 0, 0, fmt.Errorf("k/n/z inválidos")
	}
	p := float64(k) / float64(n)
	den := 1 + z*z/float64(n)
	centro := (p + z*z/(2*float64(n))) / den
	margen := z * math.Sqrt(p*(1-p)/float64(n)+z*z/(4*float64(n)*float64(n))) / den
	inf, sup = centro-margen, centro+margen
	if inf < 0 {
		inf = 0
	}
	if sup > 1 {
		sup = 1
	}
	return inf, sup, nil
}

// Evaluar con z=1.96 (95%). Si todo el IC supera el umbral: actuar; si todo
// queda debajo: vigilar; si lo cruza: remuestrear, sugiriendo cuántas
// unidades más para que el ancho del IC baje de la distancia al umbral.
func Evaluar(k, n int, umbral float64) (Resultado, error) {
	if umbral <= 0 || umbral >= 1 {
		return Resultado{}, fmt.Errorf("umbral en (0,1)")
	}
	inf, sup, err := Wilson(k, n, 1.96)
	if err != nil {
		return Resultado{}, err
	}
	r := Resultado{Incidencia: float64(k) / float64(n), ICInferior: inf, ICSuperior: sup, Umbral: umbral}
	switch {
	case inf > umbral:
		r.Decision = Actuar
	case sup < umbral:
		r.Decision = Vigilar
	default:
		r.Decision = Remuestrear
		// n necesario para semiancho < |p-umbral| (aprox. normal), mínimo +20.
		p := r.Incidencia
		dist := math.Abs(p - umbral)
		if dist < 0.01 {
			dist = 0.01
		}
		necesario := int(math.Ceil(1.96 * 1.96 * p * (1 - p) / (dist * dist)))
		if necesario-n < 20 {
			r.Faltan = 20
		} else {
			r.Faltan = necesario - n
		}
	}
	return r, nil
}

// Umbrales de ejemplo configurables (fracción), para arrancar la conversación
// con el técnico; no son recomendación oficial.
var UmbralesEjemplo = map[string]float64{
	"roya_hojas":    0.10,
	"broca_frutos":  0.02,
	"minador_hojas": 0.20,
}

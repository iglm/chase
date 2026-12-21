// Package unidades implementa la capacidad 61: unidades y conversiones
// agronómicas (equivalente cosechado de pint, solo biblioteca estándar).
//
// Factores exactos SI donde existen (pulgada, libra, acre, galón US).
// Supuestos agronómicos declarados, porque varían por región y producto:
//   - fanegada/cuadra colombiana = 6 400 m² (uso andino extendido; en otras
//     zonas la cuadra puede ser otra superficie, por eso es configurable
//     vía ConvertirConFactor si el dato local difiere).
//   - arroba colombiana = 12,5 kg; carga de café pergamino seco = 125 kg
//     (10 arrobas); quintal = 100 lb = 45,359237 kg.
//   - ppm en agua ≈ mg/L suponiendo densidad del agua de 1 kg/L.
package unidades

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Dimension identifica la magnitud física de una unidad.
type Dimension string

const (
	Longitud      Dimension = "longitud"
	Area          Dimension = "area"
	Masa          Dimension = "masa"
	Volumen       Dimension = "volumen"
	Concentracion Dimension = "concentracion"  // fracción másica/volumétrica adimensional escalada
	TasaMasaArea  Dimension = "tasa_masa_area" // kg/ha y afines
	Presion       Dimension = "presion"
	Caudal        Dimension = "caudal"
	Velocidad     Dimension = "velocidad"
	Temperatura   Dimension = "temperatura"
)

type unidad struct {
	dim    Dimension
	factor float64 // multiplicar para llegar a la unidad base de la dimensión
}

// Bases: m, m², kg, L, fracción (1 = 100 %), kg/ha, kPa, L/s, km/h.
var tabla = map[string]unidad{
	// Longitud (base m)
	"mm": {Longitud, 0.001}, "cm": {Longitud, 0.01}, "m": {Longitud, 1},
	"km": {Longitud, 1000}, "in": {Longitud, 0.0254}, "ft": {Longitud, 0.3048},
	"yd": {Longitud, 0.9144}, "mi": {Longitud, 1609.344},
	// Área (base m²)
	"m2": {Area, 1}, "ha": {Area, 10000}, "km2": {Area, 1e6},
	"acre": {Area, 4046.8564224}, "fanegada": {Area, 6400}, "cuadra": {Area, 6400},
	"cm2": {Area, 0.0001},
	// Masa (base kg)
	"g": {Masa, 0.001}, "kg": {Masa, 1}, "t": {Masa, 1000},
	"lb": {Masa, 0.45359237}, "oz": {Masa, 0.028349523125},
	"arroba": {Masa, 12.5}, "carga_cafe": {Masa, 125}, "quintal": {Masa, 45.359237},
	"bulto50": {Masa, 50},
	// Volumen (base L)
	"ml": {Volumen, 0.001}, "l": {Volumen, 1}, "m3": {Volumen, 1000},
	"gal": {Volumen, 3.785411784}, "cm3": {Volumen, 0.001},
	// Concentración (base fracción; ppm agua ≈ mg/L con densidad 1 kg/L)
	"fraccion": {Concentracion, 1}, "%": {Concentracion, 0.01},
	"ppm": {Concentracion, 1e-6}, "mg/l": {Concentracion, 1e-6},
	"g/l": {Concentracion, 0.001}, "mg/kg": {Concentracion, 1e-6},
	"g/kg": {Concentracion, 0.001}, "meq/100g": {Concentracion, 0}, // no convertible sin peso equivalente
	// Tasa masa/área (base kg/ha)
	"kg/ha": {TasaMasaArea, 1}, "t/ha": {TasaMasaArea, 1000},
	"g/m2": {TasaMasaArea, 10}, "kg/m2": {TasaMasaArea, 10000},
	"lb/acre":  {TasaMasaArea, 0.45359237 / 0.40468564224},
	"g/planta": {TasaMasaArea, 0}, // requiere densidad de siembra: ver KgHaAGPlanta
	// Presión (base kPa); mca = metros de columna de agua (1 mca = 9,80665 kPa)
	"kpa": {Presion, 1}, "pa": {Presion, 0.001}, "bar": {Presion, 100},
	"psi": {Presion, 6.894757293168}, "mca": {Presion, 9.80665}, "atm": {Presion, 101.325},
	// Caudal (base L/s)
	"l/s": {Caudal, 1}, "l/min": {Caudal, 1.0 / 60}, "l/h": {Caudal, 1.0 / 3600},
	"m3/h": {Caudal, 1000.0 / 3600}, "gpm": {Caudal, 3.785411784 / 60},
	// Velocidad (base km/h)
	"km/h": {Velocidad, 1}, "m/s": {Velocidad, 3.6}, "mph": {Velocidad, 1.609344},
}

var alias = map[string]string{
	"litro": "l", "litros": "l", "hectarea": "ha", "hectáreas": "ha",
	"metro": "m", "metros": "m", "carga": "carga_cafe", "cargas": "carga_cafe",
	"porcentaje": "%", "pulgada": "in", "pulgadas": "in", "pie": "ft", "pies": "ft",
}

func normalizar(u string) string {
	u = strings.ToLower(strings.TrimSpace(u))
	u = strings.ReplaceAll(u, " ", "")
	if a, ok := alias[u]; ok {
		return a
	}
	return u
}

var (
	ErrUnidadDesconocida = errors.New("unidad desconocida")
	ErrIncompatible      = errors.New("unidades de dimensiones incompatibles")
	ErrNoConvertible     = errors.New("unidad no convertible sin dato adicional")
)

// DimensionDe devuelve la dimensión de una unidad conocida.
func DimensionDe(u string) (Dimension, error) {
	if normalizar(u) == "c" || normalizar(u) == "f" || normalizar(u) == "k" {
		return Temperatura, nil
	}
	un, ok := tabla[normalizar(u)]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnidadDesconocida, u)
	}
	return un.dim, nil
}

// Convertir pasa valor de la unidad desde a la unidad hacia.
// Temperatura (c, f, k) usa conversión afín; el resto, factor lineal.
func Convertir(valor float64, desde, hacia string) (float64, error) {
	d, h := normalizar(desde), normalizar(hacia)
	if esTemp(d) || esTemp(h) {
		if !(esTemp(d) && esTemp(h)) {
			return 0, fmt.Errorf("%w: %s -> %s", ErrIncompatible, desde, hacia)
		}
		return desdeCelsius(aCelsius(valor, d), h), nil
	}
	ud, ok1 := tabla[d]
	uh, ok2 := tabla[h]
	if !ok1 {
		return 0, fmt.Errorf("%w: %q", ErrUnidadDesconocida, desde)
	}
	if !ok2 {
		return 0, fmt.Errorf("%w: %q", ErrUnidadDesconocida, hacia)
	}
	if ud.dim != uh.dim {
		return 0, fmt.Errorf("%w: %s (%s) -> %s (%s)", ErrIncompatible, desde, ud.dim, hacia, uh.dim)
	}
	if ud.factor == 0 || uh.factor == 0 {
		return 0, fmt.Errorf("%w: %s -> %s", ErrNoConvertible, desde, hacia)
	}
	return valor * ud.factor / uh.factor, nil
}

// ConvertirConFactor convierte usando un factor local declarado para la
// unidad de origen (p. ej. una cuadra de superficie distinta a 6 400 m²):
// factorDesdeBase es cuántas unidades base vale 1 unidad de origen.
func ConvertirConFactor(valor, factorDesdeBase float64, hacia string) (float64, error) {
	uh, ok := tabla[normalizar(hacia)]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnidadDesconocida, hacia)
	}
	if factorDesdeBase <= 0 || uh.factor == 0 {
		return 0, fmt.Errorf("%w: factor %v", ErrNoConvertible, factorDesdeBase)
	}
	return valor * factorDesdeBase / uh.factor, nil
}

func esTemp(u string) bool { return u == "c" || u == "f" || u == "k" }
func aCelsius(v float64, u string) float64 {
	switch u {
	case "f":
		return (v - 32) * 5 / 9
	case "k":
		return v - 273.15
	}
	return v
}
func desdeCelsius(v float64, u string) float64 {
	switch u {
	case "f":
		return v*9/5 + 32
	case "k":
		return v + 273.15
	}
	return v
}

// KgHaAGPlanta pasa una dosis por hectárea a gramos por planta según la
// densidad de siembra (plantas/ha).
func KgHaAGPlanta(kgHa, plantasHa float64) (float64, error) {
	if plantasHa <= 0 {
		return 0, errors.New("plantas/ha debe ser positivo")
	}
	return kgHa * 1000 / plantasHa, nil
}

// GPlantaAKgHa es la inversa de KgHaAGPlanta.
func GPlantaAKgHa(gPlanta, plantasHa float64) (float64, error) {
	if plantasHa <= 0 {
		return 0, errors.New("plantas/ha debe ser positivo")
	}
	return gPlanta * plantasHa / 1000, nil
}

// PpmSueloAKgHa convierte una concentración en suelo (ppm = mg/kg) a kg/ha
// en la capa muestreada: kg/ha = ppm · profundidad(cm) · densidad
// aparente(g/cm³) / 10. Derivación: masa de suelo/ha = 10⁴ m² ·
// profundidad(m) · DA(t/m³) · 1000 kg/t; nutriente = ppm·10⁻⁶ · masa.
func PpmSueloAKgHa(ppm, profundidadCm, densidadAparente float64) (float64, error) {
	if profundidadCm <= 0 || densidadAparente <= 0 {
		return 0, errors.New("profundidad y densidad aparente deben ser positivas")
	}
	return ppm * profundidadCm * densidadAparente / 10, nil
}

// KgHaAPpmSuelo es la inversa de PpmSueloAKgHa.
func KgHaAPpmSuelo(kgHa, profundidadCm, densidadAparente float64) (float64, error) {
	if profundidadCm <= 0 || densidadAparente <= 0 {
		return 0, errors.New("profundidad y densidad aparente deben ser positivas")
	}
	return kgHa * 10 / (profundidadCm * densidadAparente), nil
}

// Meq100gAPpm convierte meq/100 g (cmolc/kg) a ppm usando el peso
// equivalente del ion (g/eq): ppm = meq/100g · pesoEquivalente · 10.
// Pesos equivalentes: Ca 20,04; Mg 12,15; K 39,10; Na 22,99; Al 8,99.
func Meq100gAPpm(meq100g, pesoEquivalente float64) float64 {
	return meq100g * pesoEquivalente * 10
}

// PpmAMeq100g es la inversa de Meq100gAPpm.
func PpmAMeq100g(ppm, pesoEquivalente float64) (float64, error) {
	if pesoEquivalente <= 0 {
		return 0, errors.New("peso equivalente debe ser positivo")
	}
	return ppm / (pesoEquivalente * 10), nil
}

// LaminaMmAVolumenM3Ha: 1 mm sobre 1 ha = 10 m³.
func LaminaMmAVolumenM3Ha(mm float64) float64 { return mm * 10 }

// VolumenM3HaALaminaMm es la inversa.
func VolumenM3HaALaminaMm(m3Ha float64) float64 { return m3Ha / 10 }

// RedondearBultos devuelve bultos enteros (techo) para una masa y su sobrante.
func RedondearBultos(kg, kgBulto float64) (bultos int, sobranteKg float64, err error) {
	if kg < 0 || kgBulto <= 0 {
		return 0, 0, errors.New("kg no negativo y kg/bulto positivo")
	}
	bultos = int(math.Ceil(kg / kgBulto))
	return bultos, float64(bultos)*kgBulto - kg, nil
}

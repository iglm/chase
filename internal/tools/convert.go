package tools

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Unit conversions. Every dimension has a base unit and a factor to
// it; temperature is affine and handled separately. Colombian farm
// units are first-class: arroba = 12,5 kg, carga de café (pergamino
// seco) = 125 kg = 10 arrobas, fanegada = 6.400 m², bulto (de
// fertilizante) = 50 kg. The answer always names the unit it used so
// a regional ambiguity is visible, never silent.

type unit struct {
	name   string  // canonical display name, e.g. "km", "arrobas"
	dim    string  // longitud | masa | volumen | temperatura | area
	factor float64 // to base unit (unused for temperatura)
}

var units = map[string]unit{}

func defUnit(dim string, factor float64, display string, aliases ...string) {
	u := unit{name: display, dim: dim, factor: factor}
	for _, a := range aliases {
		units[a] = u
	}
}

func init() {
	// Longitud, base: metro.
	defUnit("longitud", 0.001, "mm", "mm", "milimetro", "milimetros", "millimeter", "millimeters")
	defUnit("longitud", 0.01, "cm", "cm", "centimetro", "centimetros", "centimeter", "centimeters")
	defUnit("longitud", 1, "m", "m", "metro", "metros", "meter", "meters", "metre", "metres")
	defUnit("longitud", 1000, "km", "km", "kilometro", "kilometros", "kilometer", "kilometers")
	defUnit("longitud", 0.0254, "pulgadas", "pulgada", "pulgadas", "inch", "inches", "in", "\"")
	defUnit("longitud", 0.3048, "pies", "pie", "pies", "foot", "feet", "ft")
	defUnit("longitud", 0.9144, "yardas", "yarda", "yardas", "yard", "yards", "yd")
	defUnit("longitud", 1609.344, "millas", "milla", "millas", "mile", "miles", "mi")

	// Masa, base: kilogramo.
	defUnit("masa", 0.000001, "mg", "mg", "miligramo", "miligramos")
	defUnit("masa", 0.001, "g", "g", "gramo", "gramos", "gram", "grams")
	defUnit("masa", 1, "kg", "kg", "kilo", "kilos", "kilogramo", "kilogramos", "kilogram", "kilograms")
	defUnit("masa", 1000, "toneladas", "t", "tonelada", "toneladas", "ton", "tons", "tonne", "tonnes")
	defUnit("masa", 0.45359237, "libras", "libra", "libras", "lb", "lbs", "pound", "pounds")
	defUnit("masa", 0.028349523125, "onzas", "onza", "onzas", "oz", "ounce", "ounces")
	defUnit("masa", 12.5, "arrobas", "arroba", "arrobas")
	defUnit("masa", 125, "cargas de café", "carga", "cargas", "carga de cafe", "cargas de cafe")
	defUnit("masa", 50, "bultos (50 kg)", "bulto", "bultos")

	// Volumen, base: litro. Galón = galón estadounidense (3,78541 L),
	// el de uso corriente en Colombia.
	defUnit("volumen", 0.001, "ml", "ml", "mililitro", "mililitros", "cc", "cm3")
	defUnit("volumen", 1, "litros", "l", "litro", "litros", "liter", "liters", "litre", "litres")
	defUnit("volumen", 1000, "m³", "m3", "metro cubico", "metros cubicos")
	defUnit("volumen", 3.785411784, "galones", "galon", "galones", "gallon", "gallons", "gal")
	defUnit("volumen", 0.0295735295625, "onzas líquidas", "onza liquida", "onzas liquidas", "fl oz")
	defUnit("volumen", 0.2365882365, "tazas", "taza", "tazas", "cup", "cups")

	// Área, base: metro cuadrado.
	defUnit("area", 0.0001, "cm²", "cm2")
	defUnit("area", 1, "m²", "m2", "metro cuadrado", "metros cuadrados")
	defUnit("area", 10000, "hectáreas", "ha", "hectarea", "hectareas", "hectare", "hectares")
	defUnit("area", 1000000, "km²", "km2", "kilometro cuadrado", "kilometros cuadrados")
	defUnit("area", 4046.8564224, "acres", "acre", "acres")
	defUnit("area", 6400, "fanegadas", "fanegada", "fanegadas")

	// Tiempo, base: segundo. Frecuente en finca y oficina
	// («90 minutos a horas»); antes caía como unidad desconocida.
	defUnit("tiempo", 1, "segundos", "segundo", "segundos", "second", "seconds", "seg")
	defUnit("tiempo", 60, "minutos", "minuto", "minutos", "minute", "minutes", "min")
	defUnit("tiempo", 3600, "horas", "hora", "horas", "hour", "hours", "h")
	defUnit("tiempo", 86400, "días", "dia", "dias", "day", "days")
	defUnit("tiempo", 604800, "semanas", "semana", "semanas", "week", "weeks")
	defUnit("tiempo", 31557600, "años", "ano", "anos", "year", "years")

	// Temperatura (afín, sin factor).
	defUnit("temperatura", 0, "°C", "c", "°c", "celsius", "centigrados", "grados celsius", "grados centigrados")
	defUnit("temperatura", 0, "°F", "f", "°f", "fahrenheit", "grados fahrenheit")
	defUnit("temperatura", 0, "K", "k", "kelvin", "grados kelvin")
}

// convertRe matches "[convierte] N unidad (a|en|to|in) unidad" over
// folded text. Unit words may be multi-word ("carga de cafe",
// "metros cuadrados"); the regex is greedy and lookup trims trailing
// filler words, so "5 km a millas por favor" still resolves.
var convertRe = regexp.MustCompile(
	`^(?:convierte|convertir|convert|pasame|pasa|cuanto es|cuantos|cuantas|how many|how much is)?\s*` +
		`(` + numberPattern + `)\s*([a-z0-9°²³" ]+?)\s+(?:a|en|to|in)\s+([a-z0-9°²³" ]+)$`)

// tryConvert claims explicit conversion phrasing and the bare
// "N unidad a unidad" shape. Unknown or cross-dimension units get a
// clear error (intent was obvious); anything else falls through.
// convertRe2 matches "cuántos kg son/hay en 10 arrobas" (target unit
// first), the other natural Spanish order.
var convertRe2 = regexp.MustCompile(
	`^(?:cuantos|cuantas|how many)\s+([a-z0-9°²³" ]+?)\s+(?:son|hay en|es|are in)\s+(` + numberPattern + `)\s*([a-z0-9°²³" ]+)$`)

func tryConvert(orig, folded string) (string, bool) {
	if m2 := convertRe2.FindStringSubmatch(strings.TrimSpace(folded)); m2 != nil {
		// Rewrite into the canonical "N from a to" shape and reuse.
		folded = m2[2] + " " + strings.TrimSpace(m2[3]) + " a " + strings.TrimSpace(m2[1])
	}
	m := convertRe.FindStringSubmatch(strings.TrimSpace(folded))
	if m == nil {
		return "", false
	}
	value, ok := parseNumber(m[1])
	if !ok {
		return "", false
	}
	from, okFrom := lookupUnit(m[2])
	to, okTo := lookupUnit(m[3])
	explicit := strings.HasPrefix(folded, "convierte") ||
		strings.HasPrefix(folded, "convert") ||
		strings.HasPrefix(folded, "pasa")
	if !okFrom || !okTo {
		if explicit {
			bad := strings.TrimSpace(m[2])
			if okFrom {
				bad = strings.TrimSpace(m[3])
			}
			return fmt.Sprintf("No conozco la unidad «%s». Conozco longitud (mm, cm, m, km, pulgadas, pies, yardas, millas), masa (g, kg, toneladas, libras, onzas, arrobas, cargas de café, bultos), volumen (ml, litros, galones, m³), temperatura (°C, °F, K), tiempo (segundos, minutos, horas, días, semanas, años) y área (m², hectáreas, fanegadas, acres).", bad), true
		}
		return "", false
	}
	if from.dim != to.dim {
		return fmt.Sprintf("No se puede convertir %s (%s) a %s (%s): son magnitudes distintas.",
			from.name, from.dim, to.name, to.dim), true
	}
	var result float64
	if from.dim == "temperatura" {
		result = convertTemp(value, from.name, to.name)
	} else {
		result = value * from.factor / to.factor
	}
	if !isFinite(result) {
		return nonFiniteMsg, true
	}
	note := ""
	if from.name == "cargas de café" || to.name == "cargas de café" {
		note = " (carga de café = 125 kg = 10 arrobas)"
	} else if from.name == "arrobas" || to.name == "arrobas" {
		note = " (arroba = 12,5 kg)"
	} else if from.name == "fanegadas" || to.name == "fanegadas" {
		note = " (fanegada = 6.400 m²)"
	}
	return fmt.Sprintf("%s %s = %s %s%s",
		formatNumber(value), from.name,
		formatNumber(roundTo(result, 6)), to.name, note), true
}

// lookupUnit resolves a possibly multi-word, possibly noisy unit
// phrase ("millas por favor", "carga de cafe") by trying the whole
// phrase, then dropping trailing words until something matches.
func lookupUnit(phrase string) (unit, bool) {
	words := strings.Fields(strings.TrimSpace(phrase))
	// Drop leading filler that the regex may have captured.
	for len(words) > 0 && (words[0] == "de" || words[0] == "grados") && len(words) > 1 {
		if _, ok := units[strings.Join(words, " ")]; ok {
			break
		}
		words = words[1:]
	}
	for n := len(words); n >= 1; n-- {
		if u, ok := units[strings.Join(words[:n], " ")]; ok {
			return u, true
		}
	}
	return unit{}, false
}

func convertTemp(v float64, from, to string) float64 {
	var c float64
	switch from {
	case "°C":
		c = v
	case "°F":
		c = (v - 32) * 5 / 9
	case "K":
		c = v - 273.15
	}
	switch to {
	case "°C":
		return c
	case "°F":
		return c*9/5 + 32
	case "K":
		return c + 273.15
	}
	return c
}

// UnitNames returns every recognized unit alias, sorted. Useful for
// help text and tests; not needed by Try.
func UnitNames() []string {
	out := make([]string, 0, len(units))
	for k := range units {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

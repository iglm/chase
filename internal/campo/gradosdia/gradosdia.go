// Package gradosdia implementa la capacidad 65: grados-día y horas frío
// (equivalente cosechado de phenolopy, solo biblioteca estándar).
//
// Supuestos declarados: método de temperaturas extremas con techo opcional
// (tmax y tmin se recortan a [base, techo] antes de promediar); los umbrales
// por cultivo de Preset son valores de literatura general, no calibración
// local de Sevilla ni de ningún lote: sirven de arranque y deben ajustarse
// con fenología observada antes de decidir cosecha o floración.
package gradosdia

import (
	"errors"
	"time"
)

// Dia es una observación diaria de temperatura (°C).
type Dia struct {
	Fecha time.Time
	Tmax  float64
	Tmin  float64
}

// Preset de umbrales térmicos por cultivo (literatura general, sin calibrar).
type Preset struct {
	Cultivo string
	Base    float64 // °C
	Techo   float64 // °C; 0 = sin techo
}

// Presets conocidos. Café: base 10 °C y techo 30 °C son los valores más
// citados para Coffea arabica; cacao: base 10 °C. Son orientativos.
var Presets = map[string]Preset{
	"cafe":   {"cafe", 10, 30},
	"cacao":  {"cacao", 10, 32},
	"maiz":   {"maiz", 10, 30},
	"frijol": {"frijol", 10, 30},
}

// GradosDiaDia: max(0, (min(tmax,techo)+max(tmin,base))/2 - base).
// Si techo <= base se ignora el techo.
func GradosDiaDia(tmax, tmin, base, techo float64) float64 {
	hi, lo := tmax, tmin
	if techo > base && hi > techo {
		hi = techo
	}
	if lo < base {
		lo = base
	}
	if hi < lo {
		hi = lo
	}
	gdd := (hi+lo)/2 - base
	if gdd < 0 {
		return 0
	}
	return gdd
}

// Acumulado suma grados-día de la serie y devuelve también el acumulado
// corriente por día (misma longitud que la serie).
func Acumulado(serie []Dia, base, techo float64) (total float64, corriente []float64) {
	corriente = make([]float64, len(serie))
	for i, d := range serie {
		total += GradosDiaDia(d.Tmax, d.Tmin, base, techo)
		corriente[i] = total
	}
	return total, corriente
}

// FechaAlcance devuelve la fecha en que el acumulado alcanza la meta
// (p. ej. grados-día a floración o a madurez). ok=false si no se alcanza.
func FechaAlcance(serie []Dia, base, techo, meta float64) (time.Time, bool) {
	acum := 0.0
	for _, d := range serie {
		acum += GradosDiaDia(d.Tmax, d.Tmin, base, techo)
		if acum >= meta {
			return d.Fecha, true
		}
	}
	return time.Time{}, false
}

// DiasParaMeta estima días para acumular meta a la tasa media reciente
// (grados-día/día de la serie). Error si la tasa es cero.
func DiasParaMeta(serie []Dia, base, techo, meta float64) (float64, error) {
	if len(serie) == 0 {
		return 0, errors.New("serie vacía")
	}
	total, _ := Acumulado(serie, base, techo)
	tasa := total / float64(len(serie))
	if tasa <= 0 {
		return 0, errors.New("tasa de acumulación cero en la serie")
	}
	return meta / tasa, nil
}

// HorasFrio cuenta horas con temperatura <= umbral (clásico 7,2 °C) en una
// serie horaria. Para series diarias no hay atajo honesto: se necesita la
// curva horaria o un modelo de interpolación declarado aparte.
func HorasFrio(horaria []float64, umbral float64) int {
	n := 0
	for _, t := range horaria {
		if t <= umbral {
			n++
		}
	}
	return n
}

// UnidadesFrioUtah suma el modelo de Utah (Richardson et al.): pesos por
// banda horaria de temperatura, con penalización por calor. Es un índice
// de frutales de clima templado; en trópico alto se reporta solo como
// referencia comparativa, no como requisito de café/cacao.
func UnidadesFrioUtah(horaria []float64) float64 {
	total := 0.0
	for _, t := range horaria {
		switch {
		case t < 1.4:
			// 0
		case t < 2.4:
			total += 0.5
		case t < 9.1:
			total += 1
		case t < 12.4:
			total += 0.5
		case t < 15.9:
			// 0
		case t < 18.0:
			total -= 0.5
		default:
			total -= 1
		}
	}
	return total
}

// HorasCalor cuenta horas por encima de un umbral (estrés térmico).
func HorasCalor(horaria []float64, umbral float64) int {
	n := 0
	for _, t := range horaria {
		if t > umbral {
			n++
		}
	}
	return n
}

// AmplitudTermicaMedia: media de (tmax-tmin) de la serie.
func AmplitudTermicaMedia(serie []Dia) (float64, error) {
	if len(serie) == 0 {
		return 0, errors.New("serie vacía")
	}
	s := 0.0
	for _, d := range serie {
		s += d.Tmax - d.Tmin
	}
	return s / float64(len(serie)), nil
}

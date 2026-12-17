// Package eco implements ideas 95 (smart Eco mode: pick the route by
// energy/cost/quality) and 96 (footprint panel data: energy, estimated
// emissions and cost per automation, with a saving recommendation).
// Deterministic and 0-token; emission factor is a declared input, not
// a hidden constant presented as fact.
package eco

import "fmt"

// Ruta is one way to solve a task (local tool, small model, big model).
type Ruta struct {
	Nombre    string
	CostoUSD  float64
	EnergiaWh float64
	Calidad   float64 // 0..1 expected quality for this task
}

// ElegirEco picks the lowest energy+cost route that still meets the
// minimum quality. Energy dominates: 1 Wh weighs like USD 0.01, so a
// free-but-hungry route does not automatically win.
func ElegirEco(rutas []Ruta, calidadMin float64) (Ruta, bool) {
	var mejor Ruta
	ok := false
	for _, r := range rutas {
		if r.Calidad < calidadMin {
			continue
		}
		if !ok || puntaje(r) < puntaje(mejor) {
			mejor, ok = r, true
		}
	}
	return mejor, ok
}

func puntaje(r Ruta) float64 { return r.EnergiaWh + r.CostoUSD*100 }

// Huella is the footprint of one automation run (idea 96 panel row).
type Huella struct {
	EnergiaWh float64
	CO2g      float64
	CostoUSD  float64
}

// Estimar converts energy+cost into a footprint. factorCO2gPorKWh is
// declared by the caller (grid mix varies); 0 means "unknown", and
// CO2g is then reported as 0 = not estimated, never invented.
func Estimar(energiaWh, costoUSD, factorCO2gPorKWh float64) Huella {
	return Huella{EnergiaWh: energiaWh, CostoUSD: costoUSD,
		CO2g: energiaWh / 1000 * factorCO2gPorKWh}
}

// Sumar aggregates footprints for the panel totals.
func Sumar(hs []Huella) Huella {
	var t Huella
	for _, h := range hs {
		t.EnergiaWh += h.EnergiaWh
		t.CO2g += h.CO2g
		t.CostoUSD += h.CostoUSD
	}
	return t
}

// Recomendacion gives one plain-language saving tip for a footprint.
func Recomendacion(h Huella) string {
	switch {
	case h.EnergiaWh >= 100:
		return fmt.Sprintf("Esta tarea usó %.0f Wh: prueba la ruta local o el modelo pequeño; suele bastar.", h.EnergiaWh)
	case h.CostoUSD >= 0.10:
		return fmt.Sprintf("Esta tarea costó USD %.2f: agrupa pedidos parecidos para pagar una sola vez.", h.CostoUSD)
	default:
		return "Huella baja: sigue así, la ruta elegida ya es liviana."
	}
}

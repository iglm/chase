// Package costos arma el costo de producción cafetero por actividad y el
// punto de equilibrio. No estaba contemplado: finanzas (#62) es VPN/TIR
// genérico, no la estructura de costos por labor del cafetal.
// Caso de uso: responderle a un caficultor de Río Pijao cuántas cargas por
// hectárea necesita solo para no perder, al precio interno del día.
package costos

import "fmt"

type Actividad struct {
	Nombre     string
	Cantidad   float64 // por hectárea (jornales, bultos, litros...)
	Unidad     string
	PrecioUnit float64
	EsVariable bool // varía con la cosecha (recolección, beneficio, transporte)
}

func (a Actividad) Total() float64 { return a.Cantidad * a.PrecioUnit }

type Analisis struct {
	CostoFijoHa      float64
	CostoVariableHa  float64 // a la producción supuesta
	CostoTotalHa     float64
	CostoPorCarga    float64
	IngresoHa        float64
	MargenHa         float64
	EquilibrioCargas float64 // cargas/ha para margen cero; -1 si nunca
	PrecioMinimo     float64 // precio por carga para margen cero a esa producción
}

// Analizar: produccionCargasHa y precioCarga del escenario; el costo variable
// se trata como costo por carga derivado de las actividades variables a esa
// producción (recolección por kg etc. ya viene prorrateada por hectárea).
func Analizar(actividades []Actividad, produccionCargasHa, precioCarga float64) (Analisis, error) {
	if produccionCargasHa <= 0 || precioCarga < 0 {
		return Analisis{}, fmt.Errorf("producción > 0 y precio >= 0")
	}
	var a Analisis
	for _, act := range actividades {
		if act.Cantidad < 0 || act.PrecioUnit < 0 {
			return Analisis{}, fmt.Errorf("actividad %q con valores negativos", act.Nombre)
		}
		if act.EsVariable {
			a.CostoVariableHa += act.Total()
		} else {
			a.CostoFijoHa += act.Total()
		}
	}
	a.CostoTotalHa = a.CostoFijoHa + a.CostoVariableHa
	a.CostoPorCarga = a.CostoTotalHa / produccionCargasHa
	a.IngresoHa = produccionCargasHa * precioCarga
	a.MargenHa = a.IngresoHa - a.CostoTotalHa
	a.PrecioMinimo = a.CostoPorCarga
	variablePorCarga := a.CostoVariableHa / produccionCargasHa
	if precioCarga > variablePorCarga {
		a.EquilibrioCargas = a.CostoFijoHa / (precioCarga - variablePorCarga)
	} else {
		a.EquilibrioCargas = -1 // ni produciendo más se cubre: cada carga pierde
	}
	return a, nil
}

// Sensibilidad: margen por hectárea para una lista de precios de carga.
func Sensibilidad(actividades []Actividad, produccionCargasHa float64, precios []float64) ([]float64, error) {
	out := make([]float64, len(precios))
	for i, p := range precios {
		a, err := Analizar(actividades, produccionCargasHa, p)
		if err != nil {
			return nil, err
		}
		out[i] = a.MargenHa
	}
	return out, nil
}

// Participacion devuelve el % del costo total de cada actividad (Pareto de
// costos: dónde se va la plata).
func Participacion(actividades []Actividad) map[string]float64 {
	total := 0.0
	for _, a := range actividades {
		total += a.Total()
	}
	out := map[string]float64{}
	if total == 0 {
		return out
	}
	for _, a := range actividades {
		out[a.Nombre] += a.Total() / total * 100
	}
	return out
}

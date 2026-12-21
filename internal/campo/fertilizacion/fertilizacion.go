// Package fertilizacion implementa la capacidad 69: fertilización NPK,
// mezclas y costo (fórmulas tipo IFDC, solo biblioteca estándar).
//
// Supuestos declarados: grados comerciales típicos (urea 46-0-0, DAP 18-46-0,
// MAP 11-52-0, KCl 0-0-60, TSP 0-46-0, sulfato de amonio 21-0-0 con 24 % S,
// nitrato de amonio 34-0-0, roca fosfórica no incluida por solubilidad
// variable); el grado real manda el de la etiqueta del bulto y por eso toda
// fuente es editable. La mezcla exacta de 3 fuentes resuelve el sistema
// lineal N-P2O5-K2O; si da cantidades negativas, esa combinación no puede
// dar el grado pedido y se dice, no se recorta en silencio.
package fertilizacion

import (
	"errors"
	"fmt"
	"math"
)

// Fuente es un fertilizante con grado N-P2O5-K2O en % y precio por kg.
type Fuente struct {
	Nombre       string
	N, P2O5, K2O float64 // %
	PrecioKg     float64 // moneda/kg; 0 = sin precio
}

// Catalogo de fuentes típicas (grado de etiqueta manda sobre estos valores).
var Catalogo = map[string]Fuente{
	"urea":           {"urea", 46, 0, 0, 0},
	"dap":            {"DAP", 18, 46, 0, 0},
	"map":            {"MAP", 11, 52, 0, 0},
	"kcl":            {"KCl", 0, 0, 60, 0},
	"tsp":            {"TSP", 0, 46, 0, 0},
	"sulfato_amonio": {"sulfato de amonio", 21, 0, 0, 0},
	"nitrato_amonio": {"nitrato de amonio", 34, 0, 0, 0},
	"15-15-15":       {"15-15-15", 15, 15, 15, 0},
	"17-6-18-2":      {"17-6-18-2", 17, 6, 18, 0},
	"25-4-24":        {"25-4-24", 25, 4, 24, 0},
}

// Requerimiento de nutrientes en kg/ha.
type Requerimiento struct {
	N, P2O5, K2O float64
}

// LineaMezcla: cantidad de una fuente en la mezcla.
type LineaMezcla struct {
	Fuente  Fuente
	KgHa    float64
	Bultos  float64 // bultos de 50 kg por ha (fracción exacta)
	CostoHa float64
}

// Mezcla resuelta con aportes y costo.
type Mezcla struct {
	Lineas       []LineaMezcla
	Aporte       Requerimiento // kg/ha realmente aportados
	TotalKgHa    float64
	CostoTotalHa float64
}

// MezclaExacta resuelve kg/ha de exactamente 3 fuentes para cubrir el
// requerimiento (sistema lineal 3x3 por eliminación gaussiana).
func MezclaExacta(req Requerimiento, fuentes [3]Fuente) (Mezcla, error) {
	// Matriz a[i][j] = fracción del nutriente i en la fuente j.
	a := [3][4]float64{
		{fuentes[0].N / 100, fuentes[1].N / 100, fuentes[2].N / 100, req.N},
		{fuentes[0].P2O5 / 100, fuentes[1].P2O5 / 100, fuentes[2].P2O5 / 100, req.P2O5},
		{fuentes[0].K2O / 100, fuentes[1].K2O / 100, fuentes[2].K2O / 100, req.K2O},
	}
	x, err := resolver3(a)
	if err != nil {
		return Mezcla{}, err
	}
	for j, v := range x {
		if v < -1e-9 {
			return Mezcla{}, fmt.Errorf("la combinación no puede dar el grado: %s daría %.2f kg/ha negativos",
				fuentes[j].Nombre, v)
		}
		if v < 0 {
			x[j] = 0
		}
	}
	return construirMezcla(fuentes[:], x[:]), nil
}

func resolver3(a [3][4]float64) ([3]float64, error) {
	for col := 0; col < 3; col++ {
		piv := col
		for f := col + 1; f < 3; f++ {
			if math.Abs(a[f][col]) > math.Abs(a[piv][col]) {
				piv = f
			}
		}
		if math.Abs(a[piv][col]) < 1e-12 {
			return [3]float64{}, errors.New("fuentes linealmente dependientes: no hay mezcla única")
		}
		a[col], a[piv] = a[piv], a[col]
		for f := col + 1; f < 3; f++ {
			factor := a[f][col] / a[col][col]
			for c := col; c < 4; c++ {
				a[f][c] -= factor * a[col][c]
			}
		}
	}
	var x [3]float64
	for i := 2; i >= 0; i-- {
		s := a[i][3]
		for c := i + 1; c < 3; c++ {
			s -= a[i][c] * x[c]
		}
		x[i] = s / a[i][i]
	}
	return x, nil
}

func construirMezcla(fuentes []Fuente, kg []float64) Mezcla {
	m := Mezcla{}
	for i, f := range fuentes {
		linea := LineaMezcla{Fuente: f, KgHa: kg[i], Bultos: kg[i] / 50,
			CostoHa: kg[i] * f.PrecioKg}
		m.Lineas = append(m.Lineas, linea)
		m.Aporte.N += kg[i] * f.N / 100
		m.Aporte.P2O5 += kg[i] * f.P2O5 / 100
		m.Aporte.K2O += kg[i] * f.K2O / 100
		m.TotalKgHa += kg[i]
		m.CostoTotalHa += linea.CostoHa
	}
	return m
}

// MezclaSecuencial es el método de campo clásico: primero la fuente de P
// (que puede aportar N, p. ej. DAP), luego la de K y por último se completa
// el N restante con la fuente nitrogenada. Si el DAP ya supera el N pedido,
// el exceso queda declarado en Aporte y la urea va en cero.
func MezclaSecuencial(req Requerimiento, fuenteP, fuenteK, fuenteN Fuente) (Mezcla, error) {
	if fuenteP.P2O5 <= 0 || fuenteK.K2O <= 0 || fuenteN.N <= 0 {
		return Mezcla{}, errors.New("cada fuente debe aportar su nutriente principal")
	}
	kgP := req.P2O5 / (fuenteP.P2O5 / 100)
	kgK := req.K2O / (fuenteK.K2O / 100)
	nYa := kgP*fuenteP.N/100 + kgK*fuenteK.N/100
	kgN := 0.0
	if req.N > nYa {
		kgN = (req.N - nYa) / (fuenteN.N / 100)
	}
	return construirMezcla([]Fuente{fuenteP, fuenteK, fuenteN}, []float64{kgP, kgK, kgN}), nil
}

// GradoDeMezcla: grado N-P2O5-K2O (%) de una mezcla ya pesada.
func GradoDeMezcla(fuentes []Fuente, kg []float64) (Requerimiento, error) {
	if len(fuentes) != len(kg) || len(kg) == 0 {
		return Requerimiento{}, errors.New("fuentes y kg de igual longitud no vacía")
	}
	m := construirMezcla(fuentes, kg)
	if m.TotalKgHa <= 0 {
		return Requerimiento{}, errors.New("masa total cero")
	}
	return Requerimiento{
		N:    m.Aporte.N / m.TotalKgHa * 100,
		P2O5: m.Aporte.P2O5 / m.TotalKgHa * 100,
		K2O:  m.Aporte.K2O / m.TotalKgHa * 100,
	}, nil
}

// CostoPorKgNutriente: precio/kg de fuente dividido por su fracción del
// nutriente (para comparar urea vs sulfato de amonio por kg de N, etc.).
func CostoPorKgNutriente(f Fuente, nutriente string) (float64, error) {
	var grado float64
	switch nutriente {
	case "N":
		grado = f.N
	case "P2O5":
		grado = f.P2O5
	case "K2O":
		grado = f.K2O
	default:
		return 0, fmt.Errorf("nutriente desconocido: %s", nutriente)
	}
	if grado <= 0 {
		return 0, fmt.Errorf("%s no aporta %s", f.Nombre, nutriente)
	}
	return f.PrecioKg / (grado / 100), nil
}

// DosisPorPlantaG: g/planta de una dosis kg/ha a una densidad dada.
func DosisPorPlantaG(kgHa, plantasHa float64) (float64, error) {
	if plantasHa <= 0 {
		return 0, errors.New("plantas/ha positivo")
	}
	return kgHa * 1000 / plantasHa, nil
}

// BultosParaArea: bultos enteros de 50 kg para un área, con sobrante.
func BultosParaArea(kgHa, areaHa float64) (bultos int, sobranteKg float64, err error) {
	if kgHa < 0 || areaHa < 0 {
		return 0, 0, errors.New("dosis y área no negativas")
	}
	total := kgHa * areaHa
	bultos = int(math.Ceil(total / 50))
	return bultos, float64(bultos)*50 - total, nil
}

// ExtraccionNutrientes estima extracción (kg) = rendimiento(t) · coeficiente
// (kg nutriente por t cosechada); el coeficiente es dato del cultivo y se
// pasa explícito, no se esconde en la función.
func ExtraccionNutrientes(rendimientoT, kgPorT float64) float64 {
	return rendimientoT * kgPorT
}

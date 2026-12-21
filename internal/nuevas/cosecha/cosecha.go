// Package cosecha convierte la cadena completa cereza -> pergamino -> excelso
// con corrección de humedad. No es densidad/población (oleada 3, #73): es el
// balance de masa de la cosecha y su rendimiento económico por árbol y lote.
// Caso de uso: Lucas pesa cereza de un pase en un lote de Sevilla y necesita
// saber cuántas cargas de pergamino seco (125 kg) y cuánto excelso salen,
// antes de decidir venta o beneficio.
package cosecha

import "fmt"

const KgPorCargaPergamino = 125.0

type Entrada struct {
	CerezaKg              float64 // cereza fresca pesada
	FactorCerezaPergamino float64 // kg cereza por kg pergamino a humedad medida (típ. 4.5-5.5, calibrable por finca)
	HumedadMedidaPct      float64 // humedad del pergamino al pesar/estimar
	HumedadObjetivoPct    float64 // humedad comercial objetivo (p. ej. 11)
	RendimientoTrilla     float64 // fracción excelso/pergamino seco, 0-1 (p. ej. 0.80)
	Arboles               int
	AreaHa                float64
	PrecioCargaPergamino  float64 // opcional, moneda local
}

type Resultado struct {
	PergaminoHumedadMedidaKg float64
	PergaminoSecoKg          float64 // corregido a humedad objetivo
	ExcelsoKg                float64
	CargasPergamino          float64
	CerezaPorArbolKg         float64
	PergaminoSecoPorHaKg     float64
	CargasPorHa              float64
	IngresoEstimado          float64
}

func Calcular(e Entrada) (Resultado, error) {
	if e.CerezaKg < 0 || e.FactorCerezaPergamino <= 0 {
		return Resultado{}, fmt.Errorf("cereza >= 0 y factor > 0 requeridos")
	}
	if e.HumedadMedidaPct < 0 || e.HumedadMedidaPct >= 100 || e.HumedadObjetivoPct < 0 || e.HumedadObjetivoPct >= 100 {
		return Resultado{}, fmt.Errorf("humedades en [0,100)")
	}
	if e.RendimientoTrilla < 0 || e.RendimientoTrilla > 1 {
		return Resultado{}, fmt.Errorf("rendimiento de trilla en [0,1]")
	}
	medido := e.CerezaKg / e.FactorCerezaPergamino
	// Conservación de materia seca: MS = m*(100-H)/100.
	seco := medido * (100 - e.HumedadMedidaPct) / (100 - e.HumedadObjetivoPct)
	r := Resultado{
		PergaminoHumedadMedidaKg: medido,
		PergaminoSecoKg:          seco,
		ExcelsoKg:                seco * e.RendimientoTrilla,
		CargasPergamino:          seco / KgPorCargaPergamino,
		IngresoEstimado:          seco / KgPorCargaPergamino * e.PrecioCargaPergamino,
	}
	if e.Arboles > 0 {
		r.CerezaPorArbolKg = e.CerezaKg / float64(e.Arboles)
	}
	if e.AreaHa > 0 {
		r.PergaminoSecoPorHaKg = seco / e.AreaHa
		r.CargasPorHa = r.CargasPergamino / e.AreaHa
	}
	return r, nil
}

// EstimarCerezaLote extrapola un muestreo de árboles a todo el lote.
func EstimarCerezaLote(cerezaMuestreadaKg float64, arbolesMuestreados, arbolesLote int) (totalKg, porArbolKg float64, err error) {
	if cerezaMuestreadaKg < 0 || arbolesMuestreados <= 0 || arbolesLote <= 0 || arbolesMuestreados > arbolesLote {
		return 0, 0, fmt.Errorf("muestreo inválido")
	}
	porArbolKg = cerezaMuestreadaKg / float64(arbolesMuestreados)
	return porArbolKg * float64(arbolesLote), porArbolKg, nil
}

// FactorReal cierra el ciclo: con cereza entrada y pergamino seco salida de
// beneficio calcula el factor real de la finca para calibrar el próximo pase.
func FactorReal(cerezaKg, pergaminoSecoKg float64) (float64, error) {
	if cerezaKg <= 0 || pergaminoSecoKg <= 0 || pergaminoSecoKg > cerezaKg {
		return 0, fmt.Errorf("masas inválidas")
	}
	return cerezaKg / pergaminoSecoKg, nil
}

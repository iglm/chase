// Package insumos compara ofertas de insumos puestas en finca: precio +
// flete, costo por kg, por kg de nutriente y por hectárea a la dosis dada, y
// cuántos bultos comprar para un área. No estaba contemplado: fertilización
// (#69) calcula mezclas, pero no la compra con flete a vereda.
// Caso de uso: la urea está más barata en Armenia que en Sevilla, pero con el
// flete a El Venado sale más cara por kg de N; Chase lo demuestra con números.
package insumos

import (
	"fmt"
	"math"
	"sort"
)

type Oferta struct {
	Producto       string
	Proveedor      string
	PresentacionKg float64 // bulto típico 50 kg
	Precio         float64 // por presentación
	FleteTotal     float64 // flete del pedido completo
	CantidadBultos int     // bultos del pedido (para prorratear flete)
	NutrientePct   float64 // % del nutriente de interés (urea 46% N); 0 si no aplica
	DosisKgHa      float64 // dosis de producto por hectárea; 0 si no aplica
}

type Comparada struct {
	Oferta
	CostoPuestoBulto    float64
	CostoPorKg          float64
	CostoPorKgNutriente float64 // 0 si no hay nutriente declarado
	CostoPorHa          float64 // 0 si no hay dosis
}

func Evaluar(o Oferta) (Comparada, error) {
	if o.PresentacionKg <= 0 || o.Precio < 0 || o.FleteTotal < 0 || o.CantidadBultos <= 0 {
		return Comparada{}, fmt.Errorf("oferta %q inválida", o.Producto)
	}
	if o.NutrientePct < 0 || o.NutrientePct > 100 || o.DosisKgHa < 0 {
		return Comparada{}, fmt.Errorf("nutriente/dosis inválidos en %q", o.Producto)
	}
	c := Comparada{Oferta: o}
	c.CostoPuestoBulto = o.Precio + o.FleteTotal/float64(o.CantidadBultos)
	c.CostoPorKg = c.CostoPuestoBulto / o.PresentacionKg
	if o.NutrientePct > 0 {
		c.CostoPorKgNutriente = c.CostoPorKg / (o.NutrientePct / 100)
	}
	if o.DosisKgHa > 0 {
		c.CostoPorHa = c.CostoPorKg * o.DosisKgHa
	}
	return c, nil
}

// Comparar ordena de menor a mayor costo por kg de nutriente (o por kg si
// ninguna declara nutriente) y devuelve el ahorro de la mejor frente a la peor
// en esa misma métrica.
func Comparar(ofertas []Oferta) (orden []Comparada, ahorroMejorVsPeor float64, err error) {
	if len(ofertas) == 0 {
		return nil, 0, fmt.Errorf("sin ofertas")
	}
	for _, o := range ofertas {
		c, err := Evaluar(o)
		if err != nil {
			return nil, 0, err
		}
		orden = append(orden, c)
	}
	metrica := func(c Comparada) float64 {
		if c.CostoPorKgNutriente > 0 {
			return c.CostoPorKgNutriente
		}
		return c.CostoPorKg
	}
	sort.SliceStable(orden, func(i, j int) bool { return metrica(orden[i]) < metrica(orden[j]) })
	return orden, metrica(orden[len(orden)-1]) - metrica(orden[0]), nil
}

// BultosParaArea: bultos enteros para cubrir dosis*área, con sobrante en kg.
func BultosParaArea(dosisKgHa, areaHa, presentacionKg float64) (bultos int, sobranteKg float64, err error) {
	if dosisKgHa <= 0 || areaHa <= 0 || presentacionKg <= 0 {
		return 0, 0, fmt.Errorf("dosis/área/presentación > 0")
	}
	necesario := dosisKgHa * areaHa
	bultos = int(math.Ceil(necesario / presentacionKg))
	return bultos, float64(bultos)*presentacionKg - necesario, nil
}

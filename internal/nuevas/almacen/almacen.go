// Package almacen gestiona bodega de insumos/kits con FEFO (primero en
// vencer, primero en salir), alertas de vencimiento y stock mínimo y días de
// cobertura. No estaba contemplado: hay códigos de barras (#82) e inventario
// como uso de Excel (#5), pero no la lógica de rotación por vencimiento.
// Caso de uso: el fungicida que vence en marzo debe salir antes que el de
// septiembre, y Chase avisa cuando la urea alcanza para menos de una labor.
package almacen

import (
	"fmt"
	"sort"
	"time"
)

type Lote struct {
	Producto string
	Cantidad float64
	Unidad   string
	Ingreso  time.Time
	Vence    time.Time // cero = sin vencimiento declarado
}

// OrdenFEFO: vencimiento más próximo primero; sin vencimiento al final;
// desempate por ingreso más viejo.
func OrdenFEFO(lotes []Lote) []Lote {
	out := append([]Lote(nil), lotes...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Vence.IsZero() != b.Vence.IsZero() {
			return b.Vence.IsZero()
		}
		if !a.Vence.Equal(b.Vence) {
			return a.Vence.Before(b.Vence)
		}
		return a.Ingreso.Before(b.Ingreso)
	})
	return out
}

// Despachar retira cantidad en orden FEFO y devuelve los lotes restantes y
// el detalle retirado. Error si no alcanza el stock (no despacha parcial).
func Despachar(lotes []Lote, producto string, cantidad float64) (restantes, retirado []Lote, err error) {
	if cantidad <= 0 {
		return nil, nil, fmt.Errorf("cantidad > 0")
	}
	stock := 0.0
	for _, l := range lotes {
		if l.Producto == producto {
			stock += l.Cantidad
		}
	}
	if stock < cantidad {
		return nil, nil, fmt.Errorf("stock insuficiente de %s: hay %g, piden %g", producto, stock, cantidad)
	}
	falta := cantidad
	for _, l := range OrdenFEFO(lotes) {
		if l.Producto != producto || falta == 0 {
			restantes = append(restantes, l)
			continue
		}
		toma := l.Cantidad
		if toma > falta {
			toma = falta
		}
		retirado = append(retirado, Lote{Producto: l.Producto, Cantidad: toma, Unidad: l.Unidad, Ingreso: l.Ingreso, Vence: l.Vence})
		falta -= toma
		if l.Cantidad-toma > 0 {
			l.Cantidad -= toma
			restantes = append(restantes, l)
		}
	}
	return restantes, retirado, nil
}

type Alerta struct {
	Producto string
	Tipo     string // vencido | por-vencer | stock-bajo
	Detalle  string
}

// Alertas: vencidos, por vencer en `diasAviso` y productos bajo stock mínimo.
func Alertas(lotes []Lote, hoy time.Time, diasAviso int, stockMinimo map[string]float64) []Alerta {
	var out []Alerta
	stock := map[string]float64{}
	for _, l := range lotes {
		stock[l.Producto] += l.Cantidad
		if l.Vence.IsZero() || l.Cantidad == 0 {
			continue
		}
		dias := int(l.Vence.Sub(hoy).Hours() / 24)
		switch {
		case dias < 0:
			out = append(out, Alerta{l.Producto, "vencido",
				fmt.Sprintf("%g %s vencieron hace %d días", l.Cantidad, l.Unidad, -dias)})
		case dias <= diasAviso:
			out = append(out, Alerta{l.Producto, "por-vencer",
				fmt.Sprintf("%g %s vencen en %d días", l.Cantidad, l.Unidad, dias)})
		}
	}
	for producto, minimo := range stockMinimo {
		if stock[producto] < minimo {
			out = append(out, Alerta{producto, "stock-bajo",
				fmt.Sprintf("hay %g, mínimo %g", stock[producto], minimo)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tipo != out[j].Tipo {
			return out[i].Tipo < out[j].Tipo
		}
		return out[i].Producto < out[j].Producto
	})
	return out
}

// DiasCobertura: cuánto dura el stock al consumo diario declarado.
func DiasCobertura(lotes []Lote, producto string, consumoDiario float64) (float64, error) {
	if consumoDiario <= 0 {
		return 0, fmt.Errorf("consumo diario > 0")
	}
	stock := 0.0
	for _, l := range lotes {
		if l.Producto == producto {
			stock += l.Cantidad
		}
	}
	return stock / consumoDiario, nil
}

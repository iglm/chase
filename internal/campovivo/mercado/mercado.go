// Package mercado apoya la decisión de venta de café SOLO con datos dados
// por el usuario (precio, bolsa, TRM, costos, umbrales). No consulta ni
// inventa precios: si falta un dato o está vencido, lo declara.
package mercado

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

// Dato es un valor de mercado con procedencia y fecha obligatorias.
type Dato struct {
	Valor  float64
	Fecha  time.Time
	Fuente string
}

func (d Dato) Validar(nombre string) error {
	if d.Valor <= 0 || math.IsNaN(d.Valor) {
		return fmt.Errorf("mercado: %s debe ser > 0 (dado: %v); no se inventa", nombre, d.Valor)
	}
	if d.Fecha.IsZero() || d.Fuente == "" {
		return fmt.Errorf("mercado: %s exige fecha y fuente declaradas", nombre)
	}
	return nil
}

// EdadDias y vigencia: un dato viejo no se usa como si fuera de hoy.
func (d Dato) EdadDias(ahora time.Time) float64 { return ahora.Sub(d.Fecha).Hours() / 24 }
func (d Dato) Vigente(ahora time.Time, maxDias float64) bool {
	e := d.EdadDias(ahora)
	return e >= 0 && e <= maxDias
}

const LibrasPorKg = 2.2046226218

// PrecioBolsaCOPkg convierte bolsa (centavos USD/libra) + diferencial dado
// (centavos/libra, puede ser negativo) a COP/kg con la TRM dada.
// Es aritmética de conversión, no una cotización: los tres datos son dados.
func PrecioBolsaCOPkg(bolsaCentLb Dato, diferencialCentLb float64, trm Dato) (float64, error) {
	if err := bolsaCentLb.Validar("bolsa"); err != nil {
		return 0, err
	}
	if err := trm.Validar("TRM"); err != nil {
		return 0, err
	}
	usdLb := (bolsaCentLb.Valor + diferencialCentLb) / 100
	if usdLb <= 0 {
		return 0, errors.New("mercado: bolsa + diferencial dado no es positivo")
	}
	return usdLb * LibrasPorKg * trm.Valor, nil
}

type Oferta struct {
	Comprador    string
	PrecioKgCOP  Dato    // precio ofrecido por kg, dado
	TransporteKg float64 // COP/kg dado, >= 0
	ComisionPct  float64 // % dado, [0,100)
	OtrosKgCOP   float64
}

type Resultado struct {
	Comprador      string
	PrecioKgCOP    float64
	NetoKgCOP      float64
	Kg             float64
	IngresoNetoCOP float64
}

// IngresoNeto: kg * (precio - transporte - otros - comisión% del precio).
func IngresoNeto(kg float64, o Oferta) (Resultado, error) {
	if kg <= 0 {
		return Resultado{}, errors.New("mercado: kg debe ser > 0")
	}
	if err := o.PrecioKgCOP.Validar("precio"); err != nil {
		return Resultado{}, err
	}
	if o.TransporteKg < 0 || o.OtrosKgCOP < 0 || o.ComisionPct < 0 || o.ComisionPct >= 100 {
		return Resultado{}, errors.New("mercado: costos dados inválidos")
	}
	netoKg := o.PrecioKgCOP.Valor*(1-o.ComisionPct/100) - o.TransporteKg - o.OtrosKgCOP
	return Resultado{o.Comprador, o.PrecioKgCOP.Valor, netoKg, kg, netoKg * kg}, nil
}

// CompararOfertas ordena por ingreso neto descendente, con los datos dados.
func CompararOfertas(kg float64, ofertas []Oferta) ([]Resultado, error) {
	if len(ofertas) == 0 {
		return nil, errors.New("mercado: sin ofertas dadas no hay comparación")
	}
	var out []Resultado
	for _, o := range ofertas {
		r, err := IngresoNeto(kg, o)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IngresoNetoCOP > out[j].IngresoNetoCOP })
	return out, nil
}

// Escenario aplica una variación porcentual DADA por el usuario al precio
// (p. ej. -10, +5) y devuelve el ingreso neto resultante. No pronostica.
func Escenario(kg float64, o Oferta, variacionPct float64) (Resultado, error) {
	o.PrecioKgCOP.Valor *= 1 + variacionPct/100
	if o.PrecioKgCOP.Valor <= 0 {
		return Resultado{}, errors.New("mercado: la variación dada deja el precio no positivo")
	}
	return IngresoNeto(kg, o)
}

// PrecioEquilibrio: precio/kg al que el ingreso neto cubre un costo total
// dado. Despeja de netoKg*kg = costoTotal.
func PrecioEquilibrio(kg, costoTotalCOP, transporteKg, otrosKg, comisionPct float64) (float64, error) {
	if kg <= 0 || comisionPct < 0 || comisionPct >= 100 {
		return 0, errors.New("mercado: kg > 0 y comisión en [0,100)")
	}
	return (costoTotalCOP/kg + transporteKg + otrosKg) / (1 - comisionPct/100), nil
}

type Alerta struct {
	Tipo    string // "umbral", "dato_vencido", "caida"
	Mensaje string
}

// Alertas evalúa reglas con umbrales dados por el usuario sobre una serie
// de precios dada (orden cronológico). Sin umbral dado no hay alerta.
func Alertas(serie []Dato, umbralVentaCOPkg float64, ahora time.Time, maxDias float64) []Alerta {
	var out []Alerta
	if len(serie) == 0 {
		return []Alerta{{"dato_vencido", "sin datos dados: no hay precio que evaluar"}}
	}
	ultimo := serie[len(serie)-1]
	if !ultimo.Vigente(ahora, maxDias) {
		out = append(out, Alerta{"dato_vencido",
			fmt.Sprintf("último dato de %s (%.1f días, fuente %s): no usar como precio de hoy",
				ultimo.Fecha.Format("2006-01-02"), ultimo.EdadDias(ahora), ultimo.Fuente)})
	}
	if umbralVentaCOPkg > 0 && ultimo.Valor >= umbralVentaCOPkg {
		out = append(out, Alerta{"umbral",
			fmt.Sprintf("precio dado %.0f COP/kg alcanzó su umbral de venta %.0f", ultimo.Valor, umbralVentaCOPkg)})
	}
	return out
}

// VariacionPct entre dos datos dados; error si el base no es válido.
func VariacionPct(base, actual Dato) (float64, error) {
	if err := base.Validar("base"); err != nil {
		return 0, err
	}
	if err := actual.Validar("actual"); err != nil {
		return 0, err
	}
	return (actual.Valor/base.Valor - 1) * 100, nil
}

// MediaMovil de los últimos n datos dados; NaN si no alcanzan (no rellena).
func MediaMovil(serie []Dato, n int) float64 {
	if n <= 0 || len(serie) < n {
		return math.NaN()
	}
	s := 0.0
	for _, d := range serie[len(serie)-n:] {
		s += d.Valor
	}
	return s / float64(n)
}

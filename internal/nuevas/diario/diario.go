// Package diario es el diario de campo estructurado con códigos de lote.
// No estaba contemplado: hay formatos genéricos (CSV #110, ICS #88) pero no el
// registro agronómico con identidad de lote y trazabilidad de labores.
// Caso de uso: anotar por WhatsApp "2026-12-20 | SEV-CAF-03-A | fertilizacion
// | 4 bulto | urea" y luego preguntar cuándo fue la última fertilización del
// lote y cuánto insumo lleva en el año (base de costos y de certificación).
package diario

import (
	"encoding/csv"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// CodigoLote: FINCA-CULTIVO-NN[-SUB], p. ej. SEV-CAF-03-A, VEN-CAC-01.
type CodigoLote struct {
	Finca, Cultivo, Sub string
	Numero              int
}

var reLote = regexp.MustCompile(`^([A-Z]{2,4})-([A-Z]{3})-([0-9]{1,3})(?:-([A-Z0-9]{1,3}))?$`)

func ParseLote(s string) (CodigoLote, error) {
	m := reLote.FindStringSubmatch(strings.ToUpper(strings.TrimSpace(s)))
	if m == nil {
		return CodigoLote{}, fmt.Errorf("código de lote inválido: %q (formato FINCA-CUL-NN[-SUB])", s)
	}
	n, _ := strconv.Atoi(m[3])
	return CodigoLote{Finca: m[1], Cultivo: m[2], Numero: n, Sub: m[4]}, nil
}

func (c CodigoLote) String() string {
	s := fmt.Sprintf("%s-%s-%02d", c.Finca, c.Cultivo, c.Numero)
	if c.Sub != "" {
		s += "-" + c.Sub
	}
	return s
}

type Entrada struct {
	Fecha    time.Time
	Lote     CodigoLote
	Labor    string
	Cantidad float64
	Unidad   string
	Nota     string
}

func (e Entrada) Validar() error {
	if e.Fecha.IsZero() || e.Labor == "" {
		return fmt.Errorf("fecha y labor requeridas")
	}
	if e.Cantidad < 0 {
		return fmt.Errorf("cantidad negativa")
	}
	if e.Cantidad > 0 && e.Unidad == "" {
		return fmt.Errorf("cantidad sin unidad")
	}
	return nil
}

// ParseLinea acepta: 2026-12-20 | SEV-CAF-03-A | fertilizacion | 4 bulto | nota
func ParseLinea(linea string) (Entrada, error) {
	partes := strings.Split(linea, "|")
	if len(partes) < 3 {
		return Entrada{}, fmt.Errorf("se esperan fecha | lote | labor [| cantidad unidad | nota]")
	}
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	fecha, err := time.Parse("2006-01-02", partes[0])
	if err != nil {
		return Entrada{}, fmt.Errorf("fecha: %w", err)
	}
	lote, err := ParseLote(partes[1])
	if err != nil {
		return Entrada{}, err
	}
	e := Entrada{Fecha: fecha, Lote: lote, Labor: strings.ToLower(partes[2])}
	if len(partes) > 3 && partes[3] != "" {
		campos := strings.Fields(partes[3])
		if len(campos) != 2 {
			return Entrada{}, fmt.Errorf("cantidad debe ser 'número unidad'")
		}
		v, err := strconv.ParseFloat(strings.Replace(campos[0], ",", ".", 1), 64)
		if err != nil {
			return Entrada{}, err
		}
		e.Cantidad, e.Unidad = v, campos[1]
	}
	if len(partes) > 4 {
		e.Nota = strings.Join(partes[4:], "|")
	}
	return e, e.Validar()
}

type Resumen struct {
	PorLoteLabor map[string]float64 // "SEV-CAF-03-A/fertilizacion/bulto" -> total
	Conteo       map[string]int
}

// Resumir agrega cantidades por lote+labor+unidad y cuenta entradas.
func Resumir(entradas []Entrada) Resumen {
	r := Resumen{PorLoteLabor: map[string]float64{}, Conteo: map[string]int{}}
	for _, e := range entradas {
		clave := e.Lote.String() + "/" + e.Labor + "/" + e.Unidad
		r.PorLoteLabor[clave] += e.Cantidad
		r.Conteo[e.Lote.String()+"/"+e.Labor]++
	}
	return r
}

// UltimaLabor devuelve la fecha más reciente de una labor en un lote y los
// días transcurridos hasta `hoy` (para alertas de "hace X días sin...").
func UltimaLabor(entradas []Entrada, lote, labor string, hoy time.Time) (time.Time, int, bool) {
	var ultima time.Time
	for _, e := range entradas {
		if e.Lote.String() == lote && e.Labor == labor && e.Fecha.After(ultima) {
			ultima = e.Fecha
		}
	}
	if ultima.IsZero() {
		return ultima, 0, false
	}
	return ultima, int(hoy.Sub(ultima).Hours() / 24), true
}

// ExportarCSV ordena por fecha y escribe CSV con encabezado.
func ExportarCSV(entradas []Entrada) (string, error) {
	orden := append([]Entrada(nil), entradas...)
	sort.Slice(orden, func(i, j int) bool { return orden[i].Fecha.Before(orden[j].Fecha) })
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"fecha", "lote", "labor", "cantidad", "unidad", "nota"})
	for _, e := range orden {
		_ = w.Write([]string{e.Fecha.Format("2006-01-02"), e.Lote.String(), e.Labor,
			strconv.FormatFloat(e.Cantidad, 'f', -1, 64), e.Unidad, e.Nota})
	}
	w.Flush()
	return b.String(), w.Error()
}

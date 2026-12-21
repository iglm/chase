// Package gemelo es el gemelo digital de finca y lotes: historia viva de
// labores, clima, cosecha y costos, con indicadores derivados solo de los
// registros dados. No inventa datos: un indicador sin base devuelve error.
package gemelo

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

type TipoEvento string

const (
	Labor   TipoEvento = "labor"
	Clima   TipoEvento = "clima"
	Cosecha TipoEvento = "cosecha"
	Costo   TipoEvento = "costo"
	Ingreso TipoEvento = "ingreso"
	Nota    TipoEvento = "nota"
)

// Evento es un hecho fechado sobre un lote. Los campos numéricos que no
// aplican quedan en cero; CantidadKg solo vale para cosecha, LluviaMm y
// TempC para clima, MontoCOP para costo/ingreso.
type Evento struct {
	ID         string     `json:"id"`
	LoteID     string     `json:"lote_id"`
	Tipo       TipoEvento `json:"tipo"`
	Fecha      time.Time  `json:"fecha"`
	Detalle    string     `json:"detalle"`
	CantidadKg float64    `json:"cantidad_kg,omitempty"`
	LluviaMm   float64    `json:"lluvia_mm,omitempty"`
	TempC      float64    `json:"temp_c,omitempty"`
	TieneTemp  bool       `json:"tiene_temp,omitempty"`
	MontoCOP   float64    `json:"monto_cop,omitempty"`
	Fuente     string     `json:"fuente,omitempty"` // procedencia declarada
}

type Lote struct {
	ID       string  `json:"id"`
	Nombre   string  `json:"nombre"`
	Finca    string  `json:"finca"`
	Vereda   string  `json:"vereda,omitempty"`
	Cultivo  string  `json:"cultivo"`
	AreaHa   float64 `json:"area_ha"`
	Plantas  int     `json:"plantas,omitempty"`
	Lat, Lon float64 `json:"-"`
	Latitud  float64 `json:"latitud,omitempty"`
	Longitud float64 `json:"longitud,omitempty"`
}

type Finca struct {
	Nombre  string   `json:"nombre"`
	Lotes   []Lote   `json:"lotes"`
	Eventos []Evento `json:"eventos"`
}

func (f *Finca) AgregarLote(l Lote) error {
	if l.ID == "" || l.Nombre == "" || l.AreaHa <= 0 {
		return errors.New("gemelo: lote exige id, nombre y área > 0 ha")
	}
	for _, x := range f.Lotes {
		if x.ID == l.ID {
			return fmt.Errorf("gemelo: lote %q duplicado", l.ID)
		}
	}
	f.Lotes = append(f.Lotes, l)
	return nil
}

func (f *Finca) Lote(id string) (Lote, bool) {
	for _, l := range f.Lotes {
		if l.ID == id {
			return l, true
		}
	}
	return Lote{}, false
}

func (f *Finca) AgregarEvento(e Evento) error {
	if e.ID == "" || e.Fecha.IsZero() {
		return errors.New("gemelo: evento exige id y fecha")
	}
	if _, ok := f.Lote(e.LoteID); !ok {
		return fmt.Errorf("gemelo: lote %q no existe", e.LoteID)
	}
	switch e.Tipo {
	case Labor, Clima, Cosecha, Costo, Ingreso, Nota:
	default:
		return fmt.Errorf("gemelo: tipo %q desconocido", e.Tipo)
	}
	if e.CantidadKg < 0 || e.LluviaMm < 0 || e.MontoCOP < 0 {
		return errors.New("gemelo: cantidades, lluvia y montos no pueden ser negativos")
	}
	for _, x := range f.Eventos {
		if x.ID == e.ID {
			return fmt.Errorf("gemelo: evento %q duplicado", e.ID)
		}
	}
	f.Eventos = append(f.Eventos, e)
	sort.Slice(f.Eventos, func(i, j int) bool {
		if f.Eventos[i].Fecha.Equal(f.Eventos[j].Fecha) {
			return f.Eventos[i].ID < f.Eventos[j].ID
		}
		return f.Eventos[i].Fecha.Before(f.Eventos[j].Fecha)
	})
	return nil
}

// Historia devuelve los eventos de un lote en [desde, hasta] (cero = abierto).
func (f *Finca) Historia(loteID string, desde, hasta time.Time) []Evento {
	var out []Evento
	for _, e := range f.Eventos {
		if e.LoteID != loteID {
			continue
		}
		if !desde.IsZero() && e.Fecha.Before(desde) {
			continue
		}
		if !hasta.IsZero() && e.Fecha.After(hasta) {
			continue
		}
		out = append(out, e)
	}
	return out
}

type Resumen struct {
	LoteID          string
	AreaHa          float64
	Labores         int
	CosechaKg       float64
	RendimientoKgHa float64
	LluviaMm        float64
	DiasConLluvia   int
	TempMediaC      float64
	TieneTemp       bool
	CostosCOP       float64
	IngresosCOP     float64
	MargenCOP       float64
	CostoPorKgCOP   float64 // NaN si no hubo cosecha
	CostoPorHaCOP   float64
	UltimaLabor     time.Time
	UltimaCosecha   time.Time
}

// ResumenLote agrega solo lo registrado en el rango. CostoPorKg es NaN sin
// cosecha registrada, nunca un cero disfrazado.
func (f *Finca) ResumenLote(loteID string, desde, hasta time.Time) (Resumen, error) {
	l, ok := f.Lote(loteID)
	if !ok {
		return Resumen{}, fmt.Errorf("gemelo: lote %q no existe", loteID)
	}
	r := Resumen{LoteID: loteID, AreaHa: l.AreaHa, CostoPorKgCOP: math.NaN()}
	var tempSum float64
	var tempN int
	for _, e := range f.Historia(loteID, desde, hasta) {
		switch e.Tipo {
		case Labor:
			r.Labores++
			if e.Fecha.After(r.UltimaLabor) {
				r.UltimaLabor = e.Fecha
			}
		case Cosecha:
			r.CosechaKg += e.CantidadKg
			if e.Fecha.After(r.UltimaCosecha) {
				r.UltimaCosecha = e.Fecha
			}
		case Clima:
			r.LluviaMm += e.LluviaMm
			if e.LluviaMm > 0 {
				r.DiasConLluvia++
			}
			if e.TieneTemp {
				tempSum += e.TempC
				tempN++
			}
		case Costo:
			r.CostosCOP += e.MontoCOP
		case Ingreso:
			r.IngresosCOP += e.MontoCOP
		}
	}
	r.RendimientoKgHa = r.CosechaKg / l.AreaHa
	r.MargenCOP = r.IngresosCOP - r.CostosCOP
	r.CostoPorHaCOP = r.CostosCOP / l.AreaHa
	if r.CosechaKg > 0 {
		r.CostoPorKgCOP = r.CostosCOP / r.CosechaKg
	}
	if tempN > 0 {
		r.TieneTemp = true
		r.TempMediaC = tempSum / float64(tempN)
	}
	return r, nil
}

// DiasSinLabor: días desde la última labor registrada hasta `ahora`;
// -1 si nunca hubo labor registrada (desconocido, no cero).
func (f *Finca) DiasSinLabor(loteID string, ahora time.Time) int {
	r, err := f.ResumenLote(loteID, time.Time{}, time.Time{})
	if err != nil || r.UltimaLabor.IsZero() {
		return -1
	}
	d := int(ahora.Sub(r.UltimaLabor).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}

// SerieMensual suma una magnitud por mes ("2006-01") para graficar.
func (f *Finca) SerieMensual(loteID string, tipo TipoEvento) map[string]float64 {
	out := map[string]float64{}
	for _, e := range f.Historia(loteID, time.Time{}, time.Time{}) {
		if e.Tipo != tipo {
			continue
		}
		v := e.MontoCOP
		if tipo == Cosecha {
			v = e.CantidadKg
		} else if tipo == Clima {
			v = e.LluviaMm
		}
		out[e.Fecha.Format("2006-01")] += v
	}
	return out
}

func (f *Finca) MarshalJSON() ([]byte, error) {
	type alias Finca
	return json.Marshal((*alias)(f))
}

func DesdeJSON(b []byte) (*Finca, error) {
	var f Finca
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	// Revalidar al cargar: nada entra al gemelo sin pasar las reglas.
	g := &Finca{Nombre: f.Nombre}
	for _, l := range f.Lotes {
		if err := g.AgregarLote(l); err != nil {
			return nil, err
		}
	}
	for _, e := range f.Eventos {
		if err := g.AgregarEvento(e); err != nil {
			return nil, err
		}
	}
	return g, nil
}

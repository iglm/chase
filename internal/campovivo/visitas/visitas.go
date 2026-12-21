// Package visitas gestiona las visitas del extensionista a su distrito:
// preparar la jornada, acuerdos con vencimiento y vencidos por vereda.
package visitas

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

type Estado string

const (
	Programada Estado = "programada"
	Realizada  Estado = "realizada"
	Cancelada  Estado = "cancelada"
)

type Acuerdo struct {
	Descripcion string    `json:"descripcion"`
	Responsable string    `json:"responsable"` // "caficultor", "extensionista", nombre dado
	Vence       time.Time `json:"vence"`
	Cumplido    bool      `json:"cumplido"`
}

type Visita struct {
	ID          string    `json:"id"`
	Caficultor  string    `json:"caficultor"`
	Finca       string    `json:"finca"`
	Vereda      string    `json:"vereda"`
	Fecha       time.Time `json:"fecha"`
	Objetivo    string    `json:"objetivo"`
	Estado      Estado    `json:"estado"`
	Latitud     float64   `json:"latitud,omitempty"`
	Longitud    float64   `json:"longitud,omitempty"`
	TieneCoords bool      `json:"tiene_coords,omitempty"`
	Acuerdos    []Acuerdo `json:"acuerdos,omitempty"`
	Hallazgos   string    `json:"hallazgos,omitempty"`
}

type Agenda struct{ Visitas []Visita }

func (a *Agenda) Agregar(v Visita) error {
	if v.ID == "" || v.Caficultor == "" || v.Vereda == "" || v.Fecha.IsZero() {
		return errors.New("visitas: visita exige id, caficultor, vereda y fecha")
	}
	if v.Estado == "" {
		v.Estado = Programada
	}
	for _, x := range a.Visitas {
		if x.ID == v.ID {
			return fmt.Errorf("visitas: id %q duplicado", v.ID)
		}
	}
	a.Visitas = append(a.Visitas, v)
	sort.Slice(a.Visitas, func(i, j int) bool { return a.Visitas[i].Fecha.Before(a.Visitas[j].Fecha) })
	return nil
}

// DelDia: visitas programadas de un día calendario (en la zona de `dia`).
func (a *Agenda) DelDia(dia time.Time) []Visita {
	var out []Visita
	for _, v := range a.Visitas {
		if v.Estado != Programada {
			continue
		}
		y1, m1, d1 := v.Fecha.In(dia.Location()).Date()
		y2, m2, d2 := dia.Date()
		if y1 == y2 && m1 == m2 && d1 == d2 {
			out = append(out, v)
		}
	}
	return out
}

type AcuerdoVencido struct {
	VisitaID    string
	Caficultor  string
	Vereda      string
	Acuerdo     Acuerdo
	DiasVencido int
}

// Vencidos: acuerdos no cumplidos con vencimiento anterior a `ahora`,
// ordenados del más vencido al menos.
func (a *Agenda) Vencidos(ahora time.Time) []AcuerdoVencido {
	var out []AcuerdoVencido
	for _, v := range a.Visitas {
		if v.Estado == Cancelada {
			continue
		}
		for _, ac := range v.Acuerdos {
			if !ac.Cumplido && ac.Vence.Before(ahora) {
				out = append(out, AcuerdoVencido{v.ID, v.Caficultor, v.Vereda, ac,
					int(ahora.Sub(ac.Vence).Hours() / 24)})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DiasVencido > out[j].DiasVencido })
	return out
}

// VencidosPorVereda cuenta acuerdos vencidos agrupados por vereda.
func (a *Agenda) VencidosPorVereda(ahora time.Time) map[string]int {
	out := map[string]int{}
	for _, v := range a.Vencidos(ahora) {
		out[v.Vereda]++
	}
	return out
}

// SinVisitarDesde: caficultores (por nombre dado) cuya última visita
// realizada es anterior a `desde`, o que nunca tuvieron una realizada.
func (a *Agenda) SinVisitarDesde(desde time.Time) []string {
	ultima := map[string]time.Time{}
	for _, v := range a.Visitas {
		if _, ok := ultima[v.Caficultor]; !ok {
			ultima[v.Caficultor] = time.Time{}
		}
		if v.Estado == Realizada && v.Fecha.After(ultima[v.Caficultor]) {
			ultima[v.Caficultor] = v.Fecha
		}
	}
	var out []string
	for nombre, f := range ultima {
		if f.IsZero() || f.Before(desde) {
			out = append(out, nombre)
		}
	}
	sort.Strings(out)
	return out
}

// DistanciaKm haversine entre dos puntos dados.
func DistanciaKm(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0088
	p := math.Pi / 180
	a := math.Sin((lat2-lat1)*p/2)*math.Sin((lat2-lat1)*p/2) +
		math.Cos(lat1*p)*math.Cos(lat2*p)*math.Sin((lon2-lon1)*p/2)*math.Sin((lon2-lon1)*p/2)
	return 2 * R * math.Asin(math.Sqrt(a))
}

// OrdenRuta ordena visitas con coordenadas por vecino más cercano desde el
// punto de partida dado (heurística declarada, no óptimo garantizado).
// Las visitas sin coordenadas van al final, en su orden original, y se
// cuentan en sinCoords para que nadie crea que entraron a la ruta.
func OrdenRuta(partidaLat, partidaLon float64, vs []Visita) (orden []Visita, km float64, sinCoords int) {
	var con, sin []Visita
	for _, v := range vs {
		if v.TieneCoords {
			con = append(con, v)
		} else {
			sin = append(sin, v)
		}
	}
	lat, lon := partidaLat, partidaLon
	for len(con) > 0 {
		mejor, mejorD := 0, math.Inf(1)
		for i, v := range con {
			if d := DistanciaKm(lat, lon, v.Latitud, v.Longitud); d < mejorD {
				mejor, mejorD = i, d
			}
		}
		km += mejorD
		lat, lon = con[mejor].Latitud, con[mejor].Longitud
		orden = append(orden, con[mejor])
		con = append(con[:mejor], con[mejor+1:]...)
	}
	return append(orden, sin...), km, len(sin)
}

// ResumenVereda: conteos por vereda para preparar la jornada.
func (a *Agenda) ResumenVereda() map[string]map[Estado]int {
	out := map[string]map[Estado]int{}
	for _, v := range a.Visitas {
		if out[v.Vereda] == nil {
			out[v.Vereda] = map[Estado]int{}
		}
		out[v.Vereda][v.Estado]++
	}
	return out
}

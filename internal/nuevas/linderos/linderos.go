// Package linderos hace topografía ligera de finca: distancia y rumbo entre
// coordenadas GPS, área de un lote por poligonal, error de cierre de una
// poligonal de rumbos/distancias y ajuste por regla de la brújula (Bowditch).
// No estaba contemplado (geoespacial de oleada 1 es distancia/área genérica;
// no hay cierre ni ajuste de poligonal de lindero).
// Caso de uso: caminar el lindero con GPS/brújula y verificar que la poligonal
// cierra y cuántas hectáreas reales tiene el lote antes de sembrar o vender.
package linderos

import (
	"fmt"
	"math"
)

type Punto struct{ Lat, Lon float64 } // grados

const radioTierraM = 6371008.8

func rad(g float64) float64 { return g * math.Pi / 180 }

// DistanciaM por haversine.
func DistanciaM(a, b Punto) float64 {
	dLat, dLon := rad(b.Lat-a.Lat), rad(b.Lon-a.Lon)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(a.Lat))*math.Cos(rad(b.Lat))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * radioTierraM * math.Asin(math.Sqrt(h))
}

// RumboGrados: azimut inicial a->b, 0=norte, horario.
func RumboGrados(a, b Punto) float64 {
	dLon := rad(b.Lon - a.Lon)
	y := math.Sin(dLon) * math.Cos(rad(b.Lat))
	x := math.Cos(rad(a.Lat))*math.Sin(rad(b.Lat)) - math.Sin(rad(a.Lat))*math.Cos(rad(b.Lat))*math.Cos(dLon)
	r := math.Atan2(y, x) * 180 / math.Pi
	if r < 0 {
		r += 360
	}
	return r
}

// aLocal proyecta a metros este/norte respecto al primer punto
// (equirectangular; válido para lotes de finca, no para regiones).
func aLocal(pts []Punto) [][2]float64 {
	lat0 := rad(pts[0].Lat)
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{radioTierraM * rad(p.Lon-pts[0].Lon) * math.Cos(lat0),
			radioTierraM * rad(p.Lat-pts[0].Lat)}
	}
	return out
}

// AreaHa del polígono (shoelace en proyección local) y perímetro.
func AreaHa(pts []Punto) (areaHa, perimetroM float64, err error) {
	if len(pts) < 3 {
		return 0, 0, fmt.Errorf("se necesitan 3+ vértices")
	}
	xy := aLocal(pts)
	suma := 0.0
	for i := range xy {
		j := (i + 1) % len(xy)
		suma += xy[i][0]*xy[j][1] - xy[j][0]*xy[i][1]
		perimetroM += DistanciaM(pts[i], pts[j])
	}
	return math.Abs(suma) / 2 / 10000, perimetroM, nil
}

type Tramo struct {
	RumboGrados float64 // azimut
	DistanciaM  float64
}

// Cierre: suma vectorial de tramos; error lineal y precisión relativa 1:X.
func Cierre(tramos []Tramo) (errorM, perimetroM, precision float64, err error) {
	if len(tramos) < 3 {
		return 0, 0, 0, fmt.Errorf("poligonal de 3+ tramos")
	}
	var dx, dy float64
	for _, t := range tramos {
		if t.DistanciaM <= 0 {
			return 0, 0, 0, fmt.Errorf("distancia no positiva")
		}
		r := rad(t.RumboGrados)
		dx += t.DistanciaM * math.Sin(r)
		dy += t.DistanciaM * math.Cos(r)
		perimetroM += t.DistanciaM
	}
	errorM = math.Hypot(dx, dy)
	if errorM > 0 {
		precision = perimetroM / errorM
	} else {
		precision = math.Inf(1)
	}
	return errorM, perimetroM, precision, nil
}

// AjustarBowditch reparte el error de cierre proporcional a la longitud de
// cada tramo y devuelve vértices locales (este,norte) en metros desde (0,0),
// ya cerrados. El último vértice coincide con el origen.
func AjustarBowditch(tramos []Tramo) ([][2]float64, error) {
	if _, _, _, err := Cierre(tramos); err != nil {
		return nil, err
	}
	var dx, dy, per float64
	for _, t := range tramos {
		r := rad(t.RumboGrados)
		dx += t.DistanciaM * math.Sin(r)
		dy += t.DistanciaM * math.Cos(r)
		per += t.DistanciaM
	}
	pts := make([][2]float64, 0, len(tramos)+1)
	x, y := 0.0, 0.0
	pts = append(pts, [2]float64{x, y})
	for _, t := range tramos {
		r := rad(t.RumboGrados)
		x += t.DistanciaM*math.Sin(r) - dx*t.DistanciaM/per
		y += t.DistanciaM*math.Cos(r) - dy*t.DistanciaM/per
		pts = append(pts, [2]float64{x, y})
	}
	return pts, nil
}

// AreaLocalHa de vértices este/norte ya ajustados.
func AreaLocalHa(pts [][2]float64) float64 {
	suma := 0.0
	for i := range pts {
		j := (i + 1) % len(pts)
		suma += pts[i][0]*pts[j][1] - pts[j][0]*pts[i][1]
	}
	return math.Abs(suma) / 2 / 10000
}

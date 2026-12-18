package campo

import (
	"math"
	"sort"
	"strings"
)

type Punto struct{ Lat, Lon, Alt float64 }

func DistanciaM(a, b Punto) float64 {
	const R = 6371000.0
	dLat := (b.Lat - a.Lat) * math.Pi / 180
	dLon := (b.Lon - a.Lon) * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(a.Lat*math.Pi/180)*math.Cos(b.Lat*math.Pi/180)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

// Recorrido suma por segmentos sin contar saltos entre segmentos.
func Recorrido(segmentos [][]Punto) (dist, subida float64) {
	for _, s := range segmentos {
		for i := 1; i < len(s); i++ {
			dist += DistanciaM(s[i-1], s[i])
			if d := s[i].Alt - s[i-1].Alt; d > 1 {
				subida += d
			}
		}
	}
	return
}
func BM25Simple(docs []string, consulta string) []int {
	q := strings.Fields(strings.ToLower(consulta))
	type par struct{ i, s int }
	var ps []par
	for i, d := range docs {
		s := 0
		dl := strings.ToLower(d)
		for _, w := range q {
			s += strings.Count(dl, w)
		}
		if s > 0 {
			ps = append(ps, par{i, s})
		}
	}
	sort.Slice(ps, func(a, b int) bool { return ps[a].s > ps[b].s })
	out := []int{}
	for _, p := range ps {
		out = append(out, p.i)
	}
	return out
}

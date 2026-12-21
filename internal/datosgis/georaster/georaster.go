// Package georaster: ráster geoespacial general (COG/NDVI zonal, DEM pendiente/TWI/flujo) sobre rejilla, solo stdlib. Sirve igual a ambiente, ciudad, transporte o agricultura.
// COG: se lee el subconjunto GeoTIFF sin comprimir por tiras (strip) uint16/float32
// con etiquetas de georreferencia; compresión/JPEG2000/tiled quedan declarados fuera
// (puerta GDAL en condicionales). NDVI/zonal y DEM trabajan sobre rejilla ya decodificada,
// que es la vía real cuando el plásmido GDAL entrega bandas.
package georaster

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
)

type Rejilla struct {
	Ancho, Alto      int
	Celda            float64 // tamaño de celda (m); 0 = 1
	NoData           float64
	TieneNoData      bool
	Valores          []float64 // fila mayor, norte arriba
	OrigenX, OrigenY float64   // esquina superior izquierda (para zonal en coords mapa)
}

func (r *Rejilla) celda() float64 {
	if r.Celda == 0 {
		return 1
	}
	return r.Celda
}
func (r *Rejilla) en(x, y int) (float64, bool) {
	if x < 0 || y < 0 || x >= r.Ancho || y >= r.Alto {
		return 0, false
	}
	v := r.Valores[y*r.Ancho+x]
	if math.IsNaN(v) || (r.TieneNoData && v == r.NoData) {
		return 0, false
	}
	return v, true
}

// NDVI = (NIR-Rojo)/(NIR+Rojo); NoData donde falte banda o denominador 0.
func NDVI(nir, rojo *Rejilla) (*Rejilla, error) {
	if nir.Ancho != rojo.Ancho || nir.Alto != rojo.Alto {
		return nil, errors.New("bandas de distinto tamaño")
	}
	out := &Rejilla{Ancho: nir.Ancho, Alto: nir.Alto, Celda: nir.Celda, OrigenX: nir.OrigenX, OrigenY: nir.OrigenY,
		NoData: -9999, TieneNoData: true, Valores: make([]float64, len(nir.Valores))}
	for i := range out.Valores {
		n, ok1 := nir.en(i%nir.Ancho, i/nir.Ancho)
		r, ok2 := rojo.en(i%nir.Ancho, i/nir.Ancho)
		if !ok1 || !ok2 || n+r == 0 {
			out.Valores[i] = out.NoData
			continue
		}
		out.Valores[i] = (n - r) / (n + r)
	}
	return out, nil
}

type Punto struct{ X, Y float64 }

func dentroPoligono(p Punto, pol []Punto) bool {
	dentro := false
	for i, j := 0, len(pol)-1; i < len(pol); j, i = i, i+1 {
		xi, yi, xj, yj := pol[i].X, pol[i].Y, pol[j].X, pol[j].Y
		if (yi > p.Y) != (yj > p.Y) && p.X < (xj-xi)*(p.Y-yi)/(yj-yi)+xi {
			dentro = !dentro
		}
	}
	return dentro
}

type Zonal struct {
	N                                    int
	Media, Min, Max, Mediana, Desv, Suma float64
	FraccionValida                       float64 // válidas / celdas del polígono
}

// ZonalPoligono: polígono en coordenadas de mapa; centro de celda dentro = cuenta.
func ZonalPoligono(r *Rejilla, pol []Punto) (Zonal, error) {
	if len(pol) < 3 {
		return Zonal{}, errors.New("polígono con menos de 3 puntos")
	}
	var vals []float64
	total := 0
	for y := 0; y < r.Alto; y++ {
		for x := 0; x < r.Ancho; x++ {
			c := Punto{r.OrigenX + (float64(x)+0.5)*r.celda(), r.OrigenY - (float64(y)+0.5)*r.celda()}
			if !dentroPoligono(c, pol) {
				continue
			}
			total++
			if v, ok := r.en(x, y); ok {
				vals = append(vals, v)
			}
		}
	}
	if total == 0 {
		return Zonal{}, errors.New("polígono sin celdas")
	}
	z := Zonal{N: len(vals), FraccionValida: float64(len(vals)) / float64(total)}
	if len(vals) == 0 {
		return z, nil
	}
	sort.Float64s(vals)
	z.Min, z.Max = vals[0], vals[len(vals)-1]
	for _, v := range vals {
		z.Suma += v
	}
	z.Media = z.Suma / float64(len(vals))
	if len(vals)%2 == 1 {
		z.Mediana = vals[len(vals)/2]
	} else {
		z.Mediana = (vals[len(vals)/2-1] + vals[len(vals)/2]) / 2
	}
	for _, v := range vals {
		z.Desv += (v - z.Media) * (v - z.Media)
	}
	z.Desv = math.Sqrt(z.Desv / float64(len(vals)))
	return z, nil
}

// ClasesNDVI: fracción de área por clase de vigor (umbrales declarados).
func ClasesNDVI(r *Rejilla) map[string]float64 {
	clases := map[string]int{"sin_vegetacion": 0, "bajo": 0, "medio": 0, "alto": 0, "muy_alto": 0}
	n := 0
	for y := 0; y < r.Alto; y++ {
		for x := 0; x < r.Ancho; x++ {
			v, ok := r.en(x, y)
			if !ok {
				continue
			}
			n++
			switch {
			case v < 0.2:
				clases["sin_vegetacion"]++
			case v < 0.4:
				clases["bajo"]++
			case v < 0.6:
				clases["medio"]++
			case v < 0.8:
				clases["alto"]++
			default:
				clases["muy_alto"]++
			}
		}
	}
	out := map[string]float64{}
	for k, c := range clases {
		if n > 0 {
			out[k] = float64(c) / float64(n)
		}
	}
	return out
}

// ---- DEM ----
var dirs8 = [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}

// PendienteAspecto: método de Horn (3x3). Pendiente en grados, aspecto en grados desde norte.
func PendienteAspecto(dem *Rejilla) (pend, asp *Rejilla) {
	pend = &Rejilla{Ancho: dem.Ancho, Alto: dem.Alto, Celda: dem.Celda, NoData: -9999, TieneNoData: true, Valores: make([]float64, len(dem.Valores))}
	asp = &Rejilla{Ancho: dem.Ancho, Alto: dem.Alto, Celda: dem.Celda, NoData: -9999, TieneNoData: true, Valores: make([]float64, len(dem.Valores))}
	c := dem.celda()
	for y := 0; y < dem.Alto; y++ {
		for x := 0; x < dem.Ancho; x++ {
			z := make([]float64, 9)
			ok := true
			k := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					v, bien := dem.en(x+dx, y+dy)
					if !bien { // borde: replicar centro
						v, bien = dem.en(x, y)
						if !bien {
							ok = false
						}
					}
					z[k] = v
					k++
				}
			}
			i := y*dem.Ancho + x
			if !ok {
				pend.Valores[i], asp.Valores[i] = -9999, -9999
				continue
			}
			dzdx := ((z[2] + 2*z[5] + z[8]) - (z[0] + 2*z[3] + z[6])) / (8 * c)
			dzdy := ((z[6] + 2*z[7] + z[8]) - (z[0] + 2*z[1] + z[2])) / (8 * c) // positivo hacia sur (fila crece)
			pend.Valores[i] = math.Atan(math.Hypot(dzdx, dzdy)) * 180 / math.Pi
			a := math.Atan2(dzdy, -dzdx) * 180 / math.Pi // dirección de bajada
			if a < 0 {
				a += 360
			}
			asp.Valores[i] = a
		}
	}
	return
}

// FlujoD8: dirección al vecino más bajo (índice dirs8, -1 = sumidero/borde) y acumulación
// (nº de celdas que drenan a cada celda, incluida ella) por orden topológico descendente.
func FlujoD8(dem *Rejilla) (dir []int, acum *Rejilla) {
	n := dem.Ancho * dem.Alto
	dir = make([]int, n)
	orden := make([]int, 0, n)
	for y := 0; y < dem.Alto; y++ {
		for x := 0; x < dem.Ancho; x++ {
			i := y*dem.Ancho + x
			dir[i] = -1
			z, ok := dem.en(x, y)
			if !ok {
				continue
			}
			orden = append(orden, i)
			mejor, mejorCaida := -1, 0.0
			for d, dd := range dirs8 {
				v, bien := dem.en(x+dd[0], y+dd[1])
				if !bien {
					continue
				}
				dist := dem.celda()
				if dd[0] != 0 && dd[1] != 0 {
					dist *= math.Sqrt2
				}
				if caida := (z - v) / dist; caida > mejorCaida {
					mejorCaida, mejor = caida, d
				}
			}
			dir[i] = mejor
		}
	}
	sort.Slice(orden, func(a, b int) bool { return dem.Valores[orden[a]] > dem.Valores[orden[b]] })
	acum = &Rejilla{Ancho: dem.Ancho, Alto: dem.Alto, Celda: dem.Celda, Valores: make([]float64, n)}
	for _, i := range orden {
		acum.Valores[i] = 1
	}
	for _, i := range orden {
		if dir[i] < 0 {
			continue
		}
		x, y := i%dem.Ancho, i/dem.Ancho
		j := (y+dirs8[dir[i]][1])*dem.Ancho + x + dirs8[dir[i]][0]
		acum.Valores[j] += acum.Valores[i]
	}
	return
}

// TWI = ln(a / tan(pendiente)), a = área específica de captación (acum*celda).
// Pendiente mínima declarada 0.001 rad para no explotar en plano.
func TWI(dem *Rejilla) *Rejilla {
	pend, _ := PendienteAspecto(dem)
	_, acum := FlujoD8(dem)
	out := &Rejilla{Ancho: dem.Ancho, Alto: dem.Alto, Celda: dem.Celda, NoData: -9999, TieneNoData: true, Valores: make([]float64, len(dem.Valores))}
	for i := range out.Valores {
		p, ok := pend.en(i%dem.Ancho, i/dem.Ancho)
		if !ok {
			out.Valores[i] = -9999
			continue
		}
		tan := math.Tan(p * math.Pi / 180)
		if tan < 0.001 {
			tan = 0.001
		}
		a := acum.Valores[i] * dem.celda() // m² por m de contorno
		out.Valores[i] = math.Log(a / tan)
	}
	return out
}

// ---- GeoTIFF/COG subconjunto: tiras sin comprimir, 1 banda, uint16 o float32 ----
type InfoCOG struct {
	Ancho, Alto                        int
	BitsPorMuestra, FormatoMuestra     int
	EscalaX, EscalaY, OrigenX, OrigenY float64
	EsCOG                              bool // tiled o overviews presentes (etiquetas vistas)
	Etiquetas                          []int
}

func LeerGeoTIFF(data []byte) (*Rejilla, *InfoCOG, error) {
	if len(data) < 8 {
		return nil, nil, errors.New("TIFF truncado")
	}
	var orden binary.ByteOrder = binary.LittleEndian
	if string(data[:2]) == "MM" {
		orden = binary.BigEndian
	} else if string(data[:2]) != "II" {
		return nil, nil, errors.New("no es TIFF")
	}
	if orden.Uint16(data[2:]) != 42 {
		return nil, nil, errors.New("BigTIFF fuera del subconjunto")
	}
	ifd := int(orden.Uint32(data[4:]))
	if ifd+2 > len(data) {
		return nil, nil, errors.New("IFD fuera")
	}
	n := int(orden.Uint16(data[ifd:]))
	tags := map[int][]byte{}
	tipos := map[int]int{}
	cuentas := map[int]int{}
	info := &InfoCOG{}
	tamTipo := map[int]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 12: 8}
	for i := 0; i < n; i++ {
		e := ifd + 2 + i*12
		if e+12 > len(data) {
			break
		}
		tag := int(orden.Uint16(data[e:]))
		tip := int(orden.Uint16(data[e+2:]))
		cuenta := int(orden.Uint32(data[e+4:]))
		info.Etiquetas = append(info.Etiquetas, tag)
		total := cuenta * tamTipo[tip]
		var raw []byte
		if total <= 4 {
			raw = data[e+8 : e+8+total]
		} else {
			off := int(orden.Uint32(data[e+8:]))
			if off+total > len(data) {
				return nil, nil, fmt.Errorf("etiqueta %d fuera", tag)
			}
			raw = data[off : off+total]
		}
		tags[tag], tipos[tag], cuentas[tag] = raw, tip, cuenta
	}
	entero := func(tag int) int {
		raw, ok := tags[tag]
		if !ok || len(raw) == 0 {
			return 0
		}
		if tipos[tag] == 3 {
			return int(orden.Uint16(raw))
		}
		return int(orden.Uint32(raw))
	}
	info.Ancho, info.Alto = entero(256), entero(257)
	info.BitsPorMuestra = entero(258)
	info.FormatoMuestra = entero(339)
	if _, ok := tags[322]; ok {
		info.EsCOG = true
	} // TileWidth
	if entero(259) != 1 && entero(259) != 0 {
		return nil, info, fmt.Errorf("compresión TIFF %d fuera del subconjunto (puerta GDAL)", entero(259))
	}
	if info.Ancho <= 0 || info.Alto <= 0 {
		return nil, info, errors.New("sin dimensiones")
	}
	if s, ok := tags[33550]; ok && len(s) >= 16 { // ModelPixelScale double[3]
		info.EscalaX = math.Float64frombits(orden.Uint64(s))
		info.EscalaY = math.Float64frombits(orden.Uint64(s[8:]))
	}
	if s, ok := tags[33922]; ok && len(s) >= 48 { // ModelTiepoint double[6]
		info.OrigenX = math.Float64frombits(orden.Uint64(s[24:]))
		info.OrigenY = math.Float64frombits(orden.Uint64(s[32:]))
	}
	// tiras
	offsetsRaw, ok1 := tags[273]
	countsRaw, ok2 := tags[279]
	if !ok1 || !ok2 {
		return nil, info, errors.New("sin tiras (strip); tiled queda en puerta GDAL")
	}
	leerEnteros := func(raw []byte, tip, cuenta int) []int {
		out := []int{}
		for i := 0; i < cuenta; i++ {
			if tip == 3 {
				out = append(out, int(orden.Uint16(raw[i*2:])))
			} else {
				out = append(out, int(orden.Uint32(raw[i*4:])))
			}
		}
		return out
	}
	offsets := leerEnteros(offsetsRaw, tipos[273], cuentas[273])
	counts := leerEnteros(countsRaw, tipos[279], cuentas[279])
	r := &Rejilla{Ancho: info.Ancho, Alto: info.Alto, Celda: info.EscalaX, OrigenX: info.OrigenX, OrigenY: info.OrigenY,
		Valores: make([]float64, info.Ancho*info.Alto)}
	idx := 0
	for si, off := range offsets {
		fin := off + counts[si]
		if fin > len(data) {
			return nil, info, errors.New("tira fuera")
		}
		raw := data[off:fin]
		switch {
		case info.BitsPorMuestra == 16 && info.FormatoMuestra != 3:
			for p := 0; p+2 <= len(raw) && idx < len(r.Valores); p += 2 {
				r.Valores[idx] = float64(orden.Uint16(raw[p:]))
				idx++
			}
		case info.BitsPorMuestra == 32 && info.FormatoMuestra == 3:
			for p := 0; p+4 <= len(raw) && idx < len(r.Valores); p += 4 {
				r.Valores[idx] = float64(math.Float32frombits(orden.Uint32(raw[p:])))
				idx++
			}
		default:
			return nil, info, fmt.Errorf("muestra %d bits formato %d fuera del subconjunto", info.BitsPorMuestra, info.FormatoMuestra)
		}
	}
	return r, info, nil
}

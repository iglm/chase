// Package sigoffline es SIG sin señal: GeoJSON de lotes, teselas XYZ,
// quadkeys y lectura básica de PMTiles v3 (cabecera + directorio raíz +
// localización de una tesela). No renderiza mapas ni descomprime teselas
// MVT: entrega bytes y geometría para que la capa de mapa los pinte.
package sigoffline

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
)

// ---------- GeoJSON ----------

type Posicion [2]float64 // [lon, lat]

type Geometria struct {
	Tipo        string          `json:"type"`
	Coordenadas json.RawMessage `json:"coordinates"`
}

type Feature struct {
	Tipo        string                 `json:"type"`
	Geometria   *Geometria             `json:"geometry"`
	Propiedades map[string]interface{} `json:"properties"`
}

type Coleccion struct {
	Tipo     string    `json:"type"`
	Features []Feature `json:"features"`
}

func ParsearGeoJSON(b []byte) (*Coleccion, error) {
	var c Coleccion
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("sigoffline: GeoJSON inválido: %w", err)
	}
	if c.Tipo != "FeatureCollection" {
		return nil, fmt.Errorf("sigoffline: se espera FeatureCollection, dado %q", c.Tipo)
	}
	return &c, nil
}

// Anillos devuelve los anillos de un Polygon (exterior + huecos).
func (g *Geometria) Anillos() ([][]Posicion, error) {
	if g == nil {
		return nil, errors.New("sigoffline: geometría nula")
	}
	if g.Tipo != "Polygon" {
		return nil, fmt.Errorf("sigoffline: Anillos solo para Polygon, dado %s", g.Tipo)
	}
	var anillos [][]Posicion
	if err := json.Unmarshal(g.Coordenadas, &anillos); err != nil {
		return nil, err
	}
	return anillos, nil
}

func (g *Geometria) Punto() (Posicion, error) {
	if g == nil || g.Tipo != "Point" {
		return Posicion{}, errors.New("sigoffline: Punto solo para Point")
	}
	var p Posicion
	err := json.Unmarshal(g.Coordenadas, &p)
	return p, err
}

// AreaHaPoligono: área del anillo exterior menos huecos, proyección
// equirectangular local alrededor del centroide (aprox. declarada, buena
// para lotes; no es área geodésica exacta ni reemplaza levantamiento).
func AreaHaPoligono(anillos [][]Posicion) (float64, error) {
	if len(anillos) == 0 || len(anillos[0]) < 4 {
		return 0, errors.New("sigoffline: polígono exige anillo exterior de >= 4 posiciones")
	}
	area := areaAnilloM2(anillos[0])
	for _, hueco := range anillos[1:] {
		area -= areaAnilloM2(hueco)
	}
	if area < 0 {
		area = 0
	}
	return area / 10000, nil
}

func areaAnilloM2(anillo []Posicion) float64 {
	if len(anillo) < 3 {
		return 0
	}
	lat0 := 0.0
	for _, p := range anillo {
		lat0 += p[1]
	}
	lat0 /= float64(len(anillo))
	const R = 6371008.8
	kx := R * math.Cos(lat0*math.Pi/180) * math.Pi / 180
	ky := R * math.Pi / 180
	s := 0.0
	for i := 0; i < len(anillo); i++ {
		a := anillo[i]
		b := anillo[(i+1)%len(anillo)]
		s += (a[0]*kx)*(b[1]*ky) - (b[0]*kx)*(a[1]*ky)
	}
	return math.Abs(s) / 2
}

// PuntoEnAnillo por ray casting sobre lon/lat.
func PuntoEnAnillo(p Posicion, anillo []Posicion) bool {
	dentro := false
	n := len(anillo)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		xi, yi := anillo[i][0], anillo[i][1]
		xj, yj := anillo[j][0], anillo[j][1]
		if (yi > p[1]) != (yj > p[1]) && p[0] < (xj-xi)*(p[1]-yi)/(yj-yi)+xi {
			dentro = !dentro
		}
	}
	return dentro
}

// LoteDePunto: nombre (propiedad "nombre" o "name") del primer polígono
// que contiene el punto; "" si ninguno.
func (c *Coleccion) LoteDePunto(p Posicion) string {
	for _, f := range c.Features {
		anillos, err := f.Geometria.Anillos()
		if err != nil || len(anillos) == 0 {
			continue
		}
		if PuntoEnAnillo(p, anillos[0]) {
			enHueco := false
			for _, h := range anillos[1:] {
				if PuntoEnAnillo(p, h) {
					enHueco = true
				}
			}
			if enHueco {
				continue
			}
			for _, k := range []string{"nombre", "name", "id"} {
				if v, ok := f.Propiedades[k].(string); ok {
					return v
				}
			}
			return "(sin nombre)"
		}
	}
	return ""
}

type Caja struct{ MinLon, MinLat, MaxLon, MaxLat float64 }

func (c *Coleccion) Caja() (Caja, error) {
	caja := Caja{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	visitar := func(p Posicion) {
		caja.MinLon = math.Min(caja.MinLon, p[0])
		caja.MaxLon = math.Max(caja.MaxLon, p[0])
		caja.MinLat = math.Min(caja.MinLat, p[1])
		caja.MaxLat = math.Max(caja.MaxLat, p[1])
	}
	var recorrer func(v interface{})
	recorrer = func(v interface{}) {
		arr, ok := v.([]interface{})
		if !ok {
			return
		}
		if len(arr) >= 2 {
			if _, esNum := arr[0].(float64); esNum {
				visitar(Posicion{arr[0].(float64), arr[1].(float64)})
				return
			}
		}
		for _, x := range arr {
			recorrer(x)
		}
	}
	for _, f := range c.Features {
		if f.Geometria == nil {
			continue
		}
		var v interface{}
		if err := json.Unmarshal(f.Geometria.Coordenadas, &v); err == nil {
			recorrer(v)
		}
	}
	if math.IsInf(caja.MinLon, 1) {
		return Caja{}, errors.New("sigoffline: colección sin coordenadas")
	}
	return caja, nil
}

// ---------- Teselas XYZ (Web Mercator) ----------

func TeselaDeLonLat(lon, lat float64, z int) (x, y int) {
	n := math.Pow(2, float64(z))
	x = int(math.Floor((lon + 180) / 360 * n))
	latRad := lat * math.Pi / 180
	y = int(math.Floor((1 - math.Log(math.Tan(latRad)+1/math.Cos(latRad))/math.Pi) / 2 * n))
	max := int(n) - 1
	if x < 0 {
		x = 0
	} else if x > max {
		x = max
	}
	if y < 0 {
		y = 0
	} else if y > max {
		y = max
	}
	return x, y
}

// EsquinaNW de una tesela (lon, lat de su esquina noroeste).
func EsquinaNW(x, y, z int) (lon, lat float64) {
	n := math.Pow(2, float64(z))
	lon = float64(x)/n*360 - 180
	lat = math.Atan(math.Sinh(math.Pi*(1-2*float64(y)/n))) * 180 / math.Pi
	return lon, lat
}

// TeselasParaCaja lista las teselas que cubren una caja a un zoom, para
// precargar el distrito antes de salir sin señal. Falla si son demasiadas.
func TeselasParaCaja(c Caja, z, maxTeselas int) ([][3]int, error) {
	x1, y1 := TeselaDeLonLat(c.MinLon, c.MaxLat, z)
	x2, y2 := TeselaDeLonLat(c.MaxLon, c.MinLat, z)
	total := (x2 - x1 + 1) * (y2 - y1 + 1)
	if maxTeselas > 0 && total > maxTeselas {
		return nil, fmt.Errorf("sigoffline: %d teselas a z%d supera el tope dado %d", total, z, maxTeselas)
	}
	var out [][3]int
	for x := x1; x <= x2; x++ {
		for y := y1; y <= y2; y++ {
			out = append(out, [3]int{z, x, y})
		}
	}
	return out, nil
}

// Quadkey de una tesela (Bing) y su inversa.
func Quadkey(x, y, z int) string {
	b := make([]byte, z)
	for i := z; i > 0; i-- {
		d := byte('0')
		mask := 1 << (i - 1)
		if x&mask != 0 {
			d++
		}
		if y&mask != 0 {
			d += 2
		}
		b[z-i] = d
	}
	return string(b)
}

func DesdeQuadkey(q string) (x, y, z int, err error) {
	z = len(q)
	for i, c := range q {
		mask := 1 << (z - i - 1)
		switch c {
		case '0':
		case '1':
			x |= mask
		case '2':
			y |= mask
		case '3':
			x |= mask
			y |= mask
		default:
			return 0, 0, 0, fmt.Errorf("sigoffline: quadkey dígito %q inválido", c)
		}
	}
	return x, y, z, nil
}

// ---------- PMTiles v3, lectura básica ----------

const pmtilesHeaderLen = 127

type PMTilesCabecera struct {
	Version                                        int
	RootOffset, RootLength                         uint64
	MetadataOffset, MetadataLength                 uint64
	LeafOffset, LeafLength                         uint64
	TileOffset, TileLength                         uint64
	NumAddressed, NumEntries, NumContents          uint64
	Clustered                                      bool
	InternalCompression, TileCompression, TileType int
	MinZoom, MaxZoom                               int
	MinLon, MinLat, MaxLon, MaxLat                 float64
	CenterZoom                                     int
	CenterLon, CenterLat                           float64
}

func ParsearPMTilesCabecera(b []byte) (PMTilesCabecera, error) {
	if len(b) < pmtilesHeaderLen {
		return PMTilesCabecera{}, errors.New("sigoffline: cabecera PMTiles truncada (<127 bytes)")
	}
	if string(b[:7]) != "PMTiles" {
		return PMTilesCabecera{}, errors.New("sigoffline: magic PMTiles ausente")
	}
	u64 := func(off int) uint64 { return binary.LittleEndian.Uint64(b[off:]) }
	i32e7 := func(off int) float64 { return float64(int32(binary.LittleEndian.Uint32(b[off:]))) / 1e7 }
	h := PMTilesCabecera{
		Version:    int(b[7]),
		RootOffset: u64(8), RootLength: u64(16),
		MetadataOffset: u64(24), MetadataLength: u64(32),
		LeafOffset: u64(40), LeafLength: u64(48),
		TileOffset: u64(56), TileLength: u64(64),
		NumAddressed: u64(72), NumEntries: u64(80), NumContents: u64(88),
		Clustered:           b[96] != 0,
		InternalCompression: int(b[97]), TileCompression: int(b[98]), TileType: int(b[99]),
		MinZoom: int(b[100]), MaxZoom: int(b[101]),
		MinLon: i32e7(102), MinLat: i32e7(106), MaxLon: i32e7(110), MaxLat: i32e7(114),
		CenterZoom: int(b[118]), CenterLon: i32e7(119), CenterLat: i32e7(123),
	}
	if h.Version != 3 {
		return h, fmt.Errorf("sigoffline: PMTiles versión %d no soportada (solo v3)", h.Version)
	}
	return h, nil
}

// TileID convierte z/x/y al id Hilbert de PMTiles.
func TileID(z, x, y int) uint64 {
	acc := uint64(0)
	for i := 0; i < z; i++ {
		acc += uint64(1) << (2 * i)
	}
	return acc + hilbertXY2D(z, x, y)
}

func hilbertXY2D(z, x, y int) uint64 {
	n := 1 << z
	d := uint64(0)
	for s := n / 2; s > 0; s /= 2 {
		rx, ry := 0, 0
		if x&s != 0 {
			rx = 1
		}
		if y&s != 0 {
			ry = 1
		}
		d += uint64(s) * uint64(s) * uint64((3*rx)^ry)
		if ry == 0 {
			if rx == 1 {
				x = s - 1 - (x & (s - 1))
				y = s - 1 - (y & (s - 1))
			}
			x, y = y, x
		}
	}
	return d
}

type EntradaDirectorio struct {
	TileID    uint64
	RunLength uint64 // 0 = apunta a directorio hoja (leaf)
	Length    uint64
	Offset    uint64 // relativo a TileOffset (o LeafOffset si RunLength==0)
}

// DecodificarDirectorio lee un directorio PMTiles (varints): ids delta,
// run lengths, lengths y offsets (0 = contiguo al anterior, si no offset+1).
// El directorio puede venir comprimido en el archivo; aquí se espera ya
// descomprimido por el llamador según InternalCompression de la cabecera.
func DecodificarDirectorio(b []byte) ([]EntradaDirectorio, error) {
	r := &lectorVarint{b: b}
	n, err := r.uvarint()
	if err != nil {
		return nil, err
	}
	entradas := make([]EntradaDirectorio, n)
	id := uint64(0)
	for i := range entradas {
		delta, err := r.uvarint()
		if err != nil {
			return nil, err
		}
		id += delta
		entradas[i].TileID = id
	}
	for i := range entradas {
		if entradas[i].RunLength, err = r.uvarint(); err != nil {
			return nil, err
		}
	}
	for i := range entradas {
		if entradas[i].Length, err = r.uvarint(); err != nil {
			return nil, err
		}
	}
	for i := range entradas {
		v, err := r.uvarint()
		if err != nil {
			return nil, err
		}
		if v == 0 && i > 0 {
			entradas[i].Offset = entradas[i-1].Offset + entradas[i-1].Length
		} else if v > 0 {
			entradas[i].Offset = v - 1
		}
	}
	return entradas, nil
}

type lectorVarint struct {
	b   []byte
	pos int
}

func (r *lectorVarint) uvarint() (uint64, error) {
	v, n := binary.Uvarint(r.b[r.pos:])
	if n <= 0 {
		return 0, io.ErrUnexpectedEOF
	}
	r.pos += n
	return v, nil
}

// BuscarTesela localiza z/x/y en un directorio ya decodificado. Devuelve
// la entrada que la cubre (RunLength>1 cubre ids consecutivos). Si la
// entrada es hoja (RunLength==0) hay que bajar a ese directorio: se
// devuelve tal cual para que el llamador lo lea de LeafOffset.
func BuscarTesela(entradas []EntradaDirectorio, z, x, y int) (EntradaDirectorio, bool) {
	id := TileID(z, x, y)
	i := sort.Search(len(entradas), func(i int) bool { return entradas[i].TileID > id }) - 1
	if i < 0 {
		return EntradaDirectorio{}, false
	}
	e := entradas[i]
	if e.RunLength == 0 {
		return e, true // hoja: el llamador desciende
	}
	if id < e.TileID+e.RunLength {
		return e, true
	}
	return EntradaDirectorio{}, false
}

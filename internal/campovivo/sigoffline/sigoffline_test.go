package sigoffline

import (
	"encoding/binary"
	"math"
	"testing"
)

const geojsonSintetico = `{"type":"FeatureCollection","features":[
 {"type":"Feature","properties":{"nombre":"Lote A"},"geometry":{"type":"Polygon",
  "coordinates":[[[-75.9,4.4],[-75.89,4.4],[-75.89,4.41],[-75.9,4.41],[-75.9,4.4]]]}},
 {"type":"Feature","properties":{"nombre":"casa"},"geometry":{"type":"Point","coordinates":[-75.895,4.405]}}
]}`

func TestGeoJSONSintetico(t *testing.T) {
	c, err := ParsearGeoJSON([]byte(geojsonSintetico))
	if err != nil {
		t.Fatal(err)
	}
	anillos, err := c.Features[0].Geometria.Anillos()
	if err != nil {
		t.Fatal(err)
	}
	// Cuadrado 0.01° x 0.01° a lat 4.4: lado ~1113 m x ~1109 m ≈ 123.5 ha.
	area, err := AreaHaPoligono(anillos)
	if err != nil || math.Abs(area-123.5) > 1.5 {
		t.Fatalf("área = %v ha err=%v", area, err)
	}
	if nombre := c.LoteDePunto(Posicion{-75.895, 4.405}); nombre != "Lote A" {
		t.Fatalf("punto dentro: %q", nombre)
	}
	if nombre := c.LoteDePunto(Posicion{-75.0, 4.405}); nombre != "" {
		t.Fatalf("punto fuera: %q", nombre)
	}
	caja, err := c.Caja()
	if err != nil || caja.MinLon != -75.9 || caja.MaxLat != 4.41 {
		t.Fatalf("caja: %+v", caja)
	}
}

func TestTeselasYQuadkey(t *testing.T) {
	// Origen lon/lat 0,0 a z1 -> tesela (1,1); esquina NW de (1,1,1) = (0,0).
	x, y := TeselaDeLonLat(0, 0, 1)
	if x != 1 || y != 1 {
		t.Fatalf("tesela origen z1 = %d,%d", x, y)
	}
	lon, lat := EsquinaNW(1, 1, 1)
	if lon != 0 || math.Abs(lat) > 1e-9 {
		t.Fatalf("esquina NW = %v,%v", lon, lat)
	}
	// Quadkey conocido: x=3,y=5,z=3 -> "213".
	if q := Quadkey(3, 5, 3); q != "213" {
		t.Fatalf("quadkey = %q", q)
	}
	x, y, z, err := DesdeQuadkey("213")
	if err != nil || x != 3 || y != 5 || z != 3 {
		t.Fatalf("desde quadkey %d %d %d %v", x, y, z, err)
	}
	teselas, err := TeselasParaCaja(Caja{-180, -85, 180, 85}, 1, 10)
	if err != nil || len(teselas) != 4 {
		t.Fatalf("teselas z1 mundo = %d err=%v", len(teselas), err)
	}
	if _, err := TeselasParaCaja(Caja{-180, -85, 180, 85}, 10, 10); err == nil {
		t.Fatal("tope de teselas debe frenar")
	}
}

func TestPMTilesSintetico(t *testing.T) {
	// Cabecera sintética construida según spec v3.
	b := make([]byte, 127)
	copy(b, "PMTiles")
	b[7] = 3
	put := func(off int, v uint64) { binary.LittleEndian.PutUint64(b[off:], v) }
	put(8, 127)   // root offset
	put(16, 50)   // root length
	put(56, 1000) // tile offset
	put(64, 500)
	put(72, 3)
	b[96] = 1 // clustered
	b[100], b[101] = 0, 14
	put32 := func(off int, v int32) { binary.LittleEndian.PutUint32(b[off:], uint32(v)) }
	put32(102, -759000000) // -75.9
	put32(106, 44000000)   // 4.4
	h, err := ParsearPMTilesCabecera(b)
	if err != nil || h.Version != 3 || h.RootOffset != 127 || h.MaxZoom != 14 ||
		math.Abs(h.MinLon+75.9) > 1e-9 || math.Abs(h.MinLat-4.4) > 1e-9 || !h.Clustered {
		t.Fatalf("cabecera: %+v err=%v", h, err)
	}
	if _, err := ParsearPMTilesCabecera([]byte("nope")); err == nil {
		t.Fatal("cabecera truncada debe fallar")
	}
	// TileID: z0 -> 0; z1 teselas ids 1..4 en orden Hilbert.
	if TileID(0, 0, 0) != 0 {
		t.Fatal("tile id z0")
	}
	ids := map[uint64]bool{}
	for x := 0; x < 2; x++ {
		for y := 0; y < 2; y++ {
			id := TileID(1, x, y)
			if id < 1 || id > 4 || ids[id] {
				t.Fatalf("tile id z1 %d,%d = %d", x, y, id)
			}
			ids[id] = true
		}
	}
	// Directorio sintético: 2 entradas. ids 0 (run 1, len 10, offset 0),
	// id 5 delta (run 2, len 7, offset contiguo=10).
	var dir []byte
	uv := func(v uint64) { dir = binary.AppendUvarint(dir, v) }
	uv(2) // n
	uv(0)
	uv(5) // deltas
	uv(1)
	uv(2) // run lengths
	uv(10)
	uv(7) // lengths
	uv(1) // offset 0 codificado como 1
	uv(0) // contiguo
	entradas, err := DecodificarDirectorio(dir)
	if err != nil || len(entradas) != 2 || entradas[1].TileID != 5 || entradas[1].Offset != 10 {
		t.Fatalf("directorio: %+v err=%v", entradas, err)
	}
	// id 6 (z2 alguna tesela) cae en la entrada run 5..6; buscar por z/x/y
	// cuya id sea 5: recorrer z2.
	encontrada := false
	for x := 0; x < 4 && !encontrada; x++ {
		for y := 0; y < 4; y++ {
			if TileID(2, x, y) == 6 {
				e, ok := BuscarTesela(entradas, 2, x, y)
				if !ok || e.TileID != 5 || e.Length != 7 {
					t.Fatalf("buscar id6: %+v ok=%v", e, ok)
				}
				encontrada = true
			}
		}
	}
	if !encontrada {
		t.Fatal("ninguna tesela z2 con id 6 (imposible)")
	}
}

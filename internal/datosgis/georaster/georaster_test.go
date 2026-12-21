package georaster

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestNDVIYZonal(t *testing.T) {
	// NIR=0.8, Rojo=0.2 -> NDVI=0.6 exacto; segunda celda NIR=Rojo -> 0
	nir := &Rejilla{Ancho: 2, Alto: 1, Celda: 10, OrigenX: 0, OrigenY: 10, Valores: []float64{0.8, 0.5}}
	rojo := &Rejilla{Ancho: 2, Alto: 1, Celda: 10, Valores: []float64{0.2, 0.5}}
	ndvi, err := NDVI(nir, rojo)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ndvi.Valores[0]-0.6) > 1e-12 || ndvi.Valores[1] != 0 {
		t.Fatalf("ndvi %v", ndvi.Valores)
	}
	// polígono que cubre solo la primera celda (centro 5,5)
	z, err := ZonalPoligono(ndvi, []Punto{{0, 0}, {10, 0}, {10, 10}, {0, 10}})
	if err != nil {
		t.Fatal(err)
	}
	if z.N != 1 || math.Abs(z.Media-0.6) > 1e-12 {
		t.Fatalf("zonal %+v", z)
	}
	clases := ClasesNDVI(ndvi)
	if clases["alto"] != 0.5 || clases["sin_vegetacion"] != 0.5 {
		t.Fatalf("clases %v", clases)
	}
}

func TestDEMPendienteFlujoTWI(t *testing.T) {
	// Plano inclinado hacia el este: z = 100 - 10*x, celda 10 m -> pendiente atan(1)=45°
	dem := &Rejilla{Ancho: 5, Alto: 5, Celda: 10, Valores: make([]float64, 25)}
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			dem.Valores[y*5+x] = 100 - 10*float64(x)
		}
	}
	pend, _ := PendienteAspecto(dem)
	if math.Abs(pend.Valores[12]-45) > 1e-9 {
		t.Fatalf("pendiente centro %v", pend.Valores[12])
	}
	dir, acum := FlujoD8(dem)
	if dir[12] != 0 { // este
		t.Fatalf("dirección %d", dir[12])
	}
	// la columna este acumula las 5 celdas de su fila
	if acum.Valores[14] != 5 {
		t.Fatalf("acumulación borde este %v", acum.Valores[14])
	}
	twi := TWI(dem)
	// centro: a=3 celdas*10=30, tan45=1 -> ln30
	if math.Abs(twi.Valores[12]-math.Log(30)) > 1e-9 {
		t.Fatalf("twi %v vs %v", twi.Valores[12], math.Log(30))
	}
	// cuenco: todo drena al centro
	cuenco := &Rejilla{Ancho: 3, Alto: 3, Celda: 1, Valores: []float64{9, 8, 9, 8, 1, 8, 9, 8, 9}}
	_, acum2 := FlujoD8(cuenco)
	if acum2.Valores[4] != 9 {
		t.Fatalf("cuenco acumulación %v", acum2.Valores[4])
	}
}

func TestGeoTIFFSubconjunto(t *testing.T) {
	// TIFF little-endian 2x1 uint16, una tira, escala 10, origen (100,200)
	var buf []byte
	le := binary.LittleEndian
	buf = append(buf, 'I', 'I')
	buf = le.AppendUint16(buf, 42)
	buf = le.AppendUint32(buf, 8) // IFD en 8
	// datos de tira tras IFD: IFD = 2 + 8*12 + 4 = 102 -> tira en 110; escala en 114; tiepoint en 138
	entradas := [][4]uint32{
		{256, 4, 1, 2}, {257, 4, 1, 1}, {258, 3, 1, 16}, {259, 3, 1, 1},
		{273, 4, 1, 110}, {279, 4, 1, 4}, {33550, 12, 3, 114}, {33922, 12, 6, 138},
	}
	buf = le.AppendUint16(buf, uint16(len(entradas)))
	for _, e := range entradas {
		buf = le.AppendUint16(buf, uint16(e[0]))
		buf = le.AppendUint16(buf, uint16(e[1]))
		buf = le.AppendUint32(buf, e[2])
		buf = le.AppendUint32(buf, e[3])
	}
	buf = le.AppendUint32(buf, 0)
	for len(buf) < 110 {
		buf = append(buf, 0)
	}
	buf = le.AppendUint16(buf, 1000)
	buf = le.AppendUint16(buf, 2000)
	for _, d := range []float64{10, 10, 0} {
		buf = le.AppendUint64(buf, math.Float64bits(d))
	}
	for _, d := range []float64{0, 0, 0, 100, 200, 0} {
		buf = le.AppendUint64(buf, math.Float64bits(d))
	}
	r, info, err := LeerGeoTIFF(buf)
	if err != nil {
		t.Fatal(err)
	}
	if r.Valores[0] != 1000 || r.Valores[1] != 2000 || info.EscalaX != 10 || info.OrigenX != 100 || info.OrigenY != 200 {
		t.Fatalf("r %+v info %+v", r, info)
	}
}

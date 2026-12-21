package geosql

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestGeometriaYSQL(t *testing.T) {
	lote, _ := ParseWKT("POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))")
	if lote.Area() != 5000 || lote.Longitud() != 300 {
		t.Fatalf("área/longitud %v %v", lote.Area(), lote.Longitud())
	}
	dentro, _ := ParseWKT("POINT(50 25)")
	fuera, _ := ParseWKT("POINT(200 25)")
	if !Intersecta(lote, dentro) || Intersecta(lote, fuera) || !DentroDe(dentro, lote) {
		t.Fatal("predicados")
	}
	if d := Distancia(fuera, lote); d != 100 {
		t.Fatalf("distancia %v", d)
	}
	// WKB y GeoPackage ida y vuelta
	g2, err := ParseWKB(lote.WKB())
	if err != nil || g2.Area() != 5000 {
		t.Fatalf("wkb %v %+v", err, g2)
	}
	g3, srs, err := ParseGeoPackageGeom(lote.GeoPackage(3116))
	if err != nil || srs != 3116 || g3.Area() != 5000 {
		t.Fatalf("gpkg %v %d %+v", err, srs, g3)
	}
	// cabecera GeoPackage
	cab := make([]byte, 100)
	copy(cab, "SQLite format 3\x00")
	binary.BigEndian.PutUint32(cab[68:], 0x47504B47)
	if ValidarArchivoGeoPackage(cab) != nil {
		t.Fatal("validación gpkg")
	}

	base := NuevaBase()
	tabla := base.CrearTabla("lotes")
	tabla.Insertar(Fila{Geom: lote, Attrs: map[string]any{"nombre": "A1", "kg": 1200.0}})
	otro, _ := ParseWKT("POLYGON((500 500, 600 500, 600 600, 500 600, 500 500))")
	tabla.Insertar(Fila{Geom: otro, Attrs: map[string]any{"nombre": "B1", "kg": 300.0}})
	res, err := base.Consultar("SELECT nombre, ST_Area(geom) FROM lotes WHERE ST_Intersects(geom, 'POINT(50 25)') AND kg > 1000")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Filas) != 1 || res.Filas[0][0] != "A1" || res.Filas[0][1] != 5000.0 {
		t.Fatalf("res %+v", res)
	}
	res, err = base.Consultar("SELECT nombre FROM lotes WHERE ST_DWithin(geom, 'POINT(150 25)', 60)")
	if err != nil || len(res.Filas) != 1 {
		t.Fatalf("dwithin %+v %v", res, err)
	}
	if math.Abs(tabla.Filas[0].Geom.Area()-5000) > 1e-9 {
		t.Fatal("área tabla")
	}
	if len(tabla.Candidatos(0, 0, 10, 10)) != 1 {
		t.Fatal("índice rejilla")
	}
}

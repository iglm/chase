package pdftable

import "testing"

func TestTablaPorGeometria(t *testing.T) {
	palabras := []Palabra{
		{"Lote", 10, 40, 10, 20}, {"Kg", 100, 115, 10, 20}, {"Precio", 200, 240, 10, 20},
		{"A1", 10, 25, 30, 40}, {"1.234,5", 100, 140, 30, 40}, {"$2.500", 200, 235, 30, 40},
		{"B1", 11, 26, 50, 60}, {"800,0", 100, 130, 51, 61}, {"$2.400", 200, 235, 50, 60},
	}
	tabla := Extraer(palabras, Opciones{})
	if len(tabla.Filas) != 3 || len(tabla.Filas[0]) != 3 {
		t.Fatalf("filas %+v", tabla.Filas)
	}
	if tabla.Filas[1][0] != "A1" || tabla.Filas[1][1] != "1.234,5" || tabla.Filas[2][2] != "$2.400" {
		t.Fatalf("celdas %+v", tabla.Filas)
	}
	if !tabla.EsEncabezado() {
		t.Fatal("encabezado")
	}
	if v, ok := NumeroES("1.234,56"); !ok || v != 1234.56 {
		t.Fatalf("numero es %v", v)
	}
	if v, ok := NumeroES("1.234"); !ok || v != 1234 {
		t.Fatalf("miles %v", v)
	}
	// con reglas verticales
	tabla2 := Extraer(palabras, Opciones{LineasX: []float64{0, 90, 190, 260}})
	if len(tabla2.Filas[0]) != 3 || tabla2.Filas[0][1] != "Kg" {
		t.Fatalf("reglas %+v", tabla2.Filas)
	}
}

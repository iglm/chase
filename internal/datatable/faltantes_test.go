package datatable

import (
	"math"
	"strings"
	"testing"
)

// Paridad con tabla (oleada 1): mismos datos, mismos conteos y
// media de relleno; la tabla original nunca se toca.
func TestFaltantesPortadosDeTabla(t *testing.T) {
	tbl, err := Parse(strings.NewReader("lote,kilos,precio\nA,10,100\nB,,200\nC,30,\nD,20,300\n"), "csv", ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	conteo := tbl.ContarFaltantes()
	if conteo["kilos"] != 1 || conteo["precio"] != 1 || conteo["lote"] != 0 {
		t.Fatalf("conteo: %v", conteo)
	}
	if ok, _ := tbl.TieneFaltantes("kilos"); !ok {
		t.Fatal("kilos debía tener faltantes")
	}
	rellena, err := tbl.RellenarConMedia("kilos") // media de 10,30,20 = 20
	if err != nil {
		t.Fatal(err)
	}
	if got := rellena.Rows[1][1]; got.Kind != KindNumber || math.Abs(got.Num-20) > 1e-12 {
		t.Fatalf("relleno con media: %+v", got)
	}
	if tbl.Rows[1][1].Kind != KindNull {
		t.Fatal("la tabla original se tocó")
	}
	conCero, err := tbl.Rellenar("precio", Number(0))
	if err != nil || conCero.Rows[2][2].Num != 0 {
		t.Fatalf("rellenar: %+v %v", conCero, err)
	}
	if _, err := tbl.Rellenar("precio", Null()); err == nil {
		t.Fatal("rellenar con faltante aceptado")
	}
	completas, err := tbl.DescartarFaltantes()
	if err != nil || completas.NumRows() != 2 {
		t.Fatalf("descartar todas: %d filas %v", completas.NumRows(), err)
	}
	soloKilos, err := tbl.DescartarFaltantes("kilos")
	if err != nil || soloKilos.NumRows() != 3 {
		t.Fatalf("descartar por kilos: %d filas %v", soloKilos.NumRows(), err)
	}
	desc := tbl.DescribirColumnas()
	if len(desc) != 2 || desc[0].Column != "kilos" || desc[0].Count != 3 || desc[0].Nulls != 1 ||
		math.Abs(desc[0].Mean-20) > 1e-12 || math.Abs(desc[0].Median-20) > 1e-12 {
		t.Fatalf("describir columnas: %+v", desc)
	}
}

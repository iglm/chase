package docdata

import (
	"strings"
	"testing"
)

func TestFigureProvenancePage2(t *testing.T) {
	pages := []string{"portada", "total cosecha 4.200 kg vereda", "cierre"}
	f, ok := FindFigure(pages, "4.200")
	if !ok || f.Page != 2 || !strings.Contains(f.Cite(), "pagina 2") {
		t.Fatalf("%+v", f)
	}
}

func TestColombianCSV(t *testing.T) {
	data := []byte("lote;kilos\nA;1.240,5\nB;texto\nC;759,5\nD;\nE;n/a\n")
	r, err := ParseColombianCSV(data, 1)
	if err != nil { t.Fatal(err) }
	if FormatRat(r.Sum) != "2000" || r.Excluded != 3 {
		t.Fatalf("suma=%s excluidas=%d dialecto=%s", FormatRat(r.Sum), r.Excluded, r.Dialect)
	}
}

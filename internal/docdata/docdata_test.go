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
	if err != nil {
		t.Fatal(err)
	}
	if FormatRat(r.Sum) != "2000" || r.Excluded != 3 {
		t.Fatalf("suma=%s excluidas=%d dialecto=%s", FormatRat(r.Sum), r.Excluded, r.Dialect)
	}
}

func TestColombianCSV_UTF8AndQuotedFields(t *testing.T) {
	// Delimitador coma con campos entrecomillados (incluyendo coma decimal y comillas escapadas).
	commaCSV := []byte("lote,descripción,kilos\n\"Año 1\",\"café \"\"especial\"\", lavado\",\"1.240,5\"\n\"Piña\",\"sin dato\",\"n/a\"\n\"Cañón\",\"secado, finca\",\"759,5\"\n")
	r, err := ParseColombianCSV(commaCSV, 2)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if FormatRat(r.Sum) != "2000" || r.Excluded != 1 {
		t.Fatalf("suma=%s excluidas=%d dialecto=%s", FormatRat(r.Sum), r.Excluded, r.Dialect)
	}
	if !strings.Contains(r.Dialect, `separador ","`) {
		t.Fatalf("dialecto inesperado: %s", r.Dialect)
	}

	// Delimitador punto y coma con texto UTF-8 entrecomillado que contiene ';'.
	semiCSV := []byte("lote;descripción;kilos\n\"Café\";\"nota; áñó\";\"1.000,25\"\n\"Piña\";\"otra; línea\";\"249,75\"\n")
	r, err = ParseColombianCSV(semiCSV, 2)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if FormatRat(r.Sum) != "1250" || r.Excluded != 0 {
		t.Fatalf("suma=%s excluidas=%d dialecto=%s", FormatRat(r.Sum), r.Excluded, r.Dialect)
	}
	if !strings.Contains(r.Dialect, `separador ";"`) {
		t.Fatalf("dialecto inesperado: %s", r.Dialect)
	}
}

func TestColombianCSV_Latin1Fallback(t *testing.T) {
	// Bytes ISO-8859-1 (inválidos en UTF-8): "descripción" (0xf3), "Piña" (0xf1), "café" (0xe9), "n/a".
	data := []byte("lote;descripci\xf3n;kilos\nA;caf\xe9;1.240,5\nB;Pi\xf1a;759,5\nC;a\xf1o;texto\n")
	r, err := ParseColombianCSV(data, 2)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if FormatRat(r.Sum) != "2000" || r.Excluded != 1 {
		t.Fatalf("suma=%s excluidas=%d dialecto=%s", FormatRat(r.Sum), r.Excluded, r.Dialect)
	}
}

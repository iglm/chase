package diario

import (
	"strings"
	"testing"
	"time"
)

func TestLote(t *testing.T) {
	c, err := ParseLote("sev-caf-3-a")
	if err != nil || c.String() != "SEV-CAF-03-A" {
		t.Fatal(c, err)
	}
	if _, err := ParseLote("lote 3"); err == nil {
		t.Fatal("aceptó lote inválido")
	}
}
func TestLineaResumenUltima(t *testing.T) {
	var es []Entrada
	for _, l := range []string{
		"2026-11-02 | SEV-CAF-03-A | fertilizacion | 4 bulto | urea",
		"2026-12-20 | SEV-CAF-03-A | fertilizacion | 2,5 bulto | KCl",
		"2026-12-20 | SEV-CAF-03-A | cosecha | 320 kg | pase 2",
	} {
		e, err := ParseLinea(l)
		if err != nil {
			t.Fatal(err)
		}
		es = append(es, e)
	}
	r := Resumir(es)
	if r.PorLoteLabor["SEV-CAF-03-A/fertilizacion/bulto"] != 6.5 || r.Conteo["SEV-CAF-03-A/fertilizacion"] != 2 {
		t.Fatal(r)
	}
	_, dias, ok := UltimaLabor(es, "SEV-CAF-03-A", "fertilizacion", time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
	if !ok || dias != 10 {
		t.Fatal(dias, ok)
	}
	csv, err := ExportarCSV(es)
	if err != nil || !strings.Contains(csv, "2026-11-02,SEV-CAF-03-A,fertilizacion,4,bulto,urea") {
		t.Fatal(csv, err)
	}
}
func TestLineaInvalida(t *testing.T) {
	for _, l := range []string{"20/12/2026 | SEV-CAF-03 | poda", "2026-12-20 | X | poda", "2026-12-20 | SEV-CAF-03 | poda | muchos"} {
		if _, err := ParseLinea(l); err == nil {
			t.Fatal("aceptó:", l)
		}
	}
}

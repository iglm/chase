package contactos

import (
	"strings"
	"testing"
)

func TestGenerarYParsear(t *testing.T) {
	vcf, err := Generar(Contacto{
		NombrePila: "Héctor", Apellido: "Enríquez Enríquez",
		Telefonos:    []Telefono{{Numero: "+573001234567", Tipo: "CELL"}},
		Correos:      []string{"hector@ejemplo.co"},
		Organizacion: "Finca La Esperanza",
		Nota:         "Caficultor; lote alto, vereda de prueba con texto largo para plegar la línea de la vCard generada",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, linea := range strings.Split(vcf, "\r\n") {
		if len(linea) > 75 {
			t.Fatalf("línea vCard de %d octetos", len(linea))
		}
	}
	leidos, err := Parsear(vcf)
	if err != nil || len(leidos) != 1 {
		t.Fatalf("%v %v", leidos, err)
	}
	c := leidos[0]
	if c.Nombre != "Héctor Enríquez Enríquez" || c.Apellido != "Enríquez Enríquez" {
		t.Fatalf("nombre %+v", c)
	}
	if len(c.Telefonos) != 1 || c.Telefonos[0].Numero != "+573001234567" || c.Telefonos[0].Tipo != "CELL" {
		t.Fatalf("teléfonos %+v", c.Telefonos)
	}
	if !strings.Contains(c.Nota, "Caficultor; lote alto") {
		t.Fatalf("nota %q", c.Nota)
	}
}

func TestParsearV4YVarias(t *testing.T) {
	vcf := "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Ana Ejemplo\r\nTEL;TYPE=cell:tel:+573109876543\r\n" +
		"EMAIL:ana@ejemplo.co\r\nEND:VCARD\r\n" +
		"BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Luis Ejemplo\r\nEND:VCARD\r\n"
	leidos, err := Parsear(vcf)
	if err != nil || len(leidos) != 2 {
		t.Fatalf("%v %v", leidos, err)
	}
	if leidos[0].Telefonos[0].Numero != "+573109876543" {
		t.Fatalf("tel v4 %+v", leidos[0].Telefonos)
	}
	if _, err := Generar(Contacto{}); err == nil {
		t.Fatal("contacto sin nombre debe fallar")
	}
}

package csvco

import (
	"bytes"
	"strings"
	"testing"
)

const excelCO = "finca;hectareas;produccion_kg;precio\r\nEl Venado;2,5;1.250,75;15.000\r\nLa Esperanza;1,0;800,00;14.500\r\n"

func TestDialectoCO(t *testing.T) {
	rows, d, err := ReadAuto(strings.NewReader("\ufeff" + excelCO))
	if err != nil {
		t.Fatal(err)
	}
	if d.Delimiter != ';' || !d.DecimalComma {
		t.Fatalf("dialecto: %+v", d)
	}
	if len(rows) != 3 || rows[1][0] != "El Venado" {
		t.Fatalf("filas: %v", rows)
	}
	dicts := Dicts(rows)
	prod, err := ParseNumberCO(dicts[0]["produccion_kg"])
	if err != nil || prod != 1250.75 {
		t.Fatalf("número CO: %v %v", prod, err)
	}
	precio, _ := ParseNumberCO(dicts[0]["precio"])
	if precio != 15000 {
		t.Fatalf("miles con punto: %v", precio)
	}
}

func TestNumeros(t *testing.T) {
	casos := map[string]float64{
		"1.234.567,89": 1234567.89,
		"0,5":          0.5,
		"$ 1.500":      1500,
		"(2.000,00)":   -2000,
		"12,5%":        12.5,
		"3.14":         3.14,
	}
	for in, want := range casos {
		got, err := ParseNumberCO(in)
		if err != nil || got != want {
			t.Errorf("ParseNumberCO(%q)=%v,%v esperado %v", in, got, err, want)
		}
	}
	if s := FormatNumberCO(1234567.89, 2); s != "1.234.567,89" {
		t.Fatalf("formato: %s", s)
	}
	if s := FormatNumberCO(-1500, 0); s != "-1.500" {
		t.Fatalf("formato negativo: %s", s)
	}
}

func TestSniffYEscritura(t *testing.T) {
	if d := Sniff([]byte("a,b,c\n1,2,3\n")); d.Delimiter != ',' || d.DecimalComma {
		t.Fatalf("sniff US: %+v", d)
	}
	if d := Sniff([]byte("a\tb\n1\t2\n")); d.Delimiter != '\t' {
		t.Fatalf("sniff tab: %+v", d)
	}
	var buf bytes.Buffer
	rows := [][]string{{"finca", "kg"}, {"El Venado; norte", "1.250,75"}}
	if err := Write(&buf, rows, CO); err != nil {
		t.Fatal(err)
	}
	back, _, err := ReadAuto(&buf)
	if err != nil || back[1][0] != "El Venado; norte" {
		t.Fatalf("ida y vuelta con comillas: %v %v", back, err)
	}
}

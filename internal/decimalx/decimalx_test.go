package decimalx

import (
	"errors"
	"strings"
	"testing"
)

func TestExactoMillon(t *testing.T) {
	d, err := ParseES("0,1")
	if err != nil {
		t.Fatal(err)
	}
	total := d.Mul(FromInt(1000000))
	if total.String() != "100000" {
		t.Fatalf("1.000.000 x 0,1 = %s, esperado 100000 exactos", total)
	}
	sum := FromInt(0)
	for i := 0; i < 10000; i++ {
		sum = sum.Add(d)
	}
	if sum.String() != "1000" {
		t.Fatalf("suma repetida = %s", sum)
	}
}

func TestParseES(t *testing.T) {
	cases := map[string]string{"1.240,5": "1240.5", "2,5": "2.5", "180": "180", "1.234.567": "1234567", "-3,75": "-3.75"}
	for in, want := range cases {
		d, err := ParseES(in)
		if err != nil || d.String() != want {
			t.Fatalf("ParseES(%q)=%s err=%v, quiero %s", in, d, err, want)
		}
	}
	_, err := ParseES("1.234")
	var amb *AmbiguousError
	if !errors.As(err, &amb) || len(amb.Options) != 2 {
		t.Fatalf("1.234 debe declarar ambiguedad: %v", err)
	}
}

func TestCSVColombiano(t *testing.T) {
	rows, d, err := ParseCSV(strings.NewReader("lote;kilos\nA;1.240,5\nB;860,0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Delimiter != ';' || !d.DecimalComma {
		t.Fatalf("dialecto=%+v", d)
	}
	v, err := ParseES(rows[1][1])
	if err != nil || v.String() != "1240.5" {
		t.Fatalf("celda=%s err=%v", v, err)
	}
}

func TestSerialExcel(t *testing.T) {
	fecha, err := ExcelSerial(46023, false)
	if err != nil || fecha.Format("2006-01-02") != "2026-01-01" {
		t.Fatalf("46023=%v err=%v", fecha, err)
	}
	if _, err := ExcelSerial(60, false); err == nil {
		t.Fatal("serial 60 ficticio debe declararse")
	}
	f1904, _ := ExcelSerial(0, true)
	if f1904.Format("2006-01-02") != "1904-01-01" {
		t.Fatalf("1904: %v", f1904)
	}
}

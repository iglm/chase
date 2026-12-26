package modulos

import (
	"strings"
	"testing"
)

func TestModulosRun(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"help"}, "Módulos Go puros"},
		{[]string{"tokens", "hola", "mundo"}, "tokens estimados"},
		{[]string{"androidplan", "128", "101.3", "6"}, "20.7"},
		{[]string{"distancia", "4.5", "-75.7", "4.51", "-75.7"}, "m"},
		{[]string{"et0-es", "25"}, "kPa"},
		{[]string{"riego-vol", "10", "2"}, "200.00 m3"},
		{[]string{"gradosdia", "28", "16", "10", "32"}, "12.00 GDD"},
		{[]string{"aspersion", "200", "5", "0.5"}, "L/min"},
		{[]string{"agua-ras", "3", "2", "2"}, "RAS="},
		{[]string{"cal", "2", "1.5"}, "3.000 t/ha"},
		{[]string{"poblacion", "2", "1"}, "5000 plantas/ha"},
		{[]string{"suelo-textura", "40", "40", "20"}, ""},
	}
	for _, tc := range cases {
		out, err := Run(tc.args)
		if err != nil {
			t.Fatalf("Run(%v) error: %v", tc.args, err)
		}
		if tc.want != "" && !strings.Contains(out, tc.want) {
			t.Fatalf("Run(%v) = %q, want substring %q", tc.args, out, tc.want)
		}
	}
	if _, err := Run([]string{"no-existe"}); err == nil {
		t.Fatal("expected error for unknown module")
	}
}

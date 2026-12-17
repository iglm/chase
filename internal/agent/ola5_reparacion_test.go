package agent

import (
	"strings"
	"testing"
)

func TestCodeTaskOla5(t *testing.T) {
	rep, ok := codeTaskAnswer("En Python, calcula la suma de los cuadrados de 1 a 15 y dime el valor ejecutando el cálculo, no de memoria.")
	if !ok || !strings.Contains(rep.Text, "1240") {
		t.Fatalf("ok=%v %q", ok, rep.Text)
	}
	rep, ok = codeTaskAnswer("Analiza este log: ERROR conexion rechazada puerto 8035 reintento 36. Di causa probable y siguiente paso seguro, sin inventar más líneas.")
	if !ok || !strings.Contains(rep.Text, "8035") || !strings.Contains(strings.ToLower(rep.Text), "paso") {
		t.Fatalf("ok=%v %q", ok, rep.Text)
	}
}

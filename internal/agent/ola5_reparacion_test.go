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

func TestCodeSnippetOla5(t *testing.T) {
	cases := []struct{ msg, want string }{
		{"Este Bash falla: for f in *.csv; do echo $f done. Corrige el error y explica en una frase qué faltaba.", "; done"},
		{"Escribe SQL que sume monto por ciudad en la tabla ventas y ordene de mayor a menor, con límite 7.", "GROUP BY"},
		{"Escribe una función en Go llamada Suma11 que sume dos enteros y devuelva el resultado; incluye su prueba con 11 y 43.", "func Suma11"},
	}
	for _, c := range cases {
		rep, ok := codeSnippetAnswer(c.msg)
		if !ok || !strings.Contains(rep.Text, c.want) {
			t.Fatalf("ok=%v falta %q en %q", ok, c.want, rep.Text)
		}
	}
}

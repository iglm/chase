package tools

import "testing"

// Regression cases from the 1000-case battery (2026-12-15):
// natural Spanish forms people actually type must resolve locally.
func TestPruebas1000NaturalForms(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"cuanto es 200 dividido entre 50", "4"},
		{"cuanto es 124 multiplicado por 2", "248"},
		{"cuanto es 10 elevado a 3", "1.000"},
		{"7 a la 3", "343"},
		{"√144", "12"},
		{"convierte 90 minutos a horas", "1,5"},
		{"convierte 2 dias a horas", "48"},
		{"convierte 3 semanas a dias", "21"},
		{"dosis de fertilizante 200 kilos por hectarea para 2 hectareas", "400"},
		{"cuenta las palabras de hola mundo cafe", "3 palabras"},
		{"base64 de hola", "aG9sYQ=="},
		{`json formatea {"a":1}`, `"a": 1`},
		{"cuantos dias faltan para el 25 de diciembre", "-12-25"}, // fecha-dependiente: el 25 dic responde «es hoy»; del 26 dic en adelante apunta al año siguiente
		{"fecha dentro de 10 dias", "Dentro de 10 días"},
		{"cuantos dias hay entre el 1 de enero y el 31 de enero", "30 días"},
	} {
		mustTry(t, c.in, c.want)
	}
}

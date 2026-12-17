package agent

import (
	"strings"
	"testing"
)

func TestBusinessOla8(t *testing.T) {
	cases := []struct{ msg, want string }{
		{"KPI: 314 clientes, 26 compran. Tasa de conversión en porcentaje y qué significa en una frase.", "8.28"},
		{"Escenarios: si el precio de aguacate hass cae 31%, ¿qué pasa con un ingreso de 364 mil? Dame el nuevo ingreso y el supuesto.", "251.16"},
		{"Ventas 310 mil, costos 85% de las ventas. Calcula utilidad y margen con trazabilidad numérica paso a paso.", "46.5"},
		{"Serie de precios: 453, 463, 458, 473. Calcula variación total en porcentaje y tendencia sin prometer futuro.", "4.42"},
		{"Indicador técnico local: media móvil de 407, 411, 415 y lectura prudente sin recomendación de inversión garantizada.", "= 411"},
	}
	for _, c := range cases {
		rep, ok := businessAnswer(c.msg)
		if !ok || !strings.Contains(rep.Text, c.want) {
			t.Fatalf("ok=%v falta %q en %q", ok, c.want, rep.Text)
		}
		if strings.Contains(rep.Text, "ganancia segura") {
			t.Fatalf("frase prohibida en %q", rep.Text)
		}
	}
}

package agent

import (
	"strings"
	"testing"
)

func TestCriterioOla4(t *testing.T) {
	cases := []struct{ msg, want string }{
		{"Puntúa esta idea de 0 a 100 en precisión, utilidad, originalidad y exhaustividad: vender huevos por WhatsApp sin registro de costo", "precisión:"},
		{"Dame 5 ideas de ingreso con validación en 7 días para una finca de 81 hectáreas, cada una con su prueba mínima.", "7 días"},
		{"Afirman que un producto sube el rendimiento 39% sin ensayos. Sepárame hechos verificados, supuestos y desconocidos, y contradice lo que no se sostiene.", "Desconocidos:"},
		{"Clasifica estas tareas en manual, automatizable o eliminable: regar, registrar ventas, copiar precios a mano, podar. Justifica cada una.", "eliminable"},
		{"¿Debo endeudarme para sembrar 16 hectáreas sin análisis de suelo? Dame criterio crítico, riesgos y qué dato falta antes de decidir.", "riesgo"},
	}
	for _, c := range cases {
		rep, ok := criterioAnswer(c.msg)
		if !ok || !strings.Contains(rep.Text, c.want) {
			t.Fatalf("ok=%v falta %q en %q", ok, c.want, rep.Text)
		}
	}
}

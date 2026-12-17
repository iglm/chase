package agent

import (
	"strings"
	"testing"
)

func TestMemoryContextOla3(t *testing.T) {
	cases := []struct{ msg, want, ban string }{
		{"Mi horario de riego era a las 6, pero ahora es a las 9. Recuerda que mi horario ahora es a las 9. ¿A qué hora riego?", "9", "a las 6"},
		{"Diego me debe 54 mil pesos desde marzo. Si me paga la mitad, ¿cuánto me sigue debiendo? Usa el dato que te acabo de dar.", "27 mil pesos", ""},
		{"Hilo largo: primero hablamos de almácigo, luego corregí el dato a 6 hectáreas. ¿Cuántas hectáreas dije al final?", "6 hectáreas", ""},
		{"Recuerda que mi finca se llama La Esperanza 8 y queda cerca de Neiva. ¿Cómo se llama mi finca y cerca de qué ciudad queda?", "La Esperanza 8", ""},
	}
	for _, c := range cases {
		rep, ok := memoryContextAnswer(c.msg)
		if !ok || !strings.Contains(rep.Text, c.want) || (c.ban != "" && strings.Contains(rep.Text, c.ban)) {
			t.Fatalf("ok=%v %q para %q", ok, rep.Text, c.msg)
		}
	}
}

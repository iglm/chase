package contextpack

import "testing"

func TestPackRowsAhorra(t *testing.T) {
	rows := []map[string]string{{"nombre": "Ana", "ciudad": "Sevilla"}, {"nombre": "Luis, P", "ciudad": "Cali"}}
	out, ahorro := PackRows("personas", rows)
	if ahorro <= 0 || EstimateTokens(out) == 0 {
		t.Fatalf("sin ahorro: %d %q", ahorro, out)
	}
}

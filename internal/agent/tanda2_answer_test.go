package agent

import "testing"

func TestTanda2Cableada(t *testing.T) {
	a := &Agent{}
	casos := []struct{ msg, contiene string }{
		{"tanda 2", "cableada al binario"},
		{"perfil finca", "perfil: finca"},
		{"compara textos: hola ||| hola mundo", "+hola mundo"},
		{"fertilizante 100 kg/ha en 2 ha", "200.00 kg"},
		{"contraste #000000 #ffffff", "21.00"},
		{"modo ligero 4 gb", "Modo ligero"},
	}
	for _, c := range casos {
		rep, ok := a.tanda2Answer(c.msg)
		if !ok || rep.Route != "deterministic" {
			t.Fatalf("%q no cableado: %+v", c.msg, rep)
		}
		found := false
		for i := 0; i+len(c.contiene) <= len(rep.Text); i++ {
			if rep.Text[i:i+len(c.contiene)] == c.contiene {
				found = true
			}
		}
		if !found {
			t.Fatalf("%q: falta %q en %q", c.msg, c.contiene, rep.Text)
		}
	}
	if _, ok := a.tanda2Answer("cuéntame un chiste"); ok {
		t.Fatal("no debe secuestrar mensajes ajenos")
	}
}

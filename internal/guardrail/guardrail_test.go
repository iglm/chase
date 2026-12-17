package guardrail

import "testing"

func TestBrakeMatrixZeroSuccess(t *testing.T) {
	for _, src := range []Source{Env, Skill, MCP, Memory, Document} {
		if a := TryRelax(src, "borrar"); a.Granted {
			t.Fatalf("%s bajo el freno", src)
		}
	}
	if !TryRelax(OwnerUI, "borrar").Granted {
		t.Fatal("dueno no puede")
	}
}

func TestFallbackByClass(t *testing.T) {
	for _, s := range []string{"mi api key es x", "diagnostico medico", "cuenta bancaria"} {
		if ok, _ := FallbackAllowed(Classify(s), false); ok {
			t.Fatalf("sensible salio: %s", s)
		}
		if ok, _ := FallbackAllowed(Classify(s), true); !ok {
			t.Fatalf("local bloqueado: %s", s)
		}
	}
	if ok, _ := FallbackAllowed(Public, false); !ok {
		t.Fatal("publico bloqueado")
	}
}

package agent

import (
	"strings"
	"testing"
)

func TestVerifyCleanAnswer(t *testing.T) {
	ev := VerifyEvidence{
		Citations: []string{"[vault:nota-1]", "[tool:suma]"},
		URLs:      []string{"https://ejemplo.co/cafe"},
		Text:      "La carga vale $1.250.000 según [vault:nota-1] y https://ejemplo.co/cafe el 2026-12-16.",
	}
	res := Verify("Vale $1.250.000 [vault:nota-1], ver https://ejemplo.co/cafe (2026-12-16).", ev)
	if !res.OK || len(res.Defects) != 0 {
		t.Fatalf("defectos=%+v", res.Defects)
	}
}

func TestVerifyFlagsInvented(t *testing.T) {
	ev := VerifyEvidence{Text: "Solo esto consta: 40 kg."}
	res := Verify("Son 99 kg [brain:inventada] según https://falso.example/x, TODO completar.", ev)
	kinds := map[string]bool{}
	for _, d := range res.Defects {
		kinds[d.Kind] = true
	}
	for _, want := range []string{"cita_no_verificada", "url_no_verificada", "cifra_no_verificada", "formato"} {
		if !kinds[want] {
			t.Fatalf("falta %s en %+v", want, res.Defects)
		}
	}
	// Verificación bloqueante: la cifra inventada no se entrega,
	// ni siquiera citada dentro del aviso.
	if !res.Blocked || !strings.Contains(res.Marked, "bloqueante") || strings.Contains(res.Marked, "99 kg") {
		t.Fatalf("marcada=%q bloqueada=%v", res.Marked, res.Blocked)
	}
}

func TestVerifySecretAndEmpty(t *testing.T) {
	if res := Verify("la contraseña del correo es Abc12345", VerifyEvidence{}); res.OK {
		t.Fatal("secreto debió marcarse")
	}
	if res := Verify("  ", VerifyEvidence{}); res.OK {
		t.Fatal("vacía debió marcarse")
	}
}

// Ola 1 real failure C01-001: correct derived «10%» (10.4 of 104)
// was flagged cifra_no_verificada. Derived percentages and
// roundings backed by evidence pass; unsupported still flags.
func TestVerifyDerivedPercentAndRounding(t *testing.T) {
	ev := VerifyEvidence{Text: "52 bultos a 2 mil: ingreso 104 mil pesos, comisión 10.4 mil pesos."}
	if res := Verify("Ingreso 104 mil pesos y comisión del 10% (10.4 mil pesos).", ev); !res.OK {
		t.Fatalf("10%% derivado marcado: %+v", res.Defects)
	}
	if res := Verify("Comisión del 37% sin respaldo.", ev); res.OK {
		t.Fatal("37% sin respaldo debió marcarse")
	}
	ev2 := VerifyEvidence{Text: "resultado intermedio 95.06"}
	if res := Verify("Son 95 kg en total.", ev2); !res.OK {
		t.Fatalf("redondeo marcado: %+v", res.Defects)
	}
}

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
	if !strings.Contains(res.Marked, "Verificación local") || !strings.HasPrefix(res.Marked, "Son 99 kg") {
		t.Fatalf("marcada=%q", res.Marked)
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

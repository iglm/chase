package termuxexpert

import (
	"strings"
	"testing"
)

func TestClassifyReno7Full(t *testing.T) {
	p := Profile{Brand: "oppo", AndroidMajor: 14, RAMGB: 6, StorageGB: 128, Arch: "arm64"}
	if m, _ := Classify(p); m != ModeFull {
		t.Fatalf("Reno7 debe ser completo, dio %s", m)
	}
}

func TestClassifyGoReducedAndUnreadGuide(t *testing.T) {
	if m, _ := Classify(Profile{AndroidMajor: 13, RAMGB: 2, StorageGB: 32, AndroidGo: true}); m != ModeReduced {
		t.Fatalf("Android Go 2GB debe ser reducido, dio %s", m)
	}
	if m, _ := Classify(Profile{AndroidMajor: 14}); m != ModeGuide {
		t.Fatalf("perfil no leido debe ser guia, dio %s", m)
	}
	if m, _ := Classify(Profile{AndroidMajor: 9, RAMGB: 4, StorageGB: 64}); m != ModeGuide {
		t.Fatalf("Android 9 fuera de rango debe ser guia, dio %s", m)
	}
}

func TestAdapterGenericDeclared(t *testing.T) {
	if a := AdapterFor("oppo"); a.Generic {
		t.Fatal("oppo tiene adaptador, no generico")
	}
	if a := AdapterFor("marca-rara"); !a.Generic {
		t.Fatal("marca desconocida debe declarar generico")
	}
	if len(Brands()) != 7 {
		t.Fatalf("cobertura declarada: 7 marcas, dio %d", len(Brands()))
	}
}

func TestLimitsReno7Contract(t *testing.T) {
	l := LimitsFor(6)
	if l.GoMemLimitMiB != 512 || l.WasmCalcMiB != 16 || l.WasmParserMiB != 128 || l.WasmOCRMiB != 192 {
		t.Fatalf("contrato 6GB roto: %+v", l)
	}
	if LimitsFor(2).WasmOCRMiB != 0 {
		t.Fatal("en 2GB el OCR se descarga fuera del telefono, no corre local")
	}
	if !strings.Contains(strings.Join(l.Env(), " "), "GOMEMLIMIT=512MiB") {
		t.Fatal("Env debe exportar GOMEMLIMIT")
	}
}

func TestInstallerRefusesUnverifiable(t *testing.T) {
	if _, err := InstallerPlan("0.50.0", "", Profile{Arch: "arm64"}); err == nil {
		t.Fatal("sin SHA-256 debe negarse")
	}
	if _, err := InstallerPlan("0.50.0", "abc", Profile{Arch: "x86_64"}); err == nil {
		t.Fatal("arquitectura no arm64 debe declararse, no forzarse")
	}
	plan, err := InstallerPlan("0.50.0", "abc123", Profile{Arch: "arm64"})
	if err != nil || len(plan) == 0 {
		t.Fatalf("plan valido esperado: %v", err)
	}
}

func TestSafetyGate(t *testing.T) {
	ok := Action{Kind: "cache", PreviewShown: true, ConfirmHash: "h", UndoReady: true}
	if pass, _ := SafetyGate(ok); !pass {
		t.Fatal("cache con vista previa, hash y reversa debe pasar")
	}
	bank := Action{Kind: "datos", PreviewShown: true, ConfirmHash: "h", UndoReady: true, TouchesBankOr2FA: true}
	if pass, _ := SafetyGate(bank); pass {
		t.Fatal("banco/2FA sin respaldo verificado debe bloquear")
	}
	noUndo := Action{Kind: "bloat", PreviewShown: true, ConfirmHash: "h"}
	if pass, _ := SafetyGate(noUndo); pass {
		t.Fatal("sin deshacer debe bloquear")
	}
}

func TestSkillNeverAutoApplies(t *testing.T) {
	s := SkillFromFailure("Reno7 disco 79%", "filita con documento", "cola idempotente", "documento responde o declara plazo")
	for _, want := range []string{"Caso que la origino", "Prueba de valores conocidos", "Nunca auto-aplicar"} {
		if !strings.Contains(s, want) {
			t.Fatalf("skill sin %q", want)
		}
	}
}

func TestSurvivalDeclaresMissingBoot(t *testing.T) {
	plan := strings.Join(SurvivalPlan(Profile{Brand: "xiaomi"}), "\n")
	if !strings.Contains(plan, "sin Termux:Boot") || !strings.Contains(plan, "sin Termux:API") {
		t.Fatal("lo que falta se declara, no se finge")
	}
	if strings.Contains(plan, "proot ni distro") == false {
		t.Fatal("el plan debe decir sin proot/Ubuntu")
	}
}

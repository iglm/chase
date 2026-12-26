package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runMasterByID(t *testing.T, id int, payload, root string) (string, error) {
	t.Helper()
	return runMaster(id, payload, root)
}

func TestMaster120Bugfix114RateLimitEventos(t *testing.T) {
	out, err := runMasterByID(t, 114, "limite=3, ventana=60, eventos=0,10,20,30", "")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if !strings.Contains(out, "máximo 4 eventos") || !strings.Contains(out, "LÍMITE SUPERADO") {
		t.Fatalf("se esperaba máximo 4 eventos y LÍMITE SUPERADO, obtuve: %s", out)
	}

	out2, err := runMasterByID(t, 114, "eventos=0,10,20,30, limite=4, ventana=60", "")
	if err != nil {
		t.Fatalf("error inesperado con eventos primero: %v", err)
	}
	if !strings.Contains(out2, "máximo 4 eventos") || !strings.Contains(out2, "dentro del límite") {
		t.Fatalf("se esperaba máximo 4 eventos dentro del límite, obtuve: %s", out2)
	}
}

func TestMaster120Bugfix40ChangelogGroups(t *testing.T) {
	out, err := runMasterByID(t, 40, "feat: nueva herramienta\nfix: corrige cálculo\ndocs: actualiza guía\nFEAT(core): mayúsculas\nraro: commit\nsin prefijo", "")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	for _, want := range []string{"### feat", "- nueva herramienta", "- mayúsculas", "### fix", "- corrige cálculo", "### docs", "- actualiza guía", "### otros", "- commit", "- sin prefijo"} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en salida:\n%s", want, out)
		}
	}
}

func TestMaster120Bugfix11EvaluadorReglasOR(t *testing.T) {
	out, err := runMasterByID(t, 11, "edad>=18 || saldo>100 | edad=15, saldo=300", "")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if !strings.Contains(out, "VERDADERO") {
		t.Fatalf("se esperaba VERDADERO para OR, obtuve: %s", out)
	}

	out2, err := runMasterByID(t, 11, "edad>=18 || saldo>100 | edad=15, saldo=50", "")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if !strings.Contains(out2, "FALSO") {
		t.Fatalf("se esperaba FALSO para OR, obtuve: %s", out2)
	}

	if _, err := runMasterByID(t, 11, "edad>=18 || saldo>100", ""); err == nil {
		t.Fatalf("se esperaba error cuando falta separador | variables")
	}
}

func TestMaster120Bugfix34GitStatusLeadingSpace(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"con espacio separador y M sin stage", "lector-git-estado-local:  M archivo.go\n?? nuevo.txt\nA  listo.go", "1 en stage, 1 modificados sin stage, 1 sin seguimiento"},
		{"sin espacio separador y M sin stage", "lector-git-estado-local: M archivo.go\n?? nuevo.txt\nA  listo.go", "1 en stage, 1 modificados sin stage, 1 sin seguimiento"},
		{"con espacio separador y staged M", "lector-git-estado-local: M  listo.go", "1 en stage, 0 modificados sin stage, 0 sin seguimiento"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, ok := TryMaster120(tc.input, "")
			if !ok || !strings.Contains(out, tc.want) {
				t.Fatalf("TryMaster120(%q): ok=%v, obtuve %q, esperaba %q", tc.input, ok, out, tc.want)
			}
			out2, ok2 := TryMasterCatalog120(tc.input, "")
			if !ok2 || !strings.Contains(out2, tc.want) {
				t.Fatalf("TryMasterCatalog120(%q): ok=%v, obtuve %q, esperaba %q", tc.input, ok2, out2, tc.want)
			}
		})
	}
}

func TestMaster120Bugfix43_93_108PanicRisks(t *testing.T) {
	if _, err := runMasterByID(t, 43, "sin_igual | tampoco", ""); err == nil {
		t.Fatalf("#43 debía devolver error sin '='")
	}
	if _, err := runMasterByID(t, 93, "dias=0 | museo | finca", ""); err == nil {
		t.Fatalf("#93 debía devolver error con dias=0")
	}
	if _, err := runMasterByID(t, 93, "dias=-2 | museo", ""); err == nil {
		t.Fatalf("#93 debía devolver error con dias=-2")
	}
	if _, err := runMasterByID(t, 93, "dias=999999 | museo", ""); err == nil {
		t.Fatalf("#93 debía devolver error con dias>365")
	}
	if _, err := runMasterByID(t, 108, "notas | pesos", ""); err == nil {
		t.Fatalf("#108 debía devolver error sin '='")
	}
	if _, err := runMasterByID(t, 108, "notas= | pesos=", ""); err == nil {
		t.Fatalf("#108 debía devolver error con listas vacías")
	}
}

func TestMaster120Bugfix79And117(t *testing.T) {
	out, err := runMasterByID(t, 79, "precio=100000, Descuentos=10%,20%", "")
	if err != nil {
		t.Fatalf("#79 error inesperado: %v", err)
	}
	if !strings.Contains(out, "precio final 72000") {
		t.Fatalf("#79 debía ignorar mayúsculas en Descuentos y dar 72000, obtuve: %s", out)
	}

	out117, err := runMasterByID(t, 117, `requeridos=userId,café | {"userId":1,"café":"a|b"}`, "")
	if err != nil {
		t.Fatalf("#117 error inesperado: %v", err)
	}
	if !strings.Contains(out117, "válida") {
		t.Fatalf("#117 debía aceptar | en JSON y respetar mayúsculas/tildes, obtuve: %s", out117)
	}
}

func TestMaster120Bugfix36EvalSymlinksAndMaxInputRunes(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secretFile := filepath.Join(outside, "secreto.md")
	if err := os.WriteFile(secretFile, []byte("secreto"), 0600); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(root, "escape.md")
	if err := os.Symlink(secretFile, linkPath); err != nil {
		t.Fatal(err)
	}
	okFile := filepath.Join(root, "ok.md")
	if err := os.WriteFile(okFile, []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}

	out, err := runMasterByID(t, 36, "[esc](escape.md) [abs](/etc/passwd) [ok](ok.md)", root)
	if err != nil {
		t.Fatalf("#36 error inesperado: %v", err)
	}
	if !strings.Contains(out, "symlink sale de la raíz") {
		t.Fatalf("#36 debía bloquear symlink que sale de la raíz, obtuve: %s", out)
	}
	if !strings.Contains(out, "[abs](/etc/passwd) — local PELIGROSO") {
		t.Fatalf("#36 debía bloquear ruta absoluta, obtuve: %s", out)
	}
	if !strings.Contains(out, "[ok](ok.md) — local existe") {
		t.Fatalf("#36 debía aceptar archivo local válido, obtuve: %s", out)
	}

	huge := "contador-silabas-fonetica: " + strings.Repeat("a", maxInputRunes+10)
	if _, ok := TryMaster120(huge, ""); ok {
		t.Fatalf("TryMaster120 debía rechazar entrada > maxInputRunes")
	}
}

func TestMaster120Bugfix47And64Bounds(t *testing.T) {
	if _, err := runMasterByID(t, 47, "bins=101 | 1,2,3", ""); err == nil {
		t.Fatalf("#47 debía rechazar bins > 100")
	}
	if _, err := runMasterByID(t, 47, "bins=0 | 1,2,3", ""); err == nil {
		t.Fatalf("#47 debía rechazar bins < 1")
	}
	if _, err := runMasterByID(t, 64, "inicio=2026-12-15, cada=7, veces=366", ""); err == nil {
		t.Fatalf("#64 debía rechazar veces > 365")
	}
	if _, err := runMasterByID(t, 64, "inicio=2026-12-15, cada=7, veces=0", ""); err == nil {
		t.Fatalf("#64 debía rechazar veces < 1")
	}
}

func TestMaster120BugfixDivisionByZero(t *testing.T) {
	// #42 returns clean output without NaN/Inf when ns[0] == 0
	out42, err := runMasterByID(t, 42, "0, 5, 10, 15", "")
	if err != nil {
		t.Fatalf("#42 error inesperado: %v", err)
	}
	if strings.Contains(out42, "—") || strings.Contains(strings.ToLower(out42), "inf") || strings.Contains(strings.ToLower(out42), "nan") {
		t.Fatalf("#42 no debía dividir por cero: %s", out42)
	}
	if !strings.Contains(out42, "no aplica") {
		t.Fatalf("#42 debía indicar 'no aplica' cuando inicio es 0: %s", out42)
	}

	errCases := []struct {
		id      int
		payload string
	}{
		{20, "prior=0, sensibilidad=0.9, especificidad=1"},
		{68, "inicio=2026-12-15 08:00, horas=0"},
		{68, "inicio=2026-12-15 08:00, horas=-5"},
		{71, "monto=1000, tasa=1%, meses=0"},
		{76, "costo=1000, residual=100, vida=0"},
		{80, "inicial=0, final=100, anos=2"},
		{80, "inicial=100, final=200, anos=0"},
		{81, "distancia=0, tiempo=30"},
		{81, "distancia=10, tiempo=0"},
		{87, "peso=70, altura=0"},
		{91, "distancia=100, velocidad=0"},
		{96, "dias=0, personas=2, transporte=100"},
		{96, "dias=2, personas=0, transporte=100"},
		{98, "capacidad=0, pasajeros=2, carga=100"},
		{99, "A:300,0"},
		{102, "dias=7, estabilidad=0"},
	}
	for _, tc := range errCases {
		out, err := runMasterByID(t, tc.id, tc.payload, "")
		if err == nil {
			t.Fatalf("#%d con %q debía devolver error, obtuve salida: %s", tc.id, tc.payload, out)
		}
	}
}

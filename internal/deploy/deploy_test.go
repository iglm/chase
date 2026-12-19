package deploy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeRunner struct {
	healthFails int
	steps       []string
}

func (f *fakeRunner) Step(name string) error { f.steps = append(f.steps, name); return nil }
func (f *fakeRunner) Health(s Service) error {
	if f.healthFails > 0 {
		f.healthFails--
		return errors.New("health 500")
	}
	return nil
}

// Test site first, never production: deploy the test service, then
// break it on purpose and measure rollback + alert.
func TestDeployTestSiteAndRollback(t *testing.T) {
	svc, ok := Find("sitio-prueba")
	if !ok {
		t.Fatal("sitio de prueba fuera del catálogo")
	}
	if preview := Preview(svc, "v1"); !strings.Contains(preview, "Vista previa") || !strings.Contains(preview, "prueba.lucasmateo.cloud") {
		t.Fatalf("vista previa incompleta:\n%s", preview)
	}
	if cfg := HTTPSConfig(svc); !strings.Contains(cfg, "reverse_proxy 127.0.0.1:18080") {
		t.Fatalf("HTTPS debe apuntar a localhost: %s", cfg)
	}
	dir := t.TempDir()
	audit := &AuditLog{Path: filepath.Join(dir, "audit.jsonl")}
	var alerts []string
	alerter := NewAlerter(time.Hour, func(m string) { alerts = append(alerts, m) })

	good := Deploy(svc, "v1", &fakeRunner{}, audit, alerter)
	if !good.OK || good.RolledBack {
		t.Fatalf("despliegue sano falló: %+v", good)
	}
	// Break the test site on purpose: health fails once, rollback
	// must restore and prove health, alert exactly once.
	broken := Deploy(svc, "v2-rota", &fakeRunner{healthFails: 1}, audit, alerter)
	if broken.OK || !broken.RolledBack {
		t.Fatalf("vuelta atrás no ocurrió: %+v", broken)
	}
	if len(alerts) != 1 || !strings.Contains(alerts[0], "sitio-prueba") {
		t.Fatalf("alerta esperada una vez: %v", alerts)
	}
	// Same alert again inside the quiet window: muted, no spam.
	alerter.Send(alerts[0])
	if len(alerts) != 1 || alerter.Muted != 1 {
		t.Fatalf("spam no contenido: alerts=%v muted=%d", alerts, alerter.Muted)
	}
	if audit.Entries() != 2 {
		t.Fatalf("auditoría debió registrar 2 despliegues, tiene %d", audit.Entries())
	}
	t.Logf("sano %dms, roto %dms con vuelta atrás y 1 alerta", good.DurationMS, broken.DurationMS)
}

func TestSecretsNeverShownAndBackupRestore(t *testing.T) {
	dir := t.TempDir()
	sec := Secrets{Path: filepath.Join(dir, "secrets.env")}
	if err := sec.Set("TOKEN_PRUEBA", "valor-que-nunca-se-muestra"); err != nil {
		t.Fatal(err)
	}
	names := sec.Names()
	if len(names) != 1 || names[0] != "TOKEN_PRUEBA" || strings.Contains(strings.Join(names, ","), "valor") {
		t.Fatalf("nombres sin valores esperado: %v", names)
	}
	if info, _ := os.Stat(sec.Path); info.Mode().Perm() != 0600 {
		t.Fatalf("secretos deben ser 0600, son %v", info.Mode().Perm())
	}
	src := filepath.Join(dir, "datos")
	os.MkdirAll(filepath.Join(src, "sub"), 0700)
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("hola"), 0600)
	os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("mundo"), 0600)
	if _, err := Backup(src, filepath.Join(dir, "copia")); err != nil {
		t.Fatal(err)
	}
	if err := RestoreTest(filepath.Join(dir, "copia"), filepath.Join(dir, "restaurado")); err != nil {
		t.Fatalf("prueba de restauración falló: %v", err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "restaurado", "sub", "b.txt"))
	if string(got) != "mundo" {
		t.Fatalf("restaurado incorrecto: %q", got)
	}
	if len(Catalog()) > 8 {
		t.Fatal("catálogo debe seguir pequeño y curado")
	}
}

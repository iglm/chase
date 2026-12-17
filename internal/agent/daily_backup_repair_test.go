package agent

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// M-04: backup excludes credentials/sessions/symlinks, redacts
// secrets, is 0600, carries a manifest and verifies.
func TestBackupZipExcludesSecretsAndVerifies(t *testing.T) {
	cerebro := t.TempDir()
	state := t.TempDir()
	write := func(dir, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(cerebro, "MEMORY.md", "El lote principal es el de arriba.\n\nLa clave del wifi es campo2026 en la oficina.\n")
	write(cerebro, ".env.local", "TOKEN=supersecreto123\n")
	write(cerebro, "credenciales.json", "{}\n")
	outside := filepath.Join(t.TempDir(), "fuera.md")
	if err := os.WriteFile(outside, []byte("fuera del cerebro\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Symlink(outside, filepath.Join(cerebro, "enlace.md"))
	write(state, "notes.json", `{"notas":[]}`)
	write(state, "sessions.json", `{"secreto":"sesion"}`)
	write(state, "agenda.json", `{"eventos":[]}`)

	a := &Agent{Cerebro: cerebro, LedgerPath: filepath.Join(state, "ledger.json")}
	path, err := a.backupZip()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos del zip = %o, quiero 600", info.Mode().Perm())
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	names := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		names[f.Name] = string(data)
	}
	for _, banned := range []string{"cerebro/.env.local", "cerebro/credenciales.json", "cerebro/enlace.md", "estado/sesiones.json", "sesiones.json"} {
		if _, ok := names[banned]; ok {
			t.Fatalf("entrada prohibida en la copia: %s", banned)
		}
	}
	if _, ok := names["MANIFIESTO.json"]; !ok {
		t.Fatal("sin manifiesto")
	}
	if _, ok := names["estado/agenda.json"]; !ok {
		t.Fatalf("agenda no entró: %v", names)
	}
	for name, content := range names {
		if strings.Contains(content, "campo2026") || strings.Contains(content, "supersecreto123") {
			t.Fatalf("secreto sin redactar en %s", name)
		}
	}
}

// M-04: a missing cerebro is a visible error, never "Copia lista".
func TestBackupZipMissingCerebroErrors(t *testing.T) {
	a := &Agent{Cerebro: filepath.Join(t.TempDir(), "no-existe"), LedgerPath: filepath.Join(t.TempDir(), "ledger.json")}
	if _, err := a.backupZip(); err == nil {
		t.Fatal("cerebro ausente no dio error")
	}
}

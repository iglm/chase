package localhands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditoriaRunSinSecretosNiInterpretes(t *testing.T) {
	home := t.TempDir()
	h := &Hands{Roots: []string{home}, Home: home}
	t.Setenv("CHASE_API_KEY", "secreto-de-prueba-no-debe-salir")
	for _, cmd := range []string{"printenv", "python -c x", "node -e x", "cat /etc/passwd"} {
		if out, err := h.Run(cmd, ""); err == nil {
			t.Errorf("Run(%q) = %q, want rechazo", cmd, out)
		} else if strings.Contains(out, "secreto-de-prueba") {
			t.Errorf("Run(%q) filtro secreto", cmd)
		}
	}
}

func TestAuditoriaSymlinkAncestroYSearch(t *testing.T) {
	home := t.TempDir()
	outside := t.TempDir()
	_ = os.WriteFile(filepath.Join(outside, "secreto.txt"), []byte("clave-unica-123"), 0o600)
	if err := os.Symlink(outside, filepath.Join(home, "enlace")); err != nil {
		t.Skip("sin symlinks en este sistema")
	}
	h := &Hands{Roots: []string{home}, Home: home}
	if _, err := h.Write("enlace/nueva/nota.txt", "x"); err == nil {
		t.Error("Write por ancestro symlink fuera de raices debio fallar")
	}
	if _, err := os.Stat(filepath.Join(outside, "nueva", "nota.txt")); err == nil {
		t.Error("se escribio fuera de las raices autorizadas")
	}
	out, err := h.Search("inicio", "clave-unica-123")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "secreto.txt") {
		t.Errorf("Search siguio symlink a secreto: %q", out)
	}
}

func TestAuditoriaPapeleraUnicaYNoSobrescribe(t *testing.T) {
	home := t.TempDir()
	h := &Hands{Roots: []string{home}, Home: home}
	for _, dir := range []string{"a", "b"} {
		_ = os.MkdirAll(filepath.Join(home, dir), 0o755)
		_ = os.WriteFile(filepath.Join(home, dir, "nota.txt"), []byte(dir), 0o644)
		if _, err := h.Trash(dir + "/nota.txt"); err != nil {
			t.Fatal(err)
		}
	}
	found := 0
	_ = filepath.WalkDir(filepath.Join(home, ".chase-trash"), func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found++
		}
		return nil
	})
	if found != 2 {
		t.Errorf("papelera conserva %d archivos, want 2", found)
	}
	_ = os.WriteFile(filepath.Join(home, "x.txt"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(home, "y.txt"), []byte("y"), 0o644)
	if _, err := h.Copy("x.txt", "y.txt"); err == nil {
		t.Error("Copy sobrescribio destino en silencio")
	}
	if _, err := h.Open("programa.exe"); err == nil {
		t.Error("Open ejecuto/acepto .exe")
	}
}

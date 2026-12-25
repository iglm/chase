package localhands

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Allowlist deny-by-default: go/make/docker/npm y demás
// builders/gestores/contenedores negados por diseño, ni siquiera
// si el entorno intenta permitirlos; lo no listado tampoco corre.
func TestSeguridadAllowlistRun(t *testing.T) {
	h := testHands(t)
	t.Setenv("CHASE_LOCAL_EXEC_ALLOW", "go,make,docker,npm,printf")
	for _, cmd := range []string{
		"go version", "go run .", "make", "make test", "docker ps",
		"docker run alpine", "npm install", "npx cowsay hola",
		"yarn install", "pnpm install", "pip install x", "cargo build",
		"python -c x", "node -e x", "htop", "ls", "curl https://example.com",
		"git push", "git clone https://example.com/x", "git -c core.pager=evil status",
		"git log --output=/tmp/x", "git branch -D main", "git config user.name x",
		"date 2026-01-01", "whoami extra",
	} {
		if out, err := h.Run(cmd, ""); err == nil {
			t.Errorf("Run(%q) = %q, want rechazo", cmd, out)
		}
	}
	// Permitidos de lectura sí corren.
	out, err := h.Run("echo hola", "")
	if err != nil || !strings.Contains(out, "hola") {
		t.Fatalf("echo permitido: %v %q", err, out)
	}
	out, err = h.Run("git status", "")
	if err != nil || !strings.Contains(out, "git status") {
		t.Fatalf("git status permitido: %v %q", err, out)
	}
	// La extensión del dueño sí habilita lo no prohibido.
	if out, err := h.Run("printf hola", ""); err != nil || !strings.Contains(out, "hola") {
		t.Fatalf("printf por CHASE_LOCAL_EXEC_ALLOW: %v %q", err, out)
	}
	if out, err := h.Run("whoami", ""); err != nil || out == "" {
		t.Fatalf("whoami permitido: %v %q", err, out)
	}
}

func TestSeguridadRutasYSymlinkRelativo(t *testing.T) {
	h := testHands(t)
	for _, p := range []string{
		"my_credentials.txt",
		".docker/config.json",
		".pgpass",
		"Login Data",
		"key4.db",
	} {
		if !sensitive(p) {
			t.Errorf("sensitive(%q) = false, want true", p)
		}
	}
	script := filepath.Join(h.Roots[0], "prueba.py")
	if err := os.WriteFile(script, []byte("print(1)"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Open(script); err == nil {
		t.Fatal("Open debió bloquear script .py")
	}
	if runtime.GOOS != "windows" {
		outside := filepath.Join(t.TempDir(), "secreto.txt")
		if err := os.WriteFile(outside, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(h.Roots[0], "escape")
		if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
		if _, err := h.Run("echo escape", ""); err == nil {
			t.Fatal("Run debió rechazar symlink relativo fuera de roots")
		}
	}
}


package localhands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testHands(t *testing.T) *Hands {
	t.Helper()
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "Downloads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "Downloads", "notas.txt"), []byte("hola finca"), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Hands{Roots: []string{home}, Home: home}
}

func TestListReadSearch(t *testing.T) {
	h := testHands(t)
	out, err := h.List("Descargas")
	if err != nil || !strings.Contains(out, "notas.txt") {
		t.Fatalf("list: %v %q", err, out)
	}
	out, err = h.Read("Downloads/notas.txt")
	if err != nil || !strings.Contains(out, "hola finca") {
		t.Fatalf("read: %v %q", err, out)
	}
	out, err = h.Search("Descargas", "finca")
	if err != nil || !strings.Contains(out, "notas.txt") {
		t.Fatalf("search: %v %q", err, out)
	}
}

func TestOutsideAndSensitiveRefused(t *testing.T) {
	h := testHands(t)
	if _, err := h.Read("../fuera.txt"); err == nil {
		t.Fatal("outside root must refuse")
	}
	if _, err := h.Read(".ssh/id_rsa"); err == nil {
		t.Fatal("sensitive must refuse")
	}
	if _, err := h.Write("chase.env", "x"); err == nil {
		t.Fatal("env write must refuse")
	}
}

func TestWriteBackupTrash(t *testing.T) {
	h := testHands(t)
	if _, err := h.Write("Downloads/nuevo.txt", "uno"); err != nil {
		t.Fatal(err)
	}
	out, err := h.Write("Downloads/nuevo.txt", "dos")
	if err != nil || !strings.Contains(out, "respaldo") {
		t.Fatalf("overwrite backup: %v %q", err, out)
	}
	out, err = h.Trash("Downloads/nuevo.txt")
	if err != nil || !strings.Contains(out, ".chase-trash") {
		t.Fatalf("trash: %v %q", err, out)
	}
	if _, err := os.Stat(filepath.Join(h.Home, "Downloads", "nuevo.txt")); !os.IsNotExist(err) {
		t.Fatal("trashed file must leave origin")
	}
}

func TestRunNoShell(t *testing.T) {
	h := testHands(t)
	if _, err := h.Run("git status | cat", ""); err == nil {
		t.Fatal("pipe must refuse")
	}
	if _, err := h.Run("rm -rf x", ""); err == nil {
		t.Fatal("rm must refuse")
	}
	if _, err := h.Run("go version", ""); err == nil {
		t.Fatal("go está prohibido por diseño (builder) y debió rechazarse")
	}
	out, err := h.Run("echo hola", "")
	if err != nil || !strings.Contains(out, "hola") {
		t.Fatalf("run permitido: %v %q", err, out)
	}
}

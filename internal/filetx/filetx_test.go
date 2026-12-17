package filetx

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyAndUndoByteExact(t *testing.T) {
	root := t.TempDir()
	trash := t.TempDir()
	orig := filepath.Join(root, "informe.txt")
	borrar := filepath.Join(root, "viejo.txt")
	os.WriteFile(orig, []byte("original"), 0o600)
	os.WriteFile(borrar, []byte("a la papelera"), 0o600)

	tx, err := New(root, trash, "tx1")
	if err != nil {
		t.Fatal(err)
	}
	tx.Add(Op{Kind: OpWrite, Path: orig, Content: []byte("modificado")})
	tx.Add(Op{Kind: OpWrite, Path: filepath.Join(root, "nuevo.txt"), Content: []byte("nuevo")})
	tx.Add(Op{Kind: OpDelete, Path: borrar})
	tx.Add(Op{Kind: OpMove, Path: filepath.Join(root, "nuevo.txt"), To: filepath.Join(root, "movido.txt")})
	preview, err := tx.Preview()
	if err != nil || len(preview) != 4 {
		t.Fatalf("preview: %v %v", preview, err)
	}
	if data, _ := os.ReadFile(orig); string(data) != "original" {
		t.Fatal("Preview no debe tocar archivos")
	}
	if err := tx.Apply(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(orig); string(data) != "modificado" {
		t.Fatal("Apply no escribió")
	}
	if _, err := os.Stat(borrar); !os.IsNotExist(err) {
		t.Fatal("borrado debió salir de la raíz (a papelera)")
	}
	if err := Undo(trash, "tx1"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(orig); string(data) != "original" {
		t.Fatalf("Undo no restauró byte a byte: %q", data)
	}
	if data, _ := os.ReadFile(borrar); string(data) != "a la papelera" {
		t.Fatalf("Undo no recuperó el borrado: %q", data)
	}
	if _, err := os.Stat(filepath.Join(root, "movido.txt")); !os.IsNotExist(err) {
		t.Fatal("Undo debió retirar lo movido/creado")
	}
}

func TestEscapeAndSymlinkRejected(t *testing.T) {
	root := t.TempDir()
	tx, _ := New(root, t.TempDir(), "tx2")
	tx.Add(Op{Kind: OpWrite, Path: filepath.Join(root, "..", "fuera.txt"), Content: []byte("x")})
	if _, err := tx.Preview(); err == nil {
		t.Fatal("escapar de la raíz debe rechazarse")
	}
	outside := filepath.Join(t.TempDir(), "secreto.txt")
	os.WriteFile(outside, []byte("s"), 0o600)
	link := filepath.Join(root, "enlace.txt")
	if err := os.Symlink(outside, link); err == nil {
		tx2, _ := New(root, t.TempDir(), "tx3")
		tx2.Add(Op{Kind: OpWrite, Path: link, Content: []byte("pwn")})
		if err := tx2.Apply(); err == nil {
			t.Fatal("escribir a través de symlink debe rechazarse")
		}
		if data, _ := os.ReadFile(outside); string(data) != "s" {
			t.Fatal("el destino del symlink fue modificado")
		}
	}
}

func makeZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.zip")
	f, _ := os.Create(path)
	w := zip.NewWriter(f)
	for name, content := range entries {
		fw, _ := w.Create(name)
		fw.Write([]byte(content))
	}
	w.Close()
	f.Close()
	return path
}

func TestExtractZipSafeAndSlip(t *testing.T) {
	dest := t.TempDir()
	ok := makeZip(t, map[string]string{"lote/nota.txt": "hola"})
	written, err := ExtractZip(ok, dest, ZipLimits{})
	if err != nil || len(written) != 1 {
		t.Fatalf("extracción válida falló: %v %v", written, err)
	}
	evil := makeZip(t, map[string]string{"../fuera.txt": "pwn", "ok.txt": "ok"})
	dest2 := t.TempDir()
	if _, err := ExtractZip(evil, dest2, ZipLimits{}); err == nil {
		t.Fatal("zip-slip debe rechazarse")
	}
	if entries, _ := os.ReadDir(dest2); len(entries) != 0 {
		t.Fatal("zip rechazado no debe escribir nada")
	}
	// Bomba: mucho contenido repetido con límite total pequeño.
	bomb := makeZip(t, map[string]string{"grande.txt": strings.Repeat("A", 1<<20)})
	if _, err := ExtractZip(bomb, t.TempDir(), ZipLimits{MaxTotalBytes: 1024}); err == nil {
		t.Fatal("bomba de descompresión debe rechazarse por límite total")
	}
}

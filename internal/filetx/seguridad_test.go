package filetx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSeguridadIDValidado(t *testing.T) {
	for _, id := range []string{"", "../etc", "..", ".oculto", "a/b", `a\b`, "a..b", "/abs", "con espacio"} {
		if ValidID(id) {
			t.Errorf("id %q debió ser inválido", id)
		}
		if _, err := New(t.TempDir(), t.TempDir(), id); err == nil {
			t.Errorf("New aceptó id %q", id)
		}
		if err := Undo(t.TempDir(), id); err == nil {
			t.Errorf("Undo aceptó id %q", id)
		}
	}
	for _, id := range []string{"tx1", "tx-segura", "2026-12-17.1"} {
		if !ValidID(id) {
			t.Errorf("id %q debió ser válido", id)
		}
	}
}

// Manifiesto plantado: rutas fuera de la raíz registrada o backup
// fuera de la papelera se rechazan antes de tocar nada.
func TestSeguridadManifiestoConfinado(t *testing.T) {
	root := t.TempDir()
	trash := t.TempDir()
	fuera := t.TempDir()
	victima := filepath.Join(fuera, "victima.txt")
	if err := os.WriteFile(victima, []byte("intacto"), 0o600); err != nil {
		t.Fatal(err)
	}
	plantar := func(id string, m manifest) {
		dir := filepath.Join(trash, id)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(m)
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Path fuera de la raíz (borrar lo creado = Remove arbitrario).
	plantar("tx-mala1", manifest{ID: "tx-mala1", Root: root, Entries: []manifestEntry{
		{Kind: OpWrite, Path: victima, Existed: false},
	}})
	if err := Undo(trash, "tx-mala1"); err == nil {
		t.Fatal("manifiesto con Path fuera de raíz debió rechazarse")
	}
	// Backup fuera de la papelera (copia arbitraria sobre la raíz).
	plantar("tx-mala2", manifest{ID: "tx-mala2", Root: root, Entries: []manifestEntry{
		{Kind: OpWrite, Path: filepath.Join(root, "nota.txt"), Backup: victima,
			Existed: true, BeforeHash: "00"},
	}})
	if err := Undo(trash, "tx-mala2"); err == nil {
		t.Fatal("manifiesto con Backup fuera de papelera debió rechazarse")
	}
	// Sin raíz registrada no hay confinamiento que probar.
	plantar("tx-mala3", manifest{ID: "tx-mala3", Entries: []manifestEntry{
		{Kind: OpWrite, Path: victima, Existed: false},
	}})
	if err := Undo(trash, "tx-mala3"); err == nil {
		t.Fatal("manifiesto sin raíz debió rechazarse")
	}
	// ID del manifiesto distinto del pedido.
	plantar("tx-mala4", manifest{ID: "otra", Root: root})
	if err := Undo(trash, "tx-mala4"); err == nil {
		t.Fatal("manifiesto de otra transacción debió rechazarse")
	}
	if data, _ := os.ReadFile(victima); string(data) != "intacto" {
		t.Fatal("el manifiesto plantado tocó el archivo fuera de raíz")
	}
	// Papelera de la transacción como symlink hacia fuera.
	if err := os.Symlink(fuera, filepath.Join(trash, "tx-link")); err == nil {
		if err := Undo(trash, "tx-link"); err == nil {
			t.Fatal("papelera symlink debió rechazarse")
		}
	}
}

// Ancestro symlink con cola inexistente no escapa de la raíz, y
// mover sobre un destino existente no lo sobrescribe en silencio.
func TestSeguridadAncestroSymlinkYMover(t *testing.T) {
	root := t.TempDir()
	fuera := t.TempDir()
	if err := os.Symlink(fuera, filepath.Join(root, "enlace")); err != nil {
		t.Skip("sin symlinks en este sistema")
	}
	tx, err := New(root, t.TempDir(), "tx-ancestro")
	if err != nil {
		t.Fatal(err)
	}
	tx.Add(Op{Kind: OpWrite, Path: filepath.Join(root, "enlace", "nueva", "nota.txt"), Content: []byte("pwn")})
	if err := tx.Apply(); err == nil {
		t.Fatal("escribir por ancestro symlink fuera de raíz debió rechazarse")
	}
	if _, err := os.Stat(filepath.Join(fuera, "nueva", "nota.txt")); err == nil {
		t.Fatal("se escribió fuera de la raíz")
	}

	a := filepath.Join(root, "a.txt")
	b := filepath.Join(root, "b.txt")
	_ = os.WriteFile(a, []byte("a"), 0o600)
	_ = os.WriteFile(b, []byte("b"), 0o600)
	tx2, _ := New(root, t.TempDir(), "tx-mover")
	tx2.Add(Op{Kind: OpMove, Path: a, To: b})
	if err := tx2.Apply(); err == nil {
		t.Fatal("mover sobre destino existente debió rechazarse")
	}
	if data, _ := os.ReadFile(b); string(data) != "b" {
		t.Fatal("el destino fue sobrescrito")
	}
}

// Zip con symlink preexistente en el destino no escribe fuera.
func TestSeguridadZipSymlinkPreexistente(t *testing.T) {
	dest := t.TempDir()
	fuera := t.TempDir()
	if err := os.Symlink(fuera, filepath.Join(dest, "enlace")); err != nil {
		t.Skip("sin symlinks en este sistema")
	}
	z := makeZip(t, map[string]string{"enlace/evil.txt": "pwn"})
	if _, err := ExtractZip(z, dest, ZipLimits{}); err == nil {
		t.Fatal("extracción por symlink preexistente debió rechazarse")
	}
	if _, err := os.Stat(filepath.Join(fuera, "evil.txt")); err == nil {
		t.Fatal("el zip escribió fuera del destino")
	}
}

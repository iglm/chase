package registro

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONYRedaccion(t *testing.T) {
	var buf bytes.Buffer
	log := New(Config{Level: Info, JSON: true, Writer: &buf})
	log.Debug("no debe salir")
	log.Info("cosecha", "finca", "El Venado", "token", "secreto123", "kg", 1250)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("líneas: %v", lines)
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["msg"] != "cosecha" || rec["level"] != "INFO" || rec["token"] != "***" || rec["kg"] != float64(1250) {
		t.Fatalf("registro: %v", rec)
	}
	if strings.Contains(buf.String(), "secreto123") {
		t.Fatal("secreto filtrado")
	}
}

func TestNivelesYRotacion(t *testing.T) {
	for nombre, want := range map[string]int{"DEBUG": -4, "INFO": 0, "WARNING": 4, "ERROR": 8} {
		lvl, err := ParseLevel(nombre)
		if err != nil || int(lvl) != want {
			t.Errorf("%s: %v %v", nombre, lvl, err)
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "chase.log")
	w := &RotatingWriter{Path: path, MaxBytes: 100, Backups: 2}
	log := New(Config{Level: Info, JSON: true, Writer: w})
	for i := 0; i < 20; i++ {
		log.Info("mensaje de prueba número", "i", i)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatalf("sin respaldo rotado: %v", err)
	}
	data, _ := os.ReadFile(path)
	if len(data) == 0 {
		t.Fatal("log vacío tras rotación")
	}
}

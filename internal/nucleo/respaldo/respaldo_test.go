package respaldo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupRestauracionProbadaYHash(t *testing.T) {
	origen := t.TempDir()
	os.MkdirAll(filepath.Join(origen, "sub"), 0o755)
	os.WriteFile(filepath.Join(origen, "memoria.log"), []byte("datos"), 0o644)
	os.WriteFile(filepath.Join(origen, "sub", "nota.txt"), []byte("hola"), 0o644)
	ruta := filepath.Join(t.TempDir(), "respaldo.tar.gz")
	man, err := Crear(origen, ruta)
	if err != nil || len(man.Archivos) != 2 {
		t.Fatal(man, err)
	}
	n, err := ProbarRestauracion(ruta)
	if err != nil || n != 2 {
		t.Fatalf("prueba de restauración: %d %v", n, err)
	}
	destino := t.TempDir()
	if _, err := Restaurar(ruta, destino); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(destino, "sub", "nota.txt"))
	if string(raw) != "hola" {
		t.Fatal(string(raw))
	}
	// Corromper el archivo: la restauración probada debe fallar
	datos, _ := os.ReadFile(ruta)
	datos[len(datos)/2] ^= 0xFF
	os.WriteFile(ruta, datos, 0o644)
	if _, err := ProbarRestauracion(ruta); err == nil {
		t.Fatal("respaldo corrupto no detectado")
	}
}

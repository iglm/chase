package updater

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// La carpeta de instalación de solo lectura (ProtectSystem=strict,
// /opt/chase en el servidor) no debe matar la descarga: el temporal
// cae al temporal del sistema.
func TestCreateTempFallbackCarpetaInexistente(t *testing.T) {
	f, err := createTempFallback(filepath.Join(t.TempDir(), "no-existe", "sub"), ".chase-update-*")
	if err != nil {
		t.Fatalf("createTempFallback: %v", err)
	}
	name := f.Name()
	f.Close()
	defer os.Remove(name)
	if filepath.Dir(name) != os.TempDir() {
		t.Fatalf("temporal en %s, esperaba %s", name, os.TempDir())
	}
}

func TestIsReadOnlyErr(t *testing.T) {
	for _, s := range []string{
		"open /opt/chase/.chase-update-123: read-only file system",
		"permission denied",
		"Access is denied",
	} {
		if !isReadOnlyErr(errString(s)) {
			t.Errorf("isReadOnlyErr(%q)=false", s)
		}
	}
	if isReadOnlyErr(errString("connection reset")) {
		t.Error("error de red marcado como solo lectura")
	}
}

type errString string

func (e errString) Error() string { return string(e) }

// Apply contra destino en carpeta no escribible: descarga y verifica
// igual, deja el binario verificado preparado y explica el arreglo
// (ReadWritePaths) en vez del error crudo de temporal.
func TestApplyDestinoSoloLecturaPreparaVerificado(t *testing.T) {
	srv, _ := releaseServer(t, "v9.9.9", makeTarGz(t, []byte("binario-nuevo")), "")
	_ = srv
	dir := t.TempDir()
	target := filepath.Join(dir, binaryName())
	if err := os.WriteFile(target, []byte("viejo"), 0o755); err != nil {
		t.Fatal(err)
	}
	staging := t.TempDir()
	t.Setenv("CHASE_UPDATE_TARGET", target)
	t.Setenv("CHASE_UPDATE_STAGING_DIR", staging)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	if probe, perr := os.CreateTemp(dir, ".probe-*"); perr == nil {
		probe.Close()
		os.Remove(probe.Name())
		t.Skip("esta plataforma/usuario ignora el chmod 0555 (root o Windows)")
	}

	rel, _, err := func() (Release, bool, error) {
		t.Setenv("CHASE_UPDATE_API_URL", srv.URL+"/latest")
		return Check(context.Background())
	}()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	err = Apply(context.Background(), rel)
	if err == nil {
		t.Fatal("Apply debió fallar al reemplazar en carpeta de solo lectura")
	}
	for _, want := range []string{"solo lectura", "verificada por SHA-256", "ReadWritePaths="} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error sin %q: %v", want, err)
		}
	}
	staged := filepath.Join(staging, binaryName()+"-9.9.9")
	data, rerr := os.ReadFile(staged)
	if rerr != nil || string(data) != "binario-nuevo" {
		t.Fatalf("binario preparado %s: %q, %v", staged, data, rerr)
	}
	old, _ := os.ReadFile(target)
	if string(old) != "viejo" {
		t.Fatalf("el ejecutable actual cambió: %q", old)
	}
}

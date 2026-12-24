package localmodel

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEngineAssetPinned(t *testing.T) {
	for _, p := range []string{"linux/amd64", "linux/arm64", "darwin/arm64", "windows/amd64", "windows/arm64", "android/arm64"} {
		parts := strings.Split(p, "/")
		a, ok := EngineAssetFor(parts[0], parts[1])
		if !ok || a.Size <= 0 || len(a.SHA256) != 64 || !strings.Contains(a.File, EngineVersion) {
			t.Errorf("%s: asset invalido %+v ok=%v", p, a, ok)
		}
	}
	if _, ok := EngineAssetFor("darwin", "amd64"); ok {
		t.Error("darwin/amd64 no debe prometer motor sin asset verificado")
	}
}

func TestExtractZipGuard(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "motor.zip")
	f, _ := os.Create(archive)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("llama-b13361/llama-server.exe")
	w.Write([]byte("bin"))
	w2, _ := zw.Create("../fuera.txt")
	w2.Write([]byte("x"))
	zw.Close()
	f.Close()
	if err := extractArchive(archive, filepath.Join(dir, "out")); err == nil {
		t.Fatal("ruta insegura debio rechazarse")
	}
}

func TestExtractTarGzAndFind(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "motor.tar.gz")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := []byte("#!/bin/sh\n")
	tw.WriteHeader(&tar.Header{Name: "llama-b13361/llama-server", Mode: 0o755, Size: int64(len(body))})
	tw.Write(body)
	tw.Close()
	gz.Close()
	os.WriteFile(archive, buf.Bytes(), 0o644)
	out := filepath.Join(dir, "motor-"+EngineVersion)
	if err := extractArchive(archive, out); err != nil {
		t.Fatal(err)
	}
	if findEngineBinary(out, "linux") == "" {
		t.Fatal("no encontro llama-server extraido")
	}
}

func TestMaybeStartNoModelNoOp(t *testing.T) {
	t.Setenv("CHASE_LOCAL_MODEL_FILE", "")
	stop, err := MaybeStartFromEnv()
	if err != nil || stop != nil {
		t.Fatalf("sin modelo debe ser no-op: err=%v", err)
	}
	t.Setenv("CHASE_LOCAL_MODEL_FILE", "/no/existe.gguf")
	t.Setenv("CHASE_PROVIDER", "openrouter")
	stop, err = MaybeStartFromEnv()
	if err != nil || stop != nil {
		t.Fatalf("otro proveedor elegido se respeta: err=%v", err)
	}
}

// M-289 regression: relative model dir (as the Telegram service
// had it) must yield absolute engine/model paths, and StartEngine
// must not resolve the binary against its own folder.
func TestRelativePathsBecomeAbsolute(t *testing.T) {
	if got := EngineDir("modelos"); !filepath.IsAbs(got) {
		t.Fatalf("EngineDir relativo no se absolutizo: %s", got)
	}
	if _, err := StartEngine("modelos/motor-b13361/llama-b13361/llama-server", "modelos/x.gguf"); err == nil ||
		!strings.Contains(err.Error(), "no está en /") {
		t.Fatalf("StartEngine debio reportar ruta absoluta faltante, dio: %v", err)
	}
}

// B4 (M-398): el motor externo no hereda secretos del entorno.
func TestEntornoMotorListaBlanca(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "secreto-que-no-viaja")
	t.Setenv("CHASE_AGENT_API_TOKEN", "otro-secreto")
	t.Setenv("CUDA_VISIBLE_DEVICES", "0")
	env := entornoMotor("/opt/motor")
	joined := strings.Join(env, "\n")
	for _, prohibida := range []string{"OPENROUTER_API_KEY", "secreto-que-no-viaja", "CHASE_AGENT_API_TOKEN", "otro-secreto"} {
		if strings.Contains(joined, prohibida) {
			t.Fatalf("el entorno del motor filtró %q: %s", prohibida, joined)
		}
	}
	for _, esperada := range []string{"CUDA_VISIBLE_DEVICES=0", "LD_LIBRARY_PATH=/opt/motor", "DYLD_LIBRARY_PATH=/opt/motor"} {
		if !strings.Contains(joined, esperada) {
			t.Fatalf("falta %q en el entorno del motor: %s", esperada, joined)
		}
	}
}

package updater

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Regresión Lucas 2026-12-15 (Windows): /update moría con
// "rename chase.exe chase.exe.prev: Access is denied". Causas que
// cubren estas pruebas: .prev anterior existente/bloqueado (rename
// sobre destino existente en Windows) y .exe en uso que no se deja
// mover (debe quedar preparada y aplicarse al salir, no fracasar).

func winFixture(t *testing.T) (tmpName, target string) {
	t.Helper()
	dir := t.TempDir()
	target = filepath.Join(dir, "chase.exe")
	tmpName = filepath.Join(dir, ".chase-nuevo-test")
	if err := os.WriteFile(target, []byte("viejo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmpName, []byte("nuevo"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldDelay := renameRetryDelay
	renameRetryDelay = time.Millisecond
	t.Cleanup(func() { renameRetryDelay = oldDelay })
	return tmpName, target
}

func TestReplaceWindowsPrevExistenteBloqueado(t *testing.T) {
	tmpName, target := winFixture(t)
	if err := os.WriteFile(target+".prev", []byte("prev anterior"), 0o444); err != nil {
		t.Fatal(err)
	}
	// Simula Windows: rename sobre destino existente = Access denied,
	// y el .prev bloqueado no se deja borrar.
	oldRename, oldRemove := renameFile, removeFile
	renameFile = func(oldPath, newPath string) error {
		if _, err := os.Stat(newPath); err == nil {
			return errors.New("Access is denied")
		}
		return oldRename(oldPath, newPath)
	}
	removeFile = func(p string) error {
		if p == target+".prev" {
			return errors.New("Access is denied")
		}
		return oldRemove(p)
	}
	t.Cleanup(func() { renameFile, removeFile = oldRename, oldRemove })

	if err := replaceExecutableWindows(tmpName, target, true); err != nil {
		t.Fatalf("replaceExecutableWindows: %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "nuevo" {
		t.Errorf("target = %q, esperaba el binario nuevo", got)
	}
	// El respaldo del viejo existe: en .prev o apartado con nombre único.
	found := false
	entries, _ := os.ReadDir(filepath.Dir(target))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "chase.exe.prev") {
			if b, _ := os.ReadFile(filepath.Join(filepath.Dir(target), e.Name())); string(b) == "viejo" {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("no quedó respaldo del binario viejo; entradas: %v", entries)
	}
}

func TestReplaceWindowsExeEnUsoQuedaPreparada(t *testing.T) {
	tmpName, target := winFixture(t)
	oldRename, oldSpawn := renameFile, spawnStagedHelper
	renameFile = func(oldPath, newPath string) error {
		if oldPath == target {
			return errors.New("Access is denied")
		}
		return oldRename(oldPath, newPath)
	}
	var spawnedStaged, spawnedTarget string
	spawnStagedHelper = func(staged, tgt string, pid int) error {
		spawnedStaged, spawnedTarget = staged, tgt
		if pid != os.Getpid() {
			t.Errorf("pid del ayudante = %d, esperaba %d", pid, os.Getpid())
		}
		return nil
	}
	t.Cleanup(func() { renameFile, spawnStagedHelper = oldRename, oldSpawn })

	err := replaceExecutableWindows(tmpName, target, true)
	if !errors.Is(err, ErrStagedUpdate) {
		t.Fatalf("err = %v, esperaba ErrStagedUpdate", err)
	}
	if spawnedTarget != target || spawnedStaged != target+".new" {
		t.Errorf("ayudante lanzado con staged=%q target=%q", spawnedStaged, spawnedTarget)
	}
	staged, rerr := os.ReadFile(target + ".new")
	if rerr != nil || string(staged) != "nuevo" {
		t.Errorf("preparada = %q, %v; esperaba el binario nuevo", staged, rerr)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "viejo" {
		t.Errorf("target pisado antes de salir: %q", got)
	}
}

func TestApplyStagedUpdateReemplazaAlSalir(t *testing.T) {
	_, target := winFixture(t)
	staged := target + ".new"
	if err := os.WriteFile(staged, []byte("nuevo"), 0o755); err != nil {
		t.Fatal(err)
	}
	// PID imposible: el proceso anterior ya salió.
	if err := ApplyStagedUpdate(staged, target, 99999999); err != nil {
		t.Fatalf("ApplyStagedUpdate: %v", err)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "nuevo" {
		t.Errorf("target = %q, esperaba el binario nuevo", got)
	}
	prev, err := os.ReadFile(target + ".prev")
	if err != nil || string(prev) != "viejo" {
		t.Errorf(".prev = %q, %v; esperaba el binario viejo", prev, err)
	}
}

func TestApplyStagedUpdateRechazaRutasAjenas(t *testing.T) {
	dir := t.TempDir()
	if err := ApplyStagedUpdate(filepath.Join(dir, "otro.exe"), filepath.Join(dir, "chase.exe"), 123); err == nil {
		t.Error("aceptó un staged que no es chase.exe.new")
	}
}

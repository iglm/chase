package updater

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// En Unix, backupPrev debe conservar 0755: retryRename no debe
// degradar el respaldo a 0666 (world-writable y sin +x).
func TestBackupPrevPreservaPermisosUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("prueba específica de permisos POSIX")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "chase")
	if err := os.WriteFile(target, []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := backupPrev(target); err != nil {
		t.Fatalf("backupPrev: %v", err)
	}
	info, err := os.Stat(target + ".prev")
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o755 {
		t.Fatalf("permisos de chase.prev = %04o, esperaba 0755", mode)
	}
}

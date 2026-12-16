package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMobileAndLock(t *testing.T) {
	got := FormatForDisplay("Resultado: 42\n• Fórmula: x+y\n• Advertencia: ninguna", DisplayMobile)
	if got != "Resultado: 42\n• Advertencia: ninguna" {
		t.Fatalf("%q", got)
	}
	lock := filepath.Join(t.TempDir(), "x.lock")
	release, err := AcquireTimedFileLock(lock, time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireTimedFileLock(lock, time.Hour, 50*time.Millisecond); err == nil {
		t.Fatal("debió esperar/fallar")
	}
	release()
	// Stale lock is reclaimed.
	_ = os.WriteFile(lock, []byte("pid=999"), 0600)
	old := time.Now().Add(-time.Hour)
	_ = os.Chtimes(lock, old, old)
	release, err = AcquireTimedFileLock(lock, time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	release()
}

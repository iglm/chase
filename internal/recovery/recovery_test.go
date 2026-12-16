package recovery

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestResumeOrderAndInstanceHandoff(t *testing.T) {
	root := t.TempDir()
	l := Layout{Root: root, Instance: "muse-1"}
	write(t, l.LetterPath(), "carta")
	write(t, filepath.Join(root, "handoff_latest.md"), "relevo común")
	write(t, l.memoryIndexPath(), "índice")
	// SOUL.md missing on purpose: reported, not silently skipped.
	docs, missing, err := l.ReadResume()
	if err != nil || len(docs) != 3 || len(missing) != 1 ||
		!strings.HasSuffix(missing[0], "SOUL.md") {
		t.Fatalf("resume: docs=%d missing=%v err=%v", len(docs), missing, err)
	}
	if docs[0].Content != "carta" || docs[0].SHA256 != HashBytes([]byte("carta")) {
		t.Fatalf("carta primero con hash: %+v", docs[0])
	}
	if docs[1].Content != "relevo común" {
		t.Fatalf("sin relevo de instancia manda el común: %+v", docs[1])
	}
	// Writing the instance handoff makes it the preferred relevo,
	// without touching the common one.
	path, err := l.WriteHandoff("relevo muse-1")
	if err != nil || !strings.Contains(path, filepath.Join("instances", "muse-1")) {
		t.Fatalf("write handoff: %s %v", path, err)
	}
	docs, _, _ = l.ReadResume()
	if docs[1].Content != "relevo muse-1" {
		t.Fatalf("relevo de instancia manda: %+v", docs[1])
	}
	common, _ := os.ReadFile(filepath.Join(root, "handoff_latest.md"))
	if string(common) != "relevo común" {
		t.Fatal("el relevo común no debió tocarse")
	}
	// Path traversal in the instance name is rejected.
	bad := Layout{Root: root, Instance: "../fuera"}
	if _, err := bad.WriteHandoff("x"); !errors.Is(err, ErrBadInstance) {
		t.Fatalf("instancia con traversal: %v", err)
	}
}

func TestWriteLetterOnlyOnHashChange(t *testing.T) {
	l := Layout{Root: t.TempDir(), Instance: "muse-1"}
	changed, err := l.WriteLetter("carta v1")
	if err != nil || !changed {
		t.Fatalf("primera carta: changed=%v err=%v", changed, err)
	}
	info1, _ := os.Stat(l.LetterPath())
	changed, err = l.WriteLetter("carta v1")
	if err != nil || changed {
		t.Fatalf("mismo hash no reescribe: changed=%v err=%v", changed, err)
	}
	info2, _ := os.Stat(l.LetterPath())
	if !info1.ModTime().Equal(info2.ModTime()) {
		t.Fatal("mtime cambió sin cambio de contenido")
	}
	changed, _ = l.WriteLetter("carta v2")
	if !changed {
		t.Fatal("contenido nuevo sí escribe")
	}
}

func TestImmutableBackupSuffixManifestAndTamper(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 12, 15, 20, 0, 0, 0, time.UTC)
	l := Layout{Root: root, Instance: "muse-1", Now: func() time.Time { return now }}
	letter := l.LetterPath()
	write(t, letter, "carta")
	write(t, filepath.Join(root, "topics", "nota.md"), "nota")

	dir1, err := l.Backup([]string{letter, filepath.Join(root, "topics", "nota.md")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(dir1, "2026-12-15-multi-instancia-muse-1") {
		t.Fatalf("nombre de respaldo: %s", dir1)
	}
	manifest, err := VerifyBackup(dir1)
	if err != nil || len(manifest.Files) != 2 {
		t.Fatalf("manifest: %+v %v", manifest, err)
	}
	// Files are read-only.
	info, _ := os.Stat(filepath.Join(dir1, "letter_to_future.md"))
	if info.Mode().Perm() != 0o444 {
		t.Fatalf("respaldo debe ser solo lectura: %v", info.Mode())
	}
	// A second backup the same day gets a suffix; the first is intact.
	write(t, letter, "carta cambiada")
	dir2, err := l.Backup([]string{letter})
	if err != nil || dir2 == dir1 || !strings.HasSuffix(dir2, "-2") {
		t.Fatalf("sufijo incremental: %s %v", dir2, err)
	}
	orig, _ := os.ReadFile(filepath.Join(dir1, "letter_to_future.md"))
	if string(orig) != "carta" {
		t.Fatal("el primer respaldo fue pisado")
	}
	// Tampering (after chmod, as only an owner could) breaks verify.
	victim := filepath.Join(dir1, "topics", "nota.md")
	_ = os.Chmod(victim, 0o644)
	write(t, victim, "alterada")
	if _, err := VerifyBackup(dir1); !errors.Is(err, ErrManifestBroken) {
		t.Fatalf("respaldo alterado debe fallar: %v", err)
	}
	names, err := l.ListBackups()
	if err != nil || len(names) != 2 {
		t.Fatalf("list backups: %v %v", names, err)
	}
}

func TestLockExcludesTimesOutAndReleasesOnlyOwn(t *testing.T) {
	l := Layout{Root: t.TempDir(), Instance: "muse-1"}
	held, err := l.AcquireLock(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	other := Layout{Root: l.Root, Instance: "muse-6"}
	if _, err := other.AcquireLock(50 * time.Millisecond); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("segundo lock debe ceder con timeout: %v", err)
	}
	if err := held.Release(); err != nil {
		t.Fatal(err)
	}
	second, err := other.AcquireLock(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	// Releasing the old (already released) lock must not delete the new one.
	if err := held.Release(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(l.LockPath()); err != nil {
		t.Fatal("release ajeno borró el lock vigente")
	}
	if err := second.Release(); err != nil {
		t.Fatal(err)
	}
	if err := l.WithLock(time.Second, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestRetentionCandidatesPolicy(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	names := []string{
		"2026-12-14", // ayer: diario, se queda
		"2026-12-01", // hace 14 días: diario, se queda
		"2026-11-25", // semanal: una por semana
		"2026-11-24", // misma semana ISO que la anterior: candidata
		"2025-01-10", // más de un año: candidata
		"no-es-fecha",
	}
	candidates := RetentionCandidates(names, now)
	joined := strings.Join(candidates, ",")
	if !strings.Contains(joined, "2026-11-24") || !strings.Contains(joined, "2025-01-10") {
		t.Fatalf("candidatas esperadas: %v", candidates)
	}
	if strings.Contains(joined, "2026-12-14") || strings.Contains(joined, "2026-11-25") {
		t.Fatalf("no debió marcar las que se quedan: %v", candidates)
	}
}

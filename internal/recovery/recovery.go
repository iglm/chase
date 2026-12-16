// Package recovery is Chase's continuity kit: the letter to the
// future, the per-instance handoff (relevo), immutable dated backups
// with a SHA-256 manifest, and the single sync lock that keeps
// concurrent instances from stepping on each other. Stdlib only.
//
// Layout under Root (typically ~/memory):
//
//	letter_to_future.md                  carta común
//	handoff_latest.md                    relevo común
//	instances/<instance>/handoff_latest.md  relevo aislado
//	MEMORY.md, SOUL.md                   índice y alma (lectura)
//	backup/YYYY-MM-DD[-N]/               respaldo inmutable + manifest.json
//	.cerebros-sync.lock                  lock único de sincronización
package recovery

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrLockTimeout    = errors.New("recovery: lock timeout (cede y reintenta)")
	ErrBackupExists   = errors.New("recovery: backup already exists, never overwritten")
	ErrManifestBroken = errors.New("recovery: backup manifest does not verify")
	ErrBadInstance    = errors.New("recovery: invalid instance name")
)

// Lock timing mirrors the house sync policy: interactive sessions may
// wait, cron yields quickly instead of piling onto an interactive run.
const (
	InteractiveLockTimeout = 180 * time.Second
	CronLockTimeout        = 30 * time.Second
	lockStaleAfter         = 10 * time.Minute
)

// Layout locates the continuity files for one instance.
type Layout struct {
	Root     string // e.g. ~/memory
	Instance string // e.g. muse-1; empty means the common handoff
	// MemoryIndex and Soul default to Root/MEMORY.md and Root/SOUL.md;
	// set them when they live elsewhere (e.g. ~/MEMORY.md, ~/SOUL.md).
	MemoryIndex string
	Soul        string
	Now         func() time.Time
}

func (l Layout) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func validInstance(name string) bool {
	if name == "" {
		return true
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' || r == '-' || r == '_'
		if !ok {
			return false
		}
	}
	return true
}

// LetterPath is the common letter to the future.
func (l Layout) LetterPath() string { return filepath.Join(l.Root, "letter_to_future.md") }

// HandoffPath prefers the instance's isolated handoff when it exists,
// falling back to the common one.
func (l Layout) HandoffPath() string {
	if l.Instance != "" {
		p := filepath.Join(l.Root, "instances", l.Instance, "handoff_latest.md")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(l.Root, "handoff_latest.md")
}

// instanceHandoffPath is where this instance writes its own handoff.
func (l Layout) instanceHandoffPath() (string, error) {
	if !validInstance(l.Instance) {
		return "", fmt.Errorf("%w: %q", ErrBadInstance, l.Instance)
	}
	if l.Instance == "" {
		return filepath.Join(l.Root, "handoff_latest.md"), nil
	}
	return filepath.Join(l.Root, "instances", l.Instance, "handoff_latest.md"), nil
}

func (l Layout) memoryIndexPath() string {
	if l.MemoryIndex != "" {
		return l.MemoryIndex
	}
	return filepath.Join(l.Root, "MEMORY.md")
}

func (l Layout) soulPath() string {
	if l.Soul != "" {
		return l.Soul
	}
	return filepath.Join(l.Root, "SOUL.md")
}

// ResumeOrder is the mandatory reading order after a restart or
// context compaction: carta, relevo, índice de memoria, alma.
func (l Layout) ResumeOrder() []string {
	return []string{l.LetterPath(), l.HandoffPath(), l.memoryIndexPath(), l.soulPath()}
}

// Doc is one continuity document read from disk, hash included so a
// later claim about its contents can be checked.
type Doc struct {
	Path    string
	Content string
	SHA256  string
}

// ReadResume reads the resume documents in order. Missing files are
// reported by name in missing (never silently skipped); present ones
// are returned in order with their hashes.
func (l Layout) ReadResume() (docs []Doc, missing []string, err error) {
	for _, path := range l.ResumeOrder() {
		data, rerr := os.ReadFile(path)
		if errors.Is(rerr, os.ErrNotExist) {
			missing = append(missing, path)
			continue
		}
		if rerr != nil {
			return docs, missing, rerr
		}
		docs = append(docs, Doc{Path: path, Content: string(data),
			SHA256: HashBytes(data)})
	}
	return docs, missing, nil
}

// HashBytes returns the hex SHA-256 of b.
func HashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// WriteHandoff atomically replaces this instance's handoff under the
// sync lock. It writes only its own relevo, never another instance's.
func (l Layout) WriteHandoff(content string) (path string, err error) {
	path, err = l.instanceHandoffPath()
	if err != nil {
		return "", err
	}
	err = l.WithLock(InteractiveLockTimeout, func() error {
		return writeAtomic(path, []byte(content))
	})
	return path, err
}

// WriteLetter updates the common letter only when its hash actually
// changed, so unchanged letters keep their mtime and history clean.
// It reports whether anything was written.
func (l Layout) WriteLetter(content string) (changed bool, err error) {
	path := l.LetterPath()
	err = l.WithLock(InteractiveLockTimeout, func() error {
		if cur, rerr := os.ReadFile(path); rerr == nil &&
			HashBytes(cur) == HashBytes([]byte(content)) {
			return nil // sin cambio de hash: no se reescribe
		}
		changed = true
		return writeAtomic(path, []byte(content))
	})
	return changed, err
}

// --- immutable backups ---

// ManifestEntry is one backed-up file with its content hash.
type ManifestEntry struct {
	Rel    string `json:"rel"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Manifest seals a backup directory.
type Manifest struct {
	CreatedAt time.Time       `json:"created_at"`
	Instance  string          `json:"instance,omitempty"`
	Files     []ManifestEntry `json:"files"`
}

// Backup copies sources into Root/backup/YYYY-MM-DD/, or with an
// incremental suffix (-2, -3, ...) when that day already has one.
// Backups are immutable: an existing directory is never overwritten,
// files are created O_EXCL and left read-only (0444), and a
// manifest.json with SHA-256 per file seals the set. Source paths
// inside Root keep their relative path; outside ones keep their base
// name (collisions get a numeric suffix). Returns the backup dir.
func (l Layout) Backup(sources []string) (string, error) {
	if len(sources) == 0 {
		return "", errors.New("recovery: backup requires at least one source")
	}
	if !validInstance(l.Instance) {
		return "", fmt.Errorf("%w: %q", ErrBadInstance, l.Instance)
	}
	now := l.now()
	var dir string
	err := l.WithLock(InteractiveLockTimeout, func() error {
		base := filepath.Join(l.Root, "backup", now.Format("2006-01-02"))
		if l.Instance != "" {
			base += "-multi-instancia-" + l.Instance
		}
		dir = base
		for n := 2; ; n++ {
			if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
				return err
			}
			err := os.Mkdir(dir, 0o755)
			if err == nil {
				break
			}
			if !errors.Is(err, os.ErrExist) {
				return err
			}
			dir = fmt.Sprintf("%s-%d", base, n) // sufijo incremental, nunca pisar
		}
		manifest := Manifest{CreatedAt: now, Instance: l.Instance}
		used := map[string]bool{}
		for _, src := range sources {
			rel := l.relName(src, used)
			entry, err := copyImmutable(src, filepath.Join(dir, rel))
			if err != nil {
				return fmt.Errorf("recovery: backup %s: %w", src, err)
			}
			entry.Rel = rel
			manifest.Files = append(manifest.Files, entry)
		}
		sort.Slice(manifest.Files, func(i, j int) bool {
			return manifest.Files[i].Rel < manifest.Files[j].Rel
		})
		data, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return err
		}
		// The manifest itself is also write-once.
		return writeOnce(filepath.Join(dir, "manifest.json"), append(data, '\n'))
	})
	if err != nil {
		return "", err
	}
	// Verify what was just sealed before reporting it done.
	if _, err := VerifyBackup(dir); err != nil {
		return dir, err
	}
	return dir, nil
}

func (l Layout) relName(src string, used map[string]bool) string {
	rel, err := filepath.Rel(l.Root, src)
	if err != nil || strings.HasPrefix(rel, "..") {
		rel = filepath.Base(src)
	}
	rel = filepath.Clean(rel)
	if !used[rel] {
		used[rel] = true
		return rel
	}
	ext := filepath.Ext(rel)
	stem := strings.TrimSuffix(rel, ext)
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s-%d%s", stem, n, ext)
		if !used[cand] {
			used[cand] = true
			return cand
		}
	}
}

func copyImmutable(src, dst string) (ManifestEntry, error) {
	in, err := os.Open(src)
	if err != nil {
		return ManifestEntry{}, err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return ManifestEntry{}, err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o444)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return ManifestEntry{}, fmt.Errorf("%w: %s", ErrBackupExists, dst)
		}
		return ManifestEntry{}, err
	}
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(out, h), in)
	if err != nil {
		out.Close()
		return ManifestEntry{}, err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return ManifestEntry{}, err
	}
	if err := out.Close(); err != nil {
		return ManifestEntry{}, err
	}
	_ = os.Chmod(dst, 0o444)
	return ManifestEntry{SHA256: hex.EncodeToString(h.Sum(nil)), Size: size}, nil
}

func writeOnce(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o444)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrBackupExists, path)
		}
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(path, 0o444)
}

// VerifyBackup re-hashes every file in dir against its manifest.
// Any missing, resized or altered file fails verification.
func VerifyBackup(dir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("%w: %v", ErrManifestBroken, err)
	}
	if len(manifest.Files) == 0 {
		return manifest, fmt.Errorf("%w: empty manifest in %s", ErrManifestBroken, dir)
	}
	for _, entry := range manifest.Files {
		path := filepath.Join(dir, entry.Rel)
		f, err := os.Open(path)
		if err != nil {
			return manifest, fmt.Errorf("%w: %s: %v", ErrManifestBroken, entry.Rel, err)
		}
		h := sha256.New()
		size, err := io.Copy(h, f)
		f.Close()
		if err != nil {
			return manifest, err
		}
		if size != entry.Size || hex.EncodeToString(h.Sum(nil)) != entry.SHA256 {
			return manifest, fmt.Errorf("%w: %s changed (size %d->%d)",
				ErrManifestBroken, entry.Rel, entry.Size, size)
		}
	}
	return manifest, nil
}

// ListBackups returns backup directory names, oldest first.
func (l Layout) ListBackups() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(l.Root, "backup"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// RetentionCandidates applies the house retention policy as a report,
// never a deletion: keep daily backups 14 days, then one per week for
// 8 weeks, then one per month for 12 months. It returns the names
// that fall outside the policy; removing them (especially a unique
// copy) still requires an explicit human decision.
func RetentionCandidates(names []string, now time.Time) []string {
	type dated struct {
		name string
		date time.Time
	}
	var backups []dated
	for _, name := range names {
		if len(name) < 10 {
			continue
		}
		if d, err := time.Parse("2006-01-02", name[:10]); err == nil {
			backups = append(backups, dated{name, d})
		}
	}
	sort.Slice(backups, func(i, j int) bool {
		if !backups[i].date.Equal(backups[j].date) {
			return backups[i].date.After(backups[j].date) // newest first
		}
		return backups[i].name > backups[j].name
	})
	keep := map[string]bool{}
	seenWeek := map[string]bool{}
	seenMonth := map[string]bool{}
	for _, b := range backups {
		age := now.Sub(b.date)
		switch {
		case age <= 14*24*time.Hour:
			keep[b.name] = true
		case age <= (14+8*7)*24*time.Hour:
			y, w := b.date.ISOWeek()
			key := fmt.Sprintf("%d-W%02d", y, w)
			if !seenWeek[key] {
				seenWeek[key] = true
				keep[b.name] = true
			}
		case age <= (14+8*7+12*31)*24*time.Hour:
			key := b.date.Format("2006-01")
			if !seenMonth[key] {
				seenMonth[key] = true
				keep[b.name] = true
			}
		}
	}
	var candidates []string
	for _, b := range backups {
		if !keep[b.name] {
			candidates = append(candidates, b.name)
		}
	}
	sort.Strings(candidates)
	return candidates
}

// --- the single sync lock ---

// LockPath is the one lock guarding Root (cerebros sync, handoffs,
// backups): a single lock means instances queue instead of colliding.
func (l Layout) LockPath() string {
	return filepath.Join(l.Root, ".cerebros-sync.lock")
}

// Lock is a held sync lock; Release removes it only if it is still ours.
type Lock struct {
	path  string
	token string
}

// AcquireLock takes the sync lock, waiting up to timeout. On timeout
// it returns ErrLockTimeout: the caller yields and retries on its
// next run instead of writing over another instance. A lock older
// than lockStaleAfter is treated as abandoned and stolen.
func (l Layout) AcquireLock(timeout time.Duration) (*Lock, error) {
	if err := os.MkdirAll(l.Root, 0o700); err != nil {
		return nil, err
	}
	tokenBytes := make([]byte, 8)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(tokenBytes)
	lockPath := l.LockPath()
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			fmt.Fprintf(f, "%s %d %s %s\n", token, os.Getpid(),
				l.Instance, time.Now().Format(time.RFC3339Nano))
			f.Close()
			return &Lock{path: lockPath, token: token}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		if info, serr := os.Stat(lockPath); serr == nil &&
			time.Since(info.ModTime()) > lockStaleAfter {
			_ = os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("%w: %s", ErrLockTimeout, lockPath)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Release drops the lock if the file still carries our token, so a
// stolen-and-retaken lock is never deleted from under its new owner.
func (lk *Lock) Release() error {
	data, err := os.ReadFile(lk.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !strings.HasPrefix(string(data), lk.token+" ") {
		return nil // ya no es nuestro: no tocarlo
	}
	return os.Remove(lk.path)
}

// WithLock runs fn holding the sync lock.
func (l Layout) WithLock(timeout time.Duration, fn func() error) error {
	lk, err := l.AcquireLock(timeout)
	if err != nil {
		return err
	}
	defer lk.Release()
	return fn()
}

// --- atomic write (duplicated per package by design) ---

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	_ = os.Chmod(path, 0o600)
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

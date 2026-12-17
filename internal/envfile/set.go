package envfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadedPath returns the first existing candidate, or where setup
// would write — the file /model persists the chosen model into.
func LoadedPath() string {
	for _, c := range Candidates() {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return DefaultSetupPath()
}

// Set rewrites one KEY=value in path, preserving every other line
// (keys included) untouched, with 0600 permissions. Creates the
// file (and its directory) when missing.
func Set(path, key, value string) error {
	// Un valor con salto de línea escribiría una segunda clave
	// (p. ej. CHASE_PERMISSIONS) para el próximo arranque (A8).
	if strings.ContainsAny(key, "\n\r=") || strings.ContainsAny(value, "\n\r") {
		return fmt.Errorf("clave o valor con salto de línea: no se escribe en chase.env")
	}
	var lines []string
	if b, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(b), "\n"), "\n")
		if len(lines) == 1 && lines[0] == "" {
			lines = nil
		}
	}
	found := false
	for i, ln := range lines {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "export "))
		if k, _, ok := strings.Cut(t, "="); ok && strings.TrimSpace(k) == key {
			lines[i] = key + "=" + value
			found = true
		}
	}
	if !found {
		lines = append(lines, key+"="+value)
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	dir := filepath.Dir(path)
	if dir == "" {
		dir = "."
	}
	f, err := os.CreateTemp(dir, ".chase-env-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.WriteString(strings.Join(lines, "\n") + "\n"); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

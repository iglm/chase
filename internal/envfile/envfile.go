// Package envfile loads Chase's own chase.env automatically so a
// desktop/terminal user never has to source it by hand (the Windows
// friction that made Chase look Telegram-only). Existing process
// environment always wins; nothing is printed.
package envfile

import (
 "bufio"
 "os"
 "path/filepath"
 "runtime"
 "strings"
)

// Candidates in priority order.
func Candidates() []string {
 var out []string
 if v := os.Getenv("CHASE_ENV_FILE"); v != "" { out = append(out, v) }
 out = append(out, "chase.env")
 if d, err := os.UserConfigDir(); err == nil && d != "" {
  out = append(out, filepath.Join(d, "Chase", "chase.env"), filepath.Join(d, "chase", "chase.env"))
 }
 if v := os.Getenv("LOCALAPPDATA"); v != "" {
  out = append(out, filepath.Join(v, "Chase", "chase.env"))
 }
 if h, err := os.UserHomeDir(); err == nil && h != "" {
  out = append(out, filepath.Join(h, ".config", "chase", "chase.env"))
 }
 seen := map[string]bool{}; uniq := out[:0]
 for _, c := range out { if !seen[c] { seen[c]=true; uniq=append(uniq,c) } }
 return uniq
}

// DefaultSetupPath is where `chase setup` writes when no -setup-out
// is given: per-user app data on Windows, ./chase.env elsewhere.
func DefaultSetupPath() string {
 if v := os.Getenv("CHASE_ENV_FILE"); v != "" { return v }
 if runtime.GOOS == "windows" {
  if v := os.Getenv("LOCALAPPDATA"); v != "" { return filepath.Join(v, "Chase", "chase.env") }
 }
 return "chase.env"
}

// DefaultCerebro is a per-user memory dir that exists on a fresh
// Windows install (examples/cerebro does not ship in the zip).
func DefaultCerebro() string {
 if v := os.Getenv("CHASE_CEREBRO"); v != "" { return v }
 if runtime.GOOS == "windows" {
  if v := os.Getenv("LOCALAPPDATA"); v != "" { return filepath.Join(v, "Chase", "cerebro") }
 }
 if d, err := os.UserConfigDir(); err == nil && d != "" && runtime.GOOS != "linux" {
  return filepath.Join(d, "Chase", "cerebro")
 }
 return "examples/cerebro"
}

// EnsureCerebro creates the memory dir with a seed index if missing.
func EnsureCerebro(dir string) error {
 if err := os.MkdirAll(filepath.Join(dir, "memory", "topics"), 0o700); err != nil { return err }
 idx := filepath.Join(dir, "MEMORY.md")
 if _, err := os.Stat(idx); os.IsNotExist(err) {
  return os.WriteFile(idx, []byte("# MEMORY.md — índice\n\nMemoria de Chase. Detalle en memory/topics/.\n"), 0o600)
 }
 return nil
}

// LoadDefault loads the first existing candidate. Returns its path.
func LoadDefault() string {
 for _, c := range Candidates() {
  if _, err := os.Stat(c); err == nil {
   if err := Load(c); err == nil { return c }
  }
 }
 return ""
}

// Load parses KEY=value / KEY='value' / export KEY="value".
func Load(path string) error {
 f, err := os.Open(path); if err != nil { return err }; defer f.Close()
 sc := bufio.NewScanner(f); sc.Buffer(make([]byte, 64*1024), 1024*1024)
 for sc.Scan() {
  line := strings.TrimSpace(sc.Text())
  if line == "" || strings.HasPrefix(line, "#") { continue }
  line = strings.TrimPrefix(line, "export ")
  k, v, ok := strings.Cut(line, "="); if !ok { continue }
  k = strings.TrimSpace(k); v = strings.TrimSpace(v)
  if len(v) >= 2 && ((v[0]=='\'' && v[len(v)-1]=='\'') || (v[0]=='"' && v[len(v)-1]=='"')) {
   v = v[1:len(v)-1]
  }
  if k != "" && os.Getenv(k) == "" { _ = os.Setenv(k, v) }
 }
 return sc.Err()
}

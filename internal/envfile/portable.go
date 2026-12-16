package envfile

import (
	"os"
	"path/filepath"
	"strings"
)

// PortableRoot returns the USB/portable root when Chase is launched
// from the portable package. Detection is explicit and local:
// CHASE_PORTABLE_DIR, CHASE_PORTABLE=1 beside the executable, or a
// chase-portable.txt marker beside it / two levels above it (the
// USB layout keeps binaries in bin/<platform>/). In portable mode
// config, cerebro, ledger and Telegram access state stay on the USB
// instead of the host computer.
func PortableRoot() string {
	if v := strings.TrimSpace(os.Getenv("CHASE_PORTABLE_DIR")); v != "" {
		if abs, err := filepath.Abs(v); err == nil {
			return abs
		}
		return v
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	if portableEnabled(os.Getenv("CHASE_PORTABLE")) {
		return dir
	}
	for _, candidate := range []string{dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir))} {
		if candidate == "" || candidate == "." {
			continue
		}
		if st, err := os.Stat(filepath.Join(candidate, "chase-portable.txt")); err == nil && !st.IsDir() {
			return candidate
		}
	}
	return ""
}

func portableEnabled(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "si", "sí", "on":
		return true
	default:
		return false
	}
}

// PortableConfigPath is config/chase.env inside the portable root.
func PortableConfigPath() string {
	if root := PortableRoot(); root != "" {
		return filepath.Join(root, "config", "chase.env")
	}
	return ""
}

// PortableCerebroPath is cerebro/ inside the portable root.
func PortableCerebroPath() string {
	if root := PortableRoot(); root != "" {
		return filepath.Join(root, "cerebro")
	}
	return ""
}

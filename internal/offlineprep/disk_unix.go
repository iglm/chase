//go:build linux || darwin

package offlineprep

import (
	"os"
	"path/filepath"
	"syscall"
)

// DiskFreeBytes mide el espacio libre real del volumen que
// contiene path (sube al ancestro existente si path aún no
// existe). ok=false si no se pudo medir: se declara, no se
// inventa.
func DiskFreeBytes(path string) (int64, bool) {
	p := path
	for p != "" && p != "." {
		if _, err := os.Stat(p); err == nil {
			break
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	if p == "" {
		p = "."
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(p, &st); err != nil {
		return 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), true
}

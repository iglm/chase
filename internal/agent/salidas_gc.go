package agent

import (
	"os"
	"path/filepath"
	"time"
)

const defaultSalidasTTL = 7 * 24 * time.Hour

// limpiarSalidasAntiguas removes generated files (.pdf, .docx, .pptx, .xlsx,
// .svg, .png) older than maxAge inside dir so Termux and small devices do not
// accumulate orphaned attachments over time. Returns the count removed.
func limpiarSalidasAntiguas(dir string, maxAge time.Duration) int {
	if dir == "" || maxAge <= 0 {
		return 0
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	cutoff := time.Now().Add(-maxAge)
	removed := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(stringsToLowerASCII(e.Name()))
		switch ext {
		case ".pdf", ".docx", ".pptx", ".xlsx", ".svg", ".png":
		default:
			continue
		}
		info, err := e.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		if os.Remove(filepath.Join(dir, e.Name())) == nil {
			removed++
		}
	}
	return removed
}

func stringsToLowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

//go:build linux || android || darwin

package devdiag

import "syscall"

// storageGB lee total y libre del sistema de archivos de path.
func storageGB(path string) (totalGB, freeGB float64) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0
	}
	bs := float64(st.Bsize)
	totalGB = float64(st.Blocks) * bs / 1024 / 1024 / 1024
	freeGB = float64(st.Bavail) * bs / 1024 / 1024 / 1024
	return totalGB, freeGB
}

// platformRAMGB en unix sale de /proc/meminfo, ya leído en
// readMeminfo; en macOS sin meminfo devuelve 0 y el informe lo
// dice con honestidad.
func platformRAMGB() float64 { return 0 }

//go:build linux || android

package monitoreo

import "syscall"

// Disk es el uso de un sistema de archivos (psutil disk_usage).
type Disk struct {
	Total, Used, Free uint64
}

// UsedPercent es el porcentaje usado.
func (d Disk) UsedPercent() float64 {
	if d.Total == 0 {
		return 0
	}
	return float64(d.Used) / float64(d.Total) * 100
}

// DiskUsage lee statfs de una ruta.
func DiskUsage(path string) (Disk, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return Disk{}, err
	}
	bs := uint64(st.Bsize)
	total := st.Blocks * bs
	free := st.Bavail * bs
	return Disk{Total: total, Free: free, Used: total - st.Bfree*bs}, nil
}

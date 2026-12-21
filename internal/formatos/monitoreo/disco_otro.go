//go:build !linux && !android

package monitoreo

import "errors"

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

// DiskUsage solo está soportado en Linux/Termux en este subconjunto.
func DiskUsage(path string) (Disk, error) {
	return Disk{}, errors.New("DiskUsage: solo Linux/Termux")
}

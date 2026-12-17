//go:build darwin

package localmodel

import "syscall"

// detectRAMGB reads total physical RAM from the macOS sysctl
// hw.memsize (bytes), using only the standard library (no cgo, no
// external dependency). 0 means unknown.
func detectRAMGB() float64 {
	raw, err := syscall.Sysctl("hw.memsize")
	if err != nil {
		return 0
	}
	return parseMemsizeGB(raw)
}

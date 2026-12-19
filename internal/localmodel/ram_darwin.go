//go:build darwin

package localmodel

import (
	"encoding/binary"
	"syscall"
)

// platformRAMGB reads hw.memsize on macOS.
func platformRAMGB() float64 {
	s, err := syscall.Sysctl("hw.memsize")
	if err != nil || len(s) < 8 {
		return 0
	}
	n := binary.LittleEndian.Uint64([]byte(s[:8]))
	if n == 0 {
		return 0
	}
	return float64(n) / 1024 / 1024 / 1024
}

func platformFreeRAMGB() float64 { return 0 }

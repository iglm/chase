//go:build darwin

package localmodel

import "syscall"

// platformRAMGB reads hw.memsize on macOS.
func platformRAMGB() float64 {
	n, err := syscall.SysctlUint64("hw.memsize")
	if err != nil || n == 0 {
		return 0
	}
	return float64(n) / 1024 / 1024 / 1024
}

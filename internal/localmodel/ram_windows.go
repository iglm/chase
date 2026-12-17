//go:build windows

package localmodel

import (
	"syscall"
	"unsafe"
)

// memoryStatusEx mirrors the Win32 MEMORYSTATUSEX struct filled by
// GlobalMemoryStatusEx (kernel32.dll). Only totalPhys is read; the
// remaining fields keep the layout and size the API expects.
type memoryStatusEx struct {
	length               uint32
	memoryLoad           uint32
	totalPhys            uint64
	availPhys            uint64
	totalPageFile        uint64
	availPageFile        uint64
	totalVirtual         uint64
	availVirtual         uint64
	availExtendedVirtual uint64
}

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatus = kernel32.NewProc("GlobalMemoryStatusEx")
)

// detectRAMGB asks Windows for total physical RAM via
// GlobalMemoryStatusEx, using only the standard library (no cgo, no
// external dependency). 0 means unknown.
func detectRAMGB() float64 {
	var status memoryStatusEx
	status.length = uint32(unsafe.Sizeof(status))
	r1, _, _ := procGlobalMemoryStatus.Call(uintptr(unsafe.Pointer(&status)))
	if r1 == 0 {
		return 0
	}
	return bytesToGB(status.totalPhys)
}

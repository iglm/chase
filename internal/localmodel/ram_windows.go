//go:build windows

package localmodel

import (
	"syscall"
	"unsafe"
)

// platformRAMGB asks Windows for total physical memory through
// GlobalMemoryStatusEx, so the guided setup can recommend the
// right local model on a Windows PC without asking the owner.
func platformRAMGB() float64 {
	type memoryStatusEx struct {
		Length               uint32
		MemoryLoad           uint32
		TotalPhys            uint64
		AvailPhys            uint64
		TotalPageFile        uint64
		AvailPageFile        uint64
		TotalVirtual         uint64
		AvailVirtual         uint64
		AvailExtendedVirtual uint64
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GlobalMemoryStatusEx")
	var status memoryStatusEx
	status.Length = uint32(64)
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&status)))
	if ret == 0 || status.TotalPhys == 0 {
		return 0
	}
	return float64(status.TotalPhys) / 1024 / 1024 / 1024
}

func platformFreeRAMGB() float64 {
	type memoryStatusEx struct {
		Length               uint32
		MemoryLoad           uint32
		TotalPhys            uint64
		AvailPhys            uint64
		TotalPageFile        uint64
		AvailPageFile        uint64
		TotalVirtual         uint64
		AvailVirtual         uint64
		AvailExtendedVirtual uint64
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GlobalMemoryStatusEx")
	var status memoryStatusEx
	status.Length = uint32(64)
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&status)))
	if ret == 0 {
		return 0
	}
	return float64(status.AvailPhys) / 1024 / 1024 / 1024
}

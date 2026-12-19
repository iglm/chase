//go:build windows

package devdiag

import (
	"syscall"
	"unsafe"
)

// storageGB pregunta a Windows por el disco de path.
func storageGB(path string) (totalGB, freeGB float64) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetDiskFreeSpaceExW")
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0
	}
	var freeAvail, total, totalFree uint64
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&freeAvail)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&totalFree)))
	if ret == 0 || total == 0 {
		return 0, 0
	}
	return float64(total) / 1024 / 1024 / 1024, float64(freeAvail) / 1024 / 1024 / 1024
}

// platformRAMGB pregunta a Windows por la memoria física total.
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

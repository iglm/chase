//go:build !linux && !android && !darwin && !windows

package devdiag

func storageGB(path string) (totalGB, freeGB float64) { return 0, 0 }
func platformRAMGB() float64                          { return 0 }

//go:build linux || android

package localmodel

import (
	"os"
	"strconv"
	"strings"
)

// platformRAMGB reads MemTotal from /proc/meminfo (Linux, Termux).
func platformRAMGB() float64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if kb, err := strconv.ParseFloat(fields[1], 64); err == nil {
					return kb / 1024 / 1024
				}
			}
		}
	}
	return 0
}

// platformFreeRAMGB reads MemAvailable (Linux, Termux).
func platformFreeRAMGB() float64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if kb, err := strconv.ParseFloat(fields[1], 64); err == nil {
					return kb / 1024 / 1024
				}
			}
		}
	}
	return 0
}

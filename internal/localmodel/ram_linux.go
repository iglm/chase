//go:build linux

package localmodel

import "os"

// detectRAMGB reads total RAM from /proc/meminfo (ChaseOS/Alpine and
// any Linux). 0 means unknown.
func detectRAMGB() float64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMeminfoGB(b)
}

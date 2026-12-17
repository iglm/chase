package localmodel

import (
	"encoding/binary"
	"strconv"
	"strings"
)

// bytesToGB converts a byte count to gibibytes, the unit the catalog's
// MinRAMGB figures use (a "4 GB" machine reports roughly 3.7-4.0).
func bytesToGB(b uint64) float64 {
	return float64(b) / (1024 * 1024 * 1024)
}

// parseMeminfoGB extracts MemTotal from Linux /proc/meminfo content.
// Returns 0 when the line is missing or unparsable: unknown, never a guess.
func parseMeminfoGB(data []byte) float64 {
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "MemTotal:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0
		}
		kb, err := strconv.ParseFloat(fields[1], 64)
		if err != nil || kb <= 0 {
			return 0
		}
		return kb / 1024 / 1024
	}
	return 0
}

// parseMemsizeGB decodes the raw little-endian uint64 that macOS
// sysctl hw.memsize returns (total physical RAM in bytes). The stdlib
// syscall.Sysctl may strip a trailing NUL byte, so a 7-byte value is
// accepted and zero-padded; anything empty decodes to unknown (0).
func parseMemsizeGB(raw string) float64 {
	if raw == "" {
		return 0
	}
	var buf [8]byte
	copy(buf[:], raw)
	return bytesToGB(binary.LittleEndian.Uint64(buf[:]))
}

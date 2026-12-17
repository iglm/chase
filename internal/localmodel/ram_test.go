package localmodel

import (
	"encoding/binary"
	"runtime"
	"strings"
	"testing"
)

func TestParseMeminfoGB(t *testing.T) {
	data := []byte("MemTotal:        16384000 kB\nMemFree:         1024000 kB\n")
	if got := parseMeminfoGB(data); got < 15.6 || got > 15.7 {
		t.Errorf("meminfo 16GB: got %.3f", got)
	}
	for _, bad := range []string{"", "MemFree: 1 kB\n", "MemTotal: abc kB\n", "MemTotal:\n"} {
		if got := parseMeminfoGB([]byte(bad)); got != 0 {
			t.Errorf("meminfo %q: got %v want 0 (unknown)", bad, got)
		}
	}
}

func TestParseMemsizeGB(t *testing.T) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], 8*1024*1024*1024) // 8 GiB Mac
	if got := parseMemsizeGB(string(buf[:])); got != 8 {
		t.Errorf("memsize 8GiB: got %v", got)
	}
	// syscall.Sysctl may strip the trailing NUL: 7 bytes must still work.
	if got := parseMemsizeGB(string(buf[:7])); got != 8 {
		t.Errorf("memsize trimmed: got %v", got)
	}
	if got := parseMemsizeGB(""); got != 0 {
		t.Errorf("memsize empty: got %v want 0 (unknown)", got)
	}
}

func TestBytesToGB(t *testing.T) {
	if got := bytesToGB(4 * 1024 * 1024 * 1024); got != 4 {
		t.Errorf("bytesToGB 4GiB: got %v", got)
	}
	if got := bytesToGB(0); got != 0 {
		t.Errorf("bytesToGB 0: got %v", got)
	}
}

// The original bug: on a Windows/macOS PC Detect left RAM unknown, so
// no local model was ever suggested. Supported OSes must detect RAM
// natively; the manual override must keep winning over detection.
func TestDetectRAM(t *testing.T) {
	t.Setenv("CHASE_RAM_GB", "")
	h := Detect()
	switch runtime.GOOS {
	case "linux", "windows", "darwin":
		if h.RAMGB <= 0 {
			t.Errorf("Detect on %s: RAM unknown, want > 0", runtime.GOOS)
		}
		if _, ok := Recommend(h); h.RAMGB >= 1.7 && !ok {
			t.Errorf("Detect on %s: %.1f GB RAM but no model recommended", runtime.GOOS, h.RAMGB)
		}
	}
	t.Setenv("CHASE_RAM_GB", "8")
	if h := Detect(); h.RAMGB != 8 {
		t.Errorf("override: got %.1f want 8", h.RAMGB)
	}
}

// A typical PC must get a clear, named recommendation per RAM size.
func TestDescribePCRecommendation(t *testing.T) {
	cases := []struct {
		h    Hardware
		want string
	}{
		{Hardware{RAMGB: 1.9, CPUs: 2, OS: "windows", Arch: "amd64"}, "Qwen2.5 0.5B"},
		{Hardware{RAMGB: 7.7, CPUs: 8, OS: "windows", Arch: "amd64"}, "Qwen2.5 1.5B"},
		{Hardware{RAMGB: 16, CPUs: 10, OS: "darwin", Arch: "arm64"}, "Qwen2.5 1.5B"},
		{Hardware{RAMGB: 3.7, CPUs: 4, OS: "linux", Arch: "amd64"}, "Qwen2.5 1.5B"},
	}
	for _, c := range cases {
		s := Describe(c.h, "es")
		for _, want := range []string{c.want, "Modelo local recomendado", "sin clave API"} {
			if !strings.Contains(s, want) {
				t.Errorf("%s %.1fGB: describe missing %q in %q", c.h.OS, c.h.RAMGB, want, s)
			}
		}
	}
}

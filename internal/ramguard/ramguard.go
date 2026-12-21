// Package ramguard is Chase's memory government (0.38, jcode RAM
// adoption): a generous soft GOMEMLIMIT outside Termux too, heap
// return to the OS after heavy peaks and idle, and declared input
// ceilings. Calibration from the 0.30 baseline: analysing a
// 200k×8 table peaks at ~341 MiB PSS with ~159 MB live heap, and
// GOMEMLIMIT=64MiB returned the heap but made the same table ~5x
// slower (continuous GC). So the soft limit here never punishes
// real work: floor 512 MiB, one eighth of physical RAM, cap 1 GiB.
// Returning memory after a peak is FreeOSMemory's job, not the
// limit's. The owner's own GOMEMLIMIT/GOGC always win.
package ramguard

import (
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// FloorMiB is the smallest soft limit Chase sets on its own.
	// It sits above the measured table peak heap (~320 MB GC
	// target in the 0.30 baseline) so heavy work is not thrashed.
	FloorMiB = 512
	// CapMiB bounds the soft limit on big machines: Chase is a
	// lightweight agent, a multi-GB heap is a bug, not a feature.
	CapMiB = 1024
	// DefaultMaxInputMiB is the declared ceiling for one prompt
	// body (stdin pipe, terminal line, agent JSONL line, desktop
	// chat and /v1 chat). Generous for a huge pasted prompt,
	// finite so one body cannot live several times in RAM.
	DefaultMaxInputMiB = 16
)

// SoftLimitMiB returns the soft limit for a machine with totalMiB
// physical RAM (0 = unknown: the generous floor).
func SoftLimitMiB(totalMiB int64) int64 {
	if totalMiB <= 0 {
		return FloorMiB
	}
	lim := totalMiB / 8
	if lim < FloorMiB {
		return FloorMiB
	}
	if lim > CapMiB {
		return CapMiB
	}
	return lim
}

// ParseMeminfoTotalMiB extracts MemTotal from /proc/meminfo text.
func ParseMeminfoTotalMiB(content string) int64 {
	for _, line := range strings.Split(content, "\n") {
		if !strings.HasPrefix(line, "MemTotal:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0
		}
		kb, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || kb <= 0 {
			return 0
		}
		return kb / 1024
	}
	return 0
}

// TotalRAMMiB reads physical RAM where the OS exposes it cheaply
// (Linux/Android /proc/meminfo). 0 = unknown, never guessed; the
// caller then applies the generous floor.
func TotalRAMMiB() int64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return ParseMeminfoTotalMiB(string(b))
}

// ApplySoftLimit sets the soft memory limit unless the owner
// already chose one. Returns the limit in MiB and whether Chase
// applied it. CHASE_RAM_OFF=1 disables; CHASE_RAM_LIMIT_MIB=N is
// the owner's explicit value (respected even below the floor:
// it is their machine). GOMEMLIMIT in the environment always
// wins and nothing is touched.
func ApplySoftLimit(getenv func(string) string) (int64, bool) {
	if getenv == nil {
		getenv = os.Getenv
	}
	if getenv("GOMEMLIMIT") != "" {
		return 0, false
	}
	switch strings.ToLower(strings.TrimSpace(getenv("CHASE_RAM_OFF"))) {
	case "1", "true", "yes", "si", "sí", "on":
		return 0, false
	}
	if v := strings.TrimSpace(getenv("CHASE_RAM_LIMIT_MIB")); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			return 0, false // invalid explicit value: touch nothing
		}
		debug.SetMemoryLimit(n << 20)
		return n, true
	}
	lim := SoftLimitMiB(TotalRAMMiB())
	debug.SetMemoryLimit(lim << 20)
	return lim, true
}

// InputCapBytes is the declared per-prompt body ceiling.
// CHASE_MAX_INPUT_MIB overrides within [1,128].
func InputCapBytes(getenv func(string) string) int64 {
	if getenv == nil {
		getenv = os.Getenv
	}
	mib := int64(DefaultMaxInputMiB)
	if v := strings.TrimSpace(getenv("CHASE_MAX_INPUT_MIB")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			mib = n
		}
	}
	if mib < 1 {
		mib = 1
	}
	if mib > 128 {
		mib = 128
	}
	return mib << 20
}

// ReadCapped reads at most capBytes+1 from r. truncated=true when
// the input was longer than the ceiling: the caller declares the
// cut, never silently eats an unbounded stdin into RAM.
func ReadCapped(r io.Reader, capBytes int64) (data []byte, truncated bool, err error) {
	if capBytes <= 0 {
		capBytes = InputCapBytes(nil)
	}
	data, err = io.ReadAll(io.LimitReader(r, capBytes+1))
	if err != nil {
		return data, false, err
	}
	if int64(len(data)) > capBytes {
		return data[:capBytes], true, nil
	}
	return data, false, nil
}

// CapRunes caps s to maxRunes keeping head and tail, with the cut
// declared in the text itself. It scans runes without
// materialising a []rune of a potentially huge string.
func CapRunes(s string, maxRunes int, note string) string {
	if maxRunes <= 0 {
		return s
	}
	if note == "" {
		note = "…[recortado por techo de memoria: cabeza y cola]…"
	}
	// Fast path: byte length within cap implies rune length too.
	if len(s) <= maxRunes {
		return s
	}
	half := maxRunes / 2
	if half < 1 {
		half = 1
	}
	headEnd, tailStart, count := 0, len(s), 0
	for i := range s {
		count++
		if count == half+1 {
			headEnd = i
		}
	}
	if count <= maxRunes {
		return s
	}
	// Walk from the end for the last half runes.
	seen := 0
	for i := len(s); i > 0; {
		i--
		if s[i]&0xC0 != 0x80 { // rune start
			seen++
			if seen == half {
				tailStart = i
				break
			}
		}
	}
	return s[:headEnd] + "\n" + note + "\n" + s[tailStart:]
}

// HeapIdleBytes reports heap pages held but not in use: the part
// FreeOSMemory can hand back after a peak.
func HeapIdleBytes() uint64 {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return ms.HeapIdle
}

// heapStats returns (idle, alloc): alloc counts live plus
// not-yet-collected dead objects, which is exactly the state a
// finished heavy table leaves behind when no GC has run since.
func heapStats() (idle, alloc uint64) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return ms.HeapIdle, ms.HeapAlloc
}

var lastRelease atomic.Int64 // unix nano of last forced release
var releasePending atomic.Bool

// minReleaseGap rate-limits forced releases: FreeOSMemory is a
// full GC + scavenge, never something to run per turn or per
// concurrent chat.
const minReleaseGap = 2 * time.Second

// ReleaseNow forces GC and returns idle heap to the OS, at most
// once per minReleaseGap unless force. Returns whether it ran.
func ReleaseNow(force bool) bool {
	now := time.Now().UnixNano()
	for {
		last := lastRelease.Load()
		if !force && last != 0 && now-last < int64(minReleaseGap) {
			return false
		}
		if lastRelease.CompareAndSwap(last, now) {
			break
		}
	}
	debug.FreeOSMemory()
	return true
}

// shouldRelease decides from one heap snapshot whether a
// finished peak is worth returning: idle spans above threshold,
// or HeapAlloc (live + uncollected dead) more than 32 MiB above
// it. The alloc arm matters and its height is measured, not
// guessed: resting alloc is ~7 MiB and a cheap turn ~8 MiB,
// while the 100k×8 table leaves alloc ~124 MiB with idle under
// the 48 MiB heavy threshold (the dead table still sits in
// in-use spans when no GC ran since the peak). The old arm
// (2*threshold+64 MiB = 160 MiB) sat above that 124 MiB, so the
// release never fired and PSS stayed at the ~194 MiB peak in
// roughly half the replicas — the CI ram gate on 3b331d7.
// threshold+32 MiB keeps cheap and medium turns free of a
// forced GC while catching every measured table peak.
func shouldRelease(idle, alloc, threshold uint64) bool {
	return idle > threshold || alloc > threshold+(32<<20)
}

// ReleaseIfHeapIdleAbove returns memory to the OS when the heap
// shows a finished peak (see shouldRelease). A heavy peak
// forces the release (the rate-limit must not swallow it
// because a lighter release ran a second earlier); lighter
// calls schedule one delayed retry instead of being dropped.
func ReleaseIfHeapIdleAbove(threshold uint64) bool {
	idle, alloc := heapStats()
	if !shouldRelease(idle, alloc, threshold) {
		return false
	}
	if threshold >= HeavyPeakThreshold {
		return ReleaseNow(true)
	}
	if ReleaseNow(false) {
		return true
	}
	if releasePending.CompareAndSwap(false, true) {
		go func() {
			time.Sleep(minReleaseGap)
			ReleaseNow(true)
			releasePending.Store(false)
		}()
	}
	return false
}

// HeavyPeakThreshold is the idle-heap size above which a finished
// turn/tool is treated as a peak worth returning immediately
// (the 0.30 table left ~330 MiB idle; a calc turn leaves ~0).
const HeavyPeakThreshold = 48 << 20

// IdleThreshold is the smaller idle-heap size worth returning
// when the process has been idle anyway (hibernation).
const IdleThreshold = 16 << 20

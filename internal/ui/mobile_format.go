// Package ui adapts Chase output to small screens and provides a
// portable timed file lock that survives abrupt Android kills
// without depending on POSIX flock.
package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

type DisplayMode string

const (
	DisplayDesktop DisplayMode = "desktop"
	DisplayMobile  DisplayMode = "mobile"
)

// FormatForDisplay compacts long output for phones: result first,
// formula lines dropped (available on "detalle"), at most 8 lines
// and an explicit truncation notice — never a silent cut.
func FormatForDisplay(full string, mode DisplayMode) string {
	if mode != DisplayMobile {
		return full
	}
	var compact []string
	truncated := false
	for _, l := range strings.Split(strings.TrimSpace(full), "\n") {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "• Fórmula:") || strings.HasPrefix(t, "• Fórmulas:") ||
			strings.HasPrefix(t, "• Formula:") {
			continue
		}
		if len(compact) >= 8 {
			truncated = true
			break
		}
		compact = append(compact, t)
	}
	if truncated {
		compact = append(compact, "… (escribe 'detalle' para ver el desglose completo)")
	}
	return strings.Join(compact, "\n")
}

// WrapRunes hard-wraps a line at width runes for narrow screens.
func WrapRunes(line string, width int) []string {
	if width <= 0 || utf8.RuneCountInString(line) <= width {
		return []string{line}
	}
	var out []string
	r := []rune(line)
	for len(r) > width {
		cut := width
		for cut > 0 && r[cut] != ' ' {
			cut--
		}
		if cut == 0 {
			cut = width
		}
		out = append(out, strings.TrimSpace(string(r[:cut])))
		r = []rune(strings.TrimSpace(string(r[cut:])))
	}
	if len(r) > 0 {
		out = append(out, string(r))
	}
	return out
}

// AcquireTimedFileLock takes an exclusive lock file (O_CREATE|O_EXCL)
// stamped with pid and time. A lock older than ttl is treated as
// orphaned (app killed by Doze) and reclaimed; waiting is bounded
// by waitTimeout so a live holder fails loud instead of hanging.
func AcquireTimedFileLock(lockPath string, ttl, waitTimeout time.Duration) (func(), error) {
	deadline := time.Now().Add(waitTimeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = fmt.Fprintf(f, "pid=%d\nts=%d\n", os.Getpid(), time.Now().UnixNano())
			_ = f.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if info, statErr := os.Stat(lockPath); statErr == nil && time.Since(info.ModTime()) > ttl {
			_ = os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return nil, errors.New("tiempo de espera agotado adquiriendo lock de estado")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

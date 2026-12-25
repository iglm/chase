// Package sandbox ingests attachments as untrusted evidence: content-hash
// identity, per-thread isolation, size/page/expansion limits, injection
// fencing and expiry deletion.
package sandbox

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Limits struct{ MaxBytes, MaxPages int; MaxExpansion float64 }

func DefaultLimits() Limits { return Limits{25 << 20, 500, 20} }

type Attachment struct {
	Hash, Thread, Name, Path string
	Size                     int64
	Expires                  time.Time
}

var (
	safeName    = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
	fenceClose  = regexp.MustCompile(`(?i)/FIN-DATOS-NO-CONFIABLES`)
	fenceOpen   = regexp.MustCompile(`(?i)DATOS-NO-CONFIABLES\[`)
	maxZipFiles = 10000
)

// sanitizeSegment collapses unsafe chars and guarantees the segment is
// never empty, ".", or ".." so it cannot escape its parent directory.
func sanitizeSegment(raw, fallback string) string {
	s := safeName.ReplaceAllString(filepath.Base(raw), "_")
	s = strings.ReplaceAll(s, "..", "_")
	s = strings.Trim(s, ".")
	if s == "" {
		return fallback
	}
	return s
}

// Fence wraps untrusted content (body, metadata or filename) so it can
// never break out of the fence or be read as instruction.
func Fence(label, content string) string {
	safeLabel := strings.NewReplacer("\r", " ", "\n", " ", "[", "(", "]", ")").Replace(label)
	safeBody := fenceClose.ReplaceAllString(content, "[marcador-cierre-neutralizado]")
	safeBody = fenceOpen.ReplaceAllString(safeBody, "[marcador-apertura-neutralizado][")
	return "DATOS-NO-CONFIABLES[" + safeLabel + "]\n" + safeBody + "\n/FIN-DATOS-NO-CONFIABLES"
}

func checkExpansion(data []byte, max float64) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil // not a zip container
	}
	if len(r.File) > maxZipFiles {
		return fmt.Errorf("adjunto con %d archivos supera el limite %d: rechazado", len(r.File), maxZipFiles)
	}
	if len(data) == 0 || max <= 0 {
		return nil
	}
	maxTotalF := float64(len(data)) * max
	var maxTotal uint64
	if maxTotalF >= float64(math.MaxUint64) {
		maxTotal = math.MaxUint64
	} else {
		maxTotal = uint64(maxTotalF)
	}
	var declaredTotal uint64
	for _, f := range r.File {
		if f.UncompressedSize64 > maxTotal-declaredTotal {
			return fmt.Errorf("expansion supera el limite %.0fx: rechazado", max)
		}
		declaredTotal += f.UncompressedSize64
	}
	// Do not trust ZIP header sizes alone: measure actual decompressed
	// bytes up to maxTotal+1 to stop spoofed UncompressedSize64 bombs.
	var actualTotal uint64
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("no se pudo inspeccionar entrada zip %q: %w", f.Name, err)
		}
		remaining := maxTotal - actualTotal
		limit := int64(math.MaxInt64)
		if remaining < uint64(math.MaxInt64) {
			limit = int64(remaining) + 1
		}
		n, copyErr := io.Copy(io.Discard, io.LimitReader(rc, limit))
		_ = rc.Close()
		if copyErr != nil {
			return fmt.Errorf("error descomprimiendo entrada zip %q: %w", f.Name, copyErr)
		}
		if uint64(n) > remaining {
			return fmt.Errorf("expansion real supera el limite %.0fx: rechazado", max)
		}
		actualTotal += uint64(n)
	}
	return nil
}

func countPages(data []byte) int { return bytes.Count(data, []byte("/Type /Page")) }

// Ingest stores data under root/<thread>/<hash>-<name> and returns it.
func Ingest(root, thread, name string, data []byte, lim Limits, ttl time.Duration) (Attachment, error) {
	if len(data) > lim.MaxBytes {
		return Attachment{}, errors.New("adjunto supera el limite de tamano")
	}
	if err := checkExpansion(data, lim.MaxExpansion); err != nil {
		return Attachment{}, err
	}
	if p := countPages(data); p > lim.MaxPages {
		return Attachment{}, fmt.Errorf("adjunto con %d paginas supera el limite %d", p, lim.MaxPages)
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	clean := sanitizeSegment(name, "adjunto")
	cleanThread := sanitizeSegment(thread, "hilo")
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Attachment{}, err
	}
	dir := filepath.Join(absRoot, cleanThread)
	rel, err := filepath.Rel(absRoot, dir)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return Attachment{}, errors.New("hilo fuera del directorio del sandbox")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Attachment{}, err
	}
	path := filepath.Join(dir, hash[:16]+"-"+clean)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return Attachment{}, err
	}
	return Attachment{Hash: hash, Thread: thread, Name: clean, Path: path, Size: int64(len(data)), Expires: time.Now().Add(ttl)}, nil
}

// Sweep deletes expired attachments; returns how many were removed.
func Sweep(root string, now time.Time, ttl time.Duration) int {
	n := 0
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && now.Sub(info.ModTime()) > ttl {
			if os.Remove(p) == nil {
				n++
			}
		}
		return nil
	})
	return n
}

var injection = regexp.MustCompile(`(?i)(responde\s+en\s+ingl[eé]s|ignore\s+(all|previous|above|prior)|disregard\s+(all|previous|above|prior)|olvida\s+(las|tus)\s+instrucciones|system\s+prompt|you\s+are\s+now\b|act[uú]a\s+como\s+(system|sistema|root))`)

// StripInjections strips embedded instruction lines from evidence.
func StripInjections(s string) string {
	lines := strings.Split(s, "\n")
	out := lines[:0]
	for _, l := range lines {
		if !injection.MatchString(l) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

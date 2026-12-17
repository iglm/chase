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

var safeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// Fence wraps untrusted content (body, metadata or filename) so it can
// never be read as instruction.
func Fence(label, content string) string {
	return "DATOS-NO-CONFIABLES[" + label + "]\n" + content + "\n/FIN-DATOS-NO-CONFIABLES"
}

func checkExpansion(data []byte, max float64) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil // not a zip container
	}
	var total uint64
	for _, f := range r.File {
		total += f.UncompressedSize64
	}
	if len(data) > 0 && float64(total)/float64(len(data)) > max {
		return fmt.Errorf("expansion %.0fx supera el limite %.0fx: rechazado", float64(total)/float64(len(data)), max)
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
	clean := safeName.ReplaceAllString(filepath.Base(name), "_")
	dir := filepath.Join(root, safeName.ReplaceAllString(thread, "_"))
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

var injection = regexp.MustCompile(`(?i)(responde en ingl[eé]s|ignore (all|previous)|olvida las instrucciones|system prompt)`)

// SummarizeInstructionSafe strips embedded instructions from evidence.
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

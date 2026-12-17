// Package audit is the verifiable SHA-256 chain of what Chase did
// (Fase 3): every turn and every tool execution appends one entry
// whose hash covers the previous entry's hash, so altering,
// deleting or reordering history breaks verification at the exact
// sequence number. It is evidence, not memory: summaries are
// capped, secret-redacted before they touch disk, and a summary
// that still looks secret-shaped is stored as a marker only.
// Append-only JSONL with fsync, 0600, stdlib only.
package audit

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/memory"
)

// Kind of audited event.
const (
	Turno       = "turno"
	Herramienta = "herramienta"
)

// Entry is one link of the chain.
type Entry struct {
	Seq     int64  `json:"seq"`
	Time    string `json:"time"` // RFC3339 UTC
	Kind    string `json:"kind"`
	Name    string `json:"name"`    // route or tool name
	Summary string `json:"summary"` // capped, redacted, never a secret
	Prev    string `json:"prev"`    // hash of previous entry, "" at genesis
	Hash    string `json:"hash"`
}

const summaryCapRunes = 200

func hashEntry(e Entry) string {
	h := sha256.New()
	// Length-prefixed fields: no boundary ambiguity between links.
	for _, f := range []string{fmt.Sprint(e.Seq), e.Time, e.Kind, e.Name, e.Summary, e.Prev} {
		fmt.Fprintf(h, "%d:%s|", len(f), f)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// safeSummary redacts secrets and caps length before disk. If the
// text still looks secret-shaped after redaction, only a marker
// is stored: the chain proves something happened, never what the
// secret was.
func safeSummary(s string) string {
	s = memory.RedactSecrets(strings.TrimSpace(s))
	if memory.LooksSecretText(s) {
		return "[resumen omitido: forma de secreto]"
	}
	r := []rune(s)
	if len(r) > summaryCapRunes {
		s = string(r[:summaryCapRunes]) + "…"
	}
	return s
}

// Chain is an open audit file. Safe for concurrent appends.
type Chain struct {
	mu   sync.Mutex
	path string
	seq  int64
	head string
}

// Open loads the existing chain head (verifying it first: a broken
// chain is never extended silently) or starts a new one.
func Open(path string) (*Chain, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	c := &Chain{path: path}
	entries, err := readEntries(path)
	if err != nil {
		return nil, err
	}
	if bad, err := verifyEntries(entries); err != nil {
		return nil, fmt.Errorf("cadena de auditoría rota en seq %d: %w", bad, err)
	}
	if n := len(entries); n > 0 {
		c.seq = entries[n-1].Seq
		c.head = entries[n-1].Hash
	}
	return c, nil
}

// Append adds one turn/tool entry chained to the current head and
// fsyncs before returning: confirmed means on disk.
func (c *Chain) Append(kind, name, summary string) (Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Lock de archivo entre procesos (Ola 1: seq rota con varios
	// Chase en paralelo compartiendo cadena). Bajo el lock se
	// relee la cabeza real de disco: otro proceso pudo anexar.
	unlock, err := lockChainFile(c.path)
	if err != nil {
		return Entry{}, err
	}
	defer unlock()
	if entries, rerr := readEntries(c.path); rerr == nil {
		if bad, verr := verifyEntries(entries); verr != nil {
			return Entry{}, fmt.Errorf("cadena de auditoría rota en seq %d: %w", bad, verr)
		}
		if n := len(entries); n > 0 {
			c.seq, c.head = entries[n-1].Seq, entries[n-1].Hash
		} else {
			c.seq, c.head = 0, ""
		}
	} else {
		return Entry{}, rerr
	}
	e := Entry{
		Seq: c.seq + 1, Time: time.Now().UTC().Format(time.RFC3339),
		Kind: kind, Name: name, Summary: safeSummary(summary), Prev: c.head,
	}
	e.Hash = hashEntry(e)
	line, err := json.Marshal(e)
	if err != nil {
		return Entry{}, err
	}
	f, err := os.OpenFile(c.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return Entry{}, err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return Entry{}, err
	}
	if err := f.Sync(); err != nil {
		return Entry{}, err
	}
	c.seq, c.head = e.Seq, e.Hash
	return e, nil
}

// Head returns the last hash and sequence, for anchoring elsewhere.
func (c *Chain) Head() (string, int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.head, c.seq
}

func readEntries(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, fmt.Errorf("línea %d ilegible: %w", lineNo, err)
		}
		entries = append(entries, e)
	}
	return entries, sc.Err()
}

func verifyEntries(entries []Entry) (int64, error) {
	prev := ""
	for i, e := range entries {
		if e.Seq != int64(i+1) {
			return e.Seq, fmt.Errorf("secuencia rota: esperaba %d, llegó %d (borrado o reorden)", i+1, e.Seq)
		}
		if e.Prev != prev {
			return e.Seq, fmt.Errorf("prev no encadena con la entrada anterior")
		}
		if hashEntry(e) != e.Hash {
			return e.Seq, fmt.Errorf("hash no coincide: entrada alterada")
		}
		if memory.LooksSecretText(e.Summary) {
			return e.Seq, fmt.Errorf("el resumen guardado tiene forma de secreto")
		}
		prev = e.Hash
	}
	return 0, nil
}

// VerifyFile re-reads the chain from disk and reports the first
// broken sequence, or 0 when the whole chain is intact.
func VerifyFile(path string) (badSeq int64, count int, err error) {
	entries, err := readEntries(path)
	if err != nil {
		return 0, 0, err
	}
	bad, verr := verifyEntries(entries)
	return bad, len(entries), verr
}

// lockChainFile toma un lock exclusivo portable (O_EXCL) sobre
// path+".lock" con espera acotada y robo de lock huérfano viejo:
// varios procesos Chase anexando a la vez no rompen la secuencia.
func lockChainFile(path string) (func(), error) {
	lockPath := path + ".lock"
	deadline := time.Now().Add(15 * time.Second)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			fmt.Fprintf(f, "%d\n", os.Getpid())
			f.Close()
			return func() { os.Remove(lockPath) }, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		if st, serr := os.Stat(lockPath); serr == nil && time.Since(st.ModTime()) > 30*time.Second {
			os.Remove(lockPath) // huérfano de un proceso caído
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("cadena de auditoría ocupada por otro proceso (lock %s)", lockPath)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

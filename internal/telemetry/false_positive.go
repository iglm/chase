// Package telemetry records deterministic-router false positives
// without ever storing the user's private text: only the tool name,
// a count and the last-seen time. A tool the user keeps correcting
// must clear a higher confidence bar before it fires again.
package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

var correctionSignals = []string{
	"no me referia a eso", "eso no fue lo que pedi", "no era eso",
	"mal entendido", "no pedi ese calculo", "ese no es el tema",
	"ese no era el calculo", "no uses herramienta", "no calcules eso",
	"cancela eso no era",
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")

func norm(s string) string {
	s = accents.Replace(strings.ToLower(strings.TrimSpace(s)))
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune("¿?¡!.,;:()\"'«»", r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// DetectUserCorrection reports whether the reply rectifies the
// immediately previous deterministic answer.
func DetectUserCorrection(reply string) bool {
	q := norm(reply)
	for _, sig := range correctionSignals {
		if q == sig || strings.HasPrefix(q, sig+" ") || strings.Contains(" "+q+" ", " "+sig+" ") {
			return true
		}
	}
	return false
}

// AdjustedThreshold raises the firing bar by 5 per recent false
// positive, capped at 92 so a fixed tool can still earn its way back.
func AdjustedThreshold(base, recentFalsePositives int) int {
	if recentFalsePositives <= 0 {
		return base
	}
	if bumped := base + recentFalsePositives*5; bumped < 92 {
		return bumped
	}
	return 92
}

// Entry is one tool's false-positive tally. No user text, ever.
type Entry struct {
	Tool     string    `json:"tool"`
	Count    int       `json:"count"`
	LastSeen time.Time `json:"last_seen"`
}

// Store persists tallies in one versioned JSON file (0600, atomic).
type Store struct{ Path string }

type disk struct {
	SchemaVersion int     `json:"schema_version"`
	Entries       []Entry `json:"entries"`
}

func (s *Store) load() disk {
	d := disk{SchemaVersion: 1}
	if s.Path == "" {
		return d
	}
	raw, err := os.ReadFile(s.Path)
	if err != nil {
		return d
	}
	_ = json.Unmarshal(raw, &d)
	if d.SchemaVersion == 0 {
		d.SchemaVersion = 1
	}
	return d
}

// Record increments the tally for tool and returns the new count.
func (s *Store) Record(tool string, now time.Time) (int, error) {
	d := s.load()
	count := 0
	found := false
	for i := range d.Entries {
		if d.Entries[i].Tool == tool {
			d.Entries[i].Count++
			d.Entries[i].LastSeen = now.UTC()
			count = d.Entries[i].Count
			found = true
		}
	}
	if !found {
		d.Entries = append(d.Entries, Entry{Tool: tool, Count: 1, LastSeen: now.UTC()})
		count = 1
	}
	if s.Path == "" {
		return count, nil
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return count, err
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return count, err
	}
	return count, statefile.WriteAtomic(s.Path, raw)
}

// Count returns the tally for tool (0 when unknown).
func (s *Store) Count(tool string) int {
	for _, e := range s.load().Entries {
		if e.Tool == tool {
			return e.Count
		}
	}
	return 0
}

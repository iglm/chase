// Package microbe applies bacterial design principles to Chase as
// deterministic Go mechanisms (standard library only, 0 tokens).
//
// Chase is already bacterium-like: a tiny core (~36 MB RAM measured),
// local deterministic "enzymes" (tools) before any model call, and
// survival on USB, Termux, gateways and desktops. This package turns
// the metaphor into verifiable mechanisms instead of decoration:
//
//   - Endospore: a dormant, checksummed minimal state that revives
//     intact on another machine and refuses tampered copies.
//   - Plasmid: a transferable skill pack (horizontal gene transfer)
//     accepted only after restriction-modification style checks:
//     declared capabilities must be on the host allowlist and the
//     payload hash must match its manifest.
//   - Quorum sensing: instances act only when enough independent
//     signals agree, instead of one noisy copy deciding alone.
//   - CRISPR memory: hashes of known-bad patterns are remembered
//     and matched later without storing the harmful content itself.
//   - Chemotaxis: move toward the strongest useful signal (source,
//     model, route) by measured gradient, not by habit.
//
// Principles already present elsewhere in Chase (documented in
// docs/diseno-bacteriano.md): minimal genome (stdlib core), binary
// fission (USB clone), persister cells (standby instance), efflux
// pumps (privacy scanner expelling secrets), symbiosis (the model
// is the host; Chase is the microbiome that does the local work),
// biofilm (local index/cache layer), operons (tool groups activated
// together) and antibiotic resistance (provider fallback chain).
package microbe

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------- Endospore: dormant minimal state ----------

// Spore is a dormant snapshot: the smallest state needed to revive
// a Chase instance elsewhere (identity, role, pointers), never
// secrets. The checksum makes tampering detectable before revival.
type Spore struct {
	Version   int               `json:"version"`
	Instance  string            `json:"instance"`
	Role      string            `json:"role"` // active, standby, off
	CreatedAt time.Time         `json:"created_at"`
	State     map[string]string `json:"state"`
	Checksum  string            `json:"checksum"`
}

var secretKeys = []string{"key", "token", "secret", "password", "clave", "api_key"}

// Sporulate packs state into a dormant spore. It refuses secret-like
// keys: a spore travels (USB, backup, another machine), so like a
// real endospore it carries only what is needed to revive, never
// credentials.
func Sporulate(instance, role string, state map[string]string, now time.Time) (Spore, error) {
	for k := range state {
		lk := strings.ToLower(k)
		for _, s := range secretKeys {
			if strings.Contains(lk, s) {
				return Spore{}, fmt.Errorf("espora rechazada: la clave %q parece un secreto y una espora viaja sin credenciales", k)
			}
		}
	}
	sp := Spore{Version: 1, Instance: instance, Role: role, CreatedAt: now.UTC(), State: state}
	sp.Checksum = sp.compute()
	return sp, nil
}

func (s Spore) compute() string {
	keys := make([]string, 0, len(s.State))
	for k := range s.State {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	fmt.Fprintf(h, "v%d|%s|%s|%s|", s.Version, s.Instance, s.Role, s.CreatedAt.Format(time.RFC3339))
	for _, k := range keys {
		fmt.Fprintf(h, "%s=%s;", k, s.State[k])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Germinate verifies a spore before revival. A tampered or truncated
// spore does not revive halfway: it is rejected whole.
func (s Spore) Germinate() error {
	if s.Version != 1 {
		return fmt.Errorf("espora de version %d no soportada", s.Version)
	}
	if s.Checksum == "" || s.Checksum != s.compute() {
		return errors.New("espora alterada: el checksum no coincide, no se revive")
	}
	return nil
}

// Marshal renders the spore as compact JSON for USB/backup transport.
func (s Spore) Marshal() ([]byte, error) { return json.Marshal(s) }

// UnmarshalSpore parses and verifies a transported spore.
func UnmarshalSpore(b []byte) (Spore, error) {
	var s Spore
	if err := json.Unmarshal(b, &s); err != nil {
		return Spore{}, err
	}
	return s, s.Germinate()
}

// ---------- Plasmid: horizontal transfer with restriction ----------

// Plasmid is a transferable skill pack manifest. Bacteria exchange
// plasmids freely, but restriction-modification systems cut foreign
// DNA that is not properly marked; Chase does the same: a plasmid
// is accepted only if every capability it asks for is allowlisted
// by the host and its payload hash matches the manifest.
type Plasmid struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"` // e.g. read-files, charts, fieldwork
	PayloadHash  string   `json:"payload_hash"` // sha256 hex of the payload
}

// AcceptPlasmid is the restriction check before horizontal transfer.
func AcceptPlasmid(p Plasmid, payload []byte, allowed map[string]bool) error {
	if p.Name == "" || p.Version == "" {
		return errors.New("plasmido sin nombre o version: rechazado")
	}
	sum := sha256.Sum256(payload)
	if hex.EncodeToString(sum[:]) != strings.ToLower(p.PayloadHash) {
		return errors.New("plasmido alterado: el hash no coincide con el manifiesto (restriccion)")
	}
	for _, c := range p.Capabilities {
		if !allowed[c] {
			return fmt.Errorf("plasmido %s pide la capacidad %q no permitida en este huesped (restriccion)", p.Name, c)
		}
	}
	return nil
}

// ---------- Quorum sensing ----------

// Quorum decides only when at least Threshold independent signals
// agree. One instance shouting is noise; a quorum is a decision.
// Honest scope (M-258): the vote already wired in production is
// swarm.Quorum (independent workers agreeing); this signal counter
// is the standby-promotion primitive and stays library-only until a
// real multi-instance promotion flow exists — Chase has standby
// copies (CHASE_TELEGRAM_ROLE) but no automatic promotion yet, and
// inventing one here would be decoration.
type Quorum struct {
	Threshold int
	signals   map[string]bool
}

func NewQuorum(threshold int) *Quorum {
	if threshold < 1 {
		threshold = 1
	}
	return &Quorum{Threshold: threshold, signals: map[string]bool{}}
}

// Signal records one independent source agreeing. The same source
// signalling twice still counts once, like one cell secreting more
// autoinducer does not fake a population.
func (q *Quorum) Signal(source string) bool {
	q.signals[source] = true
	return q.Reached()
}

func (q *Quorum) Reached() bool { return len(q.signals) >= q.Threshold }
func (q *Quorum) Count() int    { return len(q.signals) }

// ---------- CRISPR memory ----------

// CRISPR remembers hashes of known-bad patterns (spacers) and
// recognises them later without storing the harmful content.
type CRISPR struct {
	mu      sync.Mutex
	spacers map[string]string // hash -> label
}

func NewCRISPR() *CRISPR { return &CRISPR{spacers: map[string]string{}} }

func spacerHash(pattern string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(pattern))))
	return hex.EncodeToString(sum[:])
}

// Learn stores a spacer for a bad pattern under a human label.
func (c *CRISPR) Learn(pattern, label string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.spacers[spacerHash(pattern)] = label
}

// Match reports whether content contains a remembered bad pattern,
// returning its label. Matching is by hash of the normalised
// pattern appearing in the normalised content.
func (c *CRISPR) Match(content string, patterns map[string]string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	lower := strings.ToLower(content)
	for pattern, label := range patterns {
		if _, known := c.spacers[spacerHash(pattern)]; known && strings.Contains(lower, strings.ToLower(pattern)) {
			return label, true
		}
	}
	return "", false
}

// ---------- Chemotaxis ----------

// Gradient is one measured signal source (provider, route, folder).
type Gradient struct {
	Name  string
	Score float64 // higher = more attractant (cheaper, faster, fresher)
	Cost  float64 // higher = more repellent (price, latency, risk)
}

// Chemotaxis picks the best net gradient (score-cost). Bacteria do
// not plan routes; they climb measured gradients. Ties break by
// name so the choice is deterministic and testable.
func Chemotaxis(gs []Gradient) (Gradient, bool) {
	if len(gs) == 0 {
		return Gradient{}, false
	}
	sorted := append([]Gradient(nil), gs...)
	sort.Slice(sorted, func(i, j int) bool {
		ni, nj := sorted[i].Score-sorted[i].Cost, sorted[j].Score-sorted[j].Cost
		if ni != nj {
			return ni > nj
		}
		return sorted[i].Name < sorted[j].Name
	})
	return sorted[0], true
}

// RankGradients orders every gradient best-first by net gradient
// (score-cost); ties break by lower cost, then name, so the full
// ordering is deterministic. Chemotaxis is RankGradients[0]; the
// fallback-chain walk uses the whole ranking (healthy endpoints
// attract, endpoints in circuit-breaker cooldown repel).
func RankGradients(gs []Gradient) []Gradient {
	out := append([]Gradient(nil), gs...)
	sort.SliceStable(out, func(i, j int) bool {
		ni, nj := out[i].Score-out[i].Cost, out[j].Score-out[j].Cost
		if ni != nj {
			return ni > nj
		}
		if out[i].Cost != out[j].Cost {
			return out[i].Cost < out[j].Cost
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Count reports how many spacers (bad-pattern hashes) are remembered.
func (c *CRISPR) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.spacers)
}

// Spacers exports the remembered hashes (hash -> label) for
// persistence. Only hashes travel: never the harmful content.
func (c *CRISPR) Spacers() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]string, len(c.spacers))
	for h, label := range c.spacers {
		out[h] = label
	}
	return out
}

// LoadSpacers restores previously exported spacer hashes.
func (c *CRISPR) LoadSpacers(spacers map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for h, label := range spacers {
		c.spacers[h] = label
	}
}

// Package opsverify is Chase's operational verification core: mission
// leases (one owner at a time, with expiry), a watchdog that judges
// real progress rather than mere process liveness, and verdicts bound
// to SHA-256 evidence where the producer can never approve its own
// work. Stdlib only, file-backed, 0 tokens: state lives in one JSON
// file written atomically under a cross-process lockfile.
package opsverify

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrLeaseHeld        = errors.New("opsverify: lease held by another owner")
	ErrLeaseNotFound    = errors.New("opsverify: lease not found")
	ErrBadToken         = errors.New("opsverify: token does not match lease")
	ErrLeaseExpired     = errors.New("opsverify: lease expired")
	ErrSelfApproval     = errors.New("opsverify: producer cannot verify its own work")
	ErrNoEvidence       = errors.New("opsverify: verdict requires SHA-256 evidence")
	ErrEvidenceMismatch = errors.New("opsverify: evidence SHA-256 mismatch")
	ErrLockTimeout      = errors.New("opsverify: lock timeout")
)

// Defaults mirror the house rules: a mission with no real progress for
// 25 minutes is frozen, however alive its process claims to be.
const (
	DefaultStaleAfter  = 25 * time.Minute
	DefaultLeaseTTL    = 30 * time.Minute
	DefaultLockTimeout = 5 * time.Second
	lockStaleAfter     = 30 * time.Second
)

// Evidence binds a claim to a file by content hash, not by name.
type Evidence struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Note   string `json:"note,omitempty"`
}

// HashBytes returns the hex SHA-256 of b.
func HashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// HashFile returns the hex SHA-256 of the file at path.
func HashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// EvidenceFor builds evidence for a file by hashing it now.
func EvidenceFor(path, note string) (Evidence, error) {
	sum, err := HashFile(path)
	if err != nil {
		return Evidence{}, err
	}
	return Evidence{Path: path, SHA256: sum, Note: note}, nil
}

// VerifyEvidence re-hashes the file and compares against the recorded
// SHA-256. A missing file or a changed byte both fail verification.
func VerifyEvidence(ev Evidence) (actual string, err error) {
	if ev.Path == "" || len(ev.SHA256) != 64 {
		return "", fmt.Errorf("%w: malformed evidence %+v", ErrEvidenceMismatch, ev)
	}
	actual, err = HashFile(ev.Path)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(actual, ev.SHA256) {
		return actual, fmt.Errorf("%w: %s recorded %s actual %s",
			ErrEvidenceMismatch, ev.Path, ev.SHA256, actual)
	}
	return actual, nil
}

// Lease grants one owner exclusive work on one mission until ExpiresAt.
// LastSeenAt is liveness (heartbeat); LastProgressAt is real progress.
// The watchdog trusts only the latter.
type Lease struct {
	MissionID      string    `json:"mission_id"`
	Owner          string    `json:"owner"`
	Token          string    `json:"token"`
	AcquiredAt     time.Time `json:"acquired_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	LastSeenAt     time.Time `json:"last_seen_at"`
	LastProgressAt time.Time `json:"last_progress_at"`
	ProgressSeq    int       `json:"progress_seq"`
	ProgressNote   string    `json:"progress_note,omitempty"`
	// ProgressHash chains progress reports: sha256(prev|seq|note|at),
	// so a rewritten history does not verify against the last hash.
	ProgressHash string `json:"progress_hash,omitempty"`
}

// Expired reports whether the lease deadline has passed at now.
func (l Lease) Expired(now time.Time) bool { return !now.Before(l.ExpiresAt) }

// Decision is a verifier's verdict on a producer's work.
type Decision string

const (
	Approve Decision = "approve"
	Reject  Decision = "reject"
	Block   Decision = "block"
)

// Verdict is a recorded, evidence-bound judgement. Producer and
// Verifier must differ; every evidence hash must verify at record time.
type Verdict struct {
	MissionID string     `json:"mission_id"`
	Producer  string     `json:"producer"`
	Verifier  string     `json:"verifier"`
	Decision  Decision   `json:"decision"`
	Reason    string     `json:"reason,omitempty"`
	Evidence  []Evidence `json:"evidence"`
	At        time.Time  `json:"at"`
	// Hash seals the verdict: sha256 over its canonical fields and
	// evidence hashes, so later edits are detectable via Verify.
	Hash string `json:"hash"`
}

func (v Verdict) seal() string {
	parts := []string{v.MissionID, v.Producer, v.Verifier, string(v.Decision),
		v.Reason, v.At.UTC().Format(time.RFC3339Nano)}
	for _, ev := range v.Evidence {
		parts = append(parts, ev.Path, strings.ToLower(ev.SHA256))
	}
	return HashBytes([]byte(strings.Join(parts, "|")))
}

// Verify re-checks the seal and every evidence hash against disk.
func (v Verdict) Verify() error {
	if v.Hash == "" || v.Hash != v.seal() {
		return fmt.Errorf("%w: verdict seal broken for %s", ErrEvidenceMismatch, v.MissionID)
	}
	if v.Producer == v.Verifier {
		return ErrSelfApproval
	}
	if len(v.Evidence) == 0 {
		return ErrNoEvidence
	}
	for _, ev := range v.Evidence {
		if _, err := VerifyEvidence(ev); err != nil {
			return err
		}
	}
	return nil
}

type diskState struct {
	SchemaVersion int              `json:"schema_version"`
	Leases        map[string]Lease `json:"leases"`
	Verdicts      []Verdict        `json:"verdicts,omitempty"`
}

// Store is a file-backed lease/verdict store. Now is injectable for tests.
type Store struct {
	Path string
	Now  func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Store) load() (*diskState, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return &diskState{SchemaVersion: 1, Leases: map[string]Lease{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var st diskState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("opsverify: corrupt state %s: %w", s.Path, err)
	}
	if st.Leases == nil {
		st.Leases = map[string]Lease{}
	}
	return &st, nil
}

func (s *Store) save(st *diskState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(s.Path, append(data, '\n'))
}

// mutate runs fn under the cross-process lock and persists on success.
// The write is verified by re-reading: a lease or verdict is only
// reported stored once it is actually on disk (anti false-registration).
func (s *Store) mutate(fn func(*diskState) error) error {
	return withLock(s.Path, DefaultLockTimeout, func() error {
		st, err := s.load()
		if err != nil {
			return err
		}
		if err := fn(st); err != nil {
			return err
		}
		if err := s.save(st); err != nil {
			return err
		}
		_, err = s.load()
		return err
	})
}

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Acquire takes the lease for missionID. It fails with ErrLeaseHeld
// while another owner's lease is unexpired; an expired lease may be
// taken over. The same owner re-acquiring renews and keeps progress.
func (s *Store) Acquire(missionID, owner string, ttl time.Duration) (Lease, error) {
	if missionID == "" || owner == "" {
		return Lease{}, errors.New("opsverify: mission and owner are required")
	}
	if ttl <= 0 {
		ttl = DefaultLeaseTTL
	}
	now := s.now()
	var out Lease
	err := s.mutate(func(st *diskState) error {
		if cur, ok := st.Leases[missionID]; ok && !cur.Expired(now) {
			if cur.Owner != owner {
				return fmt.Errorf("%w: %s held by %s until %s",
					ErrLeaseHeld, missionID, cur.Owner, cur.ExpiresAt.Format(time.RFC3339))
			}
			cur.ExpiresAt = now.Add(ttl)
			cur.LastSeenAt = now
			st.Leases[missionID] = cur
			out = cur
			return nil
		}
		tok, err := newToken()
		if err != nil {
			return err
		}
		out = Lease{MissionID: missionID, Owner: owner, Token: tok,
			AcquiredAt: now, ExpiresAt: now.Add(ttl),
			LastSeenAt: now, LastProgressAt: now}
		st.Leases[missionID] = out
		return nil
	})
	return out, err
}

func (s *Store) withLease(missionID, token string, fn func(*Lease, time.Time) error) (Lease, error) {
	now := s.now()
	var out Lease
	err := s.mutate(func(st *diskState) error {
		cur, ok := st.Leases[missionID]
		if !ok {
			return ErrLeaseNotFound
		}
		if token == "" || cur.Token != token {
			return ErrBadToken
		}
		if cur.Expired(now) {
			return ErrLeaseExpired
		}
		if err := fn(&cur, now); err != nil {
			return err
		}
		st.Leases[missionID] = cur
		out = cur
		return nil
	})
	return out, err
}

// Renew extends the lease deadline. It proves liveness, not progress.
func (s *Store) Renew(missionID, token string, ttl time.Duration) (Lease, error) {
	if ttl <= 0 {
		ttl = DefaultLeaseTTL
	}
	return s.withLease(missionID, token, func(l *Lease, now time.Time) error {
		l.ExpiresAt = now.Add(ttl)
		l.LastSeenAt = now
		return nil
	})
}

// Heartbeat records liveness only; it deliberately does not move
// LastProgressAt, so a live-but-stuck worker still trips the watchdog.
func (s *Store) Heartbeat(missionID, token string) (Lease, error) {
	return s.withLease(missionID, token, func(l *Lease, now time.Time) error {
		l.LastSeenAt = now
		return nil
	})
}

// ReportProgress records real progress: a note plus optional evidence
// whose hashes must verify now. It advances the hash chain.
func (s *Store) ReportProgress(missionID, token, note string, evidence ...Evidence) (Lease, error) {
	if strings.TrimSpace(note) == "" {
		return Lease{}, errors.New("opsverify: progress requires a note describing what changed")
	}
	for _, ev := range evidence {
		if _, err := VerifyEvidence(ev); err != nil {
			return Lease{}, err
		}
	}
	return s.withLease(missionID, token, func(l *Lease, now time.Time) error {
		l.ProgressSeq++
		l.LastProgressAt = now
		l.LastSeenAt = now
		l.ProgressNote = note
		chain := fmt.Sprintf("%s|%d|%s|%s", l.ProgressHash, l.ProgressSeq,
			note, now.UTC().Format(time.RFC3339Nano))
		for _, ev := range evidence {
			chain += "|" + strings.ToLower(ev.SHA256)
		}
		l.ProgressHash = HashBytes([]byte(chain))
		return nil
	})
}

// Release drops the lease. Only the token holder may release it.
func (s *Store) Release(missionID, token string) error {
	return s.mutate(func(st *diskState) error {
		cur, ok := st.Leases[missionID]
		if !ok {
			return ErrLeaseNotFound
		}
		if token == "" || cur.Token != token {
			return ErrBadToken
		}
		delete(st.Leases, missionID)
		return nil
	})
}

// Lease returns the current lease for a mission, if any.
func (s *Store) Lease(missionID string) (Lease, bool, error) {
	st, err := s.load()
	if err != nil {
		return Lease{}, false, err
	}
	l, ok := st.Leases[missionID]
	return l, ok, nil
}

// Health is the watchdog's judgement of one lease.
type Health string

const (
	Healthy         Health = "healthy"
	StaleNoProgress Health = "stale_no_progress"
	LeaseExpired    Health = "lease_expired"
)

// Finding is one watchdog result, with the ages that justify it.
type Finding struct {
	Lease         Lease
	Health        Health
	SinceProgress time.Duration
	SinceSeen     time.Duration
	Reason        string
}

// Watchdog judges every lease at now: expired first, then no real
// progress within staleAfter (heartbeats do not save it), else healthy.
// Findings are sorted by mission ID for deterministic reports.
func (s *Store) Watchdog(now time.Time, staleAfter time.Duration) ([]Finding, error) {
	if staleAfter <= 0 {
		staleAfter = DefaultStaleAfter
	}
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(st.Leases))
	for id := range st.Leases {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	findings := make([]Finding, 0, len(ids))
	for _, id := range ids {
		l := st.Leases[id]
		f := Finding{Lease: l, SinceProgress: now.Sub(l.LastProgressAt),
			SinceSeen: now.Sub(l.LastSeenAt)}
		switch {
		case l.Expired(now):
			f.Health = LeaseExpired
			f.Reason = fmt.Sprintf("lease expired at %s; takeover allowed",
				l.ExpiresAt.Format(time.RFC3339))
		case f.SinceProgress >= staleAfter:
			f.Health = StaleNoProgress
			f.Reason = fmt.Sprintf("no real progress for %s (limit %s) despite last heartbeat %s ago",
				f.SinceProgress.Round(time.Second), staleAfter, f.SinceSeen.Round(time.Second))
		default:
			f.Health = Healthy
			f.Reason = fmt.Sprintf("progress %s ago (seq %d)", f.SinceProgress.Round(time.Second), l.ProgressSeq)
		}
		findings = append(findings, f)
	}
	return findings, nil
}

// ReapExpired removes expired leases and returns their mission IDs,
// so a scheduler can re-announce those missions instead of losing them.
func (s *Store) ReapExpired(now time.Time) ([]string, error) {
	var reaped []string
	err := s.mutate(func(st *diskState) error {
		for id, l := range st.Leases {
			if l.Expired(now) {
				delete(st.Leases, id)
				reaped = append(reaped, id)
			}
		}
		sort.Strings(reaped)
		return nil
	})
	return reaped, err
}

// RecordVerdict validates and stores a verdict: producer != verifier,
// decision known, at least one evidence item, every SHA-256 verifying
// against disk at record time. The stored verdict is sealed.
func (s *Store) RecordVerdict(v Verdict) (Verdict, error) {
	if v.MissionID == "" || v.Producer == "" || v.Verifier == "" {
		return Verdict{}, errors.New("opsverify: mission, producer and verifier are required")
	}
	if v.Producer == v.Verifier {
		return Verdict{}, ErrSelfApproval
	}
	switch v.Decision {
	case Approve, Reject, Block:
	default:
		return Verdict{}, fmt.Errorf("opsverify: unknown decision %q", v.Decision)
	}
	if len(v.Evidence) == 0 {
		return Verdict{}, ErrNoEvidence
	}
	for _, ev := range v.Evidence {
		if _, err := VerifyEvidence(ev); err != nil {
			return Verdict{}, err
		}
	}
	if v.At.IsZero() {
		v.At = s.now()
	}
	v.Hash = v.seal()
	err := s.mutate(func(st *diskState) error {
		st.Verdicts = append(st.Verdicts, v)
		return nil
	})
	return v, err
}

// Verdicts returns recorded verdicts, optionally filtered by mission.
func (s *Store) Verdicts(missionID string) ([]Verdict, error) {
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	var out []Verdict
	for _, v := range st.Verdicts {
		if missionID == "" || v.MissionID == missionID {
			out = append(out, v)
		}
	}
	return out, nil
}

// LatestVerdict returns the most recent verdict for a mission.
func (s *Store) LatestVerdict(missionID string) (Verdict, bool, error) {
	vs, err := s.Verdicts(missionID)
	if err != nil || len(vs) == 0 {
		return Verdict{}, false, err
	}
	return vs[len(vs)-1], true, nil
}

// --- small stdlib file helpers (duplicated per package by design) ---

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	_ = os.Chmod(path, 0o600)
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// withLock holds an O_EXCL lockfile next to path; a lock older than
// lockStaleAfter is considered abandoned and stolen. Fails loud with
// ErrLockTimeout instead of hanging a chat turn forever.
func withLock(path string, timeout time.Duration, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	lockPath := path + ".lock"
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			fmt.Fprintf(f, "%d %s\n", os.Getpid(), time.Now().Format(time.RFC3339Nano))
			f.Close()
			defer os.Remove(lockPath)
			return fn()
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if info, serr := os.Stat(lockPath); serr == nil &&
			time.Since(info.ModTime()) > lockStaleAfter {
			_ = os.Remove(lockPath) // abandoned lock; retry acquisition
			continue
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: %s", ErrLockTimeout, lockPath)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

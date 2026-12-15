package telegram

// Owner-approved access (pairing), Hermes/OpenClaw style: a stranger
// who sends /start gets a one-time pairing code and a pending
// request; the owner approves or denies it from Telegram itself
// (/approve CODE, /deny CODE, /revoke ID, /pending, /users) or from
// the server CLI (chase -telegram-approve ...). Nobody needs Muse
// or an env edit + restart to let a new person in, and strangers
// still cost 0 tokens: pairing never reaches the agent core.
//
// State lives in one JSON file (default next to the ledger,
// CHASE_TELEGRAM_ACCESS_PATH overrides) written atomically with
// mode 0600. Pairing codes are stored only as SHA-256 hashes and
// expire after PairingTTL. Env allowlist/owners
// (CHASE_TELEGRAM_ALLOWED_IDS / CHASE_TELEGRAM_OWNER_IDS) always
// count and cannot be revoked from chat.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// PairingTTL is how long a pairing code stays valid.
const PairingTTL = 30 * time.Minute

// MaxPending caps simultaneous pairing requests (anti-spam).
const MaxPending = 20

// Failed pairing attempts per user ID: a request the owner denies
// or that expires unapproved counts as a failure; after
// MaxPairingFailures within PairingFailureWindow the ID cannot
// open new requests until the failures expire, so a stranger
// cannot spam owner notifications by repeating /start after every
// denial. The owner can always still /approve the bare ID, which
// also clears the failures.
const (
	MaxPairingFailures   = 3
	PairingFailureWindow = 24 * time.Hour
)

var (
	ErrNoPending      = errors.New("no hay una solicitud pendiente con ese código o ID")
	ErrPendingFull    = errors.New("demasiadas solicitudes pendientes; el dueño debe aprobar o negar alguna primero")
	ErrIsOwner        = errors.New("ese ID es dueño y no se puede revocar desde el chat")
	ErrPairingBlocked = errors.New("demasiados intentos de acceso fallidos para ese ID; espera a que venzan")
)

// PendingRequest is one pairing request awaiting the owner.
type PendingRequest struct {
	UserID    int64     `json:"user_id"`
	ChatID    int64     `json:"chat_id"`
	CodeHash  string    `json:"code_hash"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// PairingFailure counts one ID's denied/expired pairing attempts.
// ExpiresAt slides forward on each new failure; once it passes,
// the count is forgotten.
type PairingFailure struct {
	UserID    int64     `json:"user_id"`
	Count     int       `json:"count"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AccessState is the persisted access file.
type AccessState struct {
	Owners   []int64          `json:"owners,omitempty"`
	Approved []int64          `json:"approved,omitempty"`
	Pending  []PendingRequest `json:"pending,omitempty"`
	Failures []PairingFailure `json:"failures,omitempty"`
}

// recordFailure adds one failed attempt for userID at now.
func (st *AccessState) recordFailure(userID int64, now time.Time) {
	for i := range st.Failures {
		if st.Failures[i].UserID == userID {
			st.Failures[i].Count++
			st.Failures[i].ExpiresAt = now.Add(PairingFailureWindow)
			return
		}
	}
	st.Failures = append(st.Failures, PairingFailure{
		UserID: userID, Count: 1, ExpiresAt: now.Add(PairingFailureWindow),
	})
}

func (st *AccessState) clearFailures(userID int64) {
	kept := st.Failures[:0]
	for _, f := range st.Failures {
		if f.UserID != userID {
			kept = append(kept, f)
		}
	}
	st.Failures = kept
}

// pairingBlocked: expired failures are already pruned by Load.
func (st *AccessState) pairingBlocked(userID int64) bool {
	for _, f := range st.Failures {
		if f.UserID == userID {
			return f.Count >= MaxPairingFailures
		}
	}
	return false
}

// AccessStore guards the access file with a cross-process lockfile so
// the bot and the server CLI can both mutate it safely.
type AccessStore struct {
	Path string
	Now  func() time.Time // tests
}

func (s *AccessStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return hex.EncodeToString(sum[:])
}

// newPairingCode returns an 8-char code from an unambiguous alphabet.
func newPairingCode() (string, error) {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	out := make([]byte, 8)
	for i, b := range raw {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}

func containsID(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func removeID(ids []int64, id int64) []int64 {
	out := ids[:0]
	for _, v := range ids {
		if v != id {
			out = append(out, v)
		}
	}
	return out
}

// lock takes the lockfile, retrying briefly; a stale lock (>10s) is
// stolen so a crashed CLI never wedges the bot.
func (s *AccessStore) lock() (func(), error) {
	if s.Path == "" {
		return func() {}, nil
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return nil, err
	}
	lockPath := s.Path + ".lock"
	deadline := time.Now().Add(5 * time.Second)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if st, serr := os.Stat(lockPath); serr == nil && time.Since(st.ModTime()) > 10*time.Second {
			_ = os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("access store ocupado: %s", lockPath)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// Load reads the state (missing file = empty). Expired pending
// requests are dropped in memory; they are pruned on next save.
func (s *AccessStore) Load() (AccessState, error) {
	var st AccessState
	if s.Path == "" {
		return st, nil
	}
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, fmt.Errorf("access store ilegible %s: %w", s.Path, err)
	}
	now := s.now()
	keptF := st.Failures[:0]
	for _, f := range st.Failures {
		if now.Before(f.ExpiresAt) {
			keptF = append(keptF, f)
		}
	}
	st.Failures = keptF
	kept := st.Pending[:0]
	for _, p := range st.Pending {
		if now.Before(p.ExpiresAt) {
			kept = append(kept, p)
		} else {
			// Expired unapproved = failed attempt. Counted in
			// this in-memory copy; persisted on the next save,
			// and the pending row leaves the file with that
			// same save, so it is never counted twice.
			st.recordFailure(p.UserID, now)
		}
	}
	st.Pending = kept
	return st, nil
}

func (s *AccessStore) save(st AccessState) error {
	if s.Path == "" {
		return nil
	}
	sort.Slice(st.Owners, func(i, j int) bool { return st.Owners[i] < st.Owners[j] })
	sort.Slice(st.Approved, func(i, j int) bool { return st.Approved[i] < st.Approved[j] })
	sort.Slice(st.Failures, func(i, j int) bool { return st.Failures[i].UserID < st.Failures[j].UserID })
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	// Unique-temp atomic write: the old fixed ".tmp" name let two
	// processes (bot + CLI) tear each other's save.
	return statefile.WriteAtomic(s.Path, append(data, '\n'))
}

// mutate loads fresh state under the lock, applies fn, saves.
func (s *AccessStore) mutate(fn func(*AccessState) error) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	st, err := s.Load()
	if err != nil {
		return err
	}
	if err := fn(&st); err != nil {
		return err
	}
	return s.save(st)
}

// RequestPairing creates (or reuses) a pending request for userID.
// Returns the code to show the requester; empty code + reused=true
// when an unexpired request already exists (code shown only once,
// so a stranger cannot spam owner notifications by repeating /start).
func (s *AccessStore) RequestPairing(userID, chatID int64) (code string, reused bool, err error) {
	err = s.mutate(func(st *AccessState) error {
		for _, p := range st.Pending {
			if p.UserID == userID {
				reused = true
				return nil
			}
		}
		if st.pairingBlocked(userID) {
			return ErrPairingBlocked
		}
		if len(st.Pending) >= MaxPending {
			return ErrPendingFull
		}
		c, cerr := newPairingCode()
		if cerr != nil {
			return cerr
		}
		code = c
		now := s.now()
		st.Pending = append(st.Pending, PendingRequest{
			UserID: userID, ChatID: chatID, CodeHash: hashCode(c),
			CreatedAt: now, ExpiresAt: now.Add(PairingTTL),
		})
		return nil
	})
	return code, reused, err
}

// findPending matches arg as a pairing code or as a numeric user ID.
func findPending(st *AccessState, arg string) int {
	arg = strings.TrimSpace(arg)
	if id, err := strconv.ParseInt(arg, 10, 64); err == nil {
		for i, p := range st.Pending {
			if p.UserID == id {
				return i
			}
		}
		return -1
	}
	h := hashCode(arg)
	for i, p := range st.Pending {
		if subtle.ConstantTimeCompare([]byte(p.CodeHash), []byte(h)) == 1 {
			return i
		}
	}
	return -1
}

// Approve moves a pending request (by code or user ID) to approved.
// Approving a bare numeric ID with no pending request also works:
// the owner giving the ID is the approval (Hermes style).
func (s *AccessStore) Approve(arg string) (userID, chatID int64, err error) {
	err = s.mutate(func(st *AccessState) error {
		if i := findPending(st, arg); i >= 0 {
			userID, chatID = st.Pending[i].UserID, st.Pending[i].ChatID
			st.Pending = append(st.Pending[:i], st.Pending[i+1:]...)
		} else if id, perr := strconv.ParseInt(strings.TrimSpace(arg), 10, 64); perr == nil {
			userID, chatID = id, id // private chat id == user id
		} else {
			return ErrNoPending
		}
		if !containsID(st.Approved, userID) && !containsID(st.Owners, userID) {
			st.Approved = append(st.Approved, userID)
		}
		st.clearFailures(userID) // owner said yes: slate clean
		return nil
	})
	return userID, chatID, err
}

// Deny drops a pending request by code or user ID.
func (s *AccessStore) Deny(arg string) (userID, chatID int64, err error) {
	err = s.mutate(func(st *AccessState) error {
		i := findPending(st, arg)
		if i < 0 {
			return ErrNoPending
		}
		userID, chatID = st.Pending[i].UserID, st.Pending[i].ChatID
		st.Pending = append(st.Pending[:i], st.Pending[i+1:]...)
		st.recordFailure(userID, s.now())
		return nil
	})
	return userID, chatID, err
}

// Revoke removes an approved ID. Owners are protected.
func (s *AccessStore) Revoke(userID int64) error {
	return s.mutate(func(st *AccessState) error {
		if containsID(st.Owners, userID) {
			return ErrIsOwner
		}
		st.Approved = removeID(st.Approved, userID)
		return nil
	})
}

// AddOwner enrolls an owner (bootstrap from the server CLI) and
// clears any pending request of theirs.
func (s *AccessStore) AddOwner(userID int64) error {
	return s.mutate(func(st *AccessState) error {
		if !containsID(st.Owners, userID) {
			st.Owners = append(st.Owners, userID)
		}
		st.Approved = removeID(st.Approved, userID)
		st.clearFailures(userID)
		kept := st.Pending[:0]
		for _, p := range st.Pending {
			if p.UserID != userID {
				kept = append(kept, p)
			}
		}
		st.Pending = kept
		return nil
	})
}

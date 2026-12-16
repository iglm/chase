// Package chainlog is Chase's tamper-evident record layer: the useful part
// of blockchain technology without a token, without gas and without a
// network dependency.
//
// A hash chain signed with an Ed25519 identity (did:key) makes any later
// edit, deletion or reordering of the mission/budget/audit log detectable
// offline, at zero tokens. Periodically the Merkle root of the chain can be
// anchored to Bitcoin for free through OpenTimestamps calendar servers: only
// a 32-byte hash ever leaves the machine, never content and never personal
// data. The same identity produces an ERC-8004 agent registration file and
// gates x402 micropayment offers behind an explicit spending policy.
//
// Nothing here moves money, holds custody of third-party funds or writes
// personal data to any public ledger. See docs/blockchain.md.
package chainlog

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Identity is a Chase instance's signing identity. The private key never
// leaves the machine; the public half is a self-resolving did:key.
type Identity struct {
	Private ed25519.PrivateKey
	Public  ed25519.PublicKey
}

// NewIdentity generates a fresh Ed25519 identity.
func NewIdentity() (*Identity, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Identity{Private: priv, Public: pub}, nil
}

// IdentityFromSeed rebuilds an identity from a 32-byte seed stored by the
// owner (file permissions 0600 are the caller's duty, as with API keys).
func IdentityFromSeed(seed []byte) (*Identity, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("chainlog: seed must be %d bytes", ed25519.SeedSize)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	return &Identity{Private: priv, Public: priv.Public().(ed25519.PublicKey)}, nil
}

// DID returns the did:key identifier: multicodec ed25519-pub (0xed01)
// prefixed to the public key, base58btc encoded, multibase 'z'.
func (id *Identity) DID() string {
	raw := append([]byte{0xed, 0x01}, id.Public...)
	return "did:key:z" + base58Encode(raw)
}

// PublicKeyFromDID extracts the Ed25519 public key from a did:key produced
// by DID. It needs no network: the key travels inside the identifier.
func PublicKeyFromDID(did string) (ed25519.PublicKey, error) {
	const prefix = "did:key:z"
	if !strings.HasPrefix(did, prefix) {
		return nil, errors.New("chainlog: not a did:key identifier")
	}
	raw, err := base58Decode(strings.TrimPrefix(did, prefix))
	if err != nil {
		return nil, err
	}
	if len(raw) != 2+ed25519.PublicKeySize || raw[0] != 0xed || raw[1] != 0x01 {
		return nil, errors.New("chainlog: did:key is not an Ed25519 key")
	}
	return ed25519.PublicKey(raw[2:]), nil
}

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

func base58Encode(b []byte) string {
	zeros := 0
	for zeros < len(b) && b[zeros] == 0 {
		zeros++
	}
	var digits []byte
	for _, c := range b[zeros:] {
		carry := int(c)
		for i := range digits {
			carry += int(digits[i]) << 8
			digits[i] = byte(carry % 58)
			carry /= 58
		}
		for carry > 0 {
			digits = append(digits, byte(carry%58))
			carry /= 58
		}
	}
	var sb strings.Builder
	for i := 0; i < zeros; i++ {
		sb.WriteByte('1')
	}
	for i := len(digits) - 1; i >= 0; i-- {
		sb.WriteByte(base58Alphabet[digits[i]])
	}
	return sb.String()
}

func base58Decode(s string) ([]byte, error) {
	zeros := 0
	for zeros < len(s) && s[zeros] == '1' {
		zeros++
	}
	var bytes []byte
	for _, r := range s[zeros:] {
		idx := strings.IndexRune(base58Alphabet, r)
		if idx < 0 {
			return nil, fmt.Errorf("chainlog: invalid base58 character %q", r)
		}
		carry := idx
		for i := range bytes {
			carry += int(bytes[i]) * 58
			bytes[i] = byte(carry)
			carry >>= 8
		}
		for carry > 0 {
			bytes = append(bytes, byte(carry))
			carry >>= 8
		}
	}
	out := make([]byte, zeros+len(bytes))
	for i, v := range bytes {
		out[len(out)-1-i] = v
	}
	return out, nil
}

// Entry is one record in the chain. Content itself is never stored here:
// only its SHA-256, so the log can be shared or anchored without leaking
// missions, documents or personal data.
type Entry struct {
	Seq         uint64 `json:"seq"`
	Time        string `json:"time"` // RFC3339 UTC
	Kind        string `json:"kind"` // mission, budget, release, book, vote...
	Subject     string `json:"subject"`
	ContentHash string `json:"content_hash"` // hex SHA-256 of the content
	Prev        string `json:"prev"`         // hex hash of previous entry, "" at genesis
	Hash        string `json:"hash"`         // hex hash of this entry
	Signer      string `json:"signer"`       // did:key of the writer
	Signature   string `json:"signature"`    // hex Ed25519 signature over Hash bytes
}

// ContentDigest hashes arbitrary content for an entry.
func ContentDigest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func (e *Entry) computeHash() string {
	h := sha256.New()
	fmt.Fprintf(h, "chase-chainlog-v1\n%d\n%s\n%s\n%s\n%s\n%s\n%s",
		e.Seq, e.Time, e.Kind, e.Subject, e.ContentHash, e.Prev, e.Signer)
	return hex.EncodeToString(h.Sum(nil))
}

// Log is an append-only JSONL hash chain on local disk.
type Log struct {
	path string
	id   *Identity
	last *Entry
}

// OpenLog opens (or creates) the chain at path and loads its head. It
// verifies the existing chain before trusting it: a tampered log fails
// loudly instead of being extended.
func OpenLog(path string, id *Identity) (*Log, error) {
	if id == nil {
		return nil, errors.New("chainlog: identity required")
	}
	entries, err := ReadEntries(path)
	if err != nil {
		return nil, err
	}
	if err := VerifyEntries(entries); err != nil {
		return nil, err
	}
	l := &Log{path: path, id: id}
	if n := len(entries); n > 0 {
		head := entries[n-1]
		l.last = &head
	}
	return l, nil
}

// Append records one event. kind/subject are short labels; content is
// hashed and discarded, never written to the log.
func (l *Log) Append(kind, subject string, content []byte) (*Entry, error) {
	e := Entry{
		Time:        time.Now().UTC().Format(time.RFC3339),
		Kind:        kind,
		Subject:     subject,
		ContentHash: ContentDigest(content),
		Signer:      l.id.DID(),
	}
	if l.last != nil {
		e.Seq = l.last.Seq + 1
		e.Prev = l.last.Hash
	}
	e.Hash = e.computeHash()
	hashBytes, err := hex.DecodeString(e.Hash)
	if err != nil {
		return nil, err
	}
	e.Signature = hex.EncodeToString(ed25519.Sign(l.id.Private, hashBytes))

	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	line, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		return nil, err
	}
	if err := f.Sync(); err != nil {
		return nil, err
	}
	head := e
	l.last = &head
	return &e, nil
}

// Head returns the latest entry, or nil for an empty chain.
func (l *Log) Head() *Entry { return l.last }

// ReadEntries parses a chain file. A missing file is an empty chain.
func ReadEntries(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, fmt.Errorf("chainlog: corrupt line %d: %w", len(entries)+1, err)
		}
		entries = append(entries, e)
	}
	return entries, sc.Err()
}

// VerifyEntries checks sequence, hash links, entry hashes and signatures.
// Any edit, deletion or reordering breaks verification at the first
// touched entry. This is tamper-evidence, not tamper-proofing: anchoring
// the Merkle root outside the machine (see anchor.go) is what stops the
// owner of the disk from rebuilding a whole fake chain.
func VerifyEntries(entries []Entry) error {
	prev := ""
	for i, e := range entries {
		if e.Seq != uint64(i) {
			return fmt.Errorf("chainlog: entry %d has seq %d (deleted or reordered?)", i, e.Seq)
		}
		if e.Prev != prev {
			return fmt.Errorf("chainlog: entry %d prev link broken", i)
		}
		if e.Hash != e.computeHash() {
			return fmt.Errorf("chainlog: entry %d hash mismatch (edited?)", i)
		}
		pub, err := PublicKeyFromDID(e.Signer)
		if err != nil {
			return fmt.Errorf("chainlog: entry %d signer: %w", i, err)
		}
		sig, err := hex.DecodeString(e.Signature)
		if err != nil {
			return fmt.Errorf("chainlog: entry %d signature encoding: %w", i, err)
		}
		hashBytes, err := hex.DecodeString(e.Hash)
		if err != nil {
			return err
		}
		if !ed25519.Verify(pub, hashBytes, sig) {
			return fmt.Errorf("chainlog: entry %d signature invalid", i)
		}
		prev = e.Hash
	}
	return nil
}

// MerkleRoot folds entry hashes into one 32-byte root. Anchoring this
// single root timestamps the whole chain up to that point. Odd levels
// duplicate the last node (Bitcoin-style), which keeps proofs simple.
func MerkleRoot(entries []Entry) ([]byte, error) {
	if len(entries) == 0 {
		return nil, errors.New("chainlog: empty chain has no root")
	}
	level := make([][]byte, len(entries))
	for i, e := range entries {
		b, err := hex.DecodeString(e.Hash)
		if err != nil {
			return nil, err
		}
		level[i] = b
	}
	for len(level) > 1 {
		if len(level)%2 == 1 {
			level = append(level, level[len(level)-1])
		}
		next := make([][]byte, 0, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			h := sha256.New()
			h.Write(level[i])
			h.Write(level[i+1])
			next = append(next, h.Sum(nil))
		}
		level = next
	}
	return level[0], nil
}

// ProofStep is one sibling hash in a Merkle inclusion proof.
type ProofStep struct {
	Sibling string `json:"sibling"` // hex
	Left    bool   `json:"left"`    // sibling sits on the left
}

// InclusionProof proves entry index is inside the Merkle root without
// revealing any other entry.
func InclusionProof(entries []Entry, index int) ([]ProofStep, error) {
	if index < 0 || index >= len(entries) {
		return nil, errors.New("chainlog: proof index out of range")
	}
	level := make([][]byte, len(entries))
	for i, e := range entries {
		b, err := hex.DecodeString(e.Hash)
		if err != nil {
			return nil, err
		}
		level[i] = b
	}
	var proof []ProofStep
	idx := index
	for len(level) > 1 {
		if len(level)%2 == 1 {
			level = append(level, level[len(level)-1])
		}
		sibling := idx ^ 1
		proof = append(proof, ProofStep{
			Sibling: hex.EncodeToString(level[sibling]),
			Left:    sibling < idx,
		})
		next := make([][]byte, 0, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			h := sha256.New()
			h.Write(level[i])
			h.Write(level[i+1])
			next = append(next, h.Sum(nil))
		}
		level = next
		idx /= 2
	}
	return proof, nil
}

// VerifyInclusion recomputes the root from one entry hash and its proof.
func VerifyInclusion(entryHash string, proof []ProofStep, root []byte) bool {
	cur, err := hex.DecodeString(entryHash)
	if err != nil {
		return false
	}
	for _, step := range proof {
		sib, err := hex.DecodeString(step.Sibling)
		if err != nil {
			return false
		}
		h := sha256.New()
		if step.Left {
			h.Write(sib)
			h.Write(cur)
		} else {
			h.Write(cur)
			h.Write(sib)
		}
		cur = h.Sum(nil)
	}
	if len(cur) != len(root) {
		return false
	}
	diff := byte(0)
	for i := range cur {
		diff |= cur[i] ^ root[i]
	}
	return diff == 0
}

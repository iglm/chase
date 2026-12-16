package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

// This file holds three deterministic, 0-token helpers for small
// local models, which are the ones that most often break the
// contract: they overflow their window, they answer JSON wrapped
// in fences with trailing commas and unclosed braces, and they
// get asked the same micro-task again and again.
//
//   - EstimateTokensFamily: a conservative per-family token
//     estimate, so paging to a tiny window errs on the safe side
//     for the tokenizer actually in use.
//   - RepairJSON: mechanical repair of the common JSON breakages
//     (fences, trailing commas, unclosed braces/brackets) without
//     spending a second model call; anything it cannot validate
//     with encoding/json is rejected, never guessed.
//   - ResponseCache: exact-match cache keyed by the SHA-256 of
//     the normalized micro-task, in memory with optional atomic
//     on-disk persistence, so a repeated micro-task costs
//     0 tokens.

// EstimateTokensFamily estimates how many tokens text will cost
// under the tokenizer family named by family ("qwen", "llama",
// "gemma", anything else = unknown). Matching is case-insensitive
// and substring-based, so model names like "qwen2.5:7b" or
// "meta-llama-3.1" classify correctly.
//
// The estimate is deliberately conservative (it over-counts):
// each family gets a runes-per-token divisor below its real
// average for Spanish prose and code, non-ASCII runes and
// punctuation add weight, and the word count is a floor. A prompt
// that fits by this estimate fits the real tokenizer with margin.
// Unknown families get the densest divisor, because guessing
// cheap is how a tiny window overflows.
func EstimateTokensFamily(family, text string) int {
	if text == "" {
		return 0
	}
	// Runes per token, in tenths, kept below each family's real
	// average so the estimate stays conservative.
	divisorTenths := 23 // unknown: densest, safest
	f := strings.ToLower(family)
	switch {
	case strings.Contains(f, "qwen"):
		divisorTenths = 30
	case strings.Contains(f, "llama"):
		divisorTenths = 27
	case strings.Contains(f, "gemma"):
		divisorTenths = 25
	}

	runes := 0
	extra := 0 // weighted extras, in tenths of a rune
	for _, r := range text {
		runes++
		switch {
		case r > unicode.MaxASCII:
			// Accented/CJK/emoji runes tokenize denser than
			// ASCII in every BPE family here.
			extra += 10
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			extra += 5
		case r == '\n':
			extra += 5
		}
	}
	weightedTenths := runes*10 + extra
	est := (weightedTenths + divisorTenths - 1) / divisorTenths
	if words := len(strings.Fields(text)); words > est {
		est = words
	}
	if est < 1 {
		est = 1
	}
	return est
}

// RepairJSON mechanically repairs the JSON breakages small models
// produce most: ```json fences (with or without prose around
// them), trailing commas before } or ], and unclosed braces or
// brackets at the end. String contents and escapes are respected:
// a "}" or ",]" inside a string is data, not structure. A
// mismatched closer ({"a":[1,2}) gets the missing closers
// inserted before it; a stray closer with no opener is dropped;
// an unterminated final string is closed.
//
// The result is only returned when encoding/json validates it.
// When repair is impossible (empty input, prose with no JSON,
// structural damage beyond the cases above) RepairJSON returns
// ("", false) so the caller can fall back instead of consuming
// invalid JSON. Already-valid JSON returns trimmed, unchanged.
func RepairJSON(s string) (string, bool) {
	for _, candidate := range jsonCandidates(s) {
		if candidate == "" {
			continue
		}
		if json.Valid([]byte(candidate)) {
			return candidate, true
		}
		if repaired := repairJSONOnce(candidate); json.Valid([]byte(repaired)) {
			return repaired, true
		}
	}
	return "", false
}

// jsonCandidates yields the plausible JSON payloads inside s, in
// order of confidence: the fenced block when fences exist, the
// trimmed whole, and the substring starting at the first { or [.
func jsonCandidates(s string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(c string) {
		c = strings.TrimSpace(c)
		if c != "" && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	if i := strings.Index(s, "```"); i >= 0 {
		rest := s[i+3:]
		// Skip the optional language tag on the fence line.
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[nl+1:]
		} else {
			rest = ""
		}
		if j := strings.Index(rest, "```"); j >= 0 {
			rest = rest[:j]
		}
		add(rest)
	}
	add(s)
	if i := strings.IndexAny(s, "{["); i > 0 {
		add(s[i:])
	}
	return out
}

// repairJSONOnce applies one structural pass: drop trailing
// commas, fix mismatched/stray closers, close whatever is still
// open at the end (string first, then brackets innermost-out).
func repairJSONOnce(s string) string {
	s = dropTrailingCommas(s)

	var b strings.Builder
	b.Grow(len(s) + 8)
	var stack []byte // openers '{' and '[', outside strings
	inString := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inString {
			b.WriteByte(c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
			b.WriteByte(c)
		case '{', '[':
			stack = append(stack, c)
			b.WriteByte(c)
		case '}', ']':
			want := byte('{')
			if c == ']' {
				want = '['
			}
			// Find the matching opener. Anything opened after
			// it was never closed: close those first.
			pos := -1
			for j := len(stack) - 1; j >= 0; j-- {
				if stack[j] == want {
					pos = j
					break
				}
			}
			if pos < 0 {
				continue // stray closer: drop it
			}
			for j := len(stack) - 1; j > pos; j-- {
				b.WriteByte(closerFor(stack[j]))
			}
			stack = stack[:pos]
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	if inString {
		// A dangling escape would escape our closing quote.
		out := b.String()
		if escaped && strings.HasSuffix(out, `\`) {
			out = out[:len(out)-1]
			b.Reset()
			b.WriteString(out)
		}
		b.WriteByte('"')
	}
	for j := len(stack) - 1; j >= 0; j-- {
		b.WriteByte(closerFor(stack[j]))
	}
	// Closing brackets can expose a trailing comma that was not
	// trailing before ({"a":1,  ->  {"a":1,}).
	return dropTrailingCommas(b.String())
}

func closerFor(opener byte) byte {
	if opener == '[' {
		return ']'
	}
	return '}'
}

// dropTrailingCommas removes commas whose next non-space byte is
// } or ], respecting strings and escapes.
func dropTrailingCommas(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inString := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inString {
			b.WriteByte(c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			b.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
				j++
			}
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				continue // trailing comma: drop it
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// DefaultResponseCacheTTL applies when NewResponseCache gets a
// non-positive TTL.
const DefaultResponseCacheTTL = 24 * time.Hour

type responseCacheEntry struct {
	Value           string `json:"value"`
	ExpiresUnixNano int64  `json:"expires_unix_nano"`
}

type responseCacheFile struct {
	Version int                           `json:"version"`
	Entries map[string]responseCacheEntry `json:"entries"`
}

// ResponseCache is an exact-match cache from a normalized
// micro-task to the model's response, so asking the same
// micro-task twice costs 0 tokens the second time. It lives in
// memory and, when constructed with a path, persists to that
// file as JSON with 0600 permissions, written atomically
// (temp file + rename in the same directory). Entries expire
// after the TTL. Safe for concurrent use.
type ResponseCache struct {
	mu      sync.Mutex
	path    string
	ttl     time.Duration
	entries map[string]responseCacheEntry
	now     func() time.Time
}

// NewResponseCache builds a cache with the given TTL (<= 0 means
// DefaultResponseCacheTTL). When path is non-empty and the file
// exists, unexpired entries are loaded; a missing file is a
// fresh cache, while a corrupt or unreadable file is an error
// (silently discarding a cache the owner expected to persist
// would hide real damage). Empty path means memory only.
func NewResponseCache(path string, ttl time.Duration) (*ResponseCache, error) {
	if ttl <= 0 {
		ttl = DefaultResponseCacheTTL
	}
	c := &ResponseCache{
		path:    path,
		ttl:     ttl,
		entries: map[string]responseCacheEntry{},
		now:     time.Now,
	}
	if path == "" {
		return c, nil
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	var file responseCacheFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	now := c.now()
	for key, entry := range file.Entries {
		if entry.ExpiresUnixNano > now.UnixNano() {
			c.entries[key] = entry
		}
	}
	return c, nil
}

// NormalizeMicroTask canonicalizes a micro-task for cache keying:
// lowercased, with every run of whitespace collapsed to one
// space and the ends trimmed. "  Resume  ESTO\n" and
// "resume esto" are the same micro-task.
func NormalizeMicroTask(task string) string {
	return strings.ToLower(strings.Join(strings.Fields(task), " "))
}

// CacheKey is the SHA-256 hex digest of the normalized
// micro-task. The task text itself is never stored as a key.
func CacheKey(task string) string {
	sum := sha256.Sum256([]byte(NormalizeMicroTask(task)))
	return hex.EncodeToString(sum[:])
}

// Get returns the cached response for task when present and
// unexpired. Expired entries are evicted (and the eviction is
// persisted best-effort when the cache has a path).
func (c *ResponseCache) Get(task string) (string, bool) {
	if c == nil || NormalizeMicroTask(task) == "" {
		return "", false
	}
	key := CacheKey(task)
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return "", false
	}
	if entry.ExpiresUnixNano <= c.now().UnixNano() {
		delete(c.entries, key)
		if c.path != "" {
			_ = c.persistLocked()
		}
		return "", false
	}
	return entry.Value, true
}

// Put stores value for task and, when the cache has a path,
// persists the whole cache atomically before returning. An empty
// (after normalization) task is rejected.
func (c *ResponseCache) Put(task, value string) error {
	if c == nil {
		return errors.New("model: Put on nil ResponseCache")
	}
	if NormalizeMicroTask(task) == "" {
		return errors.New("model: Put with empty micro-task")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[CacheKey(task)] = responseCacheEntry{
		Value:           value,
		ExpiresUnixNano: c.now().Add(c.ttl).UnixNano(),
	}
	if c.path == "" {
		return nil
	}
	return c.persistLocked()
}

// Len reports how many unexpired entries the cache holds,
// pruning expired ones first.
func (c *ResponseCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneLocked()
	return len(c.entries)
}

// Prune evicts every expired entry and reports how many went.
// Persistence is best-effort: pruning must never fail a caller
// that only wanted housekeeping.
func (c *ResponseCache) Prune() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := c.pruneLocked()
	if removed > 0 && c.path != "" {
		_ = c.persistLocked()
	}
	return removed
}

func (c *ResponseCache) pruneLocked() int {
	now := c.now().UnixNano()
	removed := 0
	for key, entry := range c.entries {
		if entry.ExpiresUnixNano <= now {
			delete(c.entries, key)
			removed++
		}
	}
	return removed
}

// persistLocked writes the cache file atomically with 0600
// permissions: temp file in the same directory, fsync, rename,
// then a final chmod so a pre-existing looser file cannot keep
// loose permissions through the rename.
func (c *ResponseCache) persistLocked() error {
	c.pruneLocked()
	raw, err := json.Marshal(responseCacheFile{Version: 1, Entries: c.entries})
	if err != nil {
		return err
	}
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".response-cache-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op after a successful rename
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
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
	if err := os.Rename(tmpName, c.path); err != nil {
		return err
	}
	return os.Chmod(c.path, 0o600)
}

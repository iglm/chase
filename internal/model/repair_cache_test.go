package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEstimateTokensFamilyConservativeOrdering(t *testing.T) {
	text := "La fertilización del cafetal requiere análisis de suelo, " +
		"registro de labores y revisión de la cosecha en cada lote."
	qwen := EstimateTokensFamily("qwen2.5:7b", text)
	llama := EstimateTokensFamily("meta-llama-3.1-8b", text)
	gemma := EstimateTokensFamily("gemma3:4b", text)
	unknown := EstimateTokensFamily("modelo-desconocido", text)
	if !(qwen <= llama && llama <= gemma && gemma <= unknown) {
		t.Fatalf("ordering qwen=%d llama=%d gemma=%d unknown=%d, want non-decreasing",
			qwen, llama, gemma, unknown)
	}
	// Conservative: denser than the naive runes/4 prose average.
	if runes := len([]rune(text)); unknown*4 <= runes {
		t.Fatalf("unknown estimate %d not conservative for %d runes", unknown, runes)
	}
	if got := EstimateTokensFamily("QWEN", ""); got != 0 {
		t.Fatalf("empty text = %d, want 0", got)
	}
	if got := EstimateTokensFamily("", "hola"); got < 1 {
		t.Fatalf("short text = %d, want >= 1", got)
	}
	// Case-insensitive family matching.
	if EstimateTokensFamily("Qwen", text) != qwen {
		t.Fatal("family matching must be case-insensitive")
	}
}

func TestRepairJSON(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string // "" means repair must fail
	}{
		{"valid object", `{"a":1}`, `{"a":1}`},
		{"valid scalar", `42`, `42`},
		{"fenced", "```json\n{\"a\":1}\n```", `{"a":1}`},
		{"fence no lang", "```\n[1,2]\n```", `[1,2]`},
		{"prose around fence", "Claro, aquí va:\n```json\n{\"a\":1}\n```\n¿Algo más?", `{"a":1}`},
		{"trailing comma object", `{"a":1,"b":2,}`, `{"a":1,"b":2}`},
		{"trailing comma array", `[1,2,3,]`, `[1,2,3]`},
		{"trailing comma nested", `{"a":[1,2,],"b":{"c":3,},}`, `{"a":[1,2],"b":{"c":3}}`},
		{"unclosed object", `{"a":1`, `{"a":1}`},
		{"unclosed nested", `{"a":{"b":[1,2`, `{"a":{"b":[1,2]}}`},
		{"unclosed plus trailing comma", `{"a":1,`, `{"a":1}`},
		{"mismatched closer", `{"a":[1,2}`, `{"a":[1,2]}`},
		{"stray closer", `{"a":1}}`, `{"a":1}`},
		{"unterminated string", `{"a":"hola`, `{"a":"hola"}`},
		{"braces inside string", `{"a":"} , ] {","b":2,}`, `{"a":"} , ] {","b":2}`},
		{"escaped quote inside string", `{"a":"dijo \"hola }\"","b":1`, `{"a":"dijo \"hola }\"","b":1}`},
		{"escaped backslash before close", `{"a":"ruta\\","b":2,}`, `{"a":"ruta\\","b":2}`},
		{"prose before object", `Respuesta: {"a":1}`, `{"a":1}`},
		{"empty", ``, ``},
		{"only prose", `no hay json aquí`, ``},
		{"missing colon", `{"a" 1}`, ``},
		{"single quotes", `{'a':1}`, ``},
		{"bare words", `{a: uno}`, ``},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := RepairJSON(tc.in)
			if tc.want == "" {
				if ok {
					t.Fatalf("RepairJSON(%q) = %q, true; want failure", tc.in, got)
				}
				if got != "" {
					t.Fatalf("failed repair returned %q, want empty", got)
				}
				return
			}
			if !ok {
				t.Fatalf("RepairJSON(%q) failed, want %q", tc.in, tc.want)
			}
			if got != tc.want {
				t.Fatalf("RepairJSON(%q) = %q, want %q", tc.in, got, tc.want)
			}
			if !json.Valid([]byte(got)) {
				t.Fatalf("repaired %q is not valid JSON", got)
			}
		})
	}
}

func TestResponseCacheMemoryAndNormalization(t *testing.T) {
	cache, err := NewResponseCache("", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.Get("resume esto"); ok {
		t.Fatal("empty cache must miss")
	}
	if err := cache.Put("  Resume   ESTO\nahora ", "respuesta sintética"); err != nil {
		t.Fatal(err)
	}
	got, ok := cache.Get("resume esto ahora")
	if !ok || got != "respuesta sintética" {
		t.Fatalf("normalized Get = %q, %v", got, ok)
	}
	if cache.Len() != 1 {
		t.Fatalf("Len = %d, want 1", cache.Len())
	}
	if err := cache.Put("   ", "x"); err == nil {
		t.Fatal("empty micro-task must be rejected")
	}
	if CacheKey("Resume esto") != CacheKey(" resume  ESTO ") {
		t.Fatal("CacheKey must normalize before hashing")
	}
	if len(CacheKey("resume esto")) != 64 {
		t.Fatal("CacheKey must be a SHA-256 hex digest")
	}
}

func TestResponseCacheTTLExpiry(t *testing.T) {
	cache, err := NewResponseCache("", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	cache.now = func() time.Time { return now }
	if err := cache.Put("micro tarea", "valor"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(59 * time.Second)
	if _, ok := cache.Get("micro tarea"); !ok {
		t.Fatal("entry expired before its TTL")
	}
	now = now.Add(2 * time.Second)
	if _, ok := cache.Get("micro tarea"); ok {
		t.Fatal("entry survived past its TTL")
	}
	if cache.Len() != 0 {
		t.Fatalf("Len after expiry = %d, want 0", cache.Len())
	}
}

func TestResponseCachePersistence0600Atomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "cache.json")
	cache, err := NewResponseCache(path, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := cache.Put("micro tarea persistente", "valor guardado"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("cache file perm = %o, want 600", perm)
	}
	// Atomic write leaves no temp files behind.
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
	// A fresh cache over the same path sees the entry.
	reloaded, err := NewResponseCache(path, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := reloaded.Get("MICRO TAREA   persistente")
	if !ok || got != "valor guardado" {
		t.Fatalf("reloaded Get = %q, %v", got, ok)
	}
	// The task text itself is never stored, only its hash.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "micro tarea persistente") {
		t.Fatal("cache file must key by hash, not by task text")
	}
}

func TestResponseCacheCorruptFileIsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if err := os.WriteFile(path, []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewResponseCache(path, time.Hour); err == nil {
		t.Fatal("corrupt cache file must be an error, not a silent reset")
	}
}

func TestResponseCacheExpiredEntriesNotLoaded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	cache, err := NewResponseCache(path, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	cache.now = func() time.Time { return past }
	if err := cache.Put("vieja", "valor"); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewResponseCache(path, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reloaded.Get("vieja"); ok {
		t.Fatal("expired entry must not be loaded")
	}
}

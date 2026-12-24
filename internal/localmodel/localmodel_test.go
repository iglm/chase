package localmodel

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecommendByRAM(t *testing.T) {
	cases := []struct {
		ram  float64
		want string
		ok   bool
	}{
		{1, "", false}, {2, "qwen2.5-0.5b-instruct", true},
		{3.7, "qwen2.5-1.5b-instruct", true}, {4, "qwen2.5-1.5b-instruct", true},
		{8, "phi-3.5-mini-instruct", true}, {15.6, "granite-3.1-8b-instruct", true}, {16, "granite-3.1-8b-instruct", true},
		{0, "", false},
	}
	for _, c := range cases {
		m, ok := Recommend(Hardware{RAMGB: c.ram})
		if ok != c.ok || (ok && m.ID != c.want) {
			t.Errorf("RAM %.1f: got %q ok=%v want %q ok=%v", c.ram, m.ID, ok, c.want, c.ok)
		}
	}
	// Disk too small for the big one falls back to a smaller model.
	m, ok := Recommend(Hardware{RAMGB: 16, DiskFreeGB: 1.4})
	if !ok || m.ID != "qwen2.5-0.5b-instruct" {
		t.Errorf("disk fallback: got %q ok=%v", m.ID, ok)
	}
}

func TestDownloadVerifiesSizeAndReuses(t *testing.T) {
	payload := []byte("gguf-fake-content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	m := Model{ID: "x", File: "x.gguf", URL: srv.URL, SizeBytes: int64(len(payload))}
	dir := t.TempDir()
	dst, err := Download(m, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(dst)
	if string(b) != string(payload) {
		t.Fatalf("content %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "x.gguf.part")); !os.IsNotExist(err) {
		t.Fatal(".part should be renamed away")
	}
	// Second call reuses without network (server closed would fail otherwise).
	srv.Close()
	if _, err := Download(m, dir, nil); err != nil {
		t.Fatalf("reuse: %v", err)
	}
	// Wrong size is rejected, never renamed into place.
	m2 := Model{ID: "y", File: "y.gguf", URL: srv.URL, SizeBytes: 999}
	if _, err := Download(m2, dir, nil); err == nil {
		t.Fatal("expected size error")
	}
}

func TestDescribeSimple(t *testing.T) {
	s := Describe(Hardware{RAMGB: 4, CPUs: 4}, "es")
	for _, want := range []string{"Qwen2.5 1.5B", "sin clave API", "sin internet"} {
		if !strings.Contains(s, want) {
			t.Errorf("describe missing %q in %q", want, s)
		}
	}
	if !strings.Contains(Describe(Hardware{RAMGB: 1}, "es"), "chase setup") {
		t.Error("small machine must point to API option")
	}
}

func TestDownloadResumesPartialAndVerifiesHash(t *testing.T) {
	payload := []byte("0123456789abcdef")
	sum := sha256.Sum256(payload)
	var ranges []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ranges = append(ranges, r.Header.Get("Range"))
		if r.Header.Get("Range") == "bytes=6-" {
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[6:])
			return
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	m := Model{ID: "x", File: "x.gguf", URL: srv.URL, SizeBytes: int64(len(payload)), SHA256: hex.EncodeToString(sum[:])}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x.gguf.part"), payload[:6], 0o644); err != nil {
		t.Fatal(err)
	}
	dst, err := Download(m, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(dst)
	if string(b) != string(payload) || len(ranges) != 1 || ranges[0] != "bytes=6-" {
		t.Fatalf("resume failed content=%q ranges=%v", b, ranges)
	}
}

func TestDownloadDNSFailureIsHumanAndRetries(t *testing.T) {
	oldClient, oldDelay := downloadClient, downloadRetryDelay
	defer func() { downloadClient, downloadRetryDelay = oldClient, oldDelay }()
	downloadRetryDelay = func(int) time.Duration { return 0 }
	attempts := 0
	downloadClient = func() *http.Client {
		return &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			return nil, &net.DNSError{Err: "read udp [::1]:53: connection refused", Name: "huggingface.co", IsTemporary: true}
		})}
	}
	m := Model{ID: "x", File: "x.gguf", URL: "https://huggingface.co/model.gguf", SizeBytes: 10}
	_, err := Download(m, t.TempDir(), nil)
	if err == nil || attempts != 4 || !strings.Contains(err.Error(), "no pude resolver la dirección de descarga") || !strings.Contains(err.Error(), "reanudará") {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

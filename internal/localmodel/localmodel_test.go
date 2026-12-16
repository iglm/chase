package localmodel

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecommendByRAM(t *testing.T) {
	cases := []struct {
		ram  float64
		want string
		ok   bool
	}{
		{1, "", false}, {2, "qwen2.5-0.5b-instruct", true},
		{3.7, "qwen2.5-1.5b-instruct", true}, {4, "qwen2.5-1.5b-instruct", true},
		{8, "qwen2.5-1.5b-instruct", true}, {16, "qwen2.5-1.5b-instruct", true},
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

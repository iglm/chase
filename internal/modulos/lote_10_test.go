package modulos

import (
	"crypto/sha1"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/red/velocidad"
)

func startWSEchoServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Sec-WebSocket-Key")
		if key == "" {
			http.Error(w, "missing key", http.StatusBadRequest)
			return
		}
		h := sha1.New()
		h.Write([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(h.Sum(nil))

		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "no hijack", http.StatusInternalServerError)
			return
		}
		conn, buf, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()

		resp := "HTTP/1.1 101 Switching Protocols\r\n" +
			"Upgrade: websocket\r\n" +
			"Connection: Upgrade\r\n" +
			"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
		if _, err := buf.WriteString(resp); err != nil {
			return
		}
		if err := buf.Flush(); err != nil {
			return
		}

		// Read one masked client text frame (< 126 bytes) and echo it back unmasked.
		var hdr [2]byte
		if _, err := io.ReadFull(buf, hdr[:]); err != nil {
			return
		}
		opcode := hdr[0] & 0x0f
		masked := (hdr[1] & 0x80) != 0
		length := int(hdr[1] & 0x7f)
		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(buf, maskKey[:]); err != nil {
				return
			}
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(buf, payload); err != nil {
			return
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i%4]
			}
		}
		out := append([]byte{0x80 | opcode, byte(len(payload))}, payload...)
		_, _ = conn.Write(out)
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func TestLote10(t *testing.T) {
	dir := t.TempDir()

	// 1. Sitemap XML fixture
	smPath := filepath.Join(dir, "sitemap.xml")
	smXML := `<?xml version="1.0" encoding="UTF-8"?>` +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` +
		`<url><loc>https://example.com/hola</loc></url>` +
		`</urlset>`
	if err := os.WriteFile(smPath, []byte(smXML), 0o600); err != nil {
		t.Fatal(err)
	}

	// 2. Speed test local server
	speedSrv := httptest.NewServer(velocidad.HandlerDescarga(64))
	t.Cleanup(speedSrv.Close)

	// 3. WebSocket echo local server
	wsURL := startWSEchoServer(t)

	// 5. Storage GC dir with one orphan temp file
	gcDir := filepath.Join(dir, "state")
	if err := os.MkdirAll(gcDir, 0o700); err != nil {
		t.Fatal(err)
	}
	tmpFile := filepath.Join(gcDir, "orphan.tmp")
	if err := os.WriteFile(tmpFile, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(tmpFile, old, old); err != nil {
		t.Fatal(err)
	}

	// 8. Minimal valid WASM module exporting f() -> i32 returning 42
	wasmBytes := []byte{
		0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00, // magic + version
		0x01, 0x05, 0x01, 0x60, 0x00, 0x01, 0x7f, // type: () -> i32
		0x03, 0x02, 0x01, 0x00, // func 0 has type 0
		0x07, 0x05, 0x01, 0x01, 'f', 0x00, 0x00, // export "f" = func 0
		0x0a, 0x06, 0x01, 0x04, 0x00, 0x41, 0x2a, 0x0b, // code: i32.const 42; end
	}
	wasmPath := filepath.Join(dir, "answer.wasm")
	if err := os.WriteFile(wasmPath, wasmBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	token := strings.Repeat("a", 32)

	cases := []struct {
		name string
		cmd  string
		rest []string
		want string
	}{
		{"sitemaps", "sitemap-leer", []string{smPath}, "https://example.com/hola"},
		{"velocidad", "red-velocidad-lat", []string{speedSrv.URL, "2"}, "n=2"},
		{"websocket", "ws-eco", []string{wsURL, "ping-lote10"}, "ping-lote10"},
		{"regresion", "regresion-casos", nil, "casos="},
		{"storage", "storage-gc", []string{gcDir}, "temp"},
		{"telemetry", "telemetria-ajuste", []string{"70", "2"}, "umbral=80"},
		{"mtbridge", "mtbridge-validar", []string{token, "true"}, "adapter=mt5 readOnly=true pending=0"},
		{"wasmplugin", "wasm-ejecutar", []string{wasmPath, "f", "500"}, "42"},
		{"webladder", "webladder-plan", []string{"false", "true"}, "lightpanda"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(helpLote10, tc.cmd) {
				t.Fatalf("helpLote10 missing command %q", tc.cmd)
			}
			out, ok, err := runLote10(tc.cmd, tc.rest)
			if !ok {
				t.Fatalf("runLote10(%q) returned ok=false", tc.cmd)
			}
			if err != nil {
				t.Fatalf("runLote10(%q, %v) unexpected error: %v", tc.cmd, tc.rest, err)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("runLote10(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
			}
		})
	}

	t.Run("unknown", func(t *testing.T) {
		out, ok, err := runLote10("comando-inexistente-lote10", nil)
		if ok || err != nil || out != "" {
			t.Fatalf("expected (\"\", false, nil), got (%q, %v, %v)", out, ok, err)
		}
	})
}

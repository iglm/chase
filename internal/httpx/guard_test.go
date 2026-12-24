package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// B2 (M-398): una página ajena abierta en el navegador no puede
// hacer POST al panel loopback aunque el Host sea 127.0.0.1.
func TestLoopbackCSRFGuard(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := LoopbackCSRFGuard(1024, ok)
	casos := []struct {
		nombre   string
		metodo   string
		host     string
		origin   string
		secFetch string
		espera   int
	}{
		{"GET local", "GET", "127.0.0.1:8080", "", "", 200},
		{"POST mismo origen", "POST", "127.0.0.1:8080", "http://127.0.0.1:8080", "same-origin", 200},
		{"POST sin cabeceras de navegador (curl local)", "POST", "localhost:8080", "", "", 200},
		{"POST cross-site", "POST", "127.0.0.1:8080", "https://evil.example", "cross-site", 403},
		{"POST solo Sec-Fetch cross-site", "POST", "127.0.0.1:8080", "", "cross-site", 403},
		{"POST solo Origin ajeno", "POST", "127.0.0.1:8080", "https://evil.example", "", 403},
		{"POST Origin null", "POST", "127.0.0.1:8080", "null", "", 403},
		{"Host ajeno rebinding", "GET", "evil.example", "", "", 403},
		{"POST IPv6 loopback", "POST", "[::1]:8080", "http://[::1]:8080", "same-origin", 200},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c.metodo, "http://127.0.0.1:8080/profile", strings.NewReader("x=1"))
		req.Host = c.host
		req.RemoteAddr = "127.0.0.1:40000"
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		if c.secFetch != "" {
			req.Header.Set("Sec-Fetch-Site", c.secFetch)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.espera {
			t.Errorf("%s: código %d, esperaba %d", c.nombre, rec.Code, c.espera)
		}
	}
	// Remoto no loopback fuera aunque el Host diga loopback.
	req := httptest.NewRequest("POST", "http://127.0.0.1:8080/profile", nil)
	req.Host = "127.0.0.1:8080"
	req.RemoteAddr = "203.0.113.9:40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("remoto no loopback: %d", rec.Code)
	}
}

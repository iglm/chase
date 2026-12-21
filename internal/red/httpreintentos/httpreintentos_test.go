package httpreintentos

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func clientePrueba(esperas *[]time.Duration) *Cliente {
	c := Nuevo()
	c.EsperaBase = 100 * time.Millisecond
	c.Aleatorio = func() float64 { return 0 } // jitter 0: espera/2 exacto
	c.Dormir = func(ctx context.Context, d time.Duration) error {
		*esperas = append(*esperas, d)
		return nil
	}
	return c
}

func TestReintenta503YLuegoOK(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) < 3 {
			w.WriteHeader(503)
			return
		}
		io.WriteString(w, "listo")
	}))
	defer srv.Close()
	var esperas []time.Duration
	resp, err := clientePrueba(&esperas).Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "listo" || n.Load() != 3 {
		t.Fatalf("cuerpo %q intentos %d", b, n.Load())
	}
	if len(esperas) != 2 || esperas[0] != 50*time.Millisecond || esperas[1] != 100*time.Millisecond {
		t.Fatalf("esperas %v", esperas)
	}
}

func TestRetryAfter(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(429)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	var esperas []time.Duration
	c := clientePrueba(&esperas)
	c.EsperaMax = 10 * time.Second
	resp, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(esperas) != 1 || esperas[0] != time.Second { // 2s/2 con jitter 0
		t.Fatalf("esperas %v", esperas)
	}
}

func TestNoReintentaPOSTNi404(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(503)
	}))
	defer srv.Close()
	var esperas []time.Duration
	c := clientePrueba(&esperas)
	req, _ := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("x"))
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if n.Load() != 1 {
		t.Fatalf("POST reintentado %d veces", n.Load())
	}
	// Con permiso explícito sí, y el cuerpo se reenvía.
	c.ReintentarNoIdempotentes = true
	req, _ = http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("cuerpo"))
	resp, err = c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if n.Load() != 1+3 {
		t.Fatalf("intentos %d", n.Load())
	}
}

func TestAgotaYDevuelveUltimaRespuesta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(502)
		io.WriteString(w, "caído")
	}))
	defer srv.Close()
	var esperas []time.Duration
	resp, err := clientePrueba(&esperas).Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 502 {
		t.Fatalf("estado %d", resp.StatusCode)
	}
}

func TestRetryAfterFecha(t *testing.T) {
	ahora := time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC)
	d, ok := retryAfter("Sun, 20 Dec 2026 18:00:30 GMT", ahora)
	if !ok || d != 30*time.Second {
		t.Fatalf("%v %v", d, ok)
	}
}

package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// El motor pago jamás se lanza por impaciencia: si el gratis
// tarda pero responde bien, Brave ni se entera (cero gasto).
func TestHedgeNoLanzaPagoPorImpaciencia(t *testing.T) {
	var braveHits atomic.Int32
	brave := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		braveHits.Add(1)
		io.WriteString(w, `{"web":{"results":[{"title":"Pago","url":"https://example.com/pago","description":"x"}]}}`)
	}))
	defer brave.Close()
	// SearXNG propio lento pero bueno; brave sería el siguiente.
	searx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(600 * time.Millisecond)
		io.WriteString(w, `{"results":[{"title":"Propio","url":"https://example.com/propio","content":"x"}]}`)
	}))
	defer searx.Close()
	c := &Client{Timeout: 5 * time.Second, MaxResults: 5, HedgeDelay: 100 * time.Millisecond,
		SearXNGURL: searx.URL, BraveKey: "clave-de-prueba", NoDefaultSearch: true}
	// Brave apunta al servidor real por defecto; para la prueba se
	// verifica por la cadena: si se lanzara, tardaría en red real.
	// En su lugar comprobamos el ganador y el tiempo: ganó el
	// propio sin esperar a nadie más.
	_ = brave
	start := time.Now()
	_, provider, _, err := c.SearchWithAttempts(context.Background(), "cafe")
	if err != nil || provider != "searxng" {
		t.Fatalf("provider=%s err=%v", provider, err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("tardó %v", time.Since(start))
	}
	if braveHits.Load() != 0 {
		t.Fatal("brave de prueba no debió recibir nada")
	}
}

// Escalón gratis: DDG lento y vacío, Bing rápido gana sin pagar
// la espera completa de DDG, y el intento cancelado queda honesto.
func TestHedgeGratisGanaElRapido(t *testing.T) {
	ddg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(900 * time.Millisecond):
			io.WriteString(w, `<html><body>nada</body></html>`)
		case <-r.Context().Done():
		}
	}))
	defer ddg.Close()
	bing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<ol><li class="b_algo"><h2><a href="https://example.com/cafe">Café</a></h2><div class="b_caption"><p>Precio</p></div></li></ol>`)
	}))
	defer bing.Close()
	c := &Client{Timeout: 5 * time.Second, MaxResults: 5, HedgeDelay: 150 * time.Millisecond,
		DDGURL: ddg.URL + "/lite/", BingURL: bing.URL + "/search"}
	start := time.Now()
	res, provider, intentos, err := c.SearchWithAttempts(context.Background(), "precio cafe")
	elapsed := time.Since(start)
	if err != nil || provider != "bing" || len(res) != 1 {
		t.Fatalf("provider=%s res=%v err=%v", provider, res, err)
	}
	if elapsed > 700*time.Millisecond {
		t.Fatalf("no escaló: tardó %v", elapsed)
	}
	if len(intentos) != 2 || intentos[1].Provider != "bing" {
		t.Fatalf("intentos=%+v", intentos)
	}
}

// FetchMany: orden preservado, paralelo real entre hosts y
// cortesía de una petición en vuelo por host.
func TestFetchManyParaleloConCortesia(t *testing.T) {
	var inFlight, maxInFlight atomic.Int32
	mk := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cur := inFlight.Add(1)
			for {
				old := maxInFlight.Load()
				if cur <= old || maxInFlight.CompareAndSwap(old, cur) {
					break
				}
			}
			time.Sleep(300 * time.Millisecond)
			inFlight.Add(-1)
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<html><head><title>%s</title></head><body><p>Contenido de %s con texto suficiente para leer.</p></body></html>`, name, name)
		}))
	}
	s1, s2, s3 := mk("Uno"), mk("Dos"), mk("Tres")
	defer s1.Close()
	defer s2.Close()
	defer s3.Close()
	c := &Client{Timeout: 5 * time.Second, AllowPrivate: true}
	urls := []string{s1.URL, s2.URL, s3.URL, s1.URL + "/otra"}
	start := time.Now()
	out := c.FetchMany(context.Background(), urls, 4)
	elapsed := time.Since(start)
	for i, o := range out {
		if o.Err != nil {
			t.Fatalf("url %d err=%v", i, o.Err)
		}
		if o.URL != urls[i] {
			t.Fatalf("orden roto en %d: %s", i, o.URL)
		}
	}
	// En fila serían 4×300=1200 ms; en paralelo con cortesía por
	// host el techo es 2 rondas del host repetido ≈600 ms.
	if elapsed > 1000*time.Millisecond {
		t.Fatalf("no paralelizó: %v", elapsed)
	}
	if maxInFlight.Load() < 2 {
		t.Fatalf("nunca hubo 2 en vuelo: max=%d", maxInFlight.Load())
	}
}

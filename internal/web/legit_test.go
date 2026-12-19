package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// La misma página no se golpea dos veces: la segunda lectura
// sale de la caché cortés y el servidor ve una sola petición.
func TestFetchCacheNoGolpeaDosVeces(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `<html><head><meta property="og:title" content="Roya"></head><body><p>La roya del café avanza con humedad.</p></body></html>`)
	}))
	defer srv.Close()
	c := &Client{Timeout: 5 * time.Second, AllowPrivate: true, HostPause: -1}
	p1, err := c.Fetch(context.Background(), srv.URL+"/articulo?utm_source=x")
	if err != nil || p1.FromCache {
		t.Fatalf("primera: %+v %v", p1, err)
	}
	p2, err := c.Fetch(context.Background(), srv.URL+"/articulo")
	if err != nil || !p2.FromCache {
		t.Fatalf("segunda debió venir de caché: %+v %v", p2, err)
	}
	if hits.Load() != 1 {
		t.Fatalf("el sitio recibió %d peticiones, esperaba 1", hits.Load())
	}
}

// Ante 429 con Retry-After corto se reintenta una vez y se lee;
// ante 403 no se insiste y el error declara el bloqueo ofreciendo
// abrir el enlace, sin disfraz.
func TestFetchRetrocesoYErrorHonesto(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `<html><head><meta property="og:title" content="Calma"></head><body><p>Contenido tras la espera cortés.</p></body></html>`)
	}))
	defer srv.Close()
	c := &Client{Timeout: 5 * time.Second, AllowPrivate: true, HostPause: -1, CacheTTL: -1}
	p, err := c.Fetch(context.Background(), srv.URL+"/lento")
	if err != nil || p.Title != "Calma" || hits.Load() != 2 {
		t.Fatalf("429 con reintento: %+v hits=%d %v", p, hits.Load(), err)
	}

	var hits403 atomic.Int32
	srv403 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits403.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv403.Close()
	_, err = c.Fetch(context.Background(), srv403.URL+"/muro")
	if err == nil || !strings.Contains(err.Error(), "no lo fuerzo con disfraz") ||
		!strings.Contains(err.Error(), srv403.URL+"/muro") {
		t.Fatalf("403 debió declararse honesto: %v", err)
	}
	if hits403.Load() != 1 {
		t.Fatalf("un 403 no se reintenta: hits=%d", hits403.Load())
	}
}

// Si la página bloquea pero existe API pública oficial, se lee
// por la ruta oficial y se declara así.
func TestFetchRutaOficialWikipedia(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/rest_v1/page/summary/") {
			t.Errorf("ruta inesperada %s", r.URL.Path)
		}
		if !strings.HasPrefix(r.Header.Get("User-Agent"), "Chase/") {
			t.Errorf("presentación incoherente: %s", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"title":"Hemileia vastatrix","extract":"Hongo de la roya del café."}`)
	}))
	defer api.Close()
	// La página "bloquea" porque el host real no se toca en la
	// prueba: se fuerza el fallo con un cliente sin red útil vía
	// OfficialBase y un fetchOnce que falla por esquema privado.
	c := &Client{Timeout: 5 * time.Second, HostPause: -1, OfficialBase: api.URL}
	p, err := c.fetchOfficial(context.Background(),
		"https://es.wikipedia.org/wiki/Hemileia_vastatrix",
		officialRoute("https://es.wikipedia.org/wiki/Hemileia_vastatrix"))
	if err != nil || p.Via != "api-oficial" || !strings.Contains(p.Text, "roya") {
		t.Fatalf("ruta oficial: %+v %v", p, err)
	}
	if officialRoute("https://example.com/articulo") != "" {
		t.Fatal("sin ruta oficial mapeada debe devolver vacío")
	}
	if got := officialRoute("https://github.com/iglm/chase"); got != "https://api.github.com/repos/iglm/chase" {
		t.Fatalf("github: %s", got)
	}
	if got := officialRoute("https://zenodo.org/records/25222948"); got != "https://zenodo.org/api/records/25222948" {
		t.Fatalf("zenodo: %s", got)
	}
}

// La presentación es una sola y con la versión real: nada de
// convivir Chase/0.5 y Chase/0.6 como antes de la auditoría.
func TestPresentacionCoherente(t *testing.T) {
	if !strings.HasPrefix(userAgent(), "Chase/") ||
		!strings.Contains(userAgent(), "github.com/iglm/chase") {
		t.Fatalf("UA: %s", userAgent())
	}
	if !strings.Contains(userAgentCompatible(), userAgent()) {
		t.Fatalf("UA compatible debe declarar el mismo Chase: %s", userAgentCompatible())
	}
	if !strings.HasPrefix(acceptLanguage, "es-CO") {
		t.Fatalf("idioma: %s", acceptLanguage)
	}
}

// getJSON honra Retry-After ante 429 y reintenta una sola vez.
func TestGetJSONRetroceso429(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()
	c := &Client{Timeout: 5 * time.Second}
	var out struct {
		OK bool `json:"ok"`
	}
	if err := c.getJSON(context.Background(), srv.URL, nil, &out); err != nil || !out.OK {
		t.Fatalf("getJSON: %+v %v", out, err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits=%d, esperaba 2", hits.Load())
	}
}

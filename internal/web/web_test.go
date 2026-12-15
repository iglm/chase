package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchMetadataFirstUniversalReader(t *testing.T) {
	// Chase reads through lectura-web-universal: OpenGraph/JSON-LD
	// first, readable text after, chrome stripped, 0 model tokens.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<html><head><title>ignored</title>
<meta property="og:title" content="Café &amp; clima">
<meta property="og:description" content="Resumen público del artículo">
<meta property="article:author" content="Lucas">
<link rel="alternate" type="application/rss+xml" href="/feed.xml">
</head><body><nav><p>Inicio menú navegación larga de la página</p></nav>
<script>alert(1)</script>
<p>La roya del café avanza con humedad alta y temperaturas moderadas en la zona cafetera.</p>
</body></html>`)
	}))
	defer srv.Close()
	c := &Client{Timeout: 5e9, MaxBytes: 1 << 20, MaxChars: 1000, AllowPrivate: true}
	page, err := c.Fetch(context.Background(), srv.URL+"/articulo?utm_source=x")
	if err != nil {
		t.Fatal(err)
	}
	if page.Title != "Café & clima" || page.Via != "opengraph" || page.Author != "Lucas" {
		t.Fatalf("page=%+v", page)
	}
	if !strings.Contains(page.Text, "roya del café") || strings.Contains(page.Text, "alert") {
		t.Fatalf("text=%q", page.Text)
	}
	if len(page.Feeds) != 1 || !strings.HasSuffix(page.Feeds[0], "/feed.xml") {
		t.Fatalf("feeds=%v", page.Feeds)
	}
}

func TestFetchRejectsPrivateAndSchemes(t *testing.T) {
	c := &Client{Timeout: 5e9, MaxBytes: 1 << 20, MaxChars: 1000}
	for _, u := range []string{
		"file:///etc/passwd", "ftp://example.com/x",
		"http://127.0.0.1:8080/admin", "http://10.0.0.5/",
		"http://[::1]/", "https://user:pass@example.com/",
	} {
		if _, err := c.Fetch(context.Background(), u); err == nil {
			t.Fatalf("debió rechazar %s", u)
		}
	}
}

func TestFetchAndSearchSearXNG(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"results":[{"title":"Roya","url":"https://example.com/roya","content":"Resumen útil sobre roya del café y su manejo integrado."}]}`)
	})
	mux.HandleFunc("/roya", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<title>Roya</title><p>Contenido legible suficientemente largo sobre la roya del café.</p>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := &Client{SearXNGURL: srv.URL, Timeout: 5e9, MaxResults: 5,
		MaxBytes: 1 << 20, MaxChars: 1000, AllowPrivate: true}
	res, provider, err := c.Search(context.Background(), "roya café")
	if err != nil || provider != "searxng" || len(res) != 1 || res[0].URL == "" {
		t.Fatalf("search=%v %q %v", res, provider, err)
	}
	page, err := c.Fetch(context.Background(), srv.URL+"/roya")
	if err != nil || !strings.Contains(page.Text, "roya del café") {
		t.Fatalf("fetch=%+v %v", page, err)
	}
}

func TestSearchOptOutIsHonest(t *testing.T) {
	// Default search is ON with no provider; only an explicit
	// owner opt-out disables it, and then the error says so.
	c := &Client{Timeout: 5e9, NoDefaultSearch: true}
	if _, _, err := c.Search(context.Background(), "café"); err == nil ||
		!strings.Contains(err.Error(), "CHASE_WEB_DEFAULT_SEARCH=off") {
		t.Fatalf("err=%v", err)
	}
}

func TestDefaultSearchNoProvider(t *testing.T) {
	ddg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<a class='result-link' href='//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fcafe'>Café ejemplo</a>
		<td class='result-snippet'>Precio del café pergamino</td>`)
	}))
	defer ddg.Close()
	c := &Client{Timeout: 5 * time.Second, MaxResults: 5, DDGURL: ddg.URL + "/lite/"}
	if !c.SearchEnabled() {
		t.Fatal("default search must be on with no provider configured")
	}
	res, provider, err := c.Search(context.Background(), "precio cafe")
	if err != nil || provider != "duckduckgo" || len(res) != 1 || res[0].URL != "https://example.com/cafe" {
		t.Fatalf("default search: %+v %s %v", res, provider, err)
	}
}

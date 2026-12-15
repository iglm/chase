package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtractTextStripsChrome(t *testing.T) {
	doc := `<html><head><title> Café &amp; clima </title><style>x{}</style></head>
<body><nav><a href="/">Inicio menú navegación larga</a></nav>
<script>alert(1)</script>
<article><h1>Título principal del artículo</h1>
<p>La roya del café avanza con humedad alta y temperaturas moderadas en la zona cafetera.</p>
<p>Segundo párrafo con información suficiente para superar el filtro de ruido.</p></article>
<footer>Pie de página con enlaces y avisos legales extensos</footer></body></html>`
	title, text := ExtractText(doc)
	if title != "Café & clima" {
		t.Fatalf("title=%q", title)
	}
	if !strings.Contains(text, "roya del café") || strings.Contains(text, "alert") ||
		strings.Contains(text, "Pie de página") || strings.Contains(text, "Inicio menú") {
		t.Fatalf("text=%q", text)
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

func TestSearchWithoutProviderIsHonest(t *testing.T) {
	c := &Client{Timeout: 5e9}
	if _, _, err := c.Search(context.Background(), "café"); err == nil ||
		!strings.Contains(err.Error(), "CHASE_SEARXNG_URL") {
		t.Fatalf("err=%v", err)
	}
}

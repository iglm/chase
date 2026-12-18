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

// Segundo motor sin clave: DDG vacío no termina la búsqueda; Bing
// HTML responde antes que Wikipedia y el registro de intentos lo
// muestra en orden (motor, consulta, conteo).
func TestBingSegundoMotorTrasDDG(t *testing.T) {
	ddg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<html><body>sin resultados</body></html>`)
	}))
	defer ddg.Close()
	wrapped := "https://www.bing.com/ck/a?!&&p=x&u=a1" +
		"aHR0cHM6Ly9leGFtcGxlLmNvbS9mbGFtbWEtYg" // https://example.com/flamma-b
	bing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "flamma precio" {
			t.Errorf("bing q=%q", r.URL.Query().Get("q"))
		}
		io.WriteString(w, `<ol id="b_results">
<li class="b_algo"><h2><a href="https://example.com/flamma-a">Flamma <strong>500</strong> tienda A</a></h2>
<div class="b_caption"><p>Flamma 500 a $45.900 con envío gratis.</p></div></li>
<li class="b_algo"><h2><a href="`+wrapped+`">Flamma tienda B</a></h2>
<div class="b_caption"><p>Flamma a $62.500 en vitrina.</p></div></li>
<li class="b_algo"><h2><a href="https://www.bing.com/search?q=flamma">interno</a></h2>
<div class="b_caption"><p>no debe salir</p></div></li>
</ol>`)
	}))
	defer bing.Close()
	c := &Client{Timeout: 5 * time.Second, MaxResults: 5,
		DDGURL: ddg.URL + "/lite/", BingURL: bing.URL + "/search"}
	if got := strings.Join(c.SearchProviders(), ","); got != "duckduckgo,bing,wikipedia" {
		t.Fatalf("cadena=%s", got)
	}
	res, provider, intentos, err := c.SearchWithAttempts(context.Background(), "flamma precio")
	if err != nil || provider != "bing" || len(res) != 2 {
		t.Fatalf("bing: %+v %s %v", res, provider, err)
	}
	if res[0].URL != "https://example.com/flamma-a" || res[1].URL != "https://example.com/flamma-b" {
		t.Fatalf("urls sin desenvolver o internas: %+v", res)
	}
	if !strings.Contains(res[0].Snippet, "envío gratis") || strings.Contains(res[0].Title, "<") {
		t.Fatalf("fragmento/título: %+v", res[0])
	}
	if len(intentos) != 2 || intentos[0].Provider != "duckduckgo" || intentos[0].Results != 0 ||
		intentos[1].Provider != "bing" || intentos[1].Results != 2 || intentos[1].Query != "flamma precio" {
		t.Fatalf("intentos=%+v", intentos)
	}
}

// DDG y Bing vacíos: Wikipedia sigue siendo el último recurso y los
// tres intentos quedan registrados.
func TestBingVacioCaeAWikipedia(t *testing.T) {
	vacio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<html><body>nada</body></html>`)
	}))
	defer vacio.Close()
	wiki := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `["cafe",["Café"],["planta"],["https://es.wikipedia.org/wiki/Café"]]`)
	}))
	defer wiki.Close()
	c := &Client{Timeout: 5 * time.Second, MaxResults: 5,
		DDGURL: vacio.URL + "/lite/", BingURL: vacio.URL + "/search", WikiURL: wiki.URL + "/w/api.php"}
	res, provider, intentos, err := c.SearchWithAttempts(context.Background(), "cafe")
	if err != nil || provider != "wikipedia" || len(res) != 1 {
		t.Fatalf("wiki: %+v %s %v", res, provider, err)
	}
	if len(intentos) != 3 || intentos[1].Provider != "bing" || intentos[1].Results != 0 ||
		intentos[2].Provider != "wikipedia" || intentos[2].Results != 1 {
		t.Fatalf("intentos=%+v", intentos)
	}
}

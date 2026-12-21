package sitemaps

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const urlset = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">
<url><loc>https://ejemplo.co/cafe</loc><lastmod>2026-12-01</lastmod><changefreq>weekly</changefreq><priority>0.8</priority>
<image:image><image:loc>https://ejemplo.co/cafe.png</image:loc></image:image></url>
<url><loc>https://ejemplo.co/cacao</loc><lastmod>2026-12-15T10:30:00-05:00</lastmod></url>
</urlset>`

func TestAnalizarUrlset(t *testing.T) {
	res, err := Analizar(strings.NewReader(urlset))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.URLs) != 2 || res.URLs[0].Loc != "https://ejemplo.co/cafe" ||
		res.URLs[0].Prioridad != 0.8 || res.URLs[0].Frecuencia != "weekly" ||
		len(res.URLs[0].Imagenes) != 1 || res.URLs[0].UltimaMod.Year() != 2026 ||
		res.URLs[1].Prioridad != -1 {
		t.Fatalf("%+v", res.URLs)
	}
}

func TestGzipEIndiceRecursivo(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	gz.Write([]byte(urlset))
	gz.Close()
	res, err := Analizar(&buf)
	if err != nil || len(res.URLs) != 2 {
		t.Fatalf("gzip: %v %+v", err, res)
	}
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
		<sitemap><loc>%s/hijo.xml</loc></sitemap>
		<sitemap><loc>%s/sitemap.xml</loc></sitemap></sitemapindex>`, srv.URL, srv.URL)
	})
	mux.HandleFunc("/hijo.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(urlset))
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	urls, err := Descargar(context.Background(), nil, srv.URL+"/sitemap.xml", 100)
	if err != nil || len(urls) != 2 {
		t.Fatalf("índice recursivo sin ciclos: %v %d", err, len(urls))
	}
}

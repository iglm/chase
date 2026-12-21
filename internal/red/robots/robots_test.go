package robots

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Paridad con urllib.robotparser (oráculo Python 3.12, ver oraculo.py):
// coinciden en prefijo Disallow, grupo específico, Crawl-delay y Sitemap.
// Divergen a propósito, siguiendo RFC 9309 donde robotparser no llega:
// Allow de regla más larga y comodín * con ancla $.
const ejemplo = `User-agent: *
Disallow: /privado/
Allow: /privado/publico
Disallow: /*.pdf$
Crawl-delay: 5
Sitemap: https://ejemplo.co/sitemap.xml

User-agent: ChaseBot
Disallow: /solo-chase/
`

func TestParidadRobotparser(t *testing.T) {
	r, err := Analizar(strings.NewReader(ejemplo))
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		ua, ruta string
		esperado bool
	}{
		{"*", "/privado/x", false},           // paridad
		{"ChaseBot", "/solo-chase/a", false}, // paridad
		{"ChaseBot", "/privado/x", true},     // paridad: grupo específico manda
		{"Otro", "/inicio", true},            // paridad
		{"*", "/privado/publico", true},      // RFC 9309; robotparser dice false
		{"*", "/doc.pdf", false},             // RFC 9309; robotparser dice true
		{"*", "/doc.pdf?x=1", true},          // $ ancla al final
	}
	for _, c := range casos {
		if got := r.Permitido(c.ua, c.ruta); got != c.esperado {
			t.Errorf("%s %s = %v, esperado %v", c.ua, c.ruta, got, c.esperado)
		}
	}
	if r.Espera("*") != 5*time.Second {
		t.Errorf("espera %v", r.Espera("*"))
	}
	if len(r.Sitemaps) != 1 || r.Sitemaps[0] != "https://ejemplo.co/sitemap.xml" {
		t.Errorf("sitemaps %v", r.Sitemaps)
	}
}

func TestDescargar404Y500(t *testing.T) {
	srv404 := httptest.NewServer(http.NotFoundHandler())
	defer srv404.Close()
	r, err := Descargar(context.Background(), nil, srv404.URL)
	if err != nil || !r.Permitido("x", "/todo") {
		t.Fatalf("404: %v", err)
	}
	srv500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(500)
	}))
	defer srv500.Close()
	r, err = Descargar(context.Background(), nil, srv500.URL)
	if err != nil || r.Permitido("x", "/todo") {
		t.Fatalf("500 debe prohibir todo: %v", err)
	}
}

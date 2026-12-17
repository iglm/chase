package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// PWA iPhone: manifest solo con token (lleva el token en
// start_url), service worker e icono públicos sin secretos, y
// el guard deja pasar al dueño con token desde un Host no
// loopback (proxy HTTPS propio) sin abrir a extraños.
func TestPWA(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	h := s.Handler()

	// Manifest sin token: prohibido, el token no se regala.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, testReq("GET", "/manifest.webmanifest", nil))
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), s.Token) {
		t.Fatalf("manifest sin token: %d", rec.Code)
	}
	// Manifest con token: instalable, standalone, start_url con token.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, testReq("GET", "/manifest.webmanifest?token="+s.Token, nil))
	if rec.Code != 200 {
		t.Fatalf("manifest con token: %d", rec.Code)
	}
	var man map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &man); err != nil {
		t.Fatal(err)
	}
	if man["display"] != "standalone" || man["short_name"] != "Chase" ||
		man["start_url"] != "/?token="+s.Token {
		t.Fatalf("manifest wrong: %v", man)
	}
	if icons, ok := man["icons"].([]any); !ok || len(icons) == 0 {
		t.Fatalf("manifest sin iconos: %v", man)
	}
	// Service worker e icono: públicos, sin token, y el SW no
	// cachea la página ni /api/.
	for _, path := range []string{"/sw.js", "/icon.png"} {
		rec = httptest.NewRecorder()
		req := httptest.NewRequest("GET", path, nil)
		req.Host = "chase.tailnet.example"
		h.ServeHTTP(rec, req)
		if rec.Code != 200 || strings.Contains(rec.Body.String(), s.Token) {
			t.Fatalf("%s publico: %d", path, rec.Code)
		}
	}
	if strings.Contains(serviceWorker, "/api/") && !strings.Contains(serviceWorker, "nada de eso se cachea") {
		t.Fatal("service worker no debe cachear /api/")
	}
	if !strings.Contains(serviceWorker, "c.addAll(['/icon.png'])") {
		t.Fatal("service worker debe cachear solo el icono")
	}
	// Página con metas Apple + manifest + registro SW.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	body := rec.Body.String()
	for _, want := range []string{"apple-mobile-web-app-capable", "apple-touch-icon",
		"/manifest.webmanifest?token=" + s.Token, "serviceWorker"} {
		if !strings.Contains(body, want) {
			t.Fatalf("pagina sin %q", want)
		}
	}
	// Host no loopback CON token pero SIN declarar: prohibido
	// (contrato C1 intacto, ni el token abre un host ajeno).
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/?token="+s.Token, nil)
	req.Host = "chase.tailnet.example"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("host no declarado con token debio ser 403: %d", rec.Code)
	}
	// Host declarado por el dueño (su proxy/tailnet) CON token: pasa.
	t.Setenv("CHASE_DESKTOP_ALLOW_HOSTS", "chase.tailnet.example")
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/?token="+s.Token, nil)
	req.Host = "chase.tailnet.example"
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("dueno con token via proxy declarado: %d", rec.Code)
	}
	// Host declarado SIN token: prohibido igual.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/", nil)
	req.Host = "chase.tailnet.example"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("host declarado sin token debio ser 403: %d", rec.Code)
	}
	// Host no loopback SIN token: sigue prohibido (rebinding).
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/", nil)
	req.Host = "evil.example"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("rebinding sin token debio ser 403: %d", rec.Code)
	}
}

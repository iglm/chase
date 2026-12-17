package desktop

// PWA (frente P1 instaladores): Chase Desktop instalable en la
// pantalla de inicio del iPhone (Safari → Compartir → Añadir a
// pantalla de inicio) y en cualquier navegador con manifest.
// Sin tienda, sin cuenta, sin CDN: manifest, service worker e
// icono salen del mismo binario.
//
// Seguridad, sin rebajar el guard anti DNS-rebinding:
//   - El manifest lleva el token en start_url, así que solo se
//     sirve a quien ya tiene el token (igual que la página).
//   - El service worker NUNCA cachea la página (lleva el token
//     embebido) ni /api/: solo el icono; sin red muestra un
//     aviso honesto en vez de un chat falso.
//   - El icono es público (es el logo) y no revela nada.
//   - iOS solo registra service workers en contexto seguro
//     (HTTPS o localhost): por HTTP en LAN el acceso directo a
//     pantalla de inicio funciona igual, sin caché offline.
//     Ver docs/pwa-iphone.md.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
)

//go:embed icon.png
var pwaIcon []byte

// manifest sirve el Web App Manifest con el token en start_url:
// la PWA instalada abre directo al chat sin pedir nada. Sin
// token válido no hay manifest (el token no se regala).
func (s *Server) manifest(w http.ResponseWriter, r *http.Request) {
	if !s.tokenOK(r.URL.Query().Get("token")) && !s.tokenOK(r.Header.Get("X-Chase-Token")) {
		http.Error(w, "token", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"name":             "Chase",
		"short_name":       "Chase",
		"description":      "Chase, tu agente liviano: chat local, lo frecuente cuesta 0 tokens.",
		"lang":             "es",
		"start_url":        "/?token=" + s.Token,
		"scope":            "/",
		"display":          "standalone",
		"orientation":      "portrait",
		"background_color": "#0e1411",
		"theme_color":      "#0e1411",
		"icons": []map[string]any{
			{"src": "/icon.png", "sizes": "512x512", "type": "image/png", "purpose": "any"},
			{"src": "/icon.png", "sizes": "512x512", "type": "image/png", "purpose": "maskable"},
		},
	})
}

const serviceWorker = `// Chase PWA: solo cachea el icono. La pagina lleva el token y
// /api/ es el chat vivo: nada de eso se cachea jamas.
const CACHE = 'chase-pwa-v1';
self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(['/icon.png'])).then(() => self.skipWaiting()));
});
self.addEventListener('activate', (e) => {
  e.waitUntil(caches.keys().then((ks) => Promise.all(ks.filter((k) => k !== CACHE).map((k) => caches.delete(k)))).then(() => self.clients.claim()));
});
self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url);
  if (url.pathname === '/icon.png') {
    e.respondWith(caches.match('/icon.png').then((hit) => hit || fetch(e.request)));
    return;
  }
  if (e.request.mode === 'navigate') {
    e.respondWith(fetch(e.request).catch(() => new Response(
      '<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">' +
      '<title>Chase</title><body style="font-family:system-ui;background:#0e1411;color:#eef3ee;padding:24px">' +
      '<h1>Chase no responde</h1><p>El computador o servidor donde vive Chase esta apagado o fuera de alcance. ' +
      'Enciendelo, corre <b>chase desktop</b> y vuelve a abrir este acceso. Nada se perdio: tu cerebro vive alla.</p>',
      {headers: {'Content-Type': 'text/html; charset=utf-8'}})));
  }
});
`

func (s *Server) serviceWorker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Service-Worker-Allowed", "/")
	fmt.Fprint(w, serviceWorker)
}

func (s *Server) icon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(pwaIcon)
}

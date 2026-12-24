package httpx

// Guard anti-CSRF para servidores locales (auditoría 2026-12-23,
// parche B2, M-398): escuchar solo en loopback no basta, porque
// cualquier página web abierta en el navegador del dueño puede
// hacer POST a http://127.0.0.1:<puerto>/... (CSRF cross-site)
// aunque no pueda leer la respuesta. El guard exige Host
// loopback (anti DNS-rebinding) y, en métodos que cambian estado,
// rechaza Sec-Fetch-Site cross-site/same-site y cualquier Origin
// que no sea loopback. Clientes sin navegador (curl, la propia
// app) no mandan Origin ni Sec-Fetch-Site y siguen pasando: el
// riesgo que se cierra es el del navegador, no el local.

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

// IsLoopbackHost dice si hostport (con o sin puerto, con o sin
// corchetes IPv6) nombra el propio equipo.
func IsLoopbackHost(hostport string) bool {
	h := strings.TrimSpace(hostport)
	if parsed, _, err := net.SplitHostPort(h); err == nil {
		h = parsed
	}
	h = strings.Trim(h, "[]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// LoopbackCSRFGuard envuelve next con el guard descrito arriba.
// maxBodyBytes > 0 acota el cuerpo de los métodos con cuerpo con
// http.MaxBytesReader: un POST gigante no se carga entero en RAM
// antes de que el handler lo rechace.
func LoopbackCSRFGuard(maxBodyBytes int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsLoopbackHost(r.Host) {
			http.Error(w, "solo loopback", http.StatusForbidden)
			return
		}
		if ra, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && ra != "" {
			if ip := net.ParseIP(strings.Trim(ra, "[]")); ip != nil && !ip.IsLoopback() {
				http.Error(w, "solo loopback", http.StatusForbidden)
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			// Sec-Fetch-Site lo pone el navegador y la página
			// atacante no puede falsificarlo: cross-site y
			// same-site (otro subdominio/puerto ajeno) fuera;
			// same-origin y none (navegación directa) pasan.
			if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" && sfs != "same-origin" && sfs != "none" {
				http.Error(w, "origen cross-site bloqueado", http.StatusForbidden)
				return
			}
			if orig := strings.TrimSpace(r.Header.Get("Origin")); orig != "" {
				u, err := url.Parse(orig)
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !IsLoopbackHost(u.Host) {
					http.Error(w, "origen no local bloqueado", http.StatusForbidden)
					return
				}
			}
			if maxBodyBytes > 0 && r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
			}
		}
		next.ServeHTTP(w, r)
	})
}

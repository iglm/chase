package desktop

// Bienvenida «Empieza ya, sin clave» (primer éxito): poda de
// botones 2026-12-22 aprobada por Lucas. Antes se ocultaba con
// localStorage y reaparecía en la APK al cambiar el puerto del
// servidor local (origen distinto, almacenamiento nuevo), aunque
// ya hubiera proveedor configurado. Ahora el servidor decide:
// con proveedor configurado el bloque ni se inyecta en la página,
// y el «ya visto» se persiste en el cerebro del servidor, no en
// el navegador. Instalación nueva sin proveedor: una sola vez.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	primerExitoInicio = "<!--PRIMER_EXITO_INICIO-->"
	primerExitoFin    = "<!--PRIMER_EXITO_FIN-->"
)

// proveedorConfigurado reports whether the owner already has a
// working model provider: a key on the active client, or an
// active local runtime that needs no key. Names only, never keys.
func (s *Server) proveedorConfigurado() bool {
	s.modeloMu.Lock()
	defer s.modeloMu.Unlock()
	if s.Agent == nil || s.Agent.Client == nil {
		return false
	}
	snap := s.Agent.Client.Snapshot()
	return snap.HasKey || isLocalProvider(snap.Provider)
}

// primerExitoPath is where the «ya visto» lives: inside the
// cerebro (hidden folder, never listed as a note), falling back
// to the ledger folder when no cerebro is configured.
func (s *Server) primerExitoPath() string {
	base := ""
	if s.Agent != nil {
		base = s.Agent.Cerebro
		if base == "" && s.Agent.LedgerPath != "" {
			base = filepath.Dir(s.Agent.LedgerPath)
		}
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, ".chase", "primer-exito.json")
}

func (s *Server) primerExitoVisto() bool {
	path := s.primerExitoPath()
	if path == "" {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var v struct {
		Visto bool `json:"visto"`
	}
	return json.Unmarshal(data, &v) == nil && v.Visto
}

// mostrarPrimerExito: solo instalación nueva sin proveedor y sin
// «ya visto» en el servidor.
func (s *Server) mostrarPrimerExito() bool {
	return !s.proveedorConfigurado() && !s.primerExitoVisto()
}

// inyectarPrimerExito strips the welcome block from the page
// unless it must be shown; markers never reach the browser.
func (s *Server) inyectarPrimerExito(html string) string {
	i := strings.Index(html, primerExitoInicio)
	j := strings.Index(html, primerExitoFin)
	if i < 0 || j < i {
		return html
	}
	if s.mostrarPrimerExito() {
		return html[:i] + html[i+len(primerExitoInicio):j] +
			html[j+len(primerExitoFin):]
	}
	return html[:i] + html[j+len(primerExitoFin):]
}

// primerExitoMarcarVisto persists the «ya visto» in the cerebro
// so the welcome never reappears on another port or WebView.
func (s *Server) primerExitoMarcarVisto(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Estado string `json:"estado"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req)
	estado := strings.TrimSpace(req.Estado)
	if estado != "hecho" && estado != "omitido" {
		estado = "omitido"
	}
	path := s.primerExitoPath()
	if path == "" {
		http.Error(w, "sin cerebro donde guardar el ya visto", http.StatusInternalServerError)
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		http.Error(w, "no pude guardar el ya visto", http.StatusInternalServerError)
		return
	}
	data, _ := json.Marshal(map[string]any{
		"visto": true, "estado": estado,
		"at": time.Now().Format(time.RFC3339),
	})
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		http.Error(w, "no pude guardar el ya visto", http.StatusInternalServerError)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		http.Error(w, "no pude guardar el ya visto", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "visto": true, "estado": estado})
}

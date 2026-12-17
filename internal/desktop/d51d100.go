package desktop

// Tramo D51-D100: expone en el desktop local (loopback + token,
// igual que el resto) los núcleos deterministas de
// internal/d51d100: perfiles de modelo (D51), ayuda contextual y
// reporte redactado (D100), clasificador de bandeja (D70),
// revisión antes de compartir (D76) y diagnóstico sin secretos
// (D90). Nada gasta tokens ni sale del equipo.
//
// Cableado (una línea en Handler, la integra el coordinador):
//   s.registrarD51D100(mux)

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/iglm/chase/internal/d51d100"
)

func (s *Server) registrarD51D100(mux *http.ServeMux) {
	mux.HandleFunc("/api/d51/perfiles", s.d51Perfiles)
	mux.HandleFunc("/api/d51/ayuda", s.d51Ayuda)
	mux.HandleFunc("/api/d51/clasificar", s.d51Clasificar)
	mux.HandleFunc("/api/d51/revisar-compartir", s.d51RevisarCompartir)
	mux.HandleFunc("/api/d51/diagnostico", s.d51Diagnostico)
}

// d51Perfiles: Rápido/Equilibrado/Profundo/Local con el proveedor
// activo; el perfil Local declara «nada sale de este equipo» (D53).
func (s *Server) d51Perfiles(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	proveedor, barato, fuerte := "", "", ""
	if s.Agent != nil && s.Agent.Client != nil {
		proveedor = s.Agent.Client.Provider
		barato = s.Agent.Client.Cheap
		fuerte = s.Agent.Client.Strong
	}
	writeJSON(w, map[string]any{
		"perfiles": d51d100.PerfilesBase(proveedor, barato, fuerte, ""),
		"local":    "Local · nada sale de este equipo",
	})
}

func (s *Server) d51Ayuda(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	writeJSON(w, map[string]any{"ayuda": d51d100.AyudaContextual(r.URL.Query().Get("pantalla"))})
}

type d51ClasificarReq struct {
	Nombre    string `json:"nombre"`
	Contenido string `json:"contenido"`
}

func (s *Server) d51Clasificar(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	var req d51ClasificarReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "json inválido", http.StatusBadRequest)
		return
	}
	writeJSON(w, d51d100.ClasificarPieza(req.Nombre, []byte(req.Contenido), "desktop"))
}

type d51RevisarReq struct {
	Contenido     string   `json:"contenido"`
	Destinatarios []string `json:"destinatarios"`
	UnicaCopia    bool     `json:"unica_copia"`
}

func (s *Server) d51RevisarCompartir(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	var req d51RevisarReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "json inválido", http.StatusBadRequest)
		return
	}
	writeJSON(w, d51d100.RevisarAntesDeCompartir(req.Contenido, req.Destinatarios, req.UnicaCopia))
}

func (s *Server) d51Diagnostico(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	dir := os.TempDir()
	if s.Agent != nil && s.Agent.Cerebro != "" {
		dir = s.Agent.Cerebro
	}
	res := d51d100.Diagnosticar([]d51d100.Chequeo{
		d51d100.ChequeoDisco(dir),
		{Nombre: "modelo", Correr: func() (bool, string, string) {
			if s.Agent != nil && s.Agent.Client != nil && (s.Agent.Client.APIKey != "" || isLocalProvider(s.Agent.Client.Provider)) {
				return true, "proveedor listo: " + s.Agent.Client.Provider, ""
			}
			return false, "sin proveedor listo", "elige un perfil en Modelo o activa el modelo local"
		}},
	})
	writeJSON(w, map[string]any{"diagnostico": res})
}

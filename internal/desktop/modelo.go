package desktop

// Selector visible de proveedor y modelo (M-328): estado activo,
// opciones con cuáles están listas, cambiar en un toque sin
// reiniciar y probar la conexión. Solo loopback + token del
// desktop; las claves nunca salen: solo nombres de variables.

import (
	"encoding/json"
	"net/http"
)

func (s *Server) modeloEstado(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	s.modeloMu.Lock()
	defer s.modeloMu.Unlock()
	st := s.Agent.ProviderState()
	out := map[string]any{"estado": st}
	if r.URL.Query().Get("modelos") == "1" {
		ids, err := s.Agent.ListProviderModels()
		if err != nil {
			out["modelos_error"] = err.Error()
		} else {
			if len(ids) > 300 {
				ids = ids[:300]
			}
			out["modelos"] = ids
		}
	}
	writeJSON(w, out)
}

type modeloReq struct {
	ID     string `json:"id"`
	Fuerte bool   `json:"fuerte"`
}

func (s *Server) modeloProveedor(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req modeloReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil || req.ID == "" {
		http.Error(w, "id de proveedor requerido", http.StatusBadRequest)
		return
	}
	s.modeloMu.Lock()
	defer s.modeloMu.Unlock()
	msg := s.Agent.SwitchProvider(req.ID)
	writeJSON(w, map[string]any{"mensaje": msg, "estado": s.Agent.ProviderState()})
}

func (s *Server) modeloModelo(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req modeloReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil || req.ID == "" {
		http.Error(w, "id de modelo requerido", http.StatusBadRequest)
		return
	}
	s.modeloMu.Lock()
	defer s.modeloMu.Unlock()
	msg := s.Agent.SwitchModel(req.ID, req.Fuerte)
	writeJSON(w, map[string]any{"mensaje": msg, "estado": s.Agent.ProviderState()})
}

func (s *Server) modeloProbar(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	s.modeloMu.Lock()
	defer s.modeloMu.Unlock()
	writeJSON(w, map[string]any{"mensaje": s.Agent.TestProvider(), "estado": s.Agent.ProviderState()})
}

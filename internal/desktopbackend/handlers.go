package desktopbackend

import (
	"encoding/json"
	"io"
	"net/http"
)

// Backend agrupa los núcleos para exponerlos al desktop por HTTP/JSON.
// El coordinador lo monta en el mux existente de internal/desktop.
type Backend struct {
	Docs      *Documentos
	Memoria   *Memoria
	Proyectos *Proyectos
	Perfiles  *Perfiles
}

func NuevoBackend() *Backend {
	return &Backend{Docs: NuevoDocumentos(), Memoria: NuevaMemoria(), Proyectos: NuevosProyectos(), Perfiles: NuevosPerfiles()}
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// Handler devuelve las rutas del tramo:
//
//	POST /api/notas/guardar      {id,contenido,autor}        D14+D24
//	POST /api/notas/proponer     {id,propuesto} -> hunks     D14
//	GET  /api/notas/historial?id=                            D24
//	POST /api/preview?nombre=x.xlsx  (cuerpo = archivo)      D18
//	GET  /api/proyecto?ruta=                                 D22
//	GET  /api/memoria?ambito=                                D41
//	POST /api/memoria/corregir   {id,texto,autor}            D41+D47
//	POST /api/memoria/olvidar    {id,autor}                  D41+D47
//	GET  /api/memoria/historial?id=                          D48
//	POST /api/perfil             {nombre} -> indicador       D43
func (b *Backend) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/notas/guardar", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID, Contenido, Autor string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, b.Docs.Guardar(req.ID, req.Contenido, req.Autor, ""))
	})
	mux.HandleFunc("POST /api/notas/proponer", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID, Propuesto string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonErr(w, err)
			return
		}
		p, err := b.Docs.Proponer(req.ID, req.Propuesto)
		if err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, p)
	})
	mux.HandleFunc("GET /api/notas/historial", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, b.Docs.Historial(r.URL.Query().Get("id")))
	})
	mux.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		datos, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err != nil {
			jsonErr(w, err)
			return
		}
		vp, err := Previsualizar(r.URL.Query().Get("nombre"), datos)
		if err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, vp)
	})
	mux.HandleFunc("GET /api/proyecto", func(w http.ResponseWriter, r *http.Request) {
		p, ok := b.Proyectos.ContextoPara(r.URL.Query().Get("ruta"))
		if !ok {
			jsonErr(w, errSinProyecto)
			return
		}
		jsonOut(w, map[string]any{"proyecto": p, "declaracion": p.Declaracion()})
	})
	mux.HandleFunc("GET /api/memoria", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, b.Memoria.Activos(r.URL.Query().Get("ambito")))
	})
	mux.HandleFunc("POST /api/memoria/corregir", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID, Texto, Autor string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonErr(w, err)
			return
		}
		c, err := b.Memoria.Corregir(req.ID, req.Texto, req.Autor)
		if err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, c)
	})
	mux.HandleFunc("POST /api/memoria/olvidar", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ ID, Autor string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonErr(w, err)
			return
		}
		c, err := b.Memoria.Olvidar(req.ID, req.Autor)
		if err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, c)
	})
	mux.HandleFunc("GET /api/memoria/historial", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, b.Memoria.Historial(r.URL.Query().Get("id")))
	})
	mux.HandleFunc("POST /api/perfil", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Nombre string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonErr(w, err)
			return
		}
		if err := b.Perfiles.Cambiar(req.Nombre); err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, map[string]string{"indicador": b.Perfiles.Indicador()})
	})
	return mux
}

var errSinProyecto = errorString("sin proyecto para esa ruta")

type errorString string

func (e errorString) Error() string { return string(e) }

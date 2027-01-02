package chase

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func servidorFalso(t *testing.T) *httptest.Server {
	t.Helper()
	calc := []byte(`{"nombre":"calculadora","descripcion":"Suma","tipo":"calculadora","permisos":["ninguno"],"plantilla":""}`)
	suma := sha256.Sum256(calc)
	man, _ := json.Marshal(Manifiesto{Version: 1, Repo: "iglm/chase", Herramientas: []EntradaManifiesto{
		{Nombre: "calculadora", Archivo: "calculadora.json", SHA256: hex.EncodeToString(suma[:]), Descripcion: "Suma", Permisos: []string{"ninguno"}},
	}})
	mux := http.NewServeMux()
	mux.HandleFunc("/herramientas/manifiesto.json", func(w http.ResponseWriter, r *http.Request) { w.Write(man) })
	mux.HandleFunc("/herramientas/calculadora.json", func(w http.ResponseWriter, r *http.Request) { w.Write(calc) })
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer clave-falsa" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Chase conectado."}}]}`)
	})
	mux.HandleFunc("/v1beta/models/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "clave-falsa" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"candidates":[{"content":{"parts":[{"text":"Chase conectado."}]}}]}`)
	})
	return httptest.NewServer(mux)
}

func TestMisionDescargaConPermisoYUsa(t *testing.T) {
	srv := servidorFalso(t)
	defer srv.Close()
	c := &Chase{Dir: t.TempDir(), RepoBase: srv.URL + "/herramientas", HTTP: srv.Client()}
	var log strings.Builder
	out, err := c.Mision("suma 2 + 3", func(string) bool { return true }, &log)
	if err != nil || out != "5" {
		t.Fatalf("misión: out=%q err=%v log=%s", out, err, log.String())
	}
	// Segunda vez usa caché sin descargar ni preguntar.
	out, err = c.Mision("cuánto es 4 * 5", func(string) bool { return false }, &log)
	if err != nil || out != "20" {
		t.Fatalf("caché: out=%q err=%v", out, err)
	}
}

func TestMisionSinPermisoNoDescarga(t *testing.T) {
	srv := servidorFalso(t)
	defer srv.Close()
	c := &Chase{Dir: t.TempDir(), RepoBase: srv.URL + "/herramientas", HTTP: srv.Client()}
	_, err := c.Mision("suma 2 + 3", func(string) bool { return false }, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "no diste permiso") {
		t.Fatalf("debió rechazar sin permiso: %v", err)
	}
}

func TestAPIServidorFalso(t *testing.T) {
	srv := servidorFalso(t)
	defer srv.Close()
	c := &Chase{Dir: t.TempDir(), RepoBase: srv.URL + "/herramientas", HTTP: srv.Client()}
	for _, tc := range []struct{ prov, base string }{
		{"openrouter", srv.URL + "/v1"},
		{"7api", srv.URL + "/v1"},
		{"gemini", srv.URL + "/v1beta"},
	} {
		os.Setenv("CHASE_API", tc.prov)
		os.Setenv("CHASE_API_KEY", "clave-falsa")
		os.Setenv("CHASE_MODELO", "modelo-falso")
		os.Setenv("CHASE_API_BASE", tc.base)
		out, err := c.ProbarAPI()
		if err != nil || out != "Chase conectado." {
			t.Fatalf("%s: out=%q err=%v", tc.prov, out, err)
		}
		if strings.Contains(c.EstadoAPI(), "clave-falsa") {
			t.Fatalf("%s: EstadoAPI filtró la clave", tc.prov)
		}
	}
	os.Unsetenv("CHASE_API")
	os.Unsetenv("CHASE_API_KEY")
	os.Unsetenv("CHASE_MODELO")
	os.Unsetenv("CHASE_API_BASE")
}

func TestMemoriaYRechazo(t *testing.T) {
	c := &Chase{Dir: t.TempDir()}
	if err := c.Recordar("visita Morroazul"); err != nil {
		t.Fatal(err)
	}
	m, _ := c.Memoria()
	if !strings.Contains(m, "Morroazul") {
		t.Fatalf("memoria: %q", m)
	}
	if _, err := c.Usar("no-existe", nil); err == nil {
		t.Fatal("debió rechazar herramienta no instalada")
	}
}

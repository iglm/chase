package emparejamiento

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// gemBridgeFalso es un GemBridge OAuth de mentiras pero exigente:
// registro dinámico, autorización con PKCE S256 y state, recurso
// /mcp/ro, intercambio de código verificando el verificador, y
// refresco con rotación (el refresco viejo deja de servir).
type gemBridgeFalso struct {
	mu         sync.Mutex
	desafio    string
	retorno    string
	refrescoOK string
	llamadas   int
}

func (g *gemBridgeFalso) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/register", func(w http.ResponseWriter, r *http.Request) {
		var cuerpo struct {
			Retornos []string `json:"redirect_uris"`
			Grants   []string `json:"grant_types"`
			Metodo   string   `json:"token_endpoint_auth_method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("registro ilegible: %v", err)
		}
		if len(cuerpo.Retornos) != 1 || !strings.HasPrefix(cuerpo.Retornos[0], "http://127.0.0.1:") ||
			!strings.HasSuffix(cuerpo.Retornos[0], "/callback") {
			t.Errorf("retorno debe ser loopback efímero: %v", cuerpo.Retornos)
		}
		if cuerpo.Metodo != "none" {
			t.Errorf("cliente público con PKCE, método=%q", cuerpo.Metodo)
		}
		g.mu.Lock()
		g.retorno = cuerpo.Retornos[0]
		g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"client_id":"cliente-123"}`)
	})
	mux.HandleFunc("/oauth/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("response_type") != "code" || q.Get("client_id") != "cliente-123" ||
			q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" ||
			q.Get("state") == "" || !strings.HasSuffix(q.Get("resource"), "/mcp/ro") {
			t.Errorf("autorización incompleta: %s", r.URL.RawQuery)
			http.Error(w, "mal", http.StatusBadRequest)
			return
		}
		g.mu.Lock()
		g.desafio = q.Get("code_challenge")
		g.mu.Unlock()
		destino := q.Get("redirect_uri") + "?code=codigo-de-un-solo-uso&state=" + url.QueryEscape(q.Get("state"))
		http.Redirect(w, r, destino, http.StatusFound)
	})
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("forma ilegible: %v", err)
		}
		g.mu.Lock()
		g.llamadas++
		g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("grant_type") {
		case "authorization_code":
			suma := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if base64.RawURLEncoding.EncodeToString(suma[:]) != g.desafio {
				t.Errorf("el verificador PKCE no corresponde al desafío")
			}
			if r.Form.Get("code") != "codigo-de-un-solo-uso" || r.Form.Get("client_id") != "cliente-123" {
				t.Errorf("intercambio incompleto: %v", r.Form)
			}
			g.mu.Lock()
			g.refrescoOK = "refresco-1"
			g.mu.Unlock()
			fmt.Fprint(w, `{"access_token":"acceso-1","refresh_token":"refresco-1","token_type":"Bearer","expires_in":3600,"scope":"mcp:read"}`)
		case "refresh_token":
			g.mu.Lock()
			ok := r.Form.Get("refresh_token") == g.refrescoOK && g.refrescoOK != ""
			if ok {
				g.refrescoOK = "refresco-2" // rotación: el viejo muere
			}
			g.mu.Unlock()
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"error":"invalid_grant"}`)
				return
			}
			fmt.Fprint(w, `{"access_token":"acceso-2","refresh_token":"refresco-2","token_type":"Bearer","expires_in":3600,"scope":"mcp:read"}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":"unsupported_grant_type"}`)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// aprobar simula al dueño aprobando en su GemBridge: abre la URL de
// autorización y sigue el retorno al callback loopback de Chase.
func aprobar(t *testing.T) func(string) {
	t.Helper()
	return func(urlAutorizacion string) {
		resp, err := http.Get(urlAutorizacion)
		if err != nil {
			t.Errorf("aprobación simulada falló: %v", err)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("callback respondió %d", resp.StatusCode)
		}
	}
}

func TestConectarFlujoCompletoSinMostrarTokens(t *testing.T) {
	falso := &gemBridgeFalso{}
	srv := falso.servidor(t)
	ruta := filepath.Join(t.TempDir(), "chase", "gembridge-pairing.json")
	a := Nuevo(ruta)
	a.HTTP = srv.Client()

	pub, err := a.Conectar(context.Background(), OpcionesConexion{URL: srv.URL, Avisar: aprobar(t)})
	if err != nil {
		t.Fatalf("Conectar: %v", err)
	}
	if !pub.Emparejado || pub.Pausado || pub.ClienteID != "cliente-123" ||
		!strings.HasSuffix(pub.Recurso, "/mcp/ro") || pub.Alcance != "mcp:read" {
		t.Fatalf("público inesperado: %+v", pub)
	}
	texto := pub.Texto(time.Now())
	for _, secreto := range []string{"acceso-1", "refresco-1", "codigo-de-un-solo-uso"} {
		if strings.Contains(texto, secreto) {
			t.Fatalf("el texto de estado filtró %q", secreto)
		}
	}
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos del estado: %v, quiero 0600", info.Mode().Perm())
	}
	est, err := a.Cargar()
	if err != nil || est.Acceso != "acceso-1" || est.Refresco != "refresco-1" || est.Vence.Before(time.Now()) {
		t.Fatalf("estado guardado: %+v, %v", est, err)
	}
	// La auditoría del evento conectar no lleva tokens.
	auditoria, err := os.ReadFile(a.RutaAuditoria())
	if err != nil || strings.Contains(string(auditoria), "acceso-1") || !strings.Contains(string(auditoria), "conectar") {
		t.Fatalf("auditoría: %s, %v", auditoria, err)
	}
}

func TestCallbackConStateMaloNoConecta(t *testing.T) {
	falso := &gemBridgeFalso{}
	srv := falso.servidor(t)
	ruta := filepath.Join(t.TempDir(), "estado.json")
	a := Nuevo(ruta)
	a.HTTP = srv.Client()
	_, err := a.Conectar(context.Background(), OpcionesConexion{
		URL: srv.URL,
		Avisar: func(urlAutorizacion string) {
			u, _ := url.Parse(urlAutorizacion)
			retorno := u.Query().Get("redirect_uri")
			for i := 0; i < 3; i++ {
				resp, err := http.Get(retorno + "?code=robado&state=no-es-el-mio")
				if err == nil {
					resp.Body.Close()
				}
			}
		},
	})
	if err == nil || !strings.Contains(err.Error(), "no coinciden") {
		t.Fatalf("state malo debe cancelar, err=%v", err)
	}
	if _, err := os.Stat(ruta); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("no debió quedar estado guardado: %v", err)
	}
}

func TestPausarReanudarRevocar(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "estado.json")
	a := Nuevo(ruta)
	if err := a.Guardar(Estado{
		BaseURL: "https://gembridge.example", Recurso: "https://gembridge.example/mcp/ro",
		ClienteID: "cliente-123", Acceso: "acceso-1", Refresco: "refresco-1",
		Vence: time.Now().Add(time.Hour), Alcance: "mcp:read",
	}); err != nil {
		t.Fatal(err)
	}
	pub, err := a.Pausar()
	if err != nil || !pub.Pausado {
		t.Fatalf("Pausar: %+v, %v", pub, err)
	}
	if _, err := a.TokenValido(context.Background()); !errors.Is(err, ErrPausado) {
		t.Fatalf("pausado debe cortar el token, err=%v", err)
	}
	pub, err = a.Reanudar()
	if err != nil || pub.Pausado {
		t.Fatalf("Reanudar: %+v, %v", pub, err)
	}
	if tok, err := a.TokenValido(context.Background()); err != nil || tok != "acceso-1" {
		t.Fatalf("TokenValido tras reanudar: %q, %v", tok, err)
	}
	habia, err := a.Revocar()
	if err != nil || !habia {
		t.Fatalf("Revocar: %v, %v", habia, err)
	}
	if _, err := os.Stat(ruta); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("revocar debe borrar el estado: %v", err)
	}
	if pub, err := a.Publico(); err != nil || pub.Emparejado {
		t.Fatalf("tras revocar no hay emparejamiento: %+v, %v", pub, err)
	}
	if habia, err := a.Revocar(); err != nil || habia {
		t.Fatalf("revocar sin nada es tranquilo: %v, %v", habia, err)
	}
	if _, err := a.Pausar(); !errors.Is(err, ErrSinEmparejar) {
		t.Fatalf("pausar sin emparejar: %v", err)
	}
}

func TestRefrescoConRotacionAntesDeVencer(t *testing.T) {
	falso := &gemBridgeFalso{refrescoOK: "refresco-1"}
	srv := falso.servidor(t)
	ruta := filepath.Join(t.TempDir(), "estado.json")
	a := Nuevo(ruta)
	a.HTTP = srv.Client()
	// Vence en 30 s y el margen es 60 s: refresca antes de vencer.
	if err := a.Guardar(Estado{
		BaseURL: srv.URL, Recurso: srv.URL + "/mcp/ro", ClienteID: "cliente-123",
		Acceso: "acceso-viejo", Refresco: "refresco-1",
		Vence: time.Now().Add(30 * time.Second), Alcance: "mcp:read",
	}); err != nil {
		t.Fatal(err)
	}
	tok, err := a.TokenValido(context.Background())
	if err != nil || tok != "acceso-2" {
		t.Fatalf("TokenValido refrescado: %q, %v", tok, err)
	}
	est, err := a.Cargar()
	if err != nil || est.Refresco != "refresco-2" || est.Acceso != "acceso-2" ||
		est.Vence.Before(time.Now().Add(30*time.Minute)) {
		t.Fatalf("rotación no guardada: %+v, %v", est, err)
	}
	// Ya vigente: no vuelve a llamar al servidor.
	if tok, err := a.TokenValido(context.Background()); err != nil || tok != "acceso-2" {
		t.Fatalf("segundo TokenValido: %q, %v", tok, err)
	}
	falso.mu.Lock()
	defer falso.mu.Unlock()
	if falso.llamadas != 1 {
		t.Fatalf("llamadas a /oauth/token = %d, quiero 1", falso.llamadas)
	}
}

func TestVencidoSinRefrescoValido(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "estado.json")
	a := Nuevo(ruta)
	if err := a.Guardar(Estado{
		BaseURL: "https://gembridge.example", Recurso: "https://gembridge.example/mcp/ro",
		ClienteID: "cliente-123", Acceso: "acceso-viejo",
		Vence: time.Now().Add(-time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.TokenValido(context.Background()); !errors.Is(err, ErrVencido) {
		t.Fatalf("vencido sin refresco: %v", err)
	}
}

func TestNormalizarBase(t *testing.T) {
	casos := []struct {
		entrada, recurso, base, recursoOK string
		falla                             bool
	}{
		{"gembridge.tu-dominio", "", "https://gembridge.tu-dominio", "https://gembridge.tu-dominio/mcp/ro", false},
		{"https://gembridge.tu-dominio/mcp/ro", "", "https://gembridge.tu-dominio", "https://gembridge.tu-dominio/mcp/ro", false},
		{"https://gembridge.tu-dominio/mcp", "", "https://gembridge.tu-dominio", "https://gembridge.tu-dominio/mcp/ro", false},
		{"http://127.0.0.1:9999", "", "http://127.0.0.1:9999", "http://127.0.0.1:9999/mcp/ro", false},
		{"http://gembridge.tu-dominio", "", "", "", true}, // HTTP fuera de loopback: no
		{"https://gembridge.tu-dominio", "https://otro.example/mcp/ro", "", "", true},
		{"", "", "", "", true},
	}
	for _, c := range casos {
		base, recurso, err := normalizarBase(c.entrada, c.recurso)
		if c.falla {
			if err == nil {
				t.Errorf("normalizarBase(%q) debió fallar", c.entrada)
			}
			continue
		}
		if err != nil || base != c.base || recurso != c.recursoOK {
			t.Errorf("normalizarBase(%q) = %q, %q, %v", c.entrada, base, recurso, err)
		}
	}
}

func TestRutaPorDefectoEnvYEstadoDanado(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "mi-estado.json")
	t.Setenv("CHASE_GEMBRIDGE_STATE", ruta)
	if got := RutaPorDefecto(); got != ruta {
		t.Fatalf("RutaPorDefecto = %q, quiero %q", got, ruta)
	}
	if err := os.WriteFile(ruta, []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := PorDefecto()
	if _, err := a.Cargar(); err == nil || !strings.Contains(err.Error(), "revócalo") {
		t.Fatalf("estado dañado debe fallar cerrado con salida: %v", err)
	}
	if habia, err := a.Revocar(); err != nil || !habia {
		t.Fatalf("revocar debe poder borrar el estado dañado: %v, %v", habia, err)
	}
}

package gembridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/emparejamiento"
)

// mcpConOAuth es un GemBridge falso completo: MCP en /mcp y /mcp/ro
// registrando qué Authorization llegó, y /oauth/token con rotación.
type mcpConOAuth struct {
	mu       sync.Mutex
	auths    []string
	rutas    []string
	llamadas int
}

func (m *mcpConOAuth) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.llamadas++
		m.auths = append(m.auths, r.Header.Get("Authorization"))
		m.rutas = append(m.rutas, r.URL.Path)
		m.mu.Unlock()
		if r.URL.Path == "/oauth/token" {
			_ = r.ParseForm()
			w.Header().Set("Content-Type", "application/json")
			if r.Form.Get("grant_type") == "refresh_token" && r.Form.Get("refresh_token") == "refresco-1" {
				fmt.Fprint(w, `{"access_token":"acceso-nuevo","refresh_token":"refresco-nuevo","token_type":"Bearer","expires_in":3600,"scope":"mcp:read"}`)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":"invalid_grant"}`)
			return
		}
		var req struct {
			ID     *int   `json:"id"`
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "initialize":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"protocolVersion":"2024-11-05"}}`, *req.ID)
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"tools":[{"name":"workflow_queue_list"}]}}`, *req.ID)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (m *mcpConOAuth) ultimoAuth() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.auths) == 0 {
		return ""
	}
	return m.auths[len(m.auths)-1]
}

func almacenConEstado(t *testing.T, est emparejamiento.Estado) *emparejamiento.Almacen {
	t.Helper()
	a := emparejamiento.Nuevo(filepath.Join(t.TempDir(), "estado.json"))
	if err := a.Guardar(est); err != nil {
		t.Fatal(err)
	}
	return a
}

func estadoVigente(base string) emparejamiento.Estado {
	return emparejamiento.Estado{
		BaseURL: base, Recurso: base + "/mcp/ro", ClienteID: "cliente-123",
		Acceso: "acceso-emparejado", Refresco: "refresco-1",
		Vence: time.Now().Add(time.Hour), Alcance: "mcp:read",
	}
}

// Sin URL ni token en el entorno, el emparejamiento aprobado manda:
// recurso /mcp/ro y token emparejado.
func TestClienteUsaTokenEmparejadoSinEnv(t *testing.T) {
	falso := &mcpConOAuth{}
	srv := falso.servidor(t)
	a := almacenConEstado(t, estadoVigente(srv.URL))
	a.HTTP = srv.Client()
	c := New(Config{Pairing: a, Timeout: 2 * time.Second})
	if !c.Enabled() {
		t.Fatal("emparejado debe contar como habilitado")
	}
	tools, err := c.ListTools(context.Background())
	if err != nil || len(tools) != 1 {
		t.Fatalf("ListTools emparejado: %v, %v", tools, err)
	}
	if got := falso.ultimoAuth(); got != "Bearer acceso-emparejado" {
		t.Fatalf("Authorization = %q, quiero el token emparejado", got)
	}
	falso.mu.Lock()
	defer falso.mu.Unlock()
	for _, ruta := range falso.rutas {
		if ruta != "/mcp/ro" {
			t.Fatalf("sin URL en el entorno debe usar /mcp/ro, fue %q", ruta)
		}
	}
}

// Con token en el entorno, ese manda sobre el emparejado.
func TestClienteTokenEnvMandaSobreEmparejado(t *testing.T) {
	falso := &mcpConOAuth{}
	srv := falso.servidor(t)
	a := almacenConEstado(t, estadoVigente(srv.URL))
	a.HTTP = srv.Client()
	c := New(Config{URL: srv.URL + "/mcp", Token: "token-del-entorno", Pairing: a, Timeout: 2 * time.Second})
	if _, err := c.ListTools(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := falso.ultimoAuth(); got != "Bearer token-del-entorno" {
		t.Fatalf("Authorization = %q, quiero el del entorno", got)
	}
}

// Pausado es kill switch: corta aunque haya token en el entorno y
// ni siquiera marca al servidor.
func TestClientePausadoCortaAunqueHayaEnv(t *testing.T) {
	falso := &mcpConOAuth{}
	srv := falso.servidor(t)
	est := estadoVigente(srv.URL)
	est.Pausado = true
	a := almacenConEstado(t, est)
	a.HTTP = srv.Client()
	c := New(Config{URL: srv.URL + "/mcp", Token: "token-del-entorno", Pairing: a, Timeout: 2 * time.Second})
	_, err := c.ListTools(context.Background())
	if !errors.Is(err, ErrUnavailable) || !errors.Is(err, emparejamiento.ErrPausado) {
		t.Fatalf("pausado debe ser ErrUnavailable+ErrPausado, fue %v", err)
	}
	falso.mu.Lock()
	llamadas := falso.llamadas
	falso.mu.Unlock()
	if llamadas != 0 {
		t.Fatalf("pausado no debe llamar al servidor, llamó %d veces", llamadas)
	}
	// Reanudar manda en la llamada siguiente, sin reiniciar cliente.
	if _, err := a.Reanudar(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListTools(context.Background()); err != nil {
		t.Fatalf("tras reanudar debe funcionar: %v", err)
	}
}

// Antes de vencer, el cliente refresca con rotación y usa el acceso
// nuevo; el refresco rotado queda guardado.
func TestClienteRefrescaAntesDeVencerConRotacion(t *testing.T) {
	falso := &mcpConOAuth{}
	srv := falso.servidor(t)
	est := estadoVigente(srv.URL)
	est.Acceso = "acceso-por-vencer"
	est.Vence = time.Now().Add(30 * time.Second) // dentro del margen
	a := almacenConEstado(t, est)
	a.HTTP = srv.Client()
	c := New(Config{Pairing: a, Timeout: 2 * time.Second})
	if _, err := c.ListTools(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := falso.ultimoAuth(); got != "Bearer acceso-nuevo" {
		t.Fatalf("Authorization = %q, quiero el acceso refrescado", got)
	}
	guardado, err := a.Cargar()
	if err != nil || guardado.Refresco != "refresco-nuevo" || guardado.Acceso != "acceso-nuevo" {
		t.Fatalf("rotación no guardada: %+v, %v", guardado, err)
	}
}

// El token emparejado jamás viaja a otro origen: si la URL del
// entorno apunta a otro servidor, ese servidor no recibe el token
// (y la pausa de aquel emparejamiento tampoco lo bloquea).
func TestClienteNoFiltraTokenEmparejadoAOtroOrigen(t *testing.T) {
	propio := &mcpConOAuth{}
	srvPropio := propio.servidor(t)
	otro := &mcpConOAuth{}
	srvOtro := otro.servidor(t)
	est := estadoVigente(srvPropio.URL)
	est.Pausado = true
	a := almacenConEstado(t, est)
	a.HTTP = srvPropio.Client()
	c := New(Config{URL: srvOtro.URL + "/mcp", Pairing: a, Timeout: 2 * time.Second})
	if _, err := c.ListTools(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := otro.ultimoAuth(); got != "" {
		t.Fatalf("otro origen recibió Authorization %q: fuga del token emparejado", got)
	}
	propio.mu.Lock()
	defer propio.mu.Unlock()
	if propio.llamadas != 0 {
		t.Fatal("no debió llamar al GemBridge emparejado")
	}
}

// Vencido y sin refresco válido: ErrUnavailable para responder en
// local, sin llamar al MCP con un token muerto.
func TestClienteVencidoSinRefrescoNoLlama(t *testing.T) {
	falso := &mcpConOAuth{}
	srv := falso.servidor(t)
	est := estadoVigente(srv.URL)
	est.Refresco = ""
	est.Vence = time.Now().Add(-time.Minute)
	a := almacenConEstado(t, est)
	a.HTTP = srv.Client()
	c := New(Config{Pairing: a, Timeout: 2 * time.Second})
	_, err := c.ListTools(context.Background())
	if !errors.Is(err, ErrUnavailable) || !errors.Is(err, emparejamiento.ErrVencido) {
		t.Fatalf("vencido debe ser ErrUnavailable+ErrVencido, fue %v", err)
	}
	if strings.Contains(err.Error(), "acceso-emparejado") {
		t.Fatalf("el error filtró el token: %v", err)
	}
	falso.mu.Lock()
	defer falso.mu.Unlock()
	if falso.llamadas != 0 {
		t.Fatalf("con token vencido no debe llamar al MCP, llamó %d", falso.llamadas)
	}
}

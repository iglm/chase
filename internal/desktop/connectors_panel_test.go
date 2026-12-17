package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Lucas 2026-12-16: «¿ya el frontend está perfecto y con los
// botones cableados y completos con posibilidad de incluir
// conectores y MCP?» La respuesta se prueba: incluir/guardar/
// probar/apagar/borrar por API con token, y ningún botón estático
// sin handler.
func TestConectoresDesktopIncluirProbarBorrar(t *testing.T) {
	t.Setenv("CHASE_CONNECTORS_FILE", filepath.Join(t.TempDir(), "connectors.json"))
	t.Setenv("CHASE_CONNECTORS_JSON", "")
	t.Setenv("CHASE_MCP_SERVERS", "")
	s, _ := panelServer(t)
	post := func(path, body string, token bool) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := testReq("POST", path, strings.NewReader(body))
		if token {
			req.Header.Set("X-Chase-Token", s.Token)
		}
		s.Handler().ServeHTTP(rec, req)
		return rec
	}
	if rec := post("/api/connectors/save", `{"id":"mi-mcp"}`, false); rec.Code != http.StatusForbidden {
		t.Fatalf("sin token debe ser 403: %d", rec.Code)
	}
	rec := post("/api/connectors/save",
		`{"id":"mi-mcp","name":"Mi MCP","kind":"mcp","transport":"mcp-http","url":"https://example.com/mcp","token_env":"MI_MCP_TOKEN","enabled":true}`, true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "guardado") {
		t.Fatalf("guardar: %d %s", rec.Code, rec.Body.String())
	}
	// Secreto pegado como token_env: rechazado con explicación.
	rec = post("/api/connectors/save",
		`{"id":"malo","name":"Malo","kind":"mcp","transport":"mcp-http","url":"https://example.com/mcp","token_env":"sk-secreto"}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("secreto debe rechazarse: %d %s", rec.Code, rec.Body.String())
	}
	// La lista estructurada lo trae como tuyo, sin secretos.
	rec = get(t, s, "/api/connectors?filter=mi-mcp", true)
	var payload struct {
		Entries []struct {
			ID     string `json:"id"`
			User   bool   `json:"user"`
			Status string `json:"status"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil ||
		len(payload.Entries) != 1 || !payload.Entries[0].User {
		t.Fatalf("lista: %s err=%v", rec.Body.String(), err)
	}
	if strings.Contains(rec.Body.String(), "sk-") {
		t.Fatalf("la lista filtra secretos: %s", rec.Body.String())
	}
	// Probar un CLI instalado y un builtin: real, sin ejecutar.
	for _, id := range []string{"git", "archivos"} {
		rec = post("/api/connectors/test", `{"id":"`+id+`"}`, true)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) {
			t.Fatalf("probar %s: %d %s", id, rec.Code, rec.Body.String())
		}
	}
	// Borrar el tuyo; el catálogo no se borra.
	rec = post("/api/connectors/delete", `{"id":"mi-mcp"}`, true)
	if rec.Code != 200 {
		t.Fatalf("borrar: %d %s", rec.Code, rec.Body.String())
	}
	rec = post("/api/connectors/delete", `{"id":"gembridge"}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("catálogo no borrable: %d", rec.Code)
	}
}

// Ningún botón estático muerto: cada <button id="…"> de la página
// tiene su handler asignado en el JS incrustado.
func TestDesktopSinBotonesMuertos(t *testing.T) {
	s, _ := panelServer(t)
	rec := get(t, s, "/?token="+s.Token, false)
	body := rec.Body.String()
	ids := regexp.MustCompile(`<button[^>]* id="([^"]+)"`).FindAllStringSubmatch(body, -1)
	if len(ids) < 30 {
		t.Fatalf("pocos botones estáticos: %d", len(ids))
	}
	for _, m := range ids {
		id := m[1]
		if !strings.Contains(body, "$('"+id+"').onclick") &&
			!strings.Contains(body, "$('"+id+"').addEventListener") {
			t.Fatalf("botón muerto sin handler: %s", id)
		}
	}
	for _, want := range []string{
		`id="btnConnNuevo"`, `id="connForm"`, `id="cfGuardar"`,
		"/api/connectors/save", "/api/connectors/delete", "/api/connectors/test",
		"Incluir un conector, MCP o CLI tuyo", "Nunca pegues aquí una clave",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("frontend sin %q", want)
		}
	}
}

package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/fakemodel"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	fakemodel.Attach(t, a)
	return New(a)
}

func call(t *testing.T, s *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := testReq(method, path, strings.NewReader(body))
	req.Header.Set("X-Chase-Token", s.Token)
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestDesktopPrincipalParalelosBuscarYCanales(t *testing.T) {
	s := newTestServer(t)

	// Sidebar page carries the three sections and search.
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	for _, want := range []string{"Buscar", "Chat principal", "Canales", "Chats paralelos", "Nuevo chat paralelo"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("la página no trae %q", want)
		}
	}

	// A channel thread recorded elsewhere shows as view-only.
	s.Agent.Sessions.Record("whatsapp:+570000000000", "hola por whatsapp", "respuesta canal", "deterministic")

	// Create a parallel chat; first message names it.
	rec = call(t, s, "POST", "/api/chats/new", `{}`)
	if rec.Code != 200 {
		t.Fatalf("new: %d %s", rec.Code, rec.Body.String())
	}
	var created chatInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || !strings.HasPrefix(created.ID, parallelPrefix) {
		t.Fatalf("created=%+v err=%v", created, err)
	}
	rec = call(t, s, "POST", "/api/chat", `{"chat_id":"`+created.ID+`","message":"convierte 2 cargas a kilos"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "250") {
		t.Fatalf("chat paralelo: %d %s", rec.Code, rec.Body.String())
	}

	// List: principal + canal readonly + paralelo titled by message.
	rec = call(t, s, "GET", "/api/chats", "")
	var list struct {
		Principal []chatInfo `json:"principal"`
		Canales   []chatInfo `json:"canales"`
		Paralelos []chatInfo `json:"paralelos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Principal) != 1 || list.Principal[0].Title != "Chat principal" {
		t.Fatalf("principal=%+v", list.Principal)
	}
	if len(list.Canales) != 1 || !list.Canales[0].ReadOnly || list.Canales[0].Channel != "Canal anterior" {
		t.Fatalf("canales=%+v", list.Canales)
	}
	if len(list.Paralelos) != 1 || !strings.Contains(list.Paralelos[0].Title, "cargas") {
		t.Fatalf("paralelos=%+v", list.Paralelos)
	}

	// Search is accent-insensitive and reaches message text.
	rec = call(t, s, "GET", "/api/chats?q=CARGAS", "")
	if !strings.Contains(rec.Body.String(), created.ID) {
		t.Fatalf("buscar no halló el paralelo: %s", rec.Body.String())
	}
	rec = call(t, s, "GET", "/api/chats?q=whatsapp", "")
	if !strings.Contains(rec.Body.String(), "Canal anterior") {
		t.Fatalf("buscar no halló el canal: %s", rec.Body.String())
	}

	// Channels are view-only: sending into one is rejected.
	rec = call(t, s, "POST", "/api/chat", `{"chat_id":"whatsapp:+570000000000","message":"hola"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("canal debía ser solo visualización: %d", rec.Code)
	}

	// Rename + delete only parallel chats; principal is protected.
	rec = call(t, s, "POST", "/api/chats/rename", `{"id":"`+created.ID+`","title":"Mi tema"}`)
	if rec.Code != 200 {
		t.Fatalf("rename: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, s, "POST", "/api/chats/delete", `{"id":"desktop:local"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("principal no se borra: %d", rec.Code)
	}
	rec = call(t, s, "POST", "/api/chats/delete", `{"id":"`+created.ID+`"}`)
	if rec.Code != 200 {
		t.Fatalf("delete paralelo: %d", rec.Code)
	}
}

// Parallel chats answer at the same time, each in its own thread:
// no shared turn state, no crossed context.
func TestDesktopChatsParalelosReales(t *testing.T) {
	s := newTestServer(t)
	ids := make([]string, 4)
	for i := range ids {
		rec := call(t, s, "POST", "/api/chats/new", `{}`)
		var c chatInfo
		if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		ids[i] = c.ID
	}
	msgs := []string{
		"convierte 1 cargas a kilos",
		"convierte 2 cargas a kilos",
		"convierte 3 cargas a kilos",
		"convierte 4 cargas a kilos",
	}
	wants := []string{"125", "250", "375", "500"}
	var wg sync.WaitGroup
	errs := make([]string, len(ids))
	for i := range ids {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := httptest.NewRecorder()
			req := testReq("POST", "/api/chat",
				strings.NewReader(`{"chat_id":"`+ids[i]+`","message":"`+msgs[i]+`"}`))
			req.Header.Set("X-Chase-Token", s.Token)
			s.Handler().ServeHTTP(rec, req)
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), wants[i]) {
				errs[i] = rec.Body.String()
			}
		}(i)
	}
	wg.Wait()
	for i, e := range errs {
		if e != "" {
			t.Fatalf("chat %d cruzó o falló: %s", i, e)
		}
		sess := s.Agent.Sessions.Get(ids[i])
		if sess == nil || len(sess.Turns) != 1 || sess.Turns[0].User != msgs[i] {
			t.Fatalf("hilo %d contaminado: %+v", i, sess)
		}
	}
}

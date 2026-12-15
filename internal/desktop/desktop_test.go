package desktop

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

func TestDesktopChatLocal(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil { t.Fatal(err) }
	s := New(a)
	// index
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Chase Desktop") { t.Fatal(rec.Code) }
	// chat without token rejected
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/chat", strings.NewReader(`{"message":"hola"}`)))
	if rec.Code != http.StatusForbidden { t.Fatal(rec.Code) }
	// chat with token, deterministic
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/chat", strings.NewReader(`{"message":"convierte 2 cargas a kilos"}`))
	req.Header.Set("X-Chase-Token", s.Token)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "250") { t.Fatalf("%d %s", rec.Code, rec.Body.String()) }
}

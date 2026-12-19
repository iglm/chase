package desktop

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/fakemodel"
)

// testReq builds a loopback request like the real browser does:
// the guard rejects non-loopback Host (DNS rebinding, C1).
func testReq(method, url string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, url, body)
	req.Host = "127.0.0.1:8765"
	return req
}

func TestDesktopChatLocal(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	fakemodel.Attach(t, a)
	s := New(a)
	// index
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Chase Desktop") {
		t.Fatal(rec.Code)
	}
	// chat without token rejected
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("POST", "/api/chat", strings.NewReader(`{"message":"hola"}`)))
	if rec.Code != http.StatusForbidden {
		t.Fatal(rec.Code)
	}
	// chat with token, deterministic
	rec = httptest.NewRecorder()
	req := testReq("POST", "/api/chat", strings.NewReader(`{"message":"convierte 2 cargas a kilos"}`))
	req.Header.Set("X-Chase-Token", s.Token)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "250") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

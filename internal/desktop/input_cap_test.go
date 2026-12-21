package desktop

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Techo de entrada declarado (0.38): sobre CHASE_MAX_INPUT_MIB la
// respuesta es 413 declarado, no un 400 genérico ni memoria sin
// cota. El prompt larguísimo bajo el techo sigue entrando
// (longprompt_test.go).
func TestDesktopTechoEntrada413Declarado(t *testing.T) {
	t.Setenv("CHASE_MAX_INPUT_MIB", "1")
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	msg := strings.Repeat("café pergamino seco ", 80000) // >1 MiB
	body, _ := json.Marshal(map[string]string{"message": msg})
	rec := httptest.NewRecorder()
	req := testReq("POST", "/api/chat", strings.NewReader(string(body)))
	req.Header.Set("X-Chase-Token", s.Token)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 413 {
		t.Fatalf("código=%d, quiero 413: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "techo de entrada declarado") {
		t.Fatalf("corte no declarado: %s", rec.Body.String())
	}
	// La API /v1 declara igual.
	rec2 := httptest.NewRecorder()
	req2 := testReq("POST", "/v1/chat/completions", strings.NewReader(string(body)))
	req2.RemoteAddr = "127.0.0.1:1234" // llamador loopback, sin token
	s.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != 413 {
		t.Fatalf("/v1 código=%d, quiero 413: %s", rec2.Code, rec2.Body.String())
	}
}

package desktop

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/fakemodel"
)

// A huge prompt (>64KiB, the old desktop cap) must enter whole.
func TestDesktopHugePromptAccepted(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	fakemodel.Attach(t, a)
	s := New(a)
	msg := "resume esto: " + strings.Repeat("El café pergamino seco se vende por carga de 125 kilos. ", 3000) // ~170KB
	body, _ := json.Marshal(map[string]string{"message": msg})
	rec := httptest.NewRecorder()
	req := testReq("POST", "/api/chat", strings.NewReader(string(body)))
	req.Header.Set("X-Chase-Token", s.Token)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("huge desktop prompt rejected: %d %s", rec.Code, rec.Body.String()[:200])
	}
	if !strings.Contains(rec.Body.String(), "Prompt largo recibido completo") {
		t.Fatalf("huge prompt not processed whole: %.200s", rec.Body.String())
	}
}

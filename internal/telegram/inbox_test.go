package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/inbox"
)

// Reinicio simulado: update encolado sin procesar se reprocesa una
// sola vez; su re-entrega posterior se deduplica sin duplicar
// respuesta; el offset ya quedó confirmado tras el encolado.
func TestInboxRestartNoLossNoDuplicate(t *testing.T) {
	var mu sync.Mutex
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if strings.HasSuffix(r.URL.Path, "/sendMessage") {
			mu.Lock()
			sent = append(sent, payload["text"].(string))
			mu.Unlock()
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	cfg := Config{
		Token: "test", AllowedIDs: map[int64]bool{42: true}, OwnerIDs: map[int64]bool{42: true},
		OffsetPath: dir + "/offset", StorePath: dir + "/access.json",
		APIBase: srv.URL, HTTP: srv.Client(),
	}
	a, err := agent.New("../../examples/cerebro", dir+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}

	var u update
	raw := []byte(`{"update_id":99,"message":{"text":"¿qué hora es?","chat":{"id":42,"type":"private"},"from":{"id":42}}}`)
	if err := json.Unmarshal(raw, &u); err != nil {
		t.Fatal(err)
	}

	// Proceso 1: encola durable y "muere" antes de procesar.
	box, err := inbox.Open(dir+"/telegram-inbox", inbox.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, created, err := box.Enqueue("telegram", "99", "42", string(raw)); err != nil || !created {
		t.Fatalf("enqueue created=%v err=%v", created, err)
	}

	// Proceso 2 (reinicio): replay procesa el pendiente una vez.
	bot := New(cfg, a)
	if bot.box == nil {
		t.Fatal("inbox no abrió")
	}
	bot.replayPending()
	bot.filita.WaitIdle("telegram:42", 5*time.Second)
	mu.Lock()
	n := len(sent)
	mu.Unlock()
	if n != 1 {
		t.Fatalf("respuestas tras reinicio=%d, want 1: %v", n, sent)
	}

	// Re-entrega del mismo update: dedup, sin segunda respuesta,
	// y el offset queda confirmado en 100.
	bot.processUpdate(u)
	bot.filita.WaitIdle("telegram:42", 5*time.Second)
	mu.Lock()
	n = len(sent)
	mu.Unlock()
	if n != 1 {
		t.Fatalf("re-entrega duplicó respuesta: %d %v", n, sent)
	}
	if got := bot.loadOffset(); got != 100 {
		t.Fatalf("offset=%d want 100", got)
	}
	st, err := bot.box.Stats()
	if err != nil || st.Done != 1 || st.Pending != 0 || st.OutPending != 0 {
		t.Fatalf("stats=%+v err=%v", st, err)
	}
}

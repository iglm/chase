package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// /start de un autorizado: bienvenida de 2 opciones (la misma
// que WhatsApp), 0 tokens; el dueño además ve sus comandos.
func TestBienvenidaTelegramStart(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if strings.HasSuffix(r.URL.Path, "/sendMessage") {
			sent = append(sent, payload["text"].(string))
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer srv.Close()
	a, err := agent.New("../../examples/cerebro", t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	bot := New(Config{
		Token: "x", AllowedIDs: map[int64]bool{42: true}, OwnerIDs: map[int64]bool{42: true},
		StorePath: t.TempDir() + "/telegram-access.json",
		APIBase:   srv.URL, HTTP: srv.Client(),
	}, a)
	mk := func(uid int64, text string) update {
		var u update
		raw := []byte(`{"update_id":1,"message":{"text":` + quote(text) +
			`,"chat":{"id":` + itoa(uid) + `,"type":"private"},"from":{"id":` + itoa(uid) + `}}}`)
		_ = json.Unmarshal(raw, &u)
		return u
	}
	bot.handle(mk(42, "/start"))
	if len(sent) != 1 || !strings.Contains(sent[0], "1) Pregúntame algo") ||
		!strings.Contains(sent[0], "2) Pídeme una tarea") ||
		!strings.Contains(sent[0], "/pending") {
		t.Fatalf("bienvenida TG dueño wrong: %v", sent)
	}
}

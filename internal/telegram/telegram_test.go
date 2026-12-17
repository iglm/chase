package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/agent"
)

func TestAllowlistFailsClosed(t *testing.T) {
	cfg := Config{AllowedIDs: ParseAllowedIDs("")}
	if cfg.Allowed(123) {
		t.Fatal("empty allowlist must allow nobody")
	}
	cfg = Config{AllowedIDs: ParseAllowedIDs("123, 456,basura")}
	if !cfg.Allowed(123) || !cfg.Allowed(456) || cfg.Allowed(789) {
		t.Fatal("allowlist parse wrong")
	}
}

func TestChunkText(t *testing.T) {
	long := strings.Repeat("linea de prueba\n", 600)
	for _, c := range chunkText(long, 4000) {
		if len(c) > 4000 {
			t.Fatalf("chunk too long: %d", len(c))
		}
	}
}

func TestHandleStrangerAndOwner(t *testing.T) {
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
		Token: "test", OwnerIDs: ParseAllowedIDs("42"),
		StorePath: t.TempDir() + "/telegram-access.json",
		APIBase:   srv.URL, HTTP: srv.Client(),
	}, a)

	mk := func(uid int64, text, chatType string) update {
		var u update
		raw := []byte(`{"update_id":1,"message":{"text":` + quote(text) +
			`,"chat":{"id":` + itoa(uid) + `,"type":"` + chatType + `"},"from":{"id":` + itoa(uid) + `}}}`)
		_ = json.Unmarshal(raw, &u)
		return u
	}

	// Stranger asking a real question: ignored, zero replies.
	bot.handle(mk(7, "¿qué hora es?", "private"))
	if len(sent) != 0 {
		t.Fatalf("stranger got a reply: %v", sent)
	}
	// Stranger /start: pairing code for them + approval notice to owner.
	bot.handle(mk(7, "/start", "private"))
	if len(sent) != 2 || !strings.Contains(sent[0], "código de acceso es") ||
		!strings.Contains(sent[1], "/approve ") {
		t.Fatalf("pairing replies wrong: %v", sent)
	}
	code := strings.Fields(strings.Split(sent[1], "/approve ")[1])[0]
	// A non-owner cannot approve anyone.
	bot.handle(mk(7, "/approve "+code, "private"))
	if len(sent) != 2 {
		t.Fatalf("stranger approve answered: %v", sent)
	}
	// Owner approves by code; stranger is notified and now allowed.
	bot.handle(mk(42, "/approve "+code, "private"))
	if len(sent) != 4 || !strings.Contains(sent[2], "aprobado") {
		t.Fatalf("approve replies wrong: %v", sent)
	}
	bot.handle(mk(7, "¿qué hora es?", "private"))
	bot.filita.WaitIdle("telegram:7", 5*time.Second)
	if len(sent) != 5 || !strings.Contains(sent[4], "Son las") {
		t.Fatalf("approved user reply wrong: %v", sent)
	}
	// Approved non-owner cannot run owner commands.
	bot.handle(mk(7, "/users", "private"))
	if len(sent) != 6 || !strings.Contains(sent[5], "solo del dueño") {
		t.Fatalf("non-owner command wrong: %v", sent)
	}
	// Owner revokes by ID; stranger is out again.
	bot.handle(mk(42, "/revoke 7", "private"))
	bot.handle(mk(7, "¿qué hora es?", "private"))
	if len(sent) != 7 || !strings.Contains(sent[6], "revocado") {
		t.Fatalf("revoke wrong: %v", sent)
	}
	// Owner deterministic question: answered with 0 tokens.
	bot.handle(mk(42, "¿qué hora es?", "private"))
	bot.filita.WaitIdle("telegram:42", 5*time.Second)
	if len(sent) != 8 || !strings.Contains(sent[7], "Son las") {
		t.Fatalf("owner reply wrong: %v", sent)
	}
	// Groups ignored even for the owner.
	bot.handle(mk(42, "¿qué hora es?", "group"))
	if len(sent) != 8 {
		t.Fatalf("group message answered: %v", sent)
	}
}

// M-346: botones inline de proveedor/modelo y callback seguro.
func TestBotonesProveedorModelo(t *testing.T) {
	kb := keyboardFromButtons([]agent.ReplyButton{
		{Label: "Groq", Say: "usa el proveedor groq"},
		{Label: "🧠 Cambiar modelo", Say: "cambia de modelo"},
		{Label: "largo", Say: strings.Repeat("x", 80)},
	})
	flat := 0
	for _, row := range kb {
		for _, btn := range row {
			flat++
			if len(btn.CallbackData) > 64 {
				t.Fatalf("callback_data >64: %q", btn.CallbackData)
			}
		}
	}
	if flat != 2 {
		t.Fatalf("botones en teclado = %d, quiero 2 (el largo se omite)", flat)
	}
	for say, want := range map[string]bool{
		"cambia de proveedor": true, "usa el proveedor groq": true,
		"/model 3": true, "/model 0": false, "borra todo": false,
		"usa el proveedor groq; rm": false,
	} {
		if got := validButtonSay(say); got != want {
			t.Fatalf("validButtonSay(%q)=%v quiero %v", say, got, want)
		}
	}

	var sent []string
	var markups []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if strings.HasSuffix(r.URL.Path, "/sendMessage") {
			sent = append(sent, payload["text"].(string))
			if mk, ok := payload["reply_markup"]; ok {
				b, _ := json.Marshal(mk)
				markups = append(markups, string(b))
			}
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer srv.Close()
	a, err := agent.New("../../examples/cerebro", t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	bot := New(Config{
		Token: "test-token", OwnerIDs: map[int64]bool{42: true},
		StorePath: t.TempDir() + "/telegram-access.json",
		APIBase:   srv.URL, HTTP: srv.Client(),
	}, a)
	// /start del dueño trae botones de proveedor/modelo.
	var u update
	raw := []byte(`{"update_id":1,"message":{"text":"/start","chat":{"id":42,"type":"private"},"from":{"id":42}}}`)
	_ = json.Unmarshal(raw, &u)
	bot.handle(u)
	if len(markups) != 1 || !strings.Contains(markups[0], "say:cambia de proveedor") ||
		!strings.Contains(markups[0], "inline_keyboard") {
		t.Fatalf("start sin botones: sent=%v markups=%v", sent, markups)
	}
	// Callback del dueño: equivale a escribir la frase.
	sent, markups = nil, nil
	raw = []byte(`{"update_id":2,"callback_query":{"id":"cb1","data":"say:que proveedor usas","from":{"id":42},"message":{"chat":{"id":42,"type":"private"}}}}`)
	_ = json.Unmarshal(raw, &u)
	bot.handle(u)
	bot.filita.WaitIdle("telegram:42", 5*time.Second)
	joined := strings.Join(sent, "\n")
	if !strings.Contains(joined, "Proveedor") && !strings.Contains(joined, "API activa") {
		t.Fatalf("callback dueño sin respuesta de estado: %v", sent)
	}
	// Callback de no-dueño: no cambia nada ni responde estado.
	sent = nil
	raw = []byte(`{"update_id":3,"callback_query":{"id":"cb2","data":"say:cambia de proveedor","from":{"id":7},"message":{"chat":{"id":7,"type":"private"}}}}`)
	_ = json.Unmarshal(raw, &u)
	bot.handle(u)
	bot.filita.WaitIdle("telegram:7", 5*time.Second)
	if len(sent) != 0 {
		t.Fatalf("callback no-dueño respondió: %v", sent)
	}
}

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

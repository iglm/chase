package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/fakemodel"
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
	fakemodel.Attach(t, a)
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

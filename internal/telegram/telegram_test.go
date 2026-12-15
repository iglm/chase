package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
		Token: "test", AllowedIDs: ParseAllowedIDs("42"),
		APIBase: srv.URL, HTTP: srv.Client(),
	}, a)

	mk := func(uid int64, text, chatType string) update {
		var u update
		raw := []byte(`{"update_id":1,"message":{"text":` + quote(text) +
			`,"chat":{"id":9,"type":"` + chatType + `"},"from":{"id":` + itoa(uid) + `}}}`)
		_ = json.Unmarshal(raw, &u)
		return u
	}

	// Stranger asking a real question: ignored, zero replies.
	bot.handle(mk(7, "¿qué hora es?", "private"))
	if len(sent) != 0 {
		t.Fatalf("stranger got a reply: %v", sent)
	}
	// Stranger /start: only learns their own ID for enrollment.
	bot.handle(mk(7, "/start", "private"))
	if len(sent) != 1 || !strings.Contains(sent[0], "7") {
		t.Fatalf("enrollment reply wrong: %v", sent)
	}
	// Owner deterministic question: answered with 0 tokens.
	bot.handle(mk(42, "¿qué hora es?", "private"))
	if len(sent) != 2 || !strings.Contains(sent[1], "Son las") {
		t.Fatalf("owner reply wrong: %v", sent)
	}
	// Groups ignored even for the owner.
	bot.handle(mk(42, "¿qué hora es?", "group"))
	if len(sent) != 2 {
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

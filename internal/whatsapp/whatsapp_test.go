package whatsapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []string
}

func (f *fakeSender) Send(number, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, number+": "+text)
	return nil
}

func testChannel(t *testing.T) (*Channel, *fakeSender) {
	t.Helper()
	a, err := agent.New("../../examples/cerebro", t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	ch := New(Config{AllowedNumbers: ParseAllowedNumbers("+57 300 111 2233"), VerifyToken: "vt"}, a)
	fs := &fakeSender{}
	ch.Sender = fs
	return ch, fs
}

func TestAllowlistFailsClosed(t *testing.T) {
	ch, fs := testChannel(t)
	ch.Handle(Message{ID: "1", From: "573009998877", Text: "¿qué hora es?"})
	if len(fs.sent) != 0 {
		t.Fatalf("stranger got reply: %v", fs.sent)
	}
	ch.Handle(Message{ID: "2", From: "573001112233", Text: "¿qué hora es?"})
	if len(fs.sent) != 1 || !strings.Contains(fs.sent[0], "Son las") {
		t.Fatalf("owner reply wrong: %v", fs.sent)
	}
	// Duplicate webhook delivery must not answer twice.
	ch.Handle(Message{ID: "2", From: "573001112233", Text: "¿qué hora es?"})
	if len(fs.sent) != 1 {
		t.Fatalf("duplicate answered: %v", fs.sent)
	}
}

func TestParseCloudAndEvolution(t *testing.T) {
	cloud := []byte(`{"entry":[{"changes":[{"value":{"messages":[{"id":"w1","from":"573001112233","text":{"body":"hola"}}]}}]}]}`)
	if m := ParseCloud(cloud); len(m) != 1 || m[0].Text != "hola" {
		t.Fatalf("cloud parse: %+v", m)
	}
	evo := []byte(`{"event":"messages.upsert","data":{"key":{"remoteJid":"573001112233@s.whatsapp.net","fromMe":false,"id":"e1"},"message":{"conversation":"hola"}}}`)
	if m := ParseEvolution(evo); len(m) != 1 || m[0].From != "573001112233" {
		t.Fatalf("evolution parse: %+v", m)
	}
	group := []byte(`{"event":"messages.upsert","data":{"key":{"remoteJid":"123@g.us","fromMe":false,"id":"e2"},"message":{"conversation":"hola"}}}`)
	if m := ParseEvolution(group); len(m) != 0 {
		t.Fatalf("group not dropped: %+v", m)
	}
	own := []byte(`{"event":"messages.upsert","data":{"key":{"remoteJid":"573001112233@s.whatsapp.net","fromMe":true,"id":"e3"},"message":{"conversation":"hola"}}}`)
	if m := ParseEvolution(own); len(m) != 0 {
		t.Fatalf("own message not dropped: %+v", m)
	}
}

func TestWebhookVerifyAndHealth(t *testing.T) {
	ch, _ := testChannel(t)
	srv := httptest.NewServer(ch.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/webhook?hub.mode=subscribe&hub.verify_token=vt&hub.challenge=42")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("verify: %v %v", resp, err)
	}
	resp, _ = http.Get(srv.URL + "/webhook?hub.mode=subscribe&hub.verify_token=malo&hub.challenge=42")
	if resp.StatusCode != 403 {
		t.Fatalf("bad verify accepted: %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/health")
	if resp.StatusCode != 200 {
		t.Fatalf("health: %d", resp.StatusCode)
	}
}

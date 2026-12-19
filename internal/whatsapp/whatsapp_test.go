package whatsapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/fakemodel"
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
	fakemodel.Attach(t, a)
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
	ch.filita.WaitIdle("573001112233", 5*time.Second)
	if len(fs.sent) != 1 || !strings.Contains(fs.sent[0], "Son las") {
		t.Fatalf("owner reply wrong: %v", fs.sent)
	}
	// Duplicate webhook delivery must not answer twice.
	ch.Handle(Message{ID: "2", From: "573001112233", Text: "¿qué hora es?"})
	ch.filita.WaitIdle("573001112233", 5*time.Second)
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

func TestParseTimestamps(t *testing.T) {
	cloud := []byte(`{"entry":[{"changes":[{"value":{"messages":[{"id":"w1","from":"573001112233","timestamp":"1765770000","text":{"body":"hola"}}]}}]}]}`)
	if m := ParseCloud(cloud); len(m) != 1 || m[0].Timestamp != 1765770000 {
		t.Fatalf("cloud timestamp: %+v", m)
	}
	for name, body := range map[string]string{
		"number": `{"event":"messages.upsert","data":{"messageTimestamp":1765770000,"key":{"remoteJid":"573001112233@s.whatsapp.net","fromMe":false,"id":"e1"},"message":{"conversation":"hola"}}}`,
		"string": `{"event":"messages.upsert","data":{"messageTimestamp":"1765770000","key":{"remoteJid":"573001112233@s.whatsapp.net","fromMe":false,"id":"e1"},"message":{"conversation":"hola"}}}`,
		"object": `{"event":"messages.upsert","data":{"messageTimestamp":{"low":1765770000,"high":0},"key":{"remoteJid":"573001112233@s.whatsapp.net","fromMe":false,"id":"e1"},"message":{"conversation":"hola"}}}`,
	} {
		if m := ParseEvolution([]byte(body)); len(m) != 1 || m[0].Timestamp != 1765770000 {
			t.Fatalf("evolution %s timestamp: %+v", name, m)
		}
	}
}

func TestReplayWindow(t *testing.T) {
	ch, fs := testChannel(t)
	now := time.Unix(1765770000, 0)
	ch.Now = func() time.Time { return now }
	owner := "573001112233"
	// Replayed an hour later: dropped, no reply, no tokens.
	ch.Handle(Message{ID: "viejo", From: owner, Text: "¿qué hora es?", Timestamp: now.Add(-time.Hour).Unix()})
	// Far-future timestamp: also outside the window.
	ch.Handle(Message{ID: "futuro", From: owner, Text: "¿qué hora es?", Timestamp: now.Add(time.Hour).Unix()})
	if len(fs.sent) != 0 {
		t.Fatalf("replay answered: %v", fs.sent)
	}
	// Fresh (2 min old, webhook retry) and timestamp-less pass.
	ch.Handle(Message{ID: "fresco", From: owner, Text: "¿qué hora es?", Timestamp: now.Add(-2 * time.Minute).Unix()})
	ch.Handle(Message{ID: "sints", From: owner, Text: "¿qué hora es?"})
	ch.filita.WaitIdle(owner, 5*time.Second)
	if len(fs.sent) != 2 {
		t.Fatalf("fresh messages dropped: %v", fs.sent)
	}
}

func TestDedupReinforced(t *testing.T) {
	ch, fs := testChannel(t)
	owner := "573001112233"
	// A stranger cannot burn the owner's dedup slot with the same ID.
	ch.Handle(Message{ID: "x", From: "573009998877", Text: "¿qué hora es?"})
	ch.Handle(Message{ID: "x", From: owner, Text: "¿qué hora es?"})
	ch.filita.WaitIdle(owner, 5*time.Second)
	if len(fs.sent) != 1 {
		t.Fatalf("owner blocked by stranger's ID: %v", fs.sent)
	}
	// No ID but timestamp: redelivery of the same text dedups,
	// a later identical text is a new message.
	ts := time.Now().Unix()
	ch.Handle(Message{From: owner, Text: "¿qué hora es?", Timestamp: ts})
	ch.Handle(Message{From: owner, Text: "¿qué hora es?", Timestamp: ts})
	ch.Handle(Message{From: owner, Text: "¿qué hora es?", Timestamp: ts + 60})
	ch.filita.WaitIdle(owner, 5*time.Second)
	if len(fs.sent) != 3 {
		t.Fatalf("no-ID dedup wrong: %v", fs.sent)
	}
	// Concurrent redeliveries: exactly one wins the dedup.
	var wg sync.WaitGroup
	wins := make(chan bool, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wins <- !ch.dedup(Message{ID: "conc", From: owner, Text: "hola"})
		}()
	}
	wg.Wait()
	close(wins)
	n := 0
	for w := range wins {
		if w {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("concurrent dedup winners = %d, want 1", n)
	}
}

func TestWebhookFailsClosedWithoutSecret(t *testing.T) {
	ch, _ := testChannel(t) // no AppSecret, no Evolution
	srv := httptest.NewServer(ch.Handler())
	defer srv.Close()
	body := `{"entry":[{"changes":[{"value":{"messages":[{"id":"w1","from":"573001112233","text":{"body":"hola"}}]}}]}]}`
	resp, err := http.Post(srv.URL+"/webhook", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("webhook sin secreto aceptado: %d", resp.StatusCode)
	}
	// Explicit Evolution mode: shared secret header required.
	ch.cfg.EvolutionURL = "http://127.0.0.1:8080"
	ch.cfg.EvolutionInst = "chase"
	ch.cfg.WebhookSecret = "secreto-de-prueba"
	req, _ := http.NewRequest("POST", srv.URL+"/webhook", strings.NewReader(body))
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("evolution sin header aceptado: %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", srv.URL+"/webhook", strings.NewReader(body))
	req.Header.Set("X-Chase-Webhook-Secret", "secreto-de-prueba")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("evolution con secreto rechazado: %d", resp.StatusCode)
	}
	ch.filita.WaitIdle("573001112233", 5*time.Second)
}

func TestMetaTokenOnlyToMetaHosts(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://graph.facebook.com/v21.0/123":  true,
		"https://mmg.whatsapp.net/media/abc":    true,
		"https://lookaside.fbsbx.com/media":     true,
		"https://evil.example.com/steal":        false,
		"https://graph.facebook.com.evil.com/x": false,
		"http://graph.facebook.com/x":           false,
		"https://127.0.0.1/admin":               false,
	} {
		if got := isMetaHost(raw); got != want {
			t.Errorf("isMetaHost(%q)=%v want %v", raw, got, want)
		}
	}
	for raw, want := range map[string]bool{
		"https://mmg.whatsapp.net/media": true,
		"https://127.0.0.1/x":            false,
		"https://192.168.1.1/x":          false,
		"https://localhost/x":            false,
		"http://example.com/x":           false,
	} {
		if got := publicHTTPSURL(raw); got != want {
			t.Errorf("publicHTTPSURL(%q)=%v want %v", raw, got, want)
		}
	}
}

func TestChunkWhatsApp(t *testing.T) {
	long := strings.Repeat("línea de informe con acentos áéíóú\n", 400)
	chunks := chunkWhatsApp(long)
	if len(chunks) < 2 {
		t.Fatalf("no troceó: %d", len(chunks))
	}
	for i, c := range chunks {
		if len([]rune(c)) > maxWhatsAppChunk+10 {
			t.Fatalf("trozo %d demasiado largo: %d runas", i, len([]rune(c)))
		}
		if !strings.HasPrefix(c, "(") {
			t.Fatalf("trozo %d sin numeración", i)
		}
	}
	if got := chunkWhatsApp("hola"); len(got) != 1 || got[0] != "hola" {
		t.Fatalf("corto alterado: %v", got)
	}
}

func TestParseCloudMedia(t *testing.T) {
	audio := []byte(`{"entry":[{"changes":[{"value":{"messages":[{"id":"a1","from":"573001112233","audio":{"id":"media9","voice":true}}]}}]}]}`)
	if m := ParseCloud(audio); len(m) != 1 || m[0].AudioID != "media9" {
		t.Fatalf("audio cloud: %+v", m)
	}
	img := []byte(`{"entry":[{"changes":[{"value":{"messages":[{"id":"i1","from":"573001112233","image":{"caption":"lee esta factura"}}]}}]}]}`)
	if m := ParseCloud(img); len(m) != 1 || !strings.Contains(m[0].Text, "lee esta factura") {
		t.Fatalf("imagen cloud: %+v", m)
	}
}

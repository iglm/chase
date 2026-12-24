package whatsapp

// M-450 carril A: la voz de WhatsApp corre con clon por misión,
// igual que el texto de la filita. Antes handleVoice usaba el
// agente base compartido: notas simultáneas se cruzaban el
// contexto de turno (con -race salta si se revierte el clon).

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/voice"
)

type transporteAudioM450 struct{}

func (transporteAudioM450) RoundTrip(req *http.Request) (*http.Response, error) {
	// La URL es https://media.example.test/voz-N y el «audio» es
	// ese mismo marcador, para que el STT falso lo transcriba.
	id := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(id)),
		Request:    req,
	}, nil
}

func TestM450VozWhatsAppClonPorMision(t *testing.T) {
	const n = 6
	stt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		f, _, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		data, _ := io.ReadAll(f)
		var num int
		_, _ = fmt.Sscanf(strings.TrimSpace(string(data)), "voz-%d", &num)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"text":"cuánto es %d+%d"}`, num, num)
	}))
	defer stt.Close()

	a, err := agent.New("../../examples/cerebro", t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	a.Client = nil // sin modelo: la cuenta se resuelve local y determinista
	a.Voice = &voice.Client{
		Config: voice.Config{BaseURL: stt.URL, Model: "stt-falso", APIKey: "clave-de-prueba"},
		HTTP:   stt.Client(),
	}
	var numeros []string
	for i := 1; i <= n; i++ {
		numeros = append(numeros, "5730011122"+strconv.Itoa(i))
	}
	ch := New(Config{
		AllowedNumbers: ParseAllowedNumbers(strings.Join(numeros, ",")),
		VerifyToken:    "vt",
		HTTP:           &http.Client{Transport: transporteAudioM450{}},
	}, a)
	fs := &fakeSender{}
	ch.Sender = fs

	var wg sync.WaitGroup
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ch.handleVoice(context.Background(), Message{
				ID:           "voz-" + strconv.Itoa(i),
				From:         "5730011122" + strconv.Itoa(i),
				AudioURL:     "https://media.example.test/voz-" + strconv.Itoa(i),
				AudioSeconds: 3,
			})
		}(i)
	}
	wg.Wait()

	fs.mu.Lock()
	defer fs.mu.Unlock()
	for i := 1; i <= n; i++ {
		var propio []string
		for _, s := range fs.sent {
			if strings.HasPrefix(s, "5730011122"+strconv.Itoa(i)+": ") {
				propio = append(propio, s)
			}
		}
		joined := strings.Join(propio, "\n")
		if !strings.Contains(joined, fmt.Sprintf("%d+%d", i, i)) || !strings.Contains(joined, strconv.Itoa(2*i)) {
			t.Errorf("número %d recibió respuesta cruzada o vacía: %q (todo: %v)", i, joined, fs.sent)
		}
	}
}

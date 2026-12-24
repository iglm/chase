package telegram

// M-450 carril A: voz y documentos de Telegram corren con clon
// por misión, igual que el texto de la filita. Antes handleVoice
// y handleDocument usaban el agente base compartido: notas y
// documentos simultáneos se cruzaban el contexto de turno (con
// -race salta si se revierte el clon).

import (
	"context"
	"encoding/json"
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

func TestM450VozYDocumentoTelegramClonPorMision(t *testing.T) {
	const n = 6
	// STT falso: la transcripción sale del contenido del audio
	// («voz-N» -> «cuánto es N+N»), respuesta determinista local.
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

	var mu sync.Mutex
	sent := map[int64][]string{}
	tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/getFile"):
			var payload struct {
				FileID string `json:"file_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			fmt.Fprintf(w, `{"ok":true,"result":{"file_path":"files/%s","file_size":64}}`, payload.FileID)
		case strings.Contains(r.URL.Path, "/file/bot"):
			id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
			if strings.HasPrefix(id, "voz-") {
				fmt.Fprint(w, id) // el audio ES «voz-N»
			} else {
				fmt.Fprintf(w, "contenido único del documento %s con datos de la finca", id)
			}
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			var payload struct {
				ChatID int64  `json:"chat_id"`
				Text   string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			mu.Lock()
			sent[payload.ChatID] = append(sent[payload.ChatID], payload.Text)
			mu.Unlock()
			fmt.Fprint(w, `{"ok":true,"result":{}}`)
		default:
			fmt.Fprint(w, `{"ok":true,"result":{}}`)
		}
	}))
	defer tg.Close()

	a, err := agent.New("../../examples/cerebro", t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	a.Client = nil // sin modelo: la cuenta se resuelve local y determinista
	a.Voice = &voice.Client{
		Config: voice.Config{BaseURL: stt.URL, Model: "stt-falso", APIKey: "clave-de-prueba"},
		HTTP:   stt.Client(),
	}
	bot := New(Config{
		Token:     "token-de-prueba",
		StorePath: t.TempDir() + "/telegram-access.json",
		APIBase:   tg.URL, HTTP: tg.Client(),
	}, a)

	var wg sync.WaitGroup
	for i := 1; i <= n; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			bot.handleVoice(context.Background(), int64(1000+i),
				tgFile{FileID: "voz-" + strconv.Itoa(i), FileSize: 16, Duration: 3})
		}(i)
		go func(i int) {
			defer wg.Done()
			bot.handleDocument(context.Background(), int64(2000+i),
				tgFile{FileID: "doc-" + strconv.Itoa(i), FileName: fmt.Sprintf("informe-%d.txt", i), FileSize: 64}, "")
		}(i)
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	for i := 1; i <= n; i++ {
		voz := strings.Join(sent[int64(1000+i)], "\n")
		if !strings.Contains(voz, fmt.Sprintf("%d+%d", i, i)) || !strings.Contains(voz, strconv.Itoa(2*i)) {
			t.Errorf("chat de voz %d recibió respuesta cruzada o vacía: %q", i, voz)
		}
		doc := strings.Join(sent[int64(2000+i)], "\n")
		if !strings.Contains(doc, fmt.Sprintf("informe-%d.txt", i)) {
			t.Errorf("chat de documento %d recibió respuesta cruzada o vacía: %q", i, doc)
		}
	}
}

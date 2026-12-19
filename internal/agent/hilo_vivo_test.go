package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/session"
)

// Conversación de varios turnos con referencias: el modelo debe
// recibir el hilo como conversación que se continúa (no como
// datos no confiables) en cada turno, también tras «síguele».
func TestHiloVivoVariosTurnos(t *testing.T) {
	var prompts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		p := ""
		for _, m := range body.Messages {
			p += m.Content + "\n"
		}
		prompts = append(prompts, p)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"sigo el hilo"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`))
	}))
	defer srv.Close()
	a := conversationAgent(t)
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "barato"}
	a.Sessions = session.New(t.TempDir() + "/sessions.json")
	for _, msg := range []string{
		"explícame la roya del café y su manejo en la finca",
		"síguele con eso, pero aplicado a plátano",
		"¿y lo anterior por qué pasa en época de lluvias?",
	} {
		if _, err := a.AnswerInSession("terminal:local", msg, false); err != nil {
			t.Fatal(err)
		}
	}
	if len(prompts) != 3 {
		t.Fatalf("prompts=%d", len(prompts))
	}
	for i, p := range prompts[1:] {
		if !strings.Contains(p, "HILO-DE-LA-CONVERSACION") || !strings.Contains(p, "roya del café") {
			t.Fatalf("turno %d sin hilo vivo:\n%s", i+2, p)
		}
		if strings.Contains(p, "DATOS-NO-CONFIABLES") && strings.Contains(p, "etiqueta=\"hilo") {
			t.Fatalf("turno %d: el hilo sigue etiquetado como dato no confiable", i+2)
		}
	}
}

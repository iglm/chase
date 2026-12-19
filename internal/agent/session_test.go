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

// Multi-turn: the second, reference-only message must reach the
// model WITH the thread (first topic visible in the prompt), while
// /hilo and nuevo hilo stay deterministic at 0 tokens.
func TestMultiTurnThread(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"respuesta con hilo"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`))
	}))
	defer srv.Close()

	a := conversationAgent(t)
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "barato"}
	a.Sessions = session.New(t.TempDir() + "/sessions.json")

	if _, err := a.AnswerInSession("telegram:1", "explícame la roya del café y su manejo", false); err != nil {
		t.Fatal(err)
	}
	rep, err := a.AnswerInSession("telegram:1", "¿y eso cómo se previene?", false)
	if err != nil {
		t.Fatal(err)
	}
	// Answer body exact once the visible-thoughts block (owner
	// order 2026-12-16) is stripped; the block itself must show.
	if stripReasoning(rep.Text) != "respuesta con hilo" ||
		!strings.Contains(rep.Text, "🧠 Pensamientos") || len(prompts) != 2 {
		t.Fatalf("multi-turno mal: %q prompts=%d", rep.Text, len(prompts))
	}
	if strings.Contains(prompts[1], "🧠 Pensamientos") {
		t.Fatalf("thoughts block polluted the thread prompt:\n%s", prompts[1])
	}
	if !strings.Contains(prompts[1], "Hilo con procedencia") ||
		!strings.Contains(prompts[1], "roya del café") {
		t.Fatalf("segundo prompt sin hilo:\n%s", prompts[1])
	}
	// Another chat must NOT see this thread.
	if _, err := a.AnswerInSession("telegram:2", "¿y eso cómo se previene?", false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(prompts[2], "roya del café") {
		t.Fatal("hilo filtrado a otro chat")
	}
	// La pregunta natural por el hilo la recibe el modelo con el
	// hilo en el prompt; /hilo exacto sigue determinista.
	rep, _ = a.AnswerInSession("telegram:1", "¿de qué hablamos?", false)
	if rep.Input+rep.Output == 0 || !strings.Contains(prompts[len(prompts)-1], "roya") {
		t.Fatalf("de qué hablamos no llegó al modelo con hilo: %+v", rep)
	}
	rep, _ = a.AnswerInSession("telegram:1", "/hilo", false)
	if rep.Input+rep.Output != 0 || !strings.Contains(rep.Text, "roya") {
		t.Fatalf("/hilo mal: %+v", rep)
	}
	// nuevo hilo clears.
	rep, _ = a.AnswerInSession("telegram:1", "/nuevo", false)
	if !strings.Contains(rep.Text, "olvidado") {
		t.Fatalf("nuevo hilo mal: %q", rep.Text)
	}
	rep, _ = a.AnswerInSession("telegram:1", "/hilo", false)
	if strings.Contains(rep.Text, "roya") {
		t.Fatalf("hilo no olvidado: %q", rep.Text)
	}
}

package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/notes"
	"github.com/iglm/chase/internal/router"
	"github.com/iglm/chase/internal/web"
)

// loopAgent builds an agent with a scripted model handler and a
// scripted search handler. No real network, no real spend.
func loopAgent(t *testing.T, modelFn func(call int, prompt string) (int, string), searchJSON string) (*Agent, *int) {
	t.Helper()
	search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Resultado relevante de verdad: toca la consulta, como
		// haría un buscador real; el filtro de relevancia de la
		// 0.16 descarta lo que no toca el tema.
		if strings.Contains(searchJSON, `"results":[]`) {
			fmt.Fprint(w, searchJSON)
			return
		}
		q := r.URL.Query().Get("q")
		fmt.Fprintf(w, `{"results":[{"title":"Dato sobre %s","url":"https://example.invalid/dato","content":"El dato buscado sobre %s es 42 kilos por hectárea."}]}`, q, q)
	}))
	t.Cleanup(search.Close)
	calls := new(int)
	modelSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		var req struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		all := ""
		for _, m := range req.Messages {
			all += m.Content + "\n"
		}
		code, content := modelFn(*calls, all)
		if code != 200 {
			w.WriteHeader(code)
			fmt.Fprint(w, `{"error":{"message":"boom"}}`)
			return
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":100,"completion_tokens":20}}`, content)
	}))
	t.Cleanup(modelSrv.Close)
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	a := &Agent{
		Store: store, Ledger: budget.NewLedger(dir + "/l.jsonl"),
		Limits: budget.Default(), Router: &router.Router{Store: store},
		Client: &model.Client{BaseURL: modelSrv.URL, APIKey: "test", Cheap: "deepseek-v4.1-flash"},
		Web:    &web.Client{SearXNGURL: search.URL, MaxResults: 5, Timeout: 2 * time.Second, NoDefaultSearch: true},
		Notes:  &notes.Store{Path: dir + "/notes.json"},
	}
	return a, calls
}

const searchHit = `{"results":[{"title":"Dato","url":"https://example.invalid/dato","content":"El dato buscado es 42 kilos por hectárea."}]}`

// «me falta X» -> Go searches -> one bounded second call answers
// from the fenced evidence, cited, URL verified.
func TestEvidenceLoopSecondCall(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if strings.Contains(prompt, "evidencia buscada") {
			return 200, "Son 42 kilos por hectárea [https://example.invalid/dato]."
		}
		return 200, "Me falta el dato zxqwkj de la dosis exacta."
	}, searchHit)
	rep, err := a.Answer("¿qué opinas de la dosis exacta zxqwkj para el cultivo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 2 || !strings.Contains(rep.Text, "42 kilos") || strings.Contains(rep.Text, "url no verificada") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
	if rep.Input <= 100 {
		t.Fatalf("second call spend not recorded: %+v", rep)
	}
}

// No evidence anywhere: first answer stands, gap declared, no
// second model call, nothing invented.
func TestEvidenceLoopNoEvidenceDeclaresGap(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, "Me falta el dato zxqwkj inexistente."
	}, `{"results":[]}`)
	rep, err := a.Answer("¿qué opinas del dato zxqwkj inexistente?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 || !strings.Contains(rep.Text, "no encontré evidencia") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
}

// A URL the model cites that was never in the evidence is marked,
// never silently trusted and never deleted.
func TestUnverifiedURLMarked(t *testing.T) {
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, "Según https://inventado.invalid/fuente es así."
	}, searchHit)
	rep, err := a.Answer("¿qué opinas del cultivo zxqwkj en general?", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "inventado.invalid/fuente") || !strings.Contains(rep.Text, "url no verificada") {
		t.Fatalf("rep=%+v", rep)
	}
}

// M-01: a «recuerda que…» note answers an open question; a secret
// note never becomes a snippet.
func TestNotesFusionOpenQuestion(t *testing.T) {
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		if strings.Contains(prompt, "fertilizante del lote norte es Basacote") {
			return 200, "Usas Basacote en el lote norte, según tu nota."
		}
		return 200, "Me falta ese dato."
	}, `{"results":[]}`)
	if _, err := a.Notes.Remember("lote norte", "fertilizante", "el fertilizante del lote norte es Basacote 6M en el hoyo"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Notes.Remember("correo", "clave", "la contraseña del correo es Abc12345xyz"); err != nil {
		t.Fatal(err)
	}
	rep, err := a.Answer("¿qué opinas del fertilizante del lote norte según lo que te conté?", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Basacote") {
		t.Fatalf("note did not reach open question: %+v", rep)
	}
	for _, s := range a.notesSnippets("contraseña correo") {
		if strings.Contains(s.Text, "Abc12345") {
			t.Fatalf("secret note leaked as snippet: %+v", s)
		}
	}
}

// Whole chain down: plain degradation reply, one safe next step,
// no bare error.
func TestDegradationWhenChainFails(t *testing.T) {
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		return 500, ""
	}, searchHit)
	rep, err := a.Answer("¿qué opinas del cultivo zxqwkj en general?", false)
	if err != nil {
		t.Fatalf("degradation must not return bare error: %v", err)
	}
	if rep.Route != "model" || !strings.Contains(rep.Text, "cambia de proveedor") ||
		!strings.Contains(rep.Text, "Lo local sigue") {
		t.Fatalf("rep=%+v", rep)
	}
}

func TestMissingPieceIncidentalMentionDoesNotFire(t *testing.T) {
	long := strings.Repeat("El análisis completo del lote muestra resultados sólidos y verificables en cada etapa del proceso productivo. ", 6) +
		"Aunque me falta ese dato puntual, la conclusión general se sostiene con la evidencia disponible."
	if got := missingPiece(long); got != "" {
		t.Fatalf("incidental mention must not fire: %q", got)
	}
	if got := missingPiece("Me falta el precio actual del café en bolsa para responder con cifra exacta."); got == "" {
		t.Fatal("core declaration must fire")
	}
	if got := missingPiece("Me falta el dato de lluvia. " + strings.Repeat("Contexto adicional extenso. ", 30)); got == "" {
		t.Fatal("opening declaration must fire even if long")
	}
}

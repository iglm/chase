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
	"github.com/iglm/chase/internal/delegate"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
	"github.com/iglm/chase/internal/schedule"
	"github.com/iglm/chase/internal/web"
)

// fakeSearch is a SearXNG-shaped test server; fakeModel answers
// chat completions and counts calls. No real network, no real spend.
func naturalAgent(t *testing.T) (*Agent, *int) {
	t.Helper()
	search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"results":[{"title":"Lucas Mateo Tabares Franco — autor","url":"https://example.invalid/lucasmateo.cloud","content":"Ingeniero agrónomo y autor de libros con DOI. Consulta: %s"},{"title":"Zenodo","url":"https://example.invalid/zenodo","content":"Obras publicadas con DOI."}]}`, q)
	}))
	t.Cleanup(search.Close)
	calls := new(int)
	modelSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		var req struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		content := "Respuesta sintetizada con fuentes [https://example.invalid/lucasmateo.cloud]."
		all := ""
		for _, m := range req.Messages {
			all += m.Content + "\n"
		}
		lowAll := strings.ToLower(all)
		if strings.Contains(all, "observación de herramienta") && strings.Contains(all, "Ejecutando tu meta") {
			start := strings.Index(all, "Ejecutando tu meta")
			content = strings.TrimSpace(all[start:])
			if i := strings.Index(content, "\n\nCon esa observación:"); i >= 0 {
				content = content[:i]
			}
		} else if strings.Contains(all, "Mensaje actual del dueño: sí") && !strings.Contains(all, "Meta activa guardada") {
			content = "¿Sí a qué, Lucas? No tengo ninguna meta activa esperando."
		} else if strings.Contains(all, "Meta activa guardada") && strings.Contains(all, "Mensaje actual del dueño: si") {
			content = `{"herramienta":"meta_chase","args":{"consulta":"ejecuta la meta"}}`
		} else if (strings.Contains(lowAll, "busca quien") || strings.Contains(lowAll, "busca quién") ||
			strings.Contains(lowAll, "investiga sobre") || strings.Contains(lowAll, "búscalo en la") ||
			strings.Contains(lowAll, "busca precio")) &&
			!strings.Contains(all, "OBSERVACIÓN") && !strings.Contains(all, "observación") {
			content = `{"herramienta":"buscar_web","args":{"consulta":"Lucas Mateo Tabares Franco"}}`
		} else if strings.Contains(lowAll, "notas por trozo") {
			content = "Síntesis final del texto largo."
		} else if strings.Contains(all, "trozo") {
			content = "• idea clave del trozo"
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
		Client:   &model.Client{BaseURL: modelSrv.URL, APIKey: "test", Cheap: "deepseek-v4.1-flash"},
		Web:      &web.Client{SearXNGURL: search.URL, MaxResults: 5, Timeout: 2 * time.Second, NoDefaultSearch: true},
		Schedule: &schedule.Store{Path: dir + "/schedule.json", LogPath: dir + "/s.log"},
		Shared:   &delegate.Store{Dir: dir + "/encargos"},
	}
	return a, calls
}

// The exact failure Lucas reported: "busca quien es Lucas Mateo
// tabares" must search the WEB, not die in cerebro memory.
func TestNaturalBuscaQuienEsUsesWeb(t *testing.T) {
	a, _ := naturalAgent(t)
	for _, msg := range []string{
		"busca quien es Lucas Mateo tabares",
		"busca quién es Lucas Mateo Tabares Franco",
		"investiga sobre Lucas Mateo Tabares Franco",
		// Exact phrasing Lucas used 2026-12-15 (topic first, verb
		// last, "laweb" typo): fell to the model, which claimed
		// no public figure. Must hit web research.
		"lucas Mateo Tabares búscalo en laweb",
		"Lucas Mateo Tabares Franco, búscalo en la web",
		"búscalo en la web: Lucas Mateo Tabares",
	} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("%q: %v", msg, err)
		}
		if strings.Contains(rep.Text, "No encontré nada en la memoria") {
			t.Fatalf("%q still dies in memory:\n%s", msg, rep.Text)
		}
		if !strings.Contains(rep.Text, "lucasmateo.cloud") {
			t.Fatalf("%q must cite web source:\n%s", msg, rep.Text)
		}
	}
	// Identidad pelada: la recibe el modelo con contexto, sin
	// regla local que responda antes que él.
	repLocal, _ := a.Answer("¿quién es Lucas Mateo Tabares Franco?", false)
	if repLocal.Route == "deterministic" {
		t.Fatalf("identidad secuestrada local: %+v", repLocal)
	}
	// Búsqueda plana: síntesis directa con fuentes, jamás el
	// volcado crudo de resultados (Lucas, 2026-12-19).
	rep, _ := a.Answer("busca precio del café pergamino", false)
	if !strings.Contains(rep.Text, "lucasmateo.cloud") ||
		strings.Contains(rep.Text, "Resultados web") {
		t.Fatalf("natural search: %+v", rep)
	}
	// Explicit memory forms stay memory.
	rep, _ = a.Answer("busca en tu memoria presupuesto tokens", false)
	if rep.Route == "web" {
		t.Fatalf("memory search route: %+v", rep)
	}
	rep, _ = a.Answer("busca: presupuesto tokens", false)
	if rep.Route == "web" {
		t.Fatalf("busca: route: %+v", rep)
	}
}

// Search explicitly off by owner: honest note, no local-file detour.
func TestNaturalSearchNoProviderFallsBack(t *testing.T) {
	a, _ := naturalAgent(t)
	fakeNaturalModel(t, a)
	a.Web = &web.Client{NoDefaultSearch: true}
	rep, _ := a.Answer("busca quien es Lucas Mateo Tabares", false)
	if !strings.Contains(rep.Text, "búsqueda web está apagada") ||
		strings.Contains(rep.Text, "No encontré nada en la memoria sobre: quien") {
		t.Fatalf("fallback: %+v", rep)
	}
}

// Natural cron: one-shot tomorrow, daily, every, list, cancel.
func TestNaturalSchedule(t *testing.T) {
	a, _ := naturalAgent(t)
	fakeNaturalModel(t, a)
	rep, err := a.Answer("recuérdame mañana a las 7 buscar el precio del café", false)
	if err != nil || rep.Origin != origenModelo || !strings.Contains(rep.Text, "Programado") ||
		!strings.Contains(rep.Text, "once:") {
		t.Fatalf("one-shot: %+v %v", rep, err)
	}
	jobs, _ := a.Schedule.List()
	if len(jobs) != 1 || jobs[0].Action != schedule.ActionWeb ||
		!strings.Contains(jobs[0].Payload, "precio del café") {
		t.Fatalf("job: %+v", jobs)
	}
	rep, _ = a.Answer("cada día a las 7 dime el precio del café", false)
	// No schedule verb + daily phrase: still an order via dailyRe?
	// (hasVerb false, daily branch runs) — must program daily.
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "daily:07:00") {
		t.Fatalf("daily: %+v", rep)
	}
	rep, _ = a.Answer("avísame cada 2 horas el estado", false)
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "every:2h") {
		t.Fatalf("every: %+v", rep)
	}
	rep, _ = a.Answer("qué tienes programado", false)
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "CRON-") {
		t.Fatalf("list: %+v", rep)
	}
	jobs, _ = a.Schedule.List()
	rep, _ = a.Answer("cancela el "+jobs[0].ID, false)
	if !strings.Contains(rep.Text, "Cancelado") {
		t.Fatalf("cancel: %+v", rep)
	}
	// Ordinary conversation about tomorrow is NOT a cron.
	rep, _ = a.Answer("mañana a las 7 salgo para la finca", false)
	if rep.Route == "schedule" {
		t.Fatalf("conversation hijacked as cron: %+v", rep)
	}
}

// Natural delegation to Gemini + list, no prefix.
func TestNaturalDelegate(t *testing.T) {
	a, _ := naturalAgent(t)
	fakeNaturalModel(t, a)
	rep, err := a.Answer("encárgale a Gemini que audite el libro completo con evidencia", false)
	if err != nil || rep.Origin != origenModelo || !strings.Contains(rep.Text, "Encargo dejado") {
		t.Fatalf("delegate: %+v %v", rep, err)
	}
	rep, _ = a.Answer("cómo van los encargos", false)
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "ENC-") {
		t.Fatalf("delegate list: %+v", rep)
	}
}

// Long text: hypothetical question deterministic; actual paste
// chunked map-reduce under budget; extractive without model.
func TestLongTextQuestionAndChunking(t *testing.T) {
	a, calls := naturalAgent(t)
	rep, _ := a.Answer("que pasa si te doy un texto largo que supere esos 2000", false)
	if rep.Route == "deterministic" || rep.Input+rep.Output == 0 {
		t.Fatalf("hypothetical: %+v", rep)
	}
	para := strings.Repeat("El café pergamino seco se vende por carga de 125 kilos en Colombia. ", 40) // ~2800 chars
	long := "resume esto: " + para + "\n\n" + para + "\n\n" + para
	rep, err := a.Answer(long, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Respuesta sintetizada") &&
		!strings.Contains(rep.Text, "Síntesis final") {
		t.Fatalf("chunked: %+v", rep)
	}
	if *calls < 1 {
		t.Fatalf("expected model call, got %d", *calls)
	}
	if rep.Input == 0 || rep.Output == 0 {
		t.Fatalf("tokens must be accounted: %+v", rep)
	}
	// Without model: degraded declared, never extractive substitute.
	a.Client = &model.Client{Cheap: "deepseek-v4.1-flash"}
	rep, _ = a.Answer(long, false)
	if rep.Route != "degraded" || !strings.Contains(rep.Text, "Modo degradado") {
		t.Fatalf("extractive: %+v", rep)
	}
}

// Ordinary questions are not hijacked into web/cron/delegate.
func TestNaturalDoesNotHijackOrdinary(t *testing.T) {
	a, _ := naturalAgent(t)
	for _, msg := range []string{"hola parce que haces", "¿cómo ahorro tokens?", "explícame la fotosíntesis"} {
		rep, _ := a.Answer(msg, false)
		if rep.Route == "web" || rep.Route == "schedule" || rep.Route == "delegate" {
			t.Fatalf("%q hijacked: %+v", msg, rep)
		}
	}
	if classifyPermission("busca quien es Lucas Mateo Tabares") != "web" ||
		classifyPermission("recuérdame mañana a las 7 buscar café") != "schedule" ||
		classifyPermission("encárgale a Gemini que audite") != "delegate" {
		t.Fatal("permission classification must cover natural intent")
	}
}

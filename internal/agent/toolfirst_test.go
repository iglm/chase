package agent

// Tool-first routing, covered end to end without any network:
// local tools answer first at 0 tokens; web research only on an
// explicit search request or external current info (Lucas,
// 2026-12-19: ordinary factual questions are conversation for
// memory/model, never a searcher by default); and the synthesis
// gate only lets citations that point at real sources reach the
// user.

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/tools"
	"github.com/iglm/chase/internal/web"
)

// Una pregunta factual común NO va a la web: es conversación
// para memoria/modelo. Solo el pedido explícito de buscar o el
// dato externo actual entra a investigación web (Lucas,
// 2026-12-19). La batería completa vive en
// enrutamiento_web_test.go.
func TestToolFirstFactualRoutesToResearch(t *testing.T) {
	for _, msg := range []string{
		"  ¿Cuál es la capital del Valle del Cauca?  ",
		"¿qué es la roya del café?",
		"quién fue Simón Bolívar",
		"¿qué opinas de la cosecha de este año?",
		"what model are you?",
		"cuánto es 15 más 5",
		"qué sabes de mí",
		"explícame la fotosíntesis del café",
		"qué tareas tengo hoy",
	} {
		if q, _, ok := naturalWebIntent(msg); ok {
			t.Errorf("naturalWebIntent(%q) secuestró a web con query %q", msg, q)
		}
	}
	query, research, ok := naturalWebIntent("investiga cuál es la capital del Valle del Cauca")
	if !ok || !research || query == "" {
		t.Fatalf("pedido explícito -> (%q, research=%v, ok=%v), esperaba investigación web", query, research, ok)
	}
}

// synthesisProblem is the gate between model and user: numbered
// citations [1]-[3] and URLs must point at the sources actually
// retrieved (only the first 3 are ever shown to the model), an
// answer with no citation never passes, and denying a person's
// public presence against exact-name sources is blocked.
func TestToolFirstSynthesisProblemCitations(t *testing.T) {
	results := []web.Result{
		{Title: "Lucas Mateo Tabares Franco — autor", URL: "https://example.org/lucas", Snippet: "Ingeniero agronomo y autor de libros."},
		{Title: "Zenodo", URL: "https://example.org/zenodo", Snippet: "Obras publicadas con DOI."},
		{Title: "Asociación Rural Demo", URL: "https://example.org/asociacion", Snippet: "Extension rural cafetera."},
		// A 4th result exists but is never shown to the model, so
		// citing it — by number or by URL — is an invented citation.
		{Title: "Cuarta fuente", URL: "https://example.org/cuarta", Snippet: "No llega al modelo."},
	}
	const query = "Lucas Mateo Tabares"

	cases := []struct {
		name   string
		answer string
		query  string // vacío = query por defecto
		want   string // subcadena del problema; "" = síntesis válida
	}{
		// Citas numeradas válidas, estilo Perplexity.
		{"una cita", "Es ingeniero agrónomo y autor [1].", "", ""},
		{"varias citas", "Es autor [1] y publica con DOI [2].", "", ""},
		{"primera y tercera", "Autor [1], extensionista cafetero [3].", "", ""},
		{"cita repetida", "Es autor [2]. Sus obras llevan DOI [2].", "", ""},
		{"año entre corchetes no es cita", "En [2026] seguía publicando [1].", "", ""},
		// URL de una fuente real, sola o mezclada con numeradas.
		{"url de la fuente", "Es autor [https://example.org/lucas].", "", ""},
		{"url con punto final", "Es autor, ver https://example.org/lucas.", "", ""},
		{"url entre paréntesis", "Es autor (https://example.org/lucas).", "", ""},
		{"numerada y url real", "Es autor [1] (https://example.org/zenodo).", "", ""},
		// Negativas que no niegan presencia pública: pasan.
		{"negativa sobre un libro", "No es autor de ese libro, es autor de otro [1].", "", ""},
		{"sin registros de un desconocido", "No hay registros de esa persona [1].", "Fulano Inventado Total", ""},

		// Sin cita no hay síntesis, aunque suene convincente.
		{"sin ninguna cita", "Es ingeniero agrónomo y autor de libros.", "", "no citaba ninguna fuente"},
		{"respuesta vacía", "", "", "no citaba ninguna fuente"},
		// Citas numeradas que no existen.
		{"cita cero", "Es autor [0].", "", "fuente numerada que no existe"},
		{"cuarta fuente numerada", "Es autor [4].", "", "fuente numerada que no existe"},
		{"cita nueve", "Es autor [9].", "", "fuente numerada que no existe"},
		{"cita de dos dígitos", "Es autor [12].", "", "fuente numerada que no existe"},
		// Enlaces inventados o que no estaban en las fuentes.
		{"url de la cuarta fuente", "Es autor [https://example.org/cuarta].", "", "enlace que no estaba en las fuentes"},
		{"url inventada", "Es autor [https://inventado.example/x].", "", "enlace que no estaba en las fuentes"},
		{"inventada junto a cita válida", "Es autor [1] [https://inventado.example/x].", "", "enlace que no estaba en las fuentes"},
		{"ruta distinta de la fuente", "Es autor [https://example.org/lucas/extra].", "", "enlace que no estaba en las fuentes"},
		{"http en vez de https", "Es autor [http://example.org/lucas].", "", "enlace que no estaba en las fuentes"},
		// Negar presencia pese a fuentes con el nombre exacto:
		// el fallo de identidad del 2026-12-15, en sus variantes.
		{"negación con cita numerada", "No es una figura publica [1].", "", "negaba presencia"},
		{"negación con tilde", "No es una figura pública [1].", "", "negaba presencia"},
		{"negación de registros", "No hay registros ni informacion en internet [2].", "", "negaba presencia"},
		{"negación en inglés", "He is not a public figure [1].", "", "negaba presencia"},
	}
	for _, c := range cases {
		q := c.query
		if q == "" {
			q = query
		}
		got := synthesisProblem(c.answer, q, results)
		if c.want == "" && got != "" {
			t.Errorf("%s: synthesisProblem(%q) = %q, esperaba válida", c.name, c.answer, got)
		}
		if c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: synthesisProblem(%q) = %q, esperaba problema con %q", c.name, c.answer, got, c.want)
		}
	}

	// Sin fuentes no existe cita buena: todo lo citado es inventado.
	for _, answer := range []string{
		"Es autor [1].",
		"Es autor [https://example.org/lucas].",
		"Es autor.",
	} {
		if got := synthesisProblem(answer, query, nil); got == "" {
			t.Errorf("sin fuentes, synthesisProblem(%q) debió bloquear", answer)
		}
	}
}

// tools.Try from the agent's side of the fence: it claims clear
// local work (including clear-but-invalid data, answered with a
// Spanish error instead of model improvisation) and lets factual
// questions and ordinary conversation fall through untouched.
func TestToolFirstToolsTry(t *testing.T) {
	claimed := map[string]string{
		"cuánto es (15+5)*3":      "= 60",
		"10 arrobas a kg":         "125 kg",
		"cuántos kg son 2 cargas": "250 kg",
		"15% de 200":              "es 30",
		"qué día es 2026-12-25":   "viernes 25 de diciembre de 2026",
		"sha256 de abc":           "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		"calcula 5/0":             "división entre cero",  // intención clara, dato inválido
		`json válido: {"a":}`:     "No es un JSON válido", // ídem: error local, no modelo
		"convierte 5 kg a km":     "magnitudes distintas", // ídem
	}
	for msg, want := range claimed {
		out, ok := tools.Try(msg)
		if !ok || out == "" || !strings.Contains(out, want) {
			t.Errorf("tools.Try(%q) = (%q, %v), esperaba reclamado con %q", msg, out, ok, want)
		}
	}
	for _, msg := range []string{
		"¿qué es la roya del café?", // factual: conversación, no herramienta ni web
		"¿qué opinas de la cosecha de este año?",
		"explícame la fotosíntesis del café",
		"hola parce, qué haces",
		"2026",
		"",
	} {
		if out, ok := tools.Try(msg); ok {
			t.Errorf("tools.Try(%q) = %q, no debía reclamarlo", msg, out)
		}
	}
}

// Full Answer() integration with the network made impossible:
// no model endpoint/key and web search explicitly off. Local
// tools must win before web/model at 0 tokens — even over a
// factual-looking question the calculator can settle — while a
// real factual question takes the web route and lands in the
// honest memory fallback, and opinion stays conversational.
func TestToolFirstAgentIntegrationNoNetwork(t *testing.T) {
	a := conversationAgent(t)
	fakeNaturalModel(t, a)
	a.Web = &web.Client{NoDefaultSearch: true}

	toolCases := map[string]string{
		"cuánto es (15+5)*3":      "= 60",
		"cuántos kg son 2 cargas": "250 kg", // la herramienta local manda
		"10 arrobas a kg":         "125 kg",
		"15% de 200":              "es 30",
		"herramientas":            "calculadora",
	}
	for msg, want := range toolCases {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("Answer(%q): %v", msg, err)
		}
		if rep.Origin != origenModelo || !strings.Contains(rep.Text, want) {
			t.Errorf("Answer(%q) = ruta %q, %d+%d tokens, %q; esperaba ruta tool, 0 tokens, con %q",
				msg, rep.Route, rep.Input, rep.Output, rep.Text, want)
		}
	}

	// Cálculo cerrado de campo en lenguaje natural: ruta determinista
	// sinia-modulos a 0 tokens (natural_intent.go), valor correcto.
	repDensidad, err := a.Answer("densidad de siembra 1,5 x 1 m", false)
	if err != nil {
		t.Fatalf("Answer(densidad): %v", err)
	}
	if repDensidad.Route != "sinia-modulos" || repDensidad.Input+repDensidad.Output != 0 || !strings.Contains(repDensidad.Text, "6667 plantas/ha") {
		t.Errorf("Answer(densidad) = ruta %q, %d+%d tokens, %q; esperaba sinia-modulos, 0 tokens, con 6667 plantas/ha", repDensidad.Route, repDensidad.Input, repDensidad.Output, repDensidad.Text)
	}

	// Factual común: conversación, jamás buscador por defecto
	// (Lucas, 2026-12-19). Sin modelo, lo dice y ofrece
	// configurarlo en vez de disfrazar búsqueda como respuesta.
	rep, err := a.Answer("¿cuál es la capital del Valle del Cauca?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route == "web" || rep.Origin != origenModelo {
		t.Fatalf("factual común sin modelo: %+v", rep)
	}

	// Pedido explícito de buscar con la búsqueda apagada por el
	// dueño: hueco honesto sin fingir que buscó y sin desvío a
	// archivos locales como si fueran el dato actual.
	rep, err = a.Answer("busca en internet cuál es la capital del Valle del Cauca", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Origin != origenModelo ||
		!strings.Contains(rep.Text, "búsqueda web está apagada") ||
		strings.Contains(rep.Text, "Esto sí lo tengo en la memoria") {
		t.Fatalf("explícita con web apagada: %+v", rep)
	}

	// Opinión: ni herramienta ni web; sin modelo, respuesta
	// honesta en vez de síntesis inventada.
	rep, err = a.Answer("¿qué opinas de la cosecha de este año?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route == "tool" || rep.Route == "web" || rep.Origin != origenModelo {
		t.Fatalf("opinión sin modelo: %+v", rep)
	}
}

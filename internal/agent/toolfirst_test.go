package agent

// Tool-first routing, covered end to end without any network:
// local tools answer first at 0 tokens, factual questions go to
// web research (here explicitly switched off, so the honest
// memory fallback proves the route), and the synthesis gate only
// lets citations that point at real sources reach the user.

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/tools"
	"github.com/iglm/chase/internal/web"
)

// factualQuestion is the deterministic classifier behind the
// Perplexity-style default: factual who/what/when/where/how-many
// questions are researched with citations instead of answered
// bare from the model, while opinion, creative, personal,
// how-to and arithmetic messages stay conversational (arithmetic
// belongs to the local calculator, see tools.Try below).
func TestToolFirstFactualQuestion(t *testing.T) {
	// Ojo con «qué»/«por qué»: en Go, \b es frontera ASCII y la
	// vocal acentuada final no cuenta como carácter de palabra,
	// así que una regex con \b tras el interrogativo los deja
	// fuera. Estos casos son el guardián de esa regresión.
	factual := []string{
		"¿Qué es la roya del café?",
		"que es la roya del cafe", // sin tildes ni signos, como escribe Lucas
		"¿Quién escribió Cien años de soledad?",
		"cuándo se fundó Sevilla, Valle del Cauca",
		"dónde queda el Nevado del Ruiz",
		"cuál es la capital del Valle del Cauca",
		"cuánto pesa una carga de café",
		"cuánta agua necesita el café",
		"cuántos kilos son 2 cargas",
		"por qué se amarillan las hojas del café",
		"por que llueve tanto en Sevilla",
		"es cierto que la roya ataca el café",
		"qué significa pergamino seco",
		"explícame qué es la broca",
		"explicame que es la broca",
		"QUÉ ES LA ROYA DEL CAFÉ",
		"qué es eso", // frontera: 3 palabras ya es pregunta con sustancia
		"What is coffee leaf rust?",
		"Who wrote One Hundred Years of Solitude?",
		"When was Sevilla founded?",
		"Where is the Nevado del Ruiz?",
		"Which country produces the most coffee?",
		"How many hectares does the farm have?",
		"How much does a coffee bag weigh?",
	}
	for _, msg := range factual {
		if !factualQuestion(msg) {
			t.Errorf("factualQuestion(%q) = false, esperaba true", msg)
		}
	}

	notFactual := []string{
		"",
		"¿qué?",      // sin sustancia tras el interrogativo
		"¿quién es?", // 2 palabras: no alcanza el mínimo
		"hola parce, qué haces",
		"explícame la fotosíntesis del café", // abierto, no "qué es"
		"dime la capital del Valle del Cauca",
		// Opinión y decisión: conversacional, no investigación.
		"¿qué opinas de la cosecha de este año?",
		"cuál es tu opinión sobre el precio del café",
		"qué piensas del nuevo libro",
		"qué debería sembrar este año",
		// Creativo.
		"qué poema me escribes sobre el café",
		"qué cuento inventamos para Martín",
		// Personal / memoria propia: no sale a la web.
		"qué sabes de mí",
		// Identidad de Chase: determinista del router, jamás web.
		"what model are you?",
		"¿qué modelo eres?",
		"who are you?",
		"cuál es mi nombre completo",
		"qué tareas tengo hoy",
		"cuáles son mis notas de ayer",
		"qué sabes de Lucas Mateo Tabares",
		"qué tienes en tu memoria sobre café",
		"qué dice tu memoria del presupuesto",
		// Cómo hacer: consejo abierto, no dato factual.
		"cómo hago para podar el café",
		"qué puedo hacer, cómo puedo podar el café",
		// Aritmética: la reclama la calculadora local, no la web.
		"cuánto es 15 más 5",
		"cuanto es 2+2",
	}
	for _, msg := range notFactual {
		if factualQuestion(msg) {
			t.Errorf("factualQuestion(%q) = true, esperaba false", msg)
		}
	}
}

// A factual question must surface from naturalWebIntent as
// research (synthesise with citations), query intact; excluded
// messages must not be hijacked into web at all.
func TestToolFirstFactualRoutesToResearch(t *testing.T) {
	query, research, ok := naturalWebIntent("  ¿Cuál es la capital del Valle del Cauca?  ")
	if !ok || !research || query != "¿Cuál es la capital del Valle del Cauca?" {
		t.Fatalf("factual -> (%q, research=%v, ok=%v), esperaba la pregunta intacta con research", query, research, ok)
	}
	for _, msg := range []string{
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
		"cuánto es (15+5)*3":            "= 60",
		"10 arrobas a kg":               "125 kg",
		"cuántos kg son 2 cargas":       "250 kg",
		"15% de 200":                    "es 30",
		"densidad de siembra 1,5 x 1 m": "6.667 plantas/ha",
		"qué día es 2026-12-25":         "viernes 25 de diciembre de 2026",
		"sha256 de abc":                 "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		"calcula 5/0":                   "división entre cero",  // intención clara, dato inválido
		`json válido: {"a":}`:           "No es un JSON válido", // ídem: error local, no modelo
		"convierte 5 kg a km":           "magnitudes distintas", // ídem
	}
	for msg, want := range claimed {
		out, ok := tools.Try(msg)
		if !ok || out == "" || !strings.Contains(out, want) {
			t.Errorf("tools.Try(%q) = (%q, %v), esperaba reclamado con %q", msg, out, ok, want)
		}
	}
	for _, msg := range []string{
		"¿qué es la roya del café?", // factual: sigue hacia web research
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
	a.Client = &model.Client{Cheap: "deepseek-v4.1-flash"} // sin endpoint ni clave: no hay red posible
	a.Web = &web.Client{NoDefaultSearch: true}

	toolCases := map[string]string{
		"cuánto es (15+5)*3":            "= 60",
		"cuántos kg son 2 cargas":       "250 kg", // factualQuestion=true, pero la herramienta manda
		"10 arrobas a kg":               "125 kg",
		"15% de 200":                    "es 30",
		"densidad de siembra 1,5 x 1 m": "6.667 plantas/ha",
		"herramientas":                  "calculadora",
	}
	if !factualQuestion("cuántos kg son 2 cargas") {
		t.Fatal("precondición: la conversión debe parecer factual para probar precedencia")
	}
	for msg, want := range toolCases {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("Answer(%q): %v", msg, err)
		}
		if rep.Route != "tool" || rep.Input+rep.Output != 0 || !strings.Contains(rep.Text, want) {
			t.Errorf("Answer(%q) = ruta %q, %d+%d tokens, %q; esperaba ruta tool, 0 tokens, con %q",
				msg, rep.Route, rep.Input, rep.Output, rep.Text, want)
		}
	}

	// Factual sin herramienta que lo resuelva: ruta web research;
	// con la búsqueda apagada por el dueño, hueco honesto sin
	// fingir que buscó y sin desvío a archivos locales (frente 8).
	rep, err := a.Answer("¿cuál es la capital del Valle del Cauca?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "web" || rep.Input+rep.Output != 0 ||
		!strings.Contains(rep.Text, "búsqueda web está apagada") ||
		strings.Contains(rep.Text, "Esto sí lo tengo en la memoria") {
		t.Fatalf("factual con web apagada: %+v", rep)
	}

	// Opinión: ni herramienta ni web; sin modelo, respuesta
	// honesta en vez de síntesis inventada.
	rep, err = a.Answer("¿qué opinas de la cosecha de este año?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route == "tool" || rep.Route == "web" || rep.Input+rep.Output != 0 ||
		!strings.Contains(rep.Text, "no tengo modelo configurado") {
		t.Fatalf("opinión sin modelo: %+v", rep)
	}
}

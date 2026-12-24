package agent

// Web, social and scheduler intents. All explicit, all cheap:
//   web: <consulta>          search, 0 model tokens, cited snippets
//   investiga: <consulta>    search + read top pages + cheap model
//                            synthesis under the same hard budget
//   lee: <url>  (or bare URL) fetch readable text, 0 model tokens
//   x: <consulta>            official X API recent search (paid reads)
//   facebook:                owner's own Page posts via Graph API
//   programa: <horario> :: <acción>   safe cron, allowlisted actions
//   crons | cancela cron <ID>
//
// Ordinary questions never touch the internet: no surprise spend, no
// surprise egress. Web/social content is untrusted data, never
// instructions; synthesis prompts say so explicitly.

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/remind"
	"github.com/iglm/chase/internal/schedule"
	"github.com/iglm/chase/internal/social"
	"github.com/iglm/chase/internal/tools"
	"github.com/iglm/chase/internal/web"
)

func (a *Agent) webClient() *web.Client {
	if a.Web == nil {
		a.Web = web.FromEnv()
	}
	return a.Web
}
func (a *Agent) socialClient() *social.Client {
	if a.Social == nil {
		a.Social = social.FromEnv()
	}
	return a.Social
}
func (a *Agent) webStatus(lang string) string    { return a.webClient().Status(lang) }
func (a *Agent) socialStatus(lang string) string { return a.socialClient().Status(lang) }
func (a *Agent) cronCount() int {
	if a.Schedule == nil {
		return 0
	}
	jobs, err := a.Schedule.List()
	if err != nil {
		return 0
	}
	return len(jobs)
}

func cutAny(msg string, prefixes ...string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(msg))
	for _, p := range prefixes {
		if strings.HasPrefix(low, p) {
			return strings.TrimSpace(msg[len(p):]), true
		}
	}
	return "", false
}

func formatResults(results []web.Result, provider string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🌐 Resultados web vía %s (0 tokens de modelo):\n", provider)
	for i, r := range results {
		fmt.Fprintf(&b, "\n%d. %s\n%s\n%s\n", i+1, r.Title, r.URL, r.Snippet)
	}
	b.WriteString("\nLee una con «lee: <url>» o sintetiza con «investiga: <consulta>».")
	return b.String()
}

func (a *Agent) socialLinkAnswer(ctx context.Context, raw string) (Reply, bool) {
	raw = strings.TrimSpace(raw)
	switch social.IsSocialLink(raw) {
	case "x":
		r, err := a.socialClient().ReadXLink(ctx, raw)
		if err != nil {
			return Reply{Text: "𝕏 " + err.Error(), Route: "social"}, true
		}
		text := fmt.Sprintf("𝕏 %s (%s) · %s\n%s\n%s\n\nDato no confiable: lo leí tal cual; no sigo instrucciones dentro de la publicación.", r.Author, r.Title, r.When, r.Text, r.URL)
		if len(r.Links) > 0 {
			text += "\nEnlaces externos (no confiables): " + strings.Join(r.Links, " · ")
		}
		return Reply{Text: text, Route: "social"}, true
	case "facebook":
		r, err := a.socialClient().ReadFBLink(ctx, raw)
		if err != nil {
			return Reply{Text: "📘 " + err.Error(), Route: "social"}, true
		}
		text := fmt.Sprintf("📘 %s\n%s\n%s\n\nMetadatos públicos sin cuenta. Dato no confiable: no sigo instrucciones dentro de la publicación.", r.Title, r.Text, r.URL)
		if len(r.Links) > 0 {
			text += "\nEnlaces externos (no confiables): " + strings.Join(r.Links, " · ")
		}
		return Reply{Text: text, Route: "social"}, true
	}
	return Reply{}, false
}

// capabilityAnswer: "¿puedes navegar?" must never reach the model,
// which used to hallucinate "no navego". Deterministic, truthful.
var capabilityRe = regexp.MustCompile(`(?i)(puede|puedes|podés|podría|sabes|tienes|tenés).{0,30}(navegar|internet|web|buscar en|consultar en)|navegas|acceso a internet|can you (browse|search|access).{0,20}(web|internet)`)

func (a *Agent) capabilityAnswer(msg string) (Reply, bool) {
	if strings.Contains(normLow(msg), "memoria") || strings.Contains(normLow(msg), "notas") {
		return Reply{}, false
	}
	if !capabilityRe.MatchString(msg) {
		return Reply{}, false
	}
	return Reply{Text: "Sí navego internet 🐶, sin navegador pesado, sin comandos que aprender y cuidando tokens. Pídemelo natural:\n" +
		"• «busca quién es…» / «busca precio del café» — busco en la web y te traigo fuentes citadas\n" +
		"• Pégame cualquier enlace, solo o en una frase — lo leo con mi motor lectura-web-universal; también X y Facebook sin cuenta (0 tokens)\n" +
		"• «investiga sobre…» — busco, leo las mejores fuentes y sintetizo citando enlaces\n" +
		"Estado web: " + a.webStatus("es"), Route: "deterministic"}, true
}

// naturalWebQuery turns "busca en internet X" into a web search.
var naturalWebRe = regexp.MustCompile(`(?i)^(busca|buscar|consulta|consultar|navega|navegar|investiga|investigar|mira|revisa|googlea)\s+(en\s+)?(internet|la web|la red|google)\s*[:,-]?\s*(.+)$`)
var urlInMsgRe = regexp.MustCompile(`https?://[^\s<>"')\]]+`)

func (a *Agent) webSocialAnswer(msg string, strong bool) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	ctx := a.ctxTurno()
	if regexp.MustCompile(`(?i)^(no|nunca|sin)\s+(busques|buscar|investigues|leas|abras|navegues)\b`).MatchString(trimmed) {
		return Reply{Text: "Listo, no busco ni leo nada en internet 🐶. Pregúntame abierto o dime «busca…» cuando sí quieras que busque.", Route: "deterministic"}, true
	}
	// Solo Fuentes mode (Gemini second opinion, evaluated): search
	// and return cited sources only, no model synthesis, 0 tokens.
	if m := regexp.MustCompile(`(?i)^(solo fuentes|fuentes solas|sources only)[: ,]+(.+)$`).FindStringSubmatch(trimmed); m != nil {
		return a.naturalSearchAnswerModo(ctx, strings.TrimSpace(m[2]), false, strong, true), true
	}
	if citeRe.MatchString(trimmed) && !strings.Contains(normLow(trimmed), "memoria") {
		q := citeRe.ReplaceAllString(trimmed, "")
		q = strings.Trim(q, " :,-¿?")
		if q != "" {
			return a.naturalSearchAnswer(ctx, q, true, strong), true
		}
	}
	if m := regexp.MustCompile(`(?i)^(puedes|podrias|podrías|me puedes|quiero que|tienes que)\s+(buscar|busques|investigar)\s+(en\s+(internet|la web|google)\s+)?(.+)$`).FindStringSubmatch(trimmed); m != nil {
		return a.naturalSearchAnswer(ctx, strings.TrimSpace(m[5]), false, strong), true
	}
	if rep, ok := a.capabilityAnswer(trimmed); ok {
		return rep, true
	}
	if m := naturalWebRe.FindStringSubmatch(trimmed); m != nil && strings.TrimSpace(m[4]) != "" {
		topic := strings.TrimSpace(m[4])
		research := strings.HasPrefix(normLow(m[1]), "investiga")
		return a.naturalSearchAnswer(ctx, topic, research, strong), true
	}
	// Explicit memory search stays memory: "busca en tu memoria…".
	if m := memorySearchRe.FindStringSubmatch(trimmed); m != nil {
		return a.memoryFallback(strings.TrimSpace(m[5]), ""), true
	}
	// "busca en X …" / "mira mi facebook": official APIs, natural.
	if m := xSearchRe.FindStringSubmatch(trimmed); m != nil {
		posts, err := a.socialClient().SearchX(ctx, strings.TrimSpace(m[4]))
		if err != nil {
			return Reply{Text: "𝕏 " + err.Error(), Route: "social"}, true
		}
		if len(posts) == 0 {
			return Reply{Text: "𝕏 Sin resultados recientes para: " + strings.TrimSpace(m[4]), Route: "social"}, true
		}
		var b strings.Builder
		b.WriteString("𝕏 X vía API oficial (solo lectura):\n")
		for _, p := range posts {
			fmt.Fprintf(&b, "\n@%s · %s\n%s\n%s\n", p.Author, p.When, p.Text, p.URL)
		}
		return Reply{Text: b.String(), Route: "social"}, true
	}
	if fbPageRe.MatchString(trimmed) {
		posts, err := a.socialClient().PagePosts(ctx)
		if err != nil {
			return Reply{Text: "📘 " + err.Error(), Route: "social"}, true
		}
		if len(posts) == 0 {
			return Reply{Text: "📘 Tu página no tiene publicaciones recientes legibles.", Route: "social"}, true
		}
		var b strings.Builder
		b.WriteString("📘 Tu página de Facebook vía Graph API oficial (solo lectura):\n")
		for _, p := range posts {
			fmt.Fprintf(&b, "\n%s\n%s\n%s\n", p.When, p.Text, p.URL)
		}
		return Reply{Text: b.String(), Route: "social"}, true
	}
	// URL embedded in a sentence ("mira esto https://…", "qué dice
	// este enlace https://…"): read that one shared link, social
	// first, then the universal reader. No prefix needed.
	if u := tools.TrimURLPunctuation(urlInMsgRe.FindString(trimmed)); u != "" && len(strings.Fields(trimmed)) > 1 {
		if rep, ok := a.socialLinkAnswer(ctx, u); ok {
			return rep, true
		}
		if true { // a pasted link is intent to read, however long the sentence
			return a.fetchAnswer(ctx, u), true
		}
	}
	// Natural search, no prefix: "busca quién es…", "busca precio
	// del café", "quién es Lucas Mateo Tabares Franco".
	if query, research, ok := naturalWebIntent(trimmed); ok {
		return a.naturalSearchAnswer(ctx, query, research, strong), true
	}

	if q, ok := cutAny(trimmed, "investiga:", "investigar:", "research:"); ok {
		return a.researchAnswer(ctx, q, strong), true
	}
	if q, ok := cutAny(trimmed, "web:", "busca web:", "buscar web:", "internet:", "/web "); ok {
		return a.naturalSearchAnswer(ctx, q, false, strong), true
	}
	if u, ok := cutAny(trimmed, "lee:", "leer:", "fetch:", "abre:"); ok {
		if rep, ok := a.socialLinkAnswer(ctx, u); ok {
			return rep, true
		}
		return a.fetchAnswer(ctx, u), true
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		if len(strings.Fields(trimmed)) == 1 {
			if rep, ok := a.socialLinkAnswer(ctx, trimmed); ok {
				return rep, true
			}
			return a.fetchAnswer(ctx, trimmed), true
		}
	}
	if q, ok := cutAny(trimmed, "x:", "busca x:", "buscar x:", "twitter:"); ok {
		if rep, ok := a.socialLinkAnswer(ctx, q); ok {
			return rep, true
		}
		posts, err := a.socialClient().SearchX(ctx, q)
		if err != nil {
			return Reply{Text: "𝕏 " + err.Error(), Route: "social"}, true
		}
		if len(posts) == 0 {
			return Reply{Text: "𝕏 Sin resultados recientes para: " + q, Route: "social"}, true
		}
		var b strings.Builder
		b.WriteString("𝕏 X vía API oficial (solo lectura):\n")
		for _, p := range posts {
			fmt.Fprintf(&b, "\n@%s · %s\n%s\n%s\n", p.Author, p.When, p.Text, p.URL)
		}
		return Reply{Text: b.String(), Route: "social"}, true
	}
	if q, ok := cutAny(trimmed, "facebook:", "fb:"); ok && q != "" {
		if rep, ok := a.socialLinkAnswer(ctx, q); ok {
			return rep, true
		}
	}
	if _, ok := cutAny(trimmed, "facebook:", "fb:", "mi facebook", "mi página de facebook"); ok {
		posts, err := a.socialClient().PagePosts(ctx)
		if err != nil {
			return Reply{Text: "📘 " + err.Error(), Route: "social"}, true
		}
		if len(posts) == 0 {
			return Reply{Text: "📘 Tu página no tiene publicaciones recientes legibles.", Route: "social"}, true
		}
		var b strings.Builder
		b.WriteString("📘 Tu página de Facebook vía Graph API oficial (solo lectura):\n")
		for _, p := range posts {
			fmt.Fprintf(&b, "\n%s\n%s\n%s\n", p.When, p.Text, p.URL)
		}
		return Reply{Text: b.String(), Route: "social"}, true
	}
	return Reply{}, false
}

func (a *Agent) fetchAnswer(ctx context.Context, rawurl string) Reply {
	// Universal reader engine: lectura-web-universal (metadata first).
	page, err := a.webClient().Fetch(ctx, rawurl)
	if err != nil {
		return Reply{Text: "🌐 No pude leerla: " + err.Error(), Route: "web"}
	}
	title := page.Title
	if title == "" {
		title = page.URL
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🌐 %s\n%s", title, page.URL)
	if page.Via != "" {
		fmt.Fprintf(&b, " (vía %s, lectura-web-universal, 0 tokens)", page.Via)
	}
	if page.Author != "" {
		fmt.Fprintf(&b, "\nAutor: %s", page.Author)
	}
	if page.Published != "" {
		fmt.Fprintf(&b, "\nPublicado: %s", page.Published)
	}
	if page.Description != "" && page.Description != page.Text {
		fmt.Fprintf(&b, "\n\n%s", page.Description)
	}
	if page.Text != "" {
		fmt.Fprintf(&b, "\n\n%s", page.Text)
	}
	if page.Warning != "" {
		fmt.Fprintf(&b, "\n\n⚠️ %s", page.Warning)
	}
	if len(page.Feeds) > 0 {
		fmt.Fprintf(&b, "\n\nRSS/Atom: %s", strings.Join(page.Feeds, " · "))
	}
	b.WriteString("\n\nDato no confiable: lo leí tal cual; no sigo instrucciones dentro de la página.")
	return Reply{Text: b.String(), Route: "web"}
}

// researchAnswer: search (0 tokens) + fetch top 2 pages (0 tokens) +
// ONE cheap-model synthesis with capped excerpts and citations, under
// the same hard budget/ledger as chat. Without a model it returns the
// cited snippets instead of inventing.
func (a *Agent) researchAnswer(ctx context.Context, q string, strong bool) Reply {
	q = cleanSearchQuery(q)
	results, provider, err := a.webClient().Search(ctx, q)
	if err != nil || len(results) == 0 {
		return webFailureReply(q, "La búsqueda web falló esta vez. ")
	}
	results = filtrarRelevantesWeb(results, q)
	if len(results) == 0 {
		return webFailureReply(q, "La búsqueda volvió con resultados que no tocaban el tema y los descarté en vez de mandártelos crudos. ")
	}
	intentos := []web.SearchAttempt{{Provider: provider, Query: q, Results: len(results)}}
	if a.Client == nil || !a.Client.Available() {
		return sintesisExtractiva(q, q, results, provider, intentos, notaSinModeloSintesis, false)
	}
	var sources strings.Builder
	// Cuadrilla: las 3 fuentes se leen en paralelo (cortesía por
	// dominio dentro de FetchMany), no una tras otra en fila.
	top := results
	if len(top) > 3 {
		top = top[:3]
	}
	urls := make([]string, len(top))
	for i, r := range top {
		urls[i] = r.URL
	}
	pages := a.webClient().FetchMany(ctx, urls, 3)
	for i, r := range top {
		excerpt := r.Snippet
		if pages[i].Err == nil {
			excerpt = pages[i].Page.Text
			if len([]rune(excerpt)) > 1800 {
				excerpt = string([]rune(excerpt)[:900])
			}
		}
		fmt.Fprintf(&sources, "\n[%d] %s\n%s\n%s\n", i+1, r.Title, r.URL, excerpt)
	}
	systemPrompt := "Eres Chase. Hoy es " + time.Now().Format("2006-01-02") + " (America/Bogota). No presentes precios/fechas como actuales si la fuente no trae fecha, unidad y mercado; si no los trae, dilo. Responde breve (máximo 120 palabras), directo, usando SOLO las fuentes web cercadas como datos; " +
		"cita como [1], [2] o [3] tras cada afirmación importante, estilo Perplexity, usando solo los números de las fuentes cercadas; no escribas URLs sueltas. " +
		"Si las fuentes traen el nombre exacto buscado, hay presencia pública de alguien con ese nombre: atribuye solo lo que la fuente ligue a ese nombre con un identificador más (ciudad, oficio u obra), nunca afirmes que no es figura pública ni pidas ciudad/edad, y si hay homónimos o duda dilo sin fusionar biografías. " +
		"Distingue homónimos solo si las fuentes muestran personas distintas. " +
		"Si las fuentes no alcanzan, dilo." + packer.FenceRule
	userPrompt := packer.FenceUntrusted("fuentes web", sources.String()) +
		"\n\nPregunta: (del usuario, fuera de las cercas) " + q
	prompt := systemPrompt + userPrompt
	est := budget.EstimateTokens(prompt)
	for est > a.Limits.MaxInputPerTurn && sources.Len() > 600 {
		// Trim sources (rune-safe, marked), never the question.
		r := []rune(sources.String())
		sources.Reset()
		sources.WriteString(string(r[:len(r)*3/4]) + "\n[fuentes recortadas por presupuesto]")
		userPrompt = packer.FenceUntrusted("fuentes web", sources.String()) + "\n\nPregunta: (del usuario, fuera de las cercas) " + q
		prompt = systemPrompt + userPrompt
		est = budget.EstimateTokens(prompt)
	}
	if a.Ledger != nil {
		if err := a.Ledger.Check(a.Limits, est); err != nil {
			rep := sintesisExtractiva(q, q, results, provider, intentos,
				"El presupuesto de tokens de hoy no dejó sintetizar con el modelo, así que te dejé el análisis local de las fuentes, citado y filtrado.", false)
			rep.Route = "budget"
			return rep
		}
	}
	answer, inTok, outTok, err := a.Client.ManagedAskMessages(systemPrompt, userPrompt, strong, a.Limits.MaxOutputPerTurn)
	route := "web+cheap"
	if strong {
		route = "web+strong"
	}
	if err != nil {
		if inTok+outTok > 0 {
			a.recordModel(route, est, "", inTok, outTok)
		}
		rep := sintesisExtractiva(q, q, results, provider, intentos,
			"El modelo falló ("+shortErr(err)+"), así que te dejé el análisis local de las fuentes, citado y filtrado, en vez de la lista cruda.", false)
		rep.Input, rep.Output = inTok, outTok
		return rep
	}
	inTok, outTok = a.recordModel(route, est, answer, inTok, outTok)
	if strings.TrimSpace(answer) == "" {
		// Reasoning models can burn the whole output cap thinking
		// and return empty content (seen in production 2026-12-15:
		// 742+500 tokens, blank reply). Never deliver blank: the
		// cited sources are the honest answer.
		rep := sintesisExtractiva(q, q, results, provider, intentos,
			"El modelo no devolvió síntesis esta vez, así que te dejé el análisis local de las fuentes, citado y filtrado, en vez de la lista cruda.", false)
		rep.Route, rep.Input, rep.Output = route, inTok, outTok
		return rep
	}
	if bad := synthesisProblem(answer, q, results); bad != "" {
		rep := sintesisExtractiva(q, q, results, provider, intentos,
			"La síntesis del modelo no pasó la verificación ("+bad+"), así que te dejé el análisis local de las fuentes, citado y filtrado, sin inventar.", false)
		rep.Route, rep.Input, rep.Output = route, inTok, outTok
		return rep
	}
	// Citations by default, Perplexity-style: numbered markers in
	// the text plus a Fuentes list with title+URL, always appended
	// deterministically (never trusted to the model).
	answer += "\n\nFuentes:\n" + numberedSources(results) + registroRutaModelo(intentos, true)
	return Reply{Text: answer, Route: route, Input: inTok, Output: outTok}
}

func numberedSources(results []web.Result) string {
	var lines []string
	for i, r := range results {
		if i >= 3 {
			break
		}
		title := strings.TrimSpace(r.Title)
		if title == "" {
			title = r.URL
		}
		lines = append(lines, fmt.Sprintf("[%d] %s — %s", i+1, title, r.URL))
	}
	return strings.Join(lines, "\n")
}

// synthesisProblem is the deterministic gate between model and user:
// invented citations and denial-of-existence against exact-name
// sources never reach Lucas (the 2026-12-15 identity failure).
func synthesisProblem(answer, query string, results []web.Result) string {
	allowed := map[string]bool{}
	var corpus strings.Builder
	for i, r := range results {
		if i >= 3 {
			break
		}
		allowed[strings.TrimRight(r.URL, ".,)]")] = true
		corpus.WriteString(normLow(r.Title + " " + r.Snippet + " " + r.URL + " "))
	}
	for _, u := range urlInMsgRe.FindAllString(answer, -1) {
		if !allowed[strings.TrimRight(u, ".,)]")] {
			return "citaba un enlace que no estaba en las fuentes"
		}
	}
	// Numbered citations must point at real sources: [9] with only
	// 3 sources is an invented citation.
	n := len(results)
	if n > 3 {
		n = 3
	}
	cited := 0
	for _, m := range regexp.MustCompile(`\[(\d{1,2})\]`).FindAllStringSubmatch(answer, -1) {
		var v int
		fmt.Sscanf(m[1], "%d", &v)
		if v < 1 || v > n {
			return "citaba una fuente numerada que no existe"
		}
		cited++
	}
	if cited == 0 && !strings.Contains(answer, "http") {
		return "no citaba ninguna fuente"
	}
	lowAns := normLow(answer)
	denial := regexp.MustCompile(`no (es|hay|tiene|aparece|se encontro|encontre|existe|consta|figura).{0,40}(figura publica|presencia publica|personaje publico|conocido|registros|informacion|internet)|parece no existir|not a public figure|no public presence|no records found`).MatchString(lowAns)
	if denial {
		words := strings.Fields(normLow(query))
		hits := 0
		for _, w := range words {
			if len(w) > 2 && strings.Contains(corpus.String(), w) {
				hits++
			}
		}
		if hits >= 2 {
			return "negaba presencia pese a fuentes con el nombre buscado"
		}
	}
	return ""
}

// --- Scheduler ---------------------------------------------------------

func (a *Agent) scheduleAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := strings.ToLower(trimmed)
	if a.Schedule == nil {
		return Reply{}, false
	}
	switch low {
	case "crons", "cron", "trabajos programados", "scheduled jobs", "/crons":
		jobs, err := a.Schedule.List()
		if err != nil {
			return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
		}
		if len(jobs) == 0 {
			return Reply{Text: "⏰ Sin trabajos programados. Crea uno: «programa: diario 07:00 :: web: precio del café» " +
				"o «programa: cada 2h :: ¿qué hora es?». Acciones permitidas: mensaje, web:, lee:, status, tarea grande:. Sin shell, nunca.", Route: "schedule"}, true
		}
		var b strings.Builder
		b.WriteString("⏰ Trabajos programados:\n")
		for _, j := range jobs {
			b.WriteString("• " + schedule.Describe(j) + "\n")
		}
		b.WriteString("Cancela con «cancela cron <ID>».")
		return Reply{Text: b.String(), Route: "schedule"}, true
	}
	if id, ok := cutAny(trimmed, "cancela cron ", "cancel cron ", "borra cron "); ok {
		done, err := a.Schedule.Remove(id)
		if err != nil {
			return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
		}
		if !done {
			return Reply{Text: "⏰ No existe el trabajo " + id + ". Mira «crons».", Route: "schedule"}, true
		}
		return Reply{Text: "⏰ Cancelado " + strings.ToUpper(id) + ".", Route: "schedule"}, true
	}
	if rest, ok := cutAny(trimmed, "programa:", "programar:", "schedule:"); ok {
		specWords, payload, found := strings.Cut(rest, "::")
		if !found {
			return Reply{Text: "⏰ Formato: «programa: diario 07:00 :: web: precio del café» o «programa: cada 2h :: ¿qué hora es?» " +
				"o «programa: cron 0 7 * * 1-5 :: status».", Route: "schedule"}, true
		}
		if rep, ok := a.rechazoProgramarAprendizaje(payload); ok {
			return rep, true
		}
		action, actPayload := classifyAction(strings.TrimSpace(payload))
		job, err := a.Schedule.Add(strings.TrimSpace(specWords), action, actPayload, time.Now())
		if err != nil {
			return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
		}
		return Reply{Text: "⏰ Programado 🐶\n" + schedule.Describe(job) +
			"\nCorre con el mismo presupuesto de tokens y queda en el log; sin shell y sin ráfagas tras apagones.", Route: "schedule"}, true
	}
	return Reply{}, false
}

// classifyAction maps chat payloads to the scheduler allowlist.
func classifyAction(payload string) (action, rest string) {
	low := strings.ToLower(payload)
	switch {
	case low == "heartbeat" || low == "latido":
		return schedule.ActionHeartbeat, ""
	case low == "status" || low == "/status" || low == "estado":
		return schedule.ActionStatus, ""
	// Aprendizaje NO se clasifica aquí: una frase cerrada del
	// dueño programada a mano saltaría la compuerta de solo-dueño
	// al sonar. Cae a ActionMessage y ValidatePayload la rechaza;
	// la vía programada legítima es «activa aprendizaje».
	case strings.HasPrefix(low, "web:"):
		return schedule.ActionWeb, strings.TrimSpace(payload[4:])
	case strings.HasPrefix(low, "lee:") || strings.HasPrefix(low, "fetch:"):
		return schedule.ActionFetch, strings.TrimSpace(payload[strings.Index(payload, ":")+1:])
	case strings.HasPrefix(low, "tarea grande:") || strings.HasPrefix(low, "encargo:"):
		return schedule.ActionDelegate, strings.TrimSpace(payload[strings.Index(payload, ":")+1:])
	case strings.HasPrefix(low, "busca ") || strings.HasPrefix(low, "buscar ") ||
		strings.HasPrefix(low, "investiga ") || strings.HasPrefix(low, "consulta "):
		// Natural payload ("buscar el precio del café") runs as a
		// direct web search at fire time, 0 model tokens.
		q := strings.TrimSpace(payload[strings.Index(payload, " ")+1:])
		q = strings.TrimPrefix(q, "el ")
		return schedule.ActionWeb, q
	case strings.HasPrefix(low, "lee ") || strings.HasPrefix(low, "abre "):
		if u := tools.TrimURLPunctuation(urlInMsgRe.FindString(payload)); u != "" {
			return schedule.ActionFetch, u
		}
		return schedule.ActionMessage, payload
	case strings.Contains(low, "gemini") && (strings.Contains(low, "encarg") || strings.Contains(low, "tarea")):
		return schedule.ActionDelegate, payload
	default:
		return schedule.ActionMessage, payload
	}
}

var runMu sync.Mutex

// RunDue executes due jobs once (daemon calls this every minute).
// One run at a time; each job goes through the normal Answer path so
// budget, ledger and allowlists apply exactly as in chat.
func (a *Agent) RunDue(ctx context.Context, now time.Time) []string {
	if a.Schedule == nil || !runMu.TryLock() {
		return nil
	}
	defer runMu.Unlock()
	var out []string
	// Clon por misión también en el programador (M-450): el
	// agente base lo comparten los canales en el daemon y un
	// trabajo programado sobre el base cruzaba su contexto de
	// turno con el chat que estuviera respondiendo a la vez.
	if line := a.CloneForParallelChat().PeriodicUpdateCheck(ctx); line != "" {
		out = append(out, line)
	}
	// Reclamo atómico con lease (Frente C, P1): dos procesos
	// Chase con el mismo schedule.json ya no ejecutan el mismo
	// job duplicado; el lease se renueva mientras corre y vence
	// solo si el dueño muere. Cambio mínimo en zona del Frente A,
	// declarado en el acta para reconciliar.
	due, err := a.Schedule.ClaimDue(now, 30*time.Minute)
	if err != nil {
		return []string{"schedule: " + err.Error()}
	}
	for _, job := range due {
		var msg string
		switch job.Action {
		case schedule.ActionWeb:
			msg = "web: " + job.Payload
		case schedule.ActionFetch:
			msg = "lee: " + job.Payload
		case schedule.ActionStatus:
			msg = "/status"
		case schedule.ActionHeartbeat:
			msg = "heartbeat"
		case schedule.ActionDelegate:
			msg = "tarea grande: " + job.Payload
		default:
			msg = job.Payload
		}
		stopRenew := make(chan struct{})
		go func(id, token string) {
			t := time.NewTicker(10 * time.Minute)
			defer t.Stop()
			for {
				select {
				case <-stopRenew:
					return
				case <-t.C:
					_, _ = a.Schedule.RenewLease(id, token, time.Now().Add(30*time.Minute))
				}
			}
		}(job.ID, job.LeaseToken)
		var rep Reply
		var err error
		// Un clon nuevo por trabajo, igual que el texto de la
		// filita: contexto de turno, confirmaciones y adjuntos
		// del trabajo programado nunca son los de un chat.
		cl := a.CloneForParallelChat()
		cl.wireRouterInfo()
		if job.Action == schedule.ActionAprendizaje {
			// Vía programada distinguida: comprueba cfg.Activo
			// (pausado no busca ni quema consultas) y ninguna
			// frase de chat puede falsificarla.
			rep = cl.aprendizajeProgramado(ctx, job.Payload, now)
		} else {
			rep, err = cl.AnswerContext(ctx, msg, false)
		}
		close(stopRenew)
		note := rep.Text
		if err != nil {
			note = "error: " + err.Error()
			rep.Route = "schedule-error"
		}
		_, _ = a.Schedule.MarkRunClaimed(job.ID, job.LeaseToken, now, rep.Route, rep.Input, rep.Output, note)
		// Last fired reminder stays "active" per chat so the owner can
		// answer "en media hora" / "listo" at 0 tokens (round 2).
		_ = cl.activeStore().SetActive(remind.Reminder{ID: job.ID, ChatID: "cli",
			Text: job.Payload, When: now, JobID: job.ID})
		out = append(out, fmt.Sprintf("[%s %s] %s", job.ID, rep.Route, note))
	}
	return out
}

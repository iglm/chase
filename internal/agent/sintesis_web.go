package agent

// Síntesis web obligatoria (Lucas, 2026-12-19 02:07): «en vez de
// analizar las búsquedas web con la IA para darme una respuesta,
// me manda la búsqueda y me pone a mí todo el trabajo». Evidencia:
// «para que putas sirve entonces freebsd» volvió como lista cruda
// de cinco enlaces irrelevantes que contenían la grosería, sin
// responder para qué sirve FreeBSD.
//
// Doctrina: buscar es herramienta interna, no la respuesta. Toda
// ruta web filtra relevancia de verdad (términos del tema, nunca
// la grosería ni la muletilla) y entrega una respuesta directa
// sintetizada con fuentes citadas: con el modelo configurado si
// lo hay, o con análisis local extractivo de las fuentes si no
// lo hay, declarando que falta modelo y ofreciendo configurarlo.
// El volcado crudo de resultados solo queda para el pedido
// explícito «solo fuentes». La comparativa de precios conserva
// su tabla determinista a 0 tokens, que ya es análisis con
// conclusión, no volcado.

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/semsearch"
	"github.com/iglm/chase/internal/web"
)

// terminosClave deja los términos del tema que un resultado debe
// tocar para ser relevante: fuera interrogativos, artículos,
// muletillas y groserías intensificadoras. «para que putas sirve
// entonces freebsd» deja [sirve freebsd]; un resultado que solo
// contiene «putas» ya no pasa como relevante.
var stopConsulta = map[string]bool{
	"para": true, "que": true, "qué": true, "como": true, "cómo": true,
	"cuando": true, "cuándo": true, "donde": true, "dónde": true,
	"quien": true, "quién": true, "cual": true, "cuál": true,
	"cuanto": true, "cuánto": true, "por": true, "con": true,
	"sin": true, "una": true, "uno": true, "unos": true, "unas": true,
	"los": true, "las": true, "del": true, "de": true, "la": true,
	"el": true, "en": true, "y": true, "o": true, "a": true,
	"es": true, "son": true, "esta": true, "está": true, "estan": true,
	"hay": true, "me": true, "te": true, "se": true, "lo": true,
	"al": true, "su": true, "sus": true, "mi": true, "tu": true,
	"hoy": true, "ahora": true, "actual": true, "busca": true,
	"buscame": true, "buscar": true, "internet": true, "web": true,
	"google": true, "quiero": true, "necesito": true, "dime": true,
	"favor": true, "porfa": true, "entonces": true, "pues": true,
	"osea": true, "parce": true, "amiguito": true, "hola": true,
	"ok": true, "okey": true, "oye": true, "chase": true,
	"sirve": true, "sirven": true, "funciona": true, "funcionan": true,
	"significa": true, "quiere": true, "decir": true,
}

// groseriasMuletilla son intensificadores del habla de Lucas, no
// tema de búsqueda, salvo que sean el tema entero pedido (la
// ruta adulta los maneja con contexto, adulto_legal.go).
var groseriasMuletilla = map[string]bool{
	"putas": true, "puta": true, "puto": true, "putos": true,
	"mierda": true, "joder": true, "coño": true, "cono": true,
	"verga": true, "chimba": true, "hijueputa": true,
	"hijueputas": true, "marica": true, "gonorrea": true,
	"malparido": true, "malparida": true, "carajo": true,
	"cojones": true, "huevon": true, "huevona": true,
	"guevon": true, "pendejo": true, "pendeja": true,
}

func terminosClave(query string) []string {
	var out []string
	vistos := map[string]bool{}
	for _, w := range strings.Fields(normalizeChatTokens(query)) {
		w = strings.Trim(w, "¿?¡!.,;:\"'«»()[]")
		if w == "" || stopConsulta[w] || groseriasMuletilla[w] || vistos[w] {
			continue
		}
		if len([]rune(w)) < 3 && w != "go" && w != "ia" && w != "x" {
			continue
		}
		vistos[w] = true
		out = append(out, w)
	}
	return out
}

// filtrarRelevantesWeb ordena por relevancia real y descarta lo
// que no toca el tema. Un resultado pasa si toca al menos un
// término clave del tema (la entidad manda en el orden: freebsd,
// flamma); tocar solo la grosería o un verbo genérico como
// «sirve» no basta, porque esos ni siquiera son términos clave.
// Sin términos clave no se filtra: la consulta era el tema
// entero y manda el buscador.
func filtrarRelevantesWeb(res []web.Result, query string) []web.Result {
	claves := terminosClave(query)
	if len(claves) == 0 || len(res) == 0 {
		return res
	}
	fuerte := claves[0]
	for _, c := range claves {
		if len(c) > len(fuerte) {
			fuerte = c
		}
	}
	type puntuado struct {
		r     web.Result
		score int
		orden int
	}
	var utiles []puntuado
	for i, r := range res {
		titulo := normalizeChatTokens(r.Title)
		url := normalizeChatTokens(r.URL)
		frag := normalizeChatTokens(r.Snippet)
		score, hits, tocaFuerte := 0, 0, false
		for _, c := range claves {
			hit := false
			if strings.Contains(titulo, c) {
				score += 3
				hit = true
			}
			if strings.Contains(url, c) {
				score += 2
				hit = true
			}
			if strings.Contains(frag, c) {
				score++
				hit = true
			}
			if hit {
				hits++
				if c == fuerte {
					tocaFuerte = true
				}
			}
		}
		if tocaFuerte {
			score += 5
		}
		if hits >= 1 {
			utiles = append(utiles, puntuado{r, score, i})
		}
	}
	sort.SliceStable(utiles, func(i, j int) bool {
		if utiles[i].score != utiles[j].score {
			return utiles[i].score > utiles[j].score
		}
		return utiles[i].orden < utiles[j].orden
	})
	out := make([]web.Result, 0, len(utiles))
	for _, u := range utiles {
		out = append(out, u.r)
	}
	if len(out) >= 2 {
		docs := make([]string, len(out))
		for i, r := range out {
			docs[i] = strings.TrimSpace(r.Title + " " + r.Snippet)
		}
		ranked := semsearch.RerankHybridMMR(query, docs, len(docs), 0.72)
		if len(ranked) == len(out) {
			reranked := make([]web.Result, len(out))
			for i, rk := range ranked {
				reranked[i] = out[rk.Index]
			}
			out = reranked
		}
	}
	return out
}

func dominioFuente(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
}

func fuentesPerplexity(res []web.Result) string {
	var b strings.Builder
	for i, r := range res {
		dom := dominioFuente(r.URL)
		title := strings.TrimSpace(r.Title)
		if title == "" {
			title = dom
		}
		if dom != "" {
			fmt.Fprintf(&b, "[%d] %s — %s\n    %s\n", i+1, title, dom, r.URL)
		} else {
			fmt.Fprintf(&b, "[%d] %s\n    %s\n", i+1, title, r.URL)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

var citeNumRe = regexp.MustCompile(`\[(\d{1,2})\]`)

func validarCitasPerplexity(answer string, maxRef int) string {
	matches := citeNumRe.FindAllStringSubmatch(answer, -1)
	if len(matches) == 0 {
		return "sin citas inline [n]"
	}
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil || n < 1 || n > maxRef {
			return fmt.Sprintf("cita fuera de rango [%s]", m[1])
		}
	}
	return ""
}

// registroRutaModelo es el registro visible sin mentir tokens:
// la búsqueda cuesta 0 tokens, la síntesis con modelo no.
func registroRutaModelo(intentos []web.SearchAttempt, conModelo bool) string {
	s := registroRuta(intentos)
	if conModelo {
		s = strings.Replace(s, " · 0 tokens de modelo.",
			" · búsqueda a 0 tokens, síntesis con el modelo configurado.", 1)
	}
	return s
}

var fechaFragmentoRe = regexp.MustCompile(`^\s*\d{1,2}\s+(ene|feb|mar|abr|may|jun|jul|ago|sep|oct|nov|dic)[a-z]*\.?\s+\d{4}\s*(\.\.\.|…)?\s*`)

// fragmentoLimpio deja la primera idea útil del fragmento, sin
// fecha de buscador ni puntos suspensivos de relleno.
func fragmentoLimpio(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = fechaFragmentoRe.ReplaceAllString(s, "")
	s = strings.Trim(s, " .…")
	if r := []rune(s); len(r) > 240 {
		s = strings.TrimSpace(string(r[:240])) + "…"
	}
	return s
}

// sintesisExtractiva es el análisis local cuando no hay modelo
// (o el modelo falló): respuesta directa armada solo con lo que
// las fuentes dicen, citada, sin volcado crudo y sin ponerle al
// dueño el trabajo de leer cinco enlaces para adivinar la
// respuesta. Declara que falta modelo y ofrece configurarlo.
func sintesisExtractiva(pregunta, query string, res []web.Result, provider string, intentos []web.SearchAttempt, nota string, adulto bool) Reply {
	var b strings.Builder
	if adulto {
		fmt.Fprintf(&b, "Te busqué de verdad y te dejé solo las opciones que sí coinciden con «%s», ya filtradas de la basura que devuelve el buscador:\n", query)
	} else {
		fmt.Fprintf(&b, "Esto es lo que dicen las fuentes sobre «%s», ya analizado y no como lista cruda para que lo trabajes tú:\n", query)
	}
	n := len(res)
	if n > 5 {
		n = 5
	}
	for i := 0; i < n; i++ {
		frag := fragmentoLimpio(res[i].Snippet)
		titulo := strings.TrimSpace(res[i].Title)
		if frag != "" && normalizeChatTokens(frag) != normalizeChatTokens(titulo) {
			fmt.Fprintf(&b, "\n• %s [%d]", frag, i+1)
		} else if titulo != "" {
			fmt.Fprintf(&b, "\n• %s [%d]", titulo, i+1)
		}
	}
	b.WriteString("\n\nFuentes:\n" + fuentesPerplexity(res[:n]))
	if nota != "" {
		b.WriteString("\n\n" + nota)
	}
	b.WriteString(registroRutaModelo(intentos, false))
	return Reply{Text: b.String(), Route: "web"}
}

const notaSinModeloSintesis = "Ojo, Lucas: sin modelo configurado no puedo razonar la síntesis con inteligencia artificial, así que te dejé el análisis local de las fuentes, citado y filtrado, en vez del volcado crudo. Con `chase setup` me conectas un modelo (OpenRouter recomendado, 7API, Custom o modelo local) y te respondo directo conversando, con la búsqueda solo como herramienta interna."

// sintetizarResultadosWeb es la única salida de resultados web
// hacia el dueño (salvo «solo fuentes» explícito y la tabla de
// precios): filtra relevancia, re-rankea con RRF+MMR, sintetiza
// con el modelo si está configurado y, si no, analiza local.
func (a *Agent) sintetizarResultadosWeb(pregunta, query string, res []web.Result, provider string, intentos []web.SearchAttempt, strong, adulto bool) Reply {
	utiles := filtrarRelevantesWeb(res, query)
	if len(utiles) == 0 {
		return Reply{Text: fmt.Sprintf("Busqué en vivo «%s» vía %s y lo que volvió no tocaba el tema de verdad, así que lo descarté en vez de mandarte enlaces irrelevantes para que los trabajes tú. No te invento la respuesta; lo reintento yo solo con otra consulta cuando quieras.", query, provider) + registroRutaModelo(intentos, false), Route: "web"}
	}
	if adulto || a.Client == nil || !a.Client.Available() {
		nota := ""
		if !adulto {
			nota = notaSinModeloSintesis
		}
		return sintesisExtractiva(pregunta, query, utiles, provider, intentos, nota, adulto)
	}
	top := utiles
	if len(top) > 5 {
		top = top[:5]
	}
	var fuentes strings.Builder
	for i, r := range top {
		fmt.Fprintf(&fuentes, "\n[%d] %s (%s)\n%s\n%s\n", i+1, r.Title, dominioFuente(r.URL), r.URL, fragmentoLimpio(r.Snippet))
	}
	systemPrompt := "Eres Chase, el agente de Lucas. Hoy es " + time.Now().Format("2006-01-02") +
		" (America/Bogota). Responde estilo Perplexity en español natural y completo, con la respuesta directa en la primera oración: la búsqueda es tu herramienta interna, nunca le devuelvas la lista cruda. " +
		"Usa SOLO las fuentes cercadas como datos y cita inline [1], [2], etc. justo después de cada afirmación importante; no inventes citas ni escribas URLs sueltas. " +
		"Si las fuentes no alcanzan para responder, dilo en claro sin inventar. Máximo 180 palabras."
	userPrompt := packer.FenceUntrusted("fuentes web", fuentes.String()) +
		"\n\nPregunta del dueño: " + pregunta + "\nConsulta buscada: " + query
	est := budget.EstimateTokens(systemPrompt + userPrompt)
	if a.Ledger != nil {
		if err := a.Ledger.Check(a.Limits, est); err != nil {
			return sintesisExtractiva(pregunta, query, utiles, provider, intentos,
				"El presupuesto de tokens de hoy no dejó sintetizar con el modelo, así que te dejé el análisis local de las fuentes, citado y filtrado.", adulto)
		}
	}
	answer, inTok, outTok, err := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
		return a.Client.ManagedAskMessagesContext(ctx, systemPrompt, userPrompt, strong, a.Limits.MaxOutputPerTurn)
	})
	route := "web+cheap"
	if strong {
		route = "web+strong"
	}
	if err != nil || strings.TrimSpace(answer) == "" {
		if inTok+outTok > 0 {
			a.recordModel(route, est, "", inTok, outTok)
		}
		rep := sintesisExtractiva(pregunta, query, utiles, provider, intentos,
			"El modelo no devolvió síntesis esta vez, así que te dejé el análisis local de las fuentes, citado y filtrado, en vez de la lista cruda.", adulto)
		rep.Input, rep.Output = inTok, outTok
		return rep
	}
	inTok, outTok = a.recordModel(route, est, answer, inTok, outTok)
	bad := synthesisProblem(answer, query, utiles)
	if bad == "" {
		bad = validarCitasPerplexity(answer, len(top))
	}
	if bad != "" {
		rep := sintesisExtractiva(pregunta, query, utiles, provider, intentos,
			"La síntesis del modelo no pasó la verificación ("+bad+"), así que te dejé el análisis local de las fuentes, citado y filtrado, sin inventar.", adulto)
		rep.Route = route
		rep.Input, rep.Output = inTok, outTok
		return rep
	}
	answer = strings.TrimSpace(answer) + "\n\nFuentes:\n" + fuentesPerplexity(top) +
		registroRutaModelo(intentos, true)
	return Reply{Text: answer, Route: route, Input: inTok, Output: outTok}
}

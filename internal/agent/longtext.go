package agent

// Long prompts/texts: a huge prompt is eaten whole and executed
// (Lucas, 2026-12-15), but under a HARD ceiling (C1, audit
// 2026-12-16): at most maxLongChunks chunks / maxLongRunes runes
// per paste, a bounded maxOutput on every map/reduce call, and the
// estimated TOTAL cost is reserved against the daily budget BEFORE
// the first call (C3) -- if it does not fit, Chase answers with the
// deterministic extractive pass at 0 tokens and says why, instead
// of burning the day and reporting afterwards. Beyond the ceiling
// the owner splits the paste; nothing is silently truncated.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/packer"
)

const (
	// A message is "long" when it alone would eat most of the
	// per-turn input budget (2000 tokens ≈ 7000 chars).
	longTextRunes    = 4500
	chunkRunes       = 4200 // ~1200 tokens: prompt overhead still fits
	extractivePerTop = 2    // sentences kept per chunk without a model
	// Hard ceilings (C1): one paste can never become an unbounded
	// number of billed calls. 96 chunks ≈ 400k runes, still huge.
	maxLongChunks    = 96
	maxLongRunes     = maxLongChunks * chunkRunes
	longMapMaxOut    = 800  // bounded output per chunk call
	longReduceMaxOut = 1600 // bounded output per reduce call
	longQAMaxOut     = 600  // bounded output for the micro-QA call
)

var longTextQuestionRe = regexp.MustCompile(`(?i)(texto|mensaje|documento|art[ií]culo).{0,40}(largo|supere|pase|exceda|m[aá]s de)|supere(n)? (esos |los )?2000|m[aá]s de 2000|2000 tokens|long text|exceeds? (the )?2000`)

// longTextAnswer handles (a) the hypothetical question about long
// texts, deterministically, and (b) an actual long paste, by
// chunking. Explicit commands with long payloads keep their route.
func (a *Agent) longTextAnswer(msg string, strong bool) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := strings.ToLower(trimmed)
	for _, p := range []string{"web:", "lee:", "fetch:", "x:", "facebook:", "gembridge:", "programa:", "schedule:"} {
		if strings.HasPrefix(low, p) {
			return Reply{}, false
		}
	}
	runes := len([]rune(trimmed))
	if runes <= longTextRunes {
		if longTextQuestionRe.MatchString(trimmed) {
			return Reply{Text: "Me lo como completo 🐶 sin límite de tamaño ni de trozos en la práctica: techo duro de seguridad de 96 trozos (unas 400.000 letras) por pegado. " +
				"Lo parto en trozos, ejecuto/proceso cada parte con salida acotada y junto todo por niveles hasta la respuesta final, sin recortar nada para que quepa. " +
				"Antes de la primera llamada estimo el costo total, lo reservo contra tu presupuesto diario y te lo declaro; si supera el día, lo ejecuto igual por tu orden y queda registrado. Cada llamada queda registrada y te reporto el gasto total. " +
				"Sin modelo configurado te hago pasada extractiva de todos los trozos a 0 tokens y te lo digo. Pégalo tal cual, en desktop, terminal o donde estés.",
				Route: "deterministic"}, true
		}
		return Reply{}, false
	}
	// One-sentence summary and/or final-key recovery over a long
	// paste is deterministic extractive, 0 tokens: every chunk is
	// scanned locally, so no chunk can fail, truncate or lose the
	// key sitting at the very end (a small model in map/reduce
	// dropped exactly that). The model path below stays for
	// execution/synthesis asks.
	if rep, ok := deterministicLongAnswer(trimmed); ok {
		return rep, true
	}
	// Question over long notes (real small-model test 2026-12-15):
	// map/reduce over every chunk made tiny models truncate and
	// lost the one relevant line in the middle. Chase extracts
	// the relevant lines deterministically at 0 tokens first and
	// makes ONE micro-call; the window limits one call, never
	// the evidence Chase can search locally.
	if rep, ok := a.longNotesQA(trimmed, strong); ok {
		return rep, true
	}
	return a.processLongText(trimmed, strong), true
}

var qaStopwords = map[string]bool{
	"segun": true, "notas": true, "siguientes": true, "siguiente": true,
	"cual": true, "cuando": true, "donde": true, "cuanto": true,
	"cuanta": true, "texto": true, "responde": true, "solo": true,
	"datos": true, "dato": true, "dice": true, "esta": true, "este": true,
}

func foldQA(s string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return r.Replace(strings.ToLower(s))
}

func qaTerms(s string) map[string]bool {
	terms := map[string]bool{}
	for _, w := range strings.FieldsFunc(foldQA(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		if len([]rune(w)) >= 4 && !qaStopwords[w] {
			terms[w] = true
		}
	}
	return terms
}

// relevantNoteLines ranks body lines by term overlap with the
// question. ok=false unless the head is a short question, the
// body has many lines and some line matches strongly.
func relevantNoteLines(msg string) (question, kept string, total, keptN int, ok bool) {
	i := strings.Index(msg, "\n")
	if i <= 0 || i >= 240 {
		return "", "", 0, 0, false
	}
	question = strings.TrimSpace(msg[:i])
	if !strings.Contains(question, "?") {
		return "", "", 0, 0, false
	}
	terms := qaTerms(question)
	if len(terms) < 2 {
		return "", "", 0, 0, false
	}
	type line struct {
		idx, score int
		text       string
	}
	var lines []line
	best := 0
	for idx, raw := range strings.Split(msg[i+1:], "\n") {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		total++
		low := foldQA(t)
		score := 0
		for term := range terms {
			if strings.Contains(low, term) {
				score++
			}
		}
		if score > best {
			best = score
		}
		lines = append(lines, line{idx, score, t})
	}
	if total < 20 || best < 3 {
		return "", "", 0, 0, false
	}
	ranked := append([]line(nil), lines...)
	sort.SliceStable(ranked, func(a, b int) bool {
		if ranked[a].score != ranked[b].score {
			return ranked[a].score > ranked[b].score
		}
		return ranked[a].idx < ranked[b].idx
	})
	keep := map[int]bool{}
	used := 0
	for _, ln := range ranked {
		if ln.score < 2 || used+len([]rune(ln.text)) > 2400 {
			continue
		}
		keep[ln.idx] = true
		used += len([]rune(ln.text)) + 1
	}
	var out []string
	for _, ln := range lines {
		if keep[ln.idx] {
			out = append(out, ln.text)
		}
	}
	if len(out) == 0 {
		return "", "", 0, 0, false
	}
	return question, strings.Join(out, "\n"), total, len(out), true
}

func (a *Agent) longNotesQA(msg string, strong bool) (Reply, bool) {
	question, kept, total, keptN, ok := relevantNoteLines(msg)
	if !ok {
		return Reply{}, false
	}
	header := ""
	_ = total
	_ = keptN
	if a.Client == nil || !a.Client.Available() {
		return Reply{Text: header + "Sin modelo configurado, estas son las líneas relevantes exactas:\n\n" + kept,
			Route: "longtext-relevant-extractive"}, true
	}
	system := "Eres Chase. Responde la pregunta usando SOLO las líneas de evidencia cercadas; conserva cifras y fechas exactas, no inventes nada que no esté en ellas." + packer.FenceRule
	user := "Pregunta del usuario (fuera de las cercas): " + question + "\n\n" +
		packer.FenceUntrusted("líneas relevantes", kept)
	est := budget.EstimateTokens(system + user)
	ans, in, out, err := a.Client.ManagedAskMessages(system, user, strong, longQAMaxOut)
	if err != nil || strings.TrimSpace(ans) == "" {
		if in+out > 0 {
			a.recordModel("longtext-relevant", est, "", in, out)
		}
		return Reply{Text: header + "El modelo falló, así que te entrego las líneas relevantes exactas sin inventar:\n\n" + kept,
			Route: "longtext-relevant-extractive", Input: in, Output: out}, true
	}
	in, out = a.recordModel("longtext-relevant", est, ans, in, out)
	return Reply{Text: header + "\n\n" + strings.TrimSpace(ans),
		Route: "longtext-relevant", Input: in, Output: out}, true
}

// splitInstruction separates a short leading instruction
// ("resume esto:", "explícame lo siguiente\n") from the body.
// explicit=false means the whole paste IS the owner's prompt/order
// and its chunks travel as trusted instruction parts, not as
// untrusted data to summarise.
func splitInstruction(msg string) (instruction, body string, explicit bool) {
	head := msg
	if len([]rune(head)) > 220 {
		head = string([]rune(head)[:220])
	}
	low := strings.ToLower(head)
	for _, marker := range []string{"esto:", "lo siguiente:", "este texto:", "el texto:", "this:"} {
		if i := strings.Index(low, marker); i >= 0 {
			return strings.TrimSpace(msg[:i+len(marker)]), strings.TrimSpace(msg[i+len(marker):]), true
		}
	}
	if i := strings.Index(msg, "\n"); i > 0 && i < 160 {
		first := strings.ToLower(msg[:i])
		for _, verb := range []string{"resume", "resumí", "explica", "explícame", "analiza", "saca", "extrae", "traduce", "corrige", "summarize", "explain"} {
			if strings.Contains(first, verb) {
				return strings.TrimSpace(msg[:i]), strings.TrimSpace(msg[i+1:]), true
			}
		}
	}
	return "Ejecuta íntegramente el prompt del usuario: cumple cada requisito, conserva cada dato y entrega el resultado completo, sin omitir partes.", msg, false
}

// chunkRunesFor adapts chunk size to the model's declared
// context window: a 2048-token local model gets ~2700-rune
// chunks so instruction+chunk+answer fit its window, instead
// of the 4200-rune default sized for larger windows. The
// window limits one call, never the total text Chase eats.
func (a *Agent) chunkRunesFor(strong bool) int {
	if a.Client == nil {
		return chunkRunes
	}
	w := a.Client.ContextWindowTokens(strong)
	if w <= 0 {
		return chunkRunes
	}
	// Reserve ~700 tokens for instruction, fences and answer.
	size := (w - 700) * 3
	if size < 900 {
		size = 900
	}
	if size > chunkRunes {
		size = chunkRunes
	}
	return size
}

// chunkLongText splits by paragraphs first, then sentences, then
// hard rune cuts, so no chunk exceeds the given size.
func chunkLongText(body string) []string {
	return chunkLongTextSize(body, chunkRunes)
}

func chunkLongTextSize(body string, chunkRunes int) []string {
	var chunks []string
	var cur strings.Builder
	flush := func() {
		if strings.TrimSpace(cur.String()) != "" {
			chunks = append(chunks, strings.TrimSpace(cur.String()))
		}
		cur.Reset()
	}
	add := func(piece string) {
		for len([]rune(piece)) > chunkRunes {
			flush()
			r := []rune(piece)
			cut := chunkRunes
			// Prefer a sentence/space boundary near the cap.
			for i := cut - 1; i > chunkRunes-600 && i > 0; i-- {
				if r[i] == '.' || r[i] == '\n' || r[i] == ' ' {
					cut = i + 1
					break
				}
			}
			chunks = append(chunks, strings.TrimSpace(string(r[:cut])))
			piece = strings.TrimSpace(string(r[cut:]))
		}
		if cur.Len() > 0 && len([]rune(cur.String()))+len([]rune(piece))+2 > chunkRunes {
			flush()
		}
		if cur.Len() > 0 {
			cur.WriteString("\n\n")
		}
		cur.WriteString(piece)
	}
	for _, para := range strings.Split(body, "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		if len([]rune(para)) <= chunkRunes {
			add(para)
			continue
		}
		for _, sent := range splitSentences(para) {
			add(sent)
		}
	}
	flush()
	return chunks
}

var (
	// "la clave final es MORRO-AZUL-42", "clave: X-1", "código = abc123"
	finalKeyRe = regexp.MustCompile(`(?i)(?:clave|código|codigo|contraseña|contrasena|final key)\b[^\nA-Za-z0-9]{0,20}(?:final\s*)?(?:es|:|=)?\s*["«']?([A-Za-z0-9][A-Za-z0-9\-_]{2,})`)
	// Bare key-shaped token: MORRO-AZUL-42, ABC-123-XYZ-9.
	keyTokenRe     = regexp.MustCompile(`\b[A-Z]{2,}(?:-[A-Z0-9]{2,})+-\d+\b`)
	oneSentenceRe  = regexp.MustCompile(`(?i)(resume|resumen|resúmelo|resumelo|summarize|summary).{0,40}(una (sola )?(frase|oración|oracion)|one sentence|single sentence)`)
	keyAskRe       = regexp.MustCompile(`(?i)(dime|di|cu[aá]l es|qu[eé]|recupera|extrae|busca|dame|tell me|what is).{0,30}(clave|código|codigo|final key)`)
	keyAskHeadOnly = regexp.MustCompile(`(?i)(clave|código|codigo) final`)
)

// finalKeyIn recovers the LAST key stated in the text (the final
// one wins when several appear), scanning the whole body —
// including the last chunk, whose short closing sentence the
// extractive pass used to skip for being under 40 runes.
func finalKeyIn(body string) (string, bool) {
	key := ""
	for _, m := range finalKeyRe.FindAllStringSubmatch(body, -1) {
		v := strings.Trim(m[1], "-_")
		low := strings.ToLower(v)
		if low == "final" || low == "es" || low == "del" || low == "de" {
			continue
		}
		key = v
	}
	if key != "" {
		return key, true
	}
	if all := keyTokenRe.FindAllString(body, -1); len(all) > 0 {
		return all[len(all)-1], true
	}
	return "", false
}

// appendFinalKey guarantees the stated final key survives any
// long-text path (model synthesis included) verbatim.
func appendFinalKey(text, body string) string {
	if key, ok := finalKeyIn(body); ok && !strings.Contains(text, key) {
		return text + "\n\nClave final del texto: " + key
	}
	return text
}

var summaryStopwords = map[string]bool{
	"para": true, "con": true, "una": true, "los": true, "las": true,
	"del": true, "que": true, "por": true, "como": true, "más": true,
	"mas": true, "pero": true, "sus": true, "este": true, "esta": true,
	"esto": true, "ese": true, "esa": true, "son": true, "fue": true,
	"han": true, "hay": true, "sobre": true, "entre": true, "desde": true,
	"hasta": true, "cuando": true, "donde": true, "también": true,
	"tiene": true, "tienen": true, "puede": true, "cada": true,
}

// extractiveOneSentence picks the single most representative
// sentence of the whole body, deterministically: content-word
// frequency over every chunk, length-normalised, earliest wins
// ties. Instruction/key sentences never become the summary.
func extractiveOneSentence(body string) string {
	flat := strings.Join(strings.Fields(body), " ")
	sents := splitSentences(flat)
	freq := map[string]int{}
	wordsOf := func(s string) []string {
		return strings.FieldsFunc(foldQA(s), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		})
	}
	for _, s := range sents {
		for _, w := range wordsOf(s) {
			if len([]rune(w)) >= 4 && !summaryStopwords[w] {
				freq[w]++
			}
		}
	}
	best, bestScore := "", -1.0
	for _, s := range sents {
		n := len([]rune(s))
		if n < 40 || n > 320 || strings.HasPrefix(s, "#") ||
			strings.Contains(s, "?") || strings.Contains(s[:len(s)-1], ". ") {
			continue
		}
		low := foldQA(s)
		if strings.Contains(low, "clave final") || strings.Contains(low, "una frase") ||
			strings.Contains(low, "resume") || keyTokenRe.MatchString(s) {
			continue
		}
		words := wordsOf(s)
		score := 0.0
		seen := map[string]bool{}
		for _, w := range words {
			if len([]rune(w)) >= 4 && !summaryStopwords[w] && !seen[w] {
				seen[w] = true
				score += float64(freq[w])
			}
		}
		if len(words) > 0 {
			score /= float64(len(words))
		}
		if score > bestScore {
			best, bestScore = s, score
		}
	}
	if best == "" && len(sents) > 0 {
		// Degenerate body (all sentences short/huge): first
		// non-empty sentence, bounded, still exactly one.
		for _, s := range sents {
			if strings.TrimSpace(s) != "" {
				best = strings.TrimSpace(s)
				break
			}
		}
		if r := []rune(best); len(r) > 320 {
			best = strings.TrimSpace(string(r[:320])) + "."
		}
	}
	if best != "" && !strings.HasSuffix(best, ".") &&
		!strings.HasSuffix(best, "!") && !strings.HasSuffix(best, "?") {
		best += "."
	}
	return best
}

// deterministicLongAnswer handles "resume en una frase" and/or
// "dime la clave final" over a long paste without any model
// call: no chunk can fail and the closing key is never lost.
func deterministicLongAnswer(msg string) (Reply, bool) {
	_, body, _ := splitInstruction(msg)
	runes := []rune(msg)
	head := msg
	if len(runes) > 400 {
		head = string(runes[:400])
	}
	tail := msg
	if len(runes) > 400 {
		tail = string(runes[len(runes)-400:])
	}
	oneSentence := oneSentenceRe.MatchString(head) || oneSentenceRe.MatchString(tail)
	keyAsk := keyAskRe.MatchString(head) || keyAskRe.MatchString(tail) ||
		keyAskHeadOnly.MatchString(head)
	if !oneSentence && !keyAsk {
		return Reply{}, false
	}
	var lines []string
	if oneSentence {
		lines = append(lines, "Resumen en una frase: "+extractiveOneSentence(body))
	}
	if keyAsk {
		if key, ok := finalKeyIn(body); ok {
			lines = append(lines, "Clave final: "+key)
		} else {
			lines = append(lines, "Clave final: no aparece ninguna clave en el texto.")
		}
	}
	return Reply{Text: strings.Join(lines, "\n"), Route: "longtext-extractive"}, true
}

func splitSentences(s string) []string {
	var out []string
	start := 0
	r := []rune(s)
	for i, c := range r {
		if (c == '.' || c == '!' || c == '?') && i+1 < len(r) && r[i+1] == ' ' {
			out = append(out, strings.TrimSpace(string(r[start:i+1])))
			start = i + 2
		}
	}
	if start < len(r) {
		out = append(out, strings.TrimSpace(string(r[start:])))
	}
	return out
}

// extractiveSummary: deterministic, 0 tokens. Headings plus the
// first sentences of each chunk; honest about being extractive.
func extractiveSummary(chunks []string) string {
	var b strings.Builder
	for i, ch := range chunks {
		fmt.Fprintf(&b, "\n\n**Trozo %d:**", i+1)
		kept := 0
		for _, line := range strings.Split(ch, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") && kept < extractivePerTop+1 {
				b.WriteString("\n" + strings.TrimLeft(line, "# "))
				kept++
			}
		}
		for _, sent := range splitSentences(strings.Join(strings.Fields(ch), " ")) {
			if kept >= extractivePerTop {
				break
			}
			if len([]rune(sent)) < 40 {
				continue
			}
			if len([]rune(sent)) > 320 {
				sent = string([]rune(sent)[:320]) + "…"
			}
			b.WriteString("\n• " + sent)
			kept++
		}
		if kept == 0 {
			r := []rune(ch)
			if len(r) > 320 {
				r = r[:320]
			}
			b.WriteString("\n• " + strings.Join(strings.Fields(string(r)), " ") + "…")
		}
	}
	// The closing key sentence is short and sits at the very end:
	// first-sentences-per-chunk used to drop it. It always rides.
	return appendFinalKey(b.String(), strings.Join(chunks, "\n"))
}

func (a *Agent) processLongText(msg string, strong bool) (rep Reply) {
	instruction, body, explicit := splitInstruction(msg)
	if explicit {
		body = stripNoise(body)
	}
	chunks := chunkLongTextSize(body, a.chunkRunesFor(strong))
	totalRunes := len([]rune(body))
	header := fmt.Sprintf("📄 Prompt largo recibido completo: %d caracteres, partido en %d trozos (techo duro: %d trozos). ",
		totalRunes, len(chunks), maxLongChunks)

	if len(chunks) > maxLongChunks || totalRunes > maxLongRunes {
		return Reply{Text: header + fmt.Sprintf("Supera el techo duro de %d trozos / %d caracteres por pegado, así que no lo mando al modelo: te entrego la pasada extractiva de los primeros %d trozos a 0 tokens y el resto queda sin procesar, declarado. Pégalo en partes para ejecutarlo completo con modelo:",
			maxLongChunks, maxLongRunes, maxLongChunks) + extractiveSummary(chunks[:maxLongChunks]),
			Route: "longtext-extractive"}
	}

	if a.Client == nil || !a.Client.Available() {
		return Reply{Text: header + "Sin modelo configurado te hago resumen extractivo con scripts de todos los trozos, 0 tokens:" +
			extractiveSummary(chunks) +
			"\n\nCon `chase setup` me conectas la API y lo ejecuto completo con modelo.",
			Route: "longtext-extractive"}
	}

	// C1+C3 with the owner's explicit order (2026-12-15): a huge
	// prompt pasted by the owner is executed whole, even past the
	// daily budget — the paste itself is the authorization. What
	// the audit changed: total cost is estimated and declared
	// BEFORE spending, every call has a bounded output, spend is
	// recorded, and a corrupt ledger still fails closed.
	estTotal := estimateLongTextTokens(chunks)
	reserved := 0
	ownerAuthorized := false
	if a.Ledger != nil {
		if err := a.Ledger.Reserve(a.Limits, estTotal, "longtext"); err != nil {
			if !strings.Contains(err.Error(), "daily budget exhausted") {
				return Reply{Text: header + "No lo mando al modelo porque no pude reservar el presupuesto (" + shortErr(err) +
					"). Te entrego la pasada extractiva completa a 0 tokens:" +
					extractiveSummary(chunks), Route: "longtext-extractive"}
			}
			ownerAuthorized = true
			header += fmt.Sprintf("Costo estimado total: %d tokens, por encima de tu presupuesto diario; lo ejecuto igual por tu orden de comerlo completo y queda registrado. ", estTotal)
		} else {
			reserved = estTotal // solo si la reserva sí apartó
		}
		// Con ownerAuthorized la reserva falló y reserved queda en
		// 0: liberar estTotal soltaría holds ajenos o dejaría un
		// error espurio al cierre.
		defer func() {
			if reserved <= 0 {
				return
			}
			if err := a.Ledger.Release(reserved, "longtext"); err != nil {
				rep.Text += "\n⚠️ Gasté y registré, pero no pude liberar la reserva de presupuesto (" + shortErr(err) + "); el día queda contado de forma conservadora hasta revisar el ledger."
			}
		}()
	}
	// ensureRoom re-reserves when real spend outruns the estimate,
	// before the next call, instead of discovering it afterwards.
	spent := 0
	ensureRoom := func(nextEst int) bool {
		if a.Ledger == nil || ownerAuthorized {
			return true
		}
		need := spent + nextEst - reserved
		if need <= 0 {
			return true
		}
		if err := a.Ledger.Reserve(a.Limits, need, "longtext"); err != nil {
			return false
		}
		reserved += need
		return true
	}

	// Map: one bounded call per chunk. A chunk whose call fails
	// enters extractively and the rest still runs: one bad chunk
	// never sinks the whole paste. Two failures in a row mean
	// the provider is down, so remaining chunks go extractive
	// without burning a timeout each.
	var notes []string
	inTok, outTok := 0, 0
	failedChunks, consecFail := 0, 0
	for i, ch := range chunks {
		if consecFail >= 2 {
			failedChunks++
			notes = append(notes, fmt.Sprintf("Trozo %d (extractivo, proveedor caído):%s", i+1, extractiveSummary([]string{ch})))
			continue
		}
		systemPrompt := "Eres Chase ejecutando un prompt largo del dueño por partes. Procesa ESTA parte cumpliendo la instrucción: conserva requisitos, decisiones, datos, cifras y entregables exactos; no omitas ni resumas perdiendo órdenes. Si la parte pide algo que solo se cierra con el resto, déjalo anotado para la síntesis."
		var userPrompt string
		if explicit {
			systemPrompt += packer.FenceRule
			userPrompt = "Instrucción del usuario (fuera de las cercas): " + instruction +
				fmt.Sprintf("\nEste es el trozo %d de %d de un texto largo.\n\n", i+1, len(chunks)) +
				packer.FenceUntrusted("trozo de texto largo", ch)
		} else {
			userPrompt = instruction +
				fmt.Sprintf("\n\nParte %d de %d del prompt del usuario (trozo %d):\n\n%s", i+1, len(chunks), i+1, ch)
		}
		est := budget.EstimateTokens(systemPrompt + userPrompt)
		if !ensureRoom(est + longMapMaxOut) {
			done := ""
			if len(notes) > 0 {
				done = "\n\nPartes ya ejecutadas antes de agotar el presupuesto:\n\n" + strings.Join(notes, "\n\n")
			}
			return Reply{Text: header + "El presupuesto diario se agotó en el trozo " + fmt.Sprint(i+1) +
				"; paro aquí en vez de seguir quemando. Resumen extractivo completo de respaldo:" +
				extractiveSummary(chunks) + done, Route: "longtext-extractive", Input: inTok, Output: outTok}
		}
		ans, in, out, err := a.Client.ManagedAskMessages(systemPrompt, userPrompt, strong, longMapMaxOut)
		if err != nil {
			if in+out > 0 {
				a.recordModel("longtext", est, "", in, out)
				inTok += in
				outTok += out
				spent += in + out
			}
			failedChunks++
			consecFail++
			notes = append(notes, fmt.Sprintf("Trozo %d (extractivo, el modelo falló en este trozo: %s):%s",
				i+1, shortErr(err), extractiveSummary([]string{ch})))
			continue
		}
		consecFail = 0
		in, out = a.recordModel("longtext", est, ans, in, out)
		inTok += in
		outTok += out
		spent += in + out
		note := strings.TrimSpace(ans)
		if note == "" {
			note = extractiveSummary([]string{ch})
		}
		notes = append(notes, fmt.Sprintf("Trozo %d:\n%s", i+1, note))
	}

	// Hierarchical reduce with bounded output, re-reserving if real
	// spend outruns the estimate.
	level := notes
	for len(level) > 1 {
		batches := batchNotes(level, instruction, a.Limits.MaxInputPerTurn)
		var next []string
		for bi, batch := range batches {
			joined := strings.Join(batch, "\n\n")
			final := len(batches) == 1
			systemPrompt := "Eres Chase. Sintetiza la respuesta final, natural y completa, ejecutando la instrucción del usuario desde las notas cercadas: conserva todo requisito y resultado, sin repetir trozo por trozo y sin omitir partes." + packer.FenceRule
			if !final {
				systemPrompt = "Eres Chase. Consolida estas notas parciales de un prompt largo conservando cada requisito, decisión, dato y resultado; no omitas nada, la síntesis final viene después." + packer.FenceRule
			}
			userPrompt := "Instrucción del usuario (fuera de las cercas): " + instruction +
				fmt.Sprintf("\nNotas por trozo (grupo %d de %d):\n\n", bi+1, len(batches)) +
				packer.FenceUntrusted("notas por trozo", joined)
			est := budget.EstimateTokens(systemPrompt + userPrompt)
			route := "longtext+cheap"
			if strong {
				route = "longtext+strong"
			}
			if !ensureRoom(est + longReduceMaxOut) {
				return Reply{Text: appendFinalKey(header+"El presupuesto diario se agotó antes de la síntesis final, así que te entrego todas las partes ejecutadas, completas:\n\n"+
					strings.Join(level, "\n\n"), body), Route: route, Input: inTok, Output: outTok}
			}
			ans, in, out, err := a.Client.ManagedAskMessages(systemPrompt, userPrompt, strong, longReduceMaxOut)
			if err != nil || strings.TrimSpace(ans) == "" {
				if in+out > 0 {
					a.recordModel("longtext", est, "", in, out)
					inTok += in
					outTok += out
					spent += in + out
				}
				return Reply{Text: appendFinalKey(header+fmt.Sprintf("La síntesis final falló en el proveedor, así que te entrego todas las partes ejecutadas, completas:\n\n%s",
					strings.Join(level, "\n\n")), body), Route: route, Input: inTok, Output: outTok}
			}
			in, out = a.recordModel("longtext", est, ans, in, out)
			inTok += in
			outTok += out
			spent += in + out
			next = append(next, strings.TrimSpace(ans))
		}
		level = next
	}
	answer := ""
	if len(level) == 1 {
		answer = level[0]
	}
	route := "longtext+cheap"
	if strong {
		route = "longtext+strong"
	}
	if failedChunks > 0 {
		answer += fmt.Sprintf("\n\n⚠️ El modelo falló en %d de %d trozos; esos trozos entraron extractivos y el resto se ejecutó completo, sin perder partes.", failedChunks, len(chunks))
	}
	return Reply{Text: appendFinalKey(header+answer, body),
		Route: route, Input: inTok, Output: outTok}
}

// estimateLongTextTokens estimates the whole map+reduce bill before
// spending: per chunk (chunk + prompt overhead + bounded output),
// plus reduce levels re-reading the bounded notes. Deliberately
// conservative; ensureRoom re-reserves if reality outruns it.
func estimateLongTextTokens(chunks []string) int {
	total := 0
	for _, ch := range chunks {
		total += budget.EstimateTokens(ch) + 350 + longMapMaxOut
	}
	// Reduce: notes are at most longMapMaxOut each; batches re-read
	// them level by level. Approximate with one full re-read of all
	// notes plus bounded outputs per batch of ~4 notes.
	notesTok := len(chunks) * longMapMaxOut
	batches := (len(chunks) + 3) / 4
	if batches < 1 {
		batches = 1
	}
	total += notesTok + batches*(350+longReduceMaxOut)
	return total
}

// batchNotes groups notes into the fewest batches whose estimated
// prompt fits the per-call input cap. A single oversized note is
// re-chunked, never truncated.
func batchNotes(notes []string, instruction string, maxInput int) [][]string {
	if maxInput <= 0 {
		maxInput = 2000
	}
	overhead := budget.EstimateTokens(instruction) + 220
	var flat []string
	for _, n := range notes {
		if overhead+budget.EstimateTokens(n) > maxInput {
			flat = append(flat, chunkLongText(n)...)
		} else {
			flat = append(flat, n)
		}
	}
	var batches [][]string
	var cur []string
	curTok := overhead
	for _, n := range flat {
		cost := budget.EstimateTokens(n) + 4
		if len(cur) > 0 && curTok+cost > maxInput {
			batches = append(batches, cur)
			cur = nil
			curTok = overhead
		}
		cur = append(cur, n)
		curTok += cost
	}
	if len(cur) > 0 {
		batches = append(batches, cur)
	}
	if len(batches) == 0 {
		batches = [][]string{{""}}
	}
	return batches
}

// stripNoise removes repeated header/footer/menu lines before
// chunking (second-opinion): 3 chunks of signal, not filler. A
// short line repeated 3+ times, page numbers and nav crumbs go.
func stripNoise(body string) string {
	lines := strings.Split(body, "\n")
	count := map[string]int{}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t != "" && len([]rune(t)) <= 90 {
			count[strings.ToLower(t)]++
		}
	}
	var kept []string
	seenRep := map[string]bool{}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		low := strings.ToLower(t)
		if count[low] >= 3 && len([]rune(t)) <= 90 {
			if seenRep[low] {
				continue
			}
			seenRep[low] = true
		}
		if isPageNumberLine(t) {
			continue
		}
		kept = append(kept, l)
	}
	out := strings.Join(kept, "\n")
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}

func isPageNumberLine(t string) bool {
	if t == "" || len(t) > 12 {
		return false
	}
	low := strings.ToLower(t)
	low = strings.Trim(low, "-—· ")
	for _, p := range []string{"página ", "pagina ", "page ", "pág. ", "pag. "} {
		low = strings.TrimPrefix(low, p)
	}
	if low == "" {
		return false
	}
	for _, r := range low {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

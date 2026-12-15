package agent

// Long texts: the 2000-token per-turn cap is a cap per model CALL,
// not a cap on what the user may paste. A long text is split into
// paragraph/sentence chunks that each fit the budget, summarised
// chunk by chunk (map), then synthesised once (reduce). Every call
// is checked against the daily budget and recorded in the ledger.
// When there is no model, or the daily budget cannot cover the
// chunks, Chase falls back to a deterministic extractive summary
// at 0 tokens and says so. Nothing is silently truncated: the
// reply always states chars, chunks and tokens spent.

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/packer"
)

const (
	// A message is "long" when it alone would eat most of the
	// per-turn input budget (2000 tokens ≈ 7000 chars).
	longTextRunes    = 5500
	chunkRunes       = 4200 // ~1200 tokens: prompt overhead still fits
	maxModelChunks   = 10
	chunkOutputCap   = 220
	extractivePerTop = 2 // sentences kept per chunk without a model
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
			return Reply{Text: "No pasa nada malo 🐶: los 2000 tokens son el tope por llamada al modelo, no un límite para lo que me pegues. " +
				"Si me das un texto largo lo parto en trozos que sí caben, resumo cada trozo por separado y luego junto todo en una síntesis. " +
				"Cada llamada va contra el presupuesto diario y queda en el registro, así que nunca quemo saldo en silencio. " +
				"Y si no hay modelo o no alcanza el presupuesto del día, te hago un resumen extractivo con scripts, a 0 tokens, y te lo digo. " +
				"Pégame el texto tal cual, sin comandos: si quieres algo concreto, empieza con «resume esto:», «explícame esto:» o «saca las ideas clave de esto:».",
				Route: "deterministic"}, true
		}
		return Reply{}, false
	}
	return a.processLongText(trimmed, strong), true
}

// splitInstruction separates a short leading instruction
// ("resume esto:", "explícame lo siguiente\n") from the body.
func splitInstruction(msg string) (instruction, body string) {
	head := msg
	if len([]rune(head)) > 220 {
		head = string([]rune(head)[:220])
	}
	low := strings.ToLower(head)
	for _, marker := range []string{"esto:", "lo siguiente:", "este texto:", "el texto:", "this:"} {
		if i := strings.Index(low, marker); i >= 0 {
			return strings.TrimSpace(msg[:i+len(marker)]), strings.TrimSpace(msg[i+len(marker):])
		}
	}
	if i := strings.Index(msg, "\n"); i > 0 && i < 160 {
		first := strings.ToLower(msg[:i])
		for _, verb := range []string{"resume", "resumí", "explica", "explícame", "analiza", "saca", "extrae", "traduce", "corrige", "summarize", "explain"} {
			if strings.Contains(first, verb) {
				return strings.TrimSpace(msg[:i]), strings.TrimSpace(msg[i+1:])
			}
		}
	}
	return "Resume el texto y saca sus ideas clave.", msg
}

// chunkLongText splits by paragraphs first, then sentences, then
// hard rune cuts, so no chunk exceeds chunkRunes.
func chunkLongText(body string) []string {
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
	return b.String()
}

func (a *Agent) processLongText(msg string, strong bool) Reply {
	instruction, body := splitInstruction(msg)
	body = stripNoise(body)
	chunks := chunkLongText(body)
	totalRunes := len([]rune(body))
	header := fmt.Sprintf("📄 Texto largo recibido: %d caracteres, partido en %d trozos que sí caben en el presupuesto por llamada. ",
		totalRunes, len(chunks))

	// No model, too many chunks, or daily budget cannot cover the
	// map calls: extractive summary of ALL chunks, 0 tokens.
	usedToday := 0
	if a.Ledger != nil {
		usedToday, _ = a.Ledger.TodayTotal()
	}
	estPerChunk := budget.EstimateTokens(strings.Repeat("x", chunkRunes)) + chunkOutputCap + 120
	canModel := a.Client != nil && a.Client.Available() &&
		len(chunks) <= maxModelChunks &&
		usedToday+estPerChunk*len(chunks)+600 <= a.Limits.MaxPerDay
	if !canModel {
		reason := "sin modelo configurado"
		if a.Client != nil && a.Client.Available() {
			reason = "el presupuesto diario no cubre resumir cada trozo con el modelo"
			if len(chunks) > maxModelChunks {
				reason = fmt.Sprintf("son más de %d trozos y no quemo el presupuesto de una vez", maxModelChunks)
			}
		}
		return Reply{Text: header + "Te hago resumen extractivo con scripts (" + reason + "), 0 tokens:" +
			extractiveSummary(chunks) +
			"\n\nSi quieres, pégame una parte concreta y la trabajo a fondo, o déjalo como tarea grande para Gemini.",
			Route: "longtext-extractive"}
	}

	// Map: one budgeted call per chunk.
	var notes []string
	inTok, outTok := 0, 0
	for i, ch := range chunks {
		systemPrompt := "Eres Chase. Extrae solo lo esencial del trozo cercado en viñetas cortas; no inventes nada que no esté ahí." + packer.FenceRule
		userPrompt := "Instrucción del usuario (fuera de las cercas): " + instruction +
			fmt.Sprintf("\nEste es el trozo %d de %d de un texto largo.\n\n", i+1, len(chunks)) +
			packer.FenceUntrusted("trozo de texto largo", ch)
		prompt := systemPrompt + userPrompt
		est := budget.EstimateTokens(prompt)
		if err := a.Ledger.Check(a.Limits, est); err != nil {
			return Reply{Text: header + "El presupuesto se agotó a mitad de camino; te dejo el resumen extractivo completo, 0 tokens extra:" +
				extractiveSummary(chunks), Route: "longtext-extractive", Input: inTok, Output: outTok}
		}
		ans, in, out, err := a.Client.AskMessages(systemPrompt, userPrompt, strong, chunkOutputCap)
		if err != nil {
			if in+out > 0 {
				a.recordModel("longtext", est, "", in, out)
				inTok += in
				outTok += out
			}
			return Reply{Text: header + "El modelo falló en el trozo " + fmt.Sprint(i+1) +
				" (" + shortErr(err) + "); te dejo el resumen extractivo completo:" +
				extractiveSummary(chunks), Route: "longtext-extractive", Input: inTok, Output: outTok}
		}
		in, out = a.recordModel("longtext", est, ans, in, out)
		inTok += in
		outTok += out
		note := strings.TrimSpace(ans)
		if note == "" {
			note = extractiveSummary([]string{ch})
		}
		notes = append(notes, fmt.Sprintf("Trozo %d:\n%s", i+1, note))
	}

	// Reduce: one synthesis call over the chunk notes (they are
	// short by construction; trim defensively to fit the cap).
	joined := strings.Join(notes, "\n\n")
	systemPrompt := "Eres Chase. Sintetiza la respuesta final, natural y completa, sin repetir trozo por trozo, desde las notas cercadas." + packer.FenceRule
	userPrompt := "Instrucción del usuario (fuera de las cercas): " + instruction + "\n\n" +
		packer.FenceUntrusted("notas por trozo", joined)
	prompt := systemPrompt + userPrompt
	for budget.EstimateTokens(prompt) > a.Limits.MaxInputPerTurn && len([]rune(joined)) > 1000 {
		joined = string([]rune(joined)[:len([]rune(joined))*3/4])
		userPrompt = "Instrucción del usuario (fuera de las cercas): " + instruction +
			"\nNotas por trozo (recortadas por presupuesto):\n\n" + packer.FenceUntrusted("notas por trozo", joined)
		prompt = systemPrompt + userPrompt
	}
	answer := joined
	if err := a.Ledger.Check(a.Limits, budget.EstimateTokens(prompt)); err == nil {
		if ans, in, out, err := a.Client.AskMessages(systemPrompt, userPrompt, strong, a.Limits.MaxOutputPerTurn); err == nil && strings.TrimSpace(ans) != "" {
			answer = strings.TrimSpace(ans)
			in, out = a.recordModel("longtext", budget.EstimateTokens(prompt), ans, in, out)
			inTok += in
			outTok += out
		} else if in+out > 0 {
			a.recordModel("longtext", budget.EstimateTokens(prompt), "", in, out)
			inTok += in
			outTok += out
		}
	}
	route := "longtext+cheap"
	if strong {
		route = "longtext+strong"
	}
	return Reply{Text: header + fmt.Sprintf("Gasto total: %d tokens de entrada + %d de salida, registrado.\n\n%s", inTok, outTok, answer),
		Route: route, Input: inTok, Output: outTok}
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

package agent

// Cinco capacidades locales cosechadas como ideas tras revisar a
// fondo ripgrep, fd, ast-grep, tokei e hyperfine en sus fuentes
// (Lucas, 2026-12-19): búsqueda rápida de texto, buscador de
// archivos, estadísticas de carpeta, medidor antes/después y
// búsqueda estructural de Go. Todo en Go nativo, dentro de las
// carpetas autorizadas, a 0 tokens y sin binarios externos.
// Buscar en tus archivos jamás sale a la web.

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/fastfind"
)

var (
	ffQuotedRe   = regexp.MustCompile(`["«]([^"»]+)["»]|'([^']+)'`)
	ffRenameRe   = regexp.MustCompile(`(?i)\b(confirmo\s+)?renombrar?\s+(?:la\s+)?funci[oó]n\s+([A-Za-z_][A-Za-z0-9_]*)\s+a\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	ffGoSearchRe = regexp.MustCompile(`(?i)\b(?:busca|encuentra|d[oó]nde\s+se\s+define|qu[eé]\s+funciones\s+llaman\s+a|llamadas\s+a|definici[oó]n\s+de)\s+(?:la\s+)?(?:funci[oó]n\s+|tipo\s+)?([A-Z][A-Za-z0-9_]*|[a-z_][A-Za-z0-9_]*\.[A-Z][A-Za-z0-9_]*)\b`)
	ffSizeRe     = regexp.MustCompile(`(?i)\b(mayores?|m[aá]s\s+grandes?|menores?|m[aá]s\s+peque[nñ]os?)\s+(?:de\s+|que\s+)?(\d+(?:[.,]\d+)?)\s*(kb|mb|gb|bytes?)\b`)
	ffDaysRe     = regexp.MustCompile(`(?i)\b[uú]ltimos\s+(\d+)\s+d[ií]as\b`)
	ffRunsRe     = regexp.MustCompile(`(?i)\b(\d+)\s+veces\b`)
)

func ffQuoted(msg string) string {
	m := ffQuotedRe.FindStringSubmatch(msg)
	if m == nil {
		return ""
	}
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

// ffRoot extracts the folder the person named, or defaults to
// their authorised home. Every path passes hands.Resolve.
func (a *Agent) ffRoot(msg string) (string, error) {
	low := normLow(msg)
	for _, marker := range []string{" en la carpeta ", " en el proyecto ", " en ", " de la carpeta ", " del proyecto "} {
		if idx := strings.LastIndex(low, marker); idx >= 0 {
			rest := strings.TrimSpace(msg[idx+len(marker):])
			rest = strings.Trim(rest, " .?!\"'«»")
			// Cut trailing filter words that are not part of a path.
			for _, cut := range []string{" de este mes", " de esta semana", " de hoy", " modificados", " mayores", " menores", " que se llamen"} {
				if i := strings.Index(normLow(rest), cut); i >= 0 {
					rest = strings.TrimSpace(rest[:i])
				}
			}
			switch normLow(rest) {
			case "mis archivos", "mi carpeta", "mi equipo", "mi computador", "mi pc", "mi celular", "casa", "inicio", "":
				return a.resolveLocalPath("inicio")
			}
			if rest != "" && !strings.Contains(normLow(rest), "internet") &&
				!strings.Contains(normLow(rest), "la web") && !strings.Contains(normLow(rest), "google") {
				if resolved, err := a.resolveLocalPath(rest); err == nil {
					return resolved, nil
				}
			}
		}
	}
	return a.resolveLocalPath("inicio")
}

func ffOpts(msg string) fastfind.Options {
	low := normLow(msg)
	return fastfind.Options{
		IncludeHidden: strings.Contains(low, "ocultos") || strings.Contains(low, "incluye todo"),
		NoIgnore:      strings.Contains(low, "sin exclusiones") || strings.Contains(low, "incluye todo"),
	}
}

func ffElapsed(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%d µs", d.Microseconds())
	}
	return fmt.Sprintf("%d ms", d.Milliseconds())
}

func (a *Agent) fastFindAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := normLow(trimmed)
	reply := func(text string) (Reply, bool) {
		return Reply{Text: text, Route: "fastfind"}, true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	opts := ffOpts(trimmed)

	// --- Renombre masivo Go: plan primero, confirmación expresa ---
	if m := ffRenameRe.FindStringSubmatch(trimmed); m != nil {
		root, err := a.ffRoot(trimmed)
		if err != nil {
			return reply("No toco ahí: " + err.Error())
		}
		confirmed := strings.TrimSpace(m[1]) != "" ||
			strings.HasPrefix(low, "confirmo") || strings.Contains(low, "confirmo:")
		if !confirmed {
			plan, err := fastfind.PlanRenameGo(ctx, root, m[2], m[3], opts)
			if err != nil {
				return reply("No pude preparar el renombre: " + err.Error())
			}
			return reply(fmt.Sprintf(
				"Plan de renombre estructural en %s (sin tocar nada todavía): la función %s pasaría a llamarse %s en %d archivos, con %d cambios (%d declaración y %d llamadas). "+
					"Si estás de acuerdo, dime exactamente: «confirmo renombrar la función %s a %s en %s». Al confirmar escribo con respaldo en memoria, verifico el formato Go y revierto todo si algo falla.",
				root, plan.Old, plan.New, len(plan.Files), plan.Edits, plan.Decls, plan.Calls,
				plan.Old, plan.New, root))
		}
		plan, err := fastfind.ApplyRenameGo(ctx, root, m[2], m[3], opts)
		if err != nil {
			return reply("No renombré nada: " + err.Error())
		}
		return reply(fmt.Sprintf(
			"Renombre aplicado con tu confirmación: %s ahora se llama %s, con %d cambios en %d archivos (%s). Cada archivo quedó verificado con el formateador de Go antes de escribirse. Corre tus pruebas del proyecto cuando puedas; si algo no cuadra, dime y lo revisamos.",
			plan.Old, plan.New, plan.Edits, len(plan.Files), strings.Join(plan.Files, ", ")))
	}

	// --- Estadísticas de carpeta o proyecto ---
	if strings.Contains(low, "estadisticas de") || strings.Contains(low, "mapa del proyecto") ||
		strings.Contains(low, "mapa de la carpeta") || strings.Contains(low, "cuantas lineas") ||
		strings.Contains(low, "cuanto codigo") || strings.Contains(low, "de que lenguajes") ||
		strings.Contains(low, "lineas de codigo hay") {
		root, err := a.ffRoot(trimmed)
		if err != nil {
			return reply("No cuento ahí: " + err.Error())
		}
		res, err := fastfind.Stats(ctx, root, opts)
		if err != nil {
			return reply("No pude contar esa carpeta: " + err.Error())
		}
		var b strings.Builder
		total := res.Code + res.Comments + res.Blanks
		fmt.Fprintf(&b, "Mapa de %s, contado localmente a 0 tokens en %s con %d trabajadores: %d archivos, %d líneas en total (%d de código, %d de comentarios y %d en blanco).\n",
			root, ffElapsed(res.Elapsed), res.Workers, res.Files, total, res.Code, res.Comments, res.Blanks)
		for i, ls := range res.Languages {
			if i >= 12 {
				fmt.Fprintf(&b, "… y %d lenguajes más\n", len(res.Languages)-12)
				break
			}
			pct := 0.0
			if res.Code > 0 {
				pct = 100 * float64(ls.Code) / float64(res.Code)
			}
			fmt.Fprintf(&b, "• %s: %d archivos, %d líneas de código (%.1f%%), %d comentarios, %d blancos\n",
				ls.Language, ls.Files, ls.Code, pct, ls.Comments, ls.Blanks)
		}
		if res.Binary+res.Generated+res.Minified+res.Unknown+res.Skipped > 0 {
			fmt.Fprintf(&b, "Honestidad de cobertura: %d binarios omitidos, %d generados, %d minificados, %d de tipo desconocido y %d entradas excluidas por reglas u ocultos.",
				res.Binary, res.Generated, res.Minified, res.Unknown, res.Skipped)
		}
		if res.Truncated {
			b.WriteString("\nOjo: llegué al tope de archivos y el conteo quedó parcial.")
		}
		return reply(strings.TrimSpace(b.String()))
	}

	// --- Medidor antes/después ---
	if (strings.HasPrefix(low, "mide ") || strings.Contains(low, "cuanto tarda buscar") ||
		strings.Contains(low, "compara cuanto tarda")) && ffQuoted(trimmed) != "" {
		pattern := ffQuoted(trimmed)
		root, err := a.ffRoot(trimmed)
		if err != nil {
			return reply("No mido ahí: " + err.Error())
		}
		benchOpts := fastfind.BenchOptions{Warmup: 1, MinRuns: 5, MaxRuns: 30, MinTotal: 200 * time.Millisecond}
		if m := ffRunsRe.FindStringSubmatch(low); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n >= 3 && n <= 50 {
				benchOpts.MinRuns = n
				benchOpts.MaxRuns = n
			}
		}
		if strings.Contains(low, "compara") {
			before, after, ratio, err := fastfind.Compare(ctx,
				"leer archivos completos", "búsqueda rápida con contexto corto", benchOpts,
				func() error {
					_, err := fastfind.FindFiles(ctx, root, fastfind.FindQuery{Options: opts, MaxResults: 100000})
					return err
				},
				func() error {
					_, err := fastfind.SearchText(ctx, root, fastfind.TextQuery{Pattern: pattern, Options: opts})
					return err
				})
			if err != nil {
				return reply("No pude medir: " + err.Error())
			}
			return reply(fmt.Sprintf(
				"Medición antes/después en %s buscando «%s», con calentamiento y repeticiones (0 tokens): recorrer el árbol tardó mediana %s (media %s, variación ±%s, %d corridas) y la búsqueda rápida con contexto corto tardó mediana %s (media %s, variación ±%s, %d corridas). Razón de medianas: %.2f×. "+
					"El ahorro grande no es solo tiempo: la búsqueda devuelve solo las líneas que coinciden, así que si un modelo tuviera que leer el resultado gastaría los tokens de unas pocas líneas y no los de archivos completos.",
				root, pattern, ffElapsed(before.Median), ffElapsed(before.Mean), ffElapsed(before.StdDev), before.Runs,
				ffElapsed(after.Median), ffElapsed(after.Mean), ffElapsed(after.StdDev), after.Runs, ratio))
		}
		res, err := fastfind.Measure(ctx, "buscar «"+pattern+"»", benchOpts, func() error {
			_, err := fastfind.SearchText(ctx, root, fastfind.TextQuery{Pattern: pattern, Options: opts})
			return err
		})
		if err != nil {
			return reply("No pude medir: " + err.Error())
		}
		return reply(fmt.Sprintf(
			"Medí buscar «%s» en %s con calentamiento y %d corridas (0 tokens): mediana %s, media %s, variación ±%s, mínimo %s, máximo %s y %d valores atípicos.",
			pattern, root, res.Runs, ffElapsed(res.Median), ffElapsed(res.Mean),
			ffElapsed(res.StdDev), ffElapsed(res.Min), ffElapsed(res.Max), res.Outliers))
	}

	// --- Búsqueda estructural Go ---
	if (strings.Contains(low, "funcion") || strings.Contains(low, "llamadas a") ||
		strings.Contains(low, "donde se define")) && ffGoSearchRe.MatchString(trimmed) &&
		!strings.Contains(low, "en internet") && !strings.Contains(low, "en la web") {
		m := ffGoSearchRe.FindStringSubmatch(trimmed)
		name := m[1]
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}
		root, err := a.ffRoot(trimmed)
		if err != nil {
			return reply("No busco ahí: " + err.Error())
		}
		res, err := fastfind.SearchGo(ctx, root, name, opts)
		if err != nil {
			return reply("No pude buscar en el código Go: " + err.Error())
		}
		if len(res.Hits) == 0 {
			return reply(fmt.Sprintf("Busqué estructuralmente «%s» en %d archivos Go de %s y no encontré declaración ni llamadas (0 tokens, %s).",
				name, res.Files, root, ffElapsed(res.Elapsed)))
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Búsqueda estructural de «%s» en %s: %d hallazgos en %d archivos Go, a 0 tokens en %s.\n",
			name, root, len(res.Hits), res.Files, ffElapsed(res.Elapsed))
		for i, h := range res.Hits {
			if i >= 40 {
				fmt.Fprintf(&b, "… y %d hallazgos más\n", len(res.Hits)-40)
				break
			}
			fmt.Fprintf(&b, "• %s:%d %s %s\n", h.Rel, h.Line, h.Kind, h.Text)
		}
		if res.ParseErrs > 0 {
			fmt.Fprintf(&b, "Ojo: %d archivos Go no se pudieron analizar.", res.ParseErrs)
		}
		return reply(strings.TrimSpace(b.String()))
	}

	// --- Buscador de archivos ---
	if (strings.HasPrefix(low, "busca archivos") || strings.HasPrefix(low, "encuentra archivos") ||
		strings.HasPrefix(low, "lista archivos") || strings.Contains(low, "archivos pdf") ||
		strings.Contains(low, "archivos de excel") || strings.Contains(low, "archivos .")) &&
		!strings.Contains(low, "en internet") && !strings.Contains(low, "en la web") {
		root, err := a.ffRoot(trimmed)
		if err != nil {
			return reply("No busco ahí: " + err.Error())
		}
		q := fastfind.FindQuery{Options: opts, FilesOnly: true}
		extWords := map[string]string{
			"pdf": "pdf", "excel": "xlsx", "word": "docx", "go": "go",
			"python": "py", "markdown": "md", "csv": "csv", "json": "json",
			"imagenes": "jpg", "fotos": "jpg", "zip": "zip", "mp3": "mp3", "mp4": "mp4",
		}
		for word, ext := range extWords {
			if strings.Contains(low, "archivos "+word) || strings.Contains(low, "archivos ."+ext) ||
				strings.Contains(low, "archivos de "+word) {
				q.Extensions = append(q.Extensions, ext)
			}
		}
		if quoted := ffQuoted(trimmed); quoted != "" {
			q.NameContains = quoted
		} else if idx := strings.Index(low, "que se llamen "); idx >= 0 {
			q.NameContains = strings.Fields(trimmed[idx+len("que se llamen "):])[0]
		}
		if m := ffSizeRe.FindStringSubmatch(low); m != nil {
			n, _ := strconv.ParseFloat(strings.Replace(m[2], ",", ".", 1), 64)
			mult := map[string]float64{"kb": 1 << 10, "mb": 1 << 20, "gb": 1 << 30, "byte": 1, "bytes": 1}[m[3]]
			if strings.HasPrefix(m[1], "mayor") || strings.Contains(m[1], "grandes") {
				q.MinSize = int64(n * mult)
			} else {
				q.MaxSize = int64(n * mult)
			}
		}
		now := time.Now()
		switch {
		case strings.Contains(low, "de hoy") || strings.Contains(low, "modificados hoy"):
			q.ModifiedAfter = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		case strings.Contains(low, "esta semana"):
			q.ModifiedAfter = now.AddDate(0, 0, -7)
		case strings.Contains(low, "este mes"):
			q.ModifiedAfter = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		default:
			if m := ffDaysRe.FindStringSubmatch(low); m != nil {
				days, _ := strconv.Atoi(m[1])
				q.ModifiedAfter = now.AddDate(0, 0, -days)
			}
		}
		res, err := fastfind.FindFiles(ctx, root, q)
		if err != nil {
			return reply("No pude buscar archivos: " + err.Error())
		}
		if len(res.Entries) == 0 {
			return reply(fmt.Sprintf("No encontré archivos con esos filtros en %s (recorrí %d entradas a 0 tokens en %s).",
				root, res.Walked, ffElapsed(res.Elapsed)))
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Encontré %d archivos en %s, recorriendo %d entradas a 0 tokens en %s con %d trabajadores:\n",
			len(res.Entries), root, res.Walked, ffElapsed(res.Elapsed), res.Workers)
		for i, e := range res.Entries {
			if i >= 40 {
				fmt.Fprintf(&b, "… y %d más\n", len(res.Entries)-40)
				break
			}
			fmt.Fprintf(&b, "• %s (%d bytes, %s)\n", e.Rel, e.Size,
				time.Unix(e.ModUnix, 0).Format("2006-01-02"))
		}
		if res.Truncated {
			b.WriteString("Ojo: hay más resultados que el tope mostrado.")
		}
		return reply(strings.TrimSpace(b.String()))
	}

	// --- Búsqueda rápida de texto en archivos ---
	// A folder mention alone is a listing request for the hands,
	// never a text search: require a search verb or quoted text.
	localCue := strings.Contains(low, "donde aparece") || strings.Contains(low, "busca el texto") ||
		strings.Contains(low, "busca la palabra") ||
		(ffQuoted(trimmed) != "" && (strings.Contains(low, "en mis archivos") ||
			strings.Contains(low, "en mi carpeta") || strings.Contains(low, "en la carpeta") ||
			strings.Contains(low, "en descargas") || strings.Contains(low, "en documentos") ||
			strings.Contains(low, "en el escritorio") || strings.Contains(low, "en el proyecto")))
	if localCue && !strings.Contains(low, "en internet") && !strings.Contains(low, "en la web") {
		pattern := ffQuoted(trimmed)
		if pattern == "" {
			// «dónde aparece broca en la carpeta X» / «busca la palabra broca en…»
			re := regexp.MustCompile(`(?i)(?:donde aparece|dónde aparece|busca el texto|busca la palabra|busca)\s+(.+?)\s+en\s+`)
			if m := re.FindStringSubmatch(trimmed); m != nil {
				pattern = strings.Trim(m[1], " «»\"'")
			}
		}
		if pattern == "" {
			return reply("Dime el texto exacto entre comillas y la carpeta, por ejemplo: «busca el texto \"broca\" en descargas». Lo busco localmente a 0 tokens, sin salir a la web.")
		}
		root, err := a.ffRoot(trimmed)
		if err != nil {
			return reply("No busco ahí: " + err.Error())
		}
		res, err := fastfind.SearchText(ctx, root, fastfind.TextQuery{
			Pattern: pattern, Regex: strings.Contains(low, "expresion regular") || strings.Contains(low, "regex"),
			Context: 1, Options: opts,
		})
		if err != nil {
			return reply("No pude buscar ese texto: " + err.Error())
		}
		if len(res.Matches) == 0 {
			return reply(fmt.Sprintf("Busqué «%s» en %d archivos de %s y no apareció (0 tokens, %s; %d binarios y %d entradas excluidas u ocultas omitidas).",
				pattern, res.FilesSearched, root, ffElapsed(res.Elapsed), res.BinarySkipped, res.Skipped))
		}
		var b strings.Builder
		fmt.Fprintf(&b, "«%s» aparece %d veces en %d archivos de %s, buscado localmente a 0 tokens en %s con %d trabajadores:\n",
			pattern, len(res.Matches), res.FilesMatched, root, ffElapsed(res.Elapsed), res.Workers)
		for i, m := range res.Matches {
			if i >= 40 {
				fmt.Fprintf(&b, "… y %d coincidencias más\n", len(res.Matches)-40)
				break
			}
			fmt.Fprintf(&b, "• %s:%d %s\n", m.Rel, m.Line, m.Text)
		}
		if res.Truncated {
			b.WriteString("Ojo: llegué al tope de coincidencias y puede haber más.")
		}
		return reply(strings.TrimSpace(b.String()))
	}

	return Reply{}, false
}

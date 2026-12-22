package agent

// Daily-life layer (second-opinion round 2): reminders with snooze,
// explicit notes vault, quick lists, flat tasks, weather/headlines/TRM,
// office files and one-phrase backup — all deterministic first, 0 model
// tokens, natural language, no commands to learn. The model only enters
// for open synthesis exactly as before.

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/agenda"
	"github.com/iglm/chase/internal/automations"
	"github.com/iglm/chase/internal/daily"
	"github.com/iglm/chase/internal/goal"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/notes"
	"github.com/iglm/chase/internal/office"
	"github.com/iglm/chase/internal/plan"
	"github.com/iglm/chase/internal/project"
	"github.com/iglm/chase/internal/remind"
	"github.com/iglm/chase/internal/schedule"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/voice"
)

func (a *Agent) notesStore() *notes.Store {
	if a.Notes != nil {
		return a.Notes
	}
	a.Notes = notes.FromEnv(a.LedgerPath)
	return a.Notes
}

func (a *Agent) dailyClient() *daily.Client {
	if a.Daily != nil {
		return a.Daily
	}
	a.Daily = daily.NewClient()
	return a.Daily
}

func (a *Agent) voiceClient() *voice.Client {
	if a.Voice != nil {
		return a.Voice
	}
	a.Voice = voice.New()
	return a.Voice
}

func (a *Agent) activeStore() *remind.ActiveStore {
	if a.Active != nil {
		return a.Active
	}
	dir := filepath.Dir(a.LedgerPath)
	// Getter con cerrojo: SetLoc concurrente no es carrera.
	loc := time.Local
	if a.Schedule != nil {
		loc = a.Schedule.LocActual()
	}
	a.Active = remind.NewActiveStore(filepath.Join(dir, "reminders-active.json"), loc)
	return a.Active
}

func (a *Agent) city() string {
	if a.City != "" {
		return a.City
	}
	if c := os.Getenv("CHASE_CITY"); c != "" {
		return c
	}
	return "Sevilla, Valle del Cauca"
}

var (
	noteSaveRe   = regexp.MustCompile(`(?i)^(anota|anótame|anotame|guarda|guardame|guárdame|recuerda|apunta|nota)( que| esto)?[:,-]?\s+(.+)$`)
	noteAskRe    = regexp.MustCompile(`(?i)^(que|qué) (te dije|anotaste|guardaste)( de| sobre)?\s*(.*)$|^(que|qué) (sabes|recuerdas) de (mi|mí|mis notas)\b\s*(.*)$|^(busca|buscar) en (mis )?notas\s+(.+)$`)
	noteForgetRe = regexp.MustCompile(`(?i)^(olvida|borra|elimina)( lo de| la nota de| la nota)\s+(.+)$`)
	listAddRe    = regexp.MustCompile(`(?i)^(agrega|añade|anade|pon|mete)\s+(.+?)\s+(a|al|en)\s+(la lista( de)?\s+|el\s+|la\s+)?([\p{L} ]+)$`)
	listAskRe    = regexp.MustCompile(`(?i)^(que|qué) (?:hay|tengo) en\s+(la lista( de)?\s+|el\s+|la\s+)?([\p{L} ]+)$|^(lista|muestra|ensename|enséñame)(me)?\s+(la lista( de)?\s+|el\s+|la\s+)?([\p{L} ]+)$|^lista\s+(del mercado|de mercado|de compras|de la compra)$`)
	listDoneRe   = regexp.MustCompile(`(?i)^(ya compre|ya compré|compre|compré|tacha|marca comprado)\s+(.+)$`)
	listCleanRe  = regexp.MustCompile(`(?i)^limpia(r)? (los )?comprados( de| del| en)?\s*(.*)$`)
	taskAddRe    = regexp.MustCompile(`(?i)^(crea|crear|agrega|añade|anade|pon)( una)? tarea[:,-]?\s+(.+)$`)
	taskAskRe    = regexp.MustCompile(`(?i)^(que|qué|cuales|cuáles) tareas (tengo|hay|quedan)|^(lista|muestra) (mis )?tareas|^mis tareas$|^como va lo de\s+(.+)$|^cómo va lo de\s+(.+)$`)
	taskDoneRe   = regexp.MustCompile(`(?i)^(termina|termine|terminé|completa|marca hecha|ya hice)( la tarea)?\s+(.+)$`)
	weatherRe    = regexp.MustCompile(`(?i)\b(clima|tiempo hace|va a llover|temperatura)\b`)
	headlinesRe  = regexp.MustCompile(`(?i)^(que paso hoy|qué pasó hoy|noticias|titulares|que hay de nuevo|qué hay de nuevo)`)
	rateRe       = regexp.MustCompile(`(?i)\b(dolar|dólar|trm)\b`)
	morningRe    = regexp.MustCompile(`(?i)^(resumen de la manana|resumen de la mañana|resumen del dia|resumen del día|mi agenda|agenda de hoy|que tengo hoy|qué tengo hoy)`)
	backupRe     = regexp.MustCompile(`(?i)^(haz|hace|crea|crear)\s+(una\s+)?copia de (mis )?datos|^respalda(r)? (mis )?datos|^backup$`)
	officePathRe = regexp.MustCompile(`(?i)((?:/|~/|\./)[\w./~-]+\.(?:xlsx|ods|gpx|kml|docx|odt|csv|tsv|json|md|txt|html)|[\w~-]+\.(?:xlsx|ods|gpx|kml|docx|odt|csv|tsv|json|md|txt|html))\b`)
)

func det(text, route string) (Reply, bool) {
	return Reply{Text: text, Route: route, Origin: origenSistema}, true
}

// dailyAnswer handles round-2 daily intents. sess may be nil (CLI).
func canonicalListName(s string) string {
	s = strings.TrimSpace(normLow(s))
	for _, p := range []string{"la lista de ", "la lista del ", "lista de ", "lista del ", "del ", "de la ", "de ", "la ", "el "} {
		s = strings.TrimPrefix(s, p)
	}
	switch s {
	case "mercado", "compras", "compra", "supermercado":
		return "mercado"
	case "":
		return "mercado"
	}
	return s
}

func (a *Agent) dailyAnswer(msg string, sess *session.Session) (Reply, bool) {
	trimmed := strings.Trim(strings.TrimSpace(msg), " \t¿¡?!.")
	trimmed = strings.TrimSuffix(trimmed, " por favor")
	trimmed = strings.TrimSuffix(trimmed, " chase")
	low := normLow(trimmed)
	chatID := "cli"
	if sess != nil && sess.ID != "" {
		chatID = sess.ID
	}

	// Snooze/close the last fired reminder: "en media hora", "listo".
	if a.Schedule != nil {
		if _, active, err := a.activeStore().Active(chatID); err == nil && active {
			if res, ok, serr := a.activeStore().ApplySnooze(chatID, trimmed, a.scheduleNow()); ok {
				if serr != nil {
					return det("⏰ "+serr.Error(), "schedule")
				}
				if res.Done {
					return det("⏰ Listo 🐶, cerrado: "+res.Reminder.Text, "schedule")
				}
				if res.Reminder.JobID != "" {
					_, _ = a.Schedule.Remove(res.Reminder.JobID)
				}
				job, jerr := a.Schedule.Add(res.SpecWords, schedule.ActionMessage, res.Reminder.Text, time.Now())
				if jerr != nil {
					return det("⏰ No pude posponerlo: "+jerr.Error(), "schedule")
				}
				_, _ = a.activeStore().Clear(chatID)
				return det(fmt.Sprintf("⏰ Pospuesto para %s 🐶 (%s).", res.Until.Format("2006-01-02 15:04"), job.ID), "schedule")
			}
		}
	}

	// Explicit notes vault.
	if m := regexp.MustCompile(`(?i)^(anota|apunta|guarda|guardame|guárdame)\s+(.+?)\s+(en|a|al)\s+(la lista( de)?\s+|el\s+|la\s+)?([\p{L} ]+)$`).FindStringSubmatch(trimmed); m != nil && regexp.MustCompile(`(?i)lista|mercado|compras`).MatchString(trimmed) {
		list := canonicalListName(m[6])
		added, err := a.notesStore().AddItems(list, splitItems(strings.TrimSpace(m[2])))
		if err != nil {
			return det("🛒 "+err.Error(), "notes")
		}
		return det(fmt.Sprintf("🛒 Agregado a %s: %s", list, joinItems(added)), "notes")
	}
	// "anota en el mercado: cafe, panela" — list first, items after.
	if m := regexp.MustCompile(`(?i)^(anota|apunta|agrega|anade|añade|pon|mete)(me)?\s+(en|a|al)\s+(el mercado|la lista( de| del)?\s*[\p{L} ]*|mercado|compras|la compra)[:,-]?\s+(.+)$`).FindStringSubmatch(trimmed); m != nil {
		list := canonicalListName(m[4])
		added, err := a.notesStore().AddItems(list, splitItems(strings.TrimSpace(m[6])))
		if err != nil {
			return det("🛒 "+err.Error(), "notes")
		}
		return det(fmt.Sprintf("🛒 Agregado a %s: %s", list, joinItems(added)), "notes")
	}
	if m := noteSaveRe.FindStringSubmatch(trimmed); m != nil && (!strings.HasPrefix(low, "guarda") || strings.HasPrefix(low, "guarda que") || strings.HasPrefix(low, "guarda esto") || strings.HasPrefix(low, "guardame") || strings.HasPrefix(low, "guárdame")) && (!strings.HasPrefix(low, "recuerda") || strings.HasPrefix(low, "recuerda que") || strings.HasPrefix(low, "no olvides que")) {
		text := strings.TrimSpace(m[3])
		entity, topic := splitEntityTopic(text)
		res, err := a.notesStore().Remember(entity, topic, text)
		if err != nil {
			return det("📝 "+err.Error(), "notes")
		}
		key := entity
		if key == "" {
			key = topic
		}
		if key == "" {
			key = "notas"
		}
		extra := ""
		if len(res.Replaced) > 0 {
			extra = " Reemplacé la nota anterior de ese tema."
		}
		if res.Duplicate {
			extra = " Ya lo tenía anotado igual."
		}
		return det(fmt.Sprintf("📝 Anotado en [%s]: %s%s", key, text, extra), "notes")
	}
	if low == "que notas tienes" || low == "qué notas tienes" || low == "mis notas" ||
		low == "muestra mis notas" || low == "muestrame mis notas" || low == "ensename mis notas" || low == "lista mis notas" || low == "que notas tengo" || low == "que hay en mis notas" {
		ns, err := a.notesStore().ListNotes("")
		if err != nil {
			return det("📝 "+err.Error(), "notes")
		}
		if len(ns) == 0 {
			return det("📝 Todavía no tienes notas. Dime «anota que…» y queda guardado a 0 tokens.", "notes")
		}
		var b strings.Builder
		b.WriteString("📝 Tus notas:\n")
		for i, n := range ns {
			if i >= 20 {
				b.WriteString("… y más; pregúntame por un tema concreto.\n")
				break
			}
			fmt.Fprintf(&b, "• %s (%s)\n", n.Text, n.UpdatedAt.Format("2006-01-02"))
		}
		return det(strings.TrimSpace(b.String()), "notes")
	}
	if m := noteAskRe.FindStringSubmatch(trimmed); m != nil {
		q := strings.TrimSpace(m[4] + m[8] + m[11])
		q = strings.Trim(q, " ?¿")
		hits, err := a.notesStore().Search(q, notes.SearchOptions{Limit: 5})
		if err != nil {
			return det("📝 "+err.Error(), "notes")
		}
		if len(hits) == 0 {
			return det("📝 No tengo notas sobre eso. Dime «anota que…» y queda guardado a 0 tokens.", "notes")
		}
		var b strings.Builder
		b.WriteString("📝 Esto anotaste:\n")
		for _, h := range hits {
			fmt.Fprintf(&b, "• %s (%s)\n", h.Note.Text, h.Note.UpdatedAt.Format("2006-01-02"))
		}
		return det(strings.TrimSpace(b.String()), "notes")
	}
	if m := noteForgetRe.FindStringSubmatch(trimmed); m != nil && len(strings.Fields(trimmed)) <= 8 {
		n, err := a.notesStore().ArchiveNote(strings.TrimSpace(m[3]))
		if err != nil {
			return det("📝 "+err.Error(), "notes")
		}
		return det("📝 Olvidado (archivado): "+n.Text, "notes")
	}

	// Quick lists.
	if m := listCleanRe.FindStringSubmatch(trimmed); m != nil {
		list := strings.TrimSpace(m[4])
		n, err := a.notesStore().ClearChecked(list)
		if err != nil {
			return det("🛒 "+err.Error(), "notes")
		}
		return det(fmt.Sprintf("🛒 Limpié %d comprados.", n), "notes")
	}
	if m := listAddRe.FindStringSubmatch(trimmed); m != nil && regexp.MustCompile(`(?i)lista|mercado|compras`).MatchString(trimmed) {
		item, list := strings.TrimSpace(m[2]), canonicalListName(m[6])
		items := splitItems(item)
		added, err := a.notesStore().AddItems(list, items)
		if err != nil {
			return det("🛒 "+err.Error(), "notes")
		}
		return det(fmt.Sprintf("🛒 Agregado a %s: %s", list, joinItems(added)), "notes")
	}
	if m := listDoneRe.FindStringSubmatch(trimmed); m != nil {
		item := strings.TrimSpace(m[2])
		for _, suf := range []string{" en el mercado", " del mercado", " de la lista", " en la lista"} {
			item = strings.TrimSuffix(item, suf)
		}
		it, err := a.notesStore().CheckItem("", strings.TrimPrefix(strings.TrimPrefix(item, "el "), "la "))
		if err != nil {
			return det("🛒 "+err.Error(), "notes")
		}
		return det("🛒 Tachado: "+it.Text, "notes")
	}
	if m := listAskRe.FindStringSubmatch(trimmed); m != nil && !regexp.MustCompile(`(?i)archivos|arhivos|descargas|documentos|escritorio|carpeta|notas|agenda|tareas|recordatorios`).MatchString(trimmed) {
		list := strings.TrimSpace(m[4])
		if list == "" && len(m) > 9 {
			list = strings.TrimSpace(m[9])
		}
		list = canonicalListName(list)
		items, err := a.notesStore().ListItems(list)
		if err != nil {
			return det("🛒 "+err.Error(), "notes")
		}
		if len(items) == 0 {
			return det("🛒 La lista "+list+" está vacía. Dime «agrega café al mercado».", "notes")
		}
		var b strings.Builder
		b.WriteString("🛒 " + list + ":\n")
		for _, it := range items {
			mark := "•"
			if it.Done {
				mark = "✓"
			}
			b.WriteString(mark + " " + it.Text + "\n")
		}
		return det(strings.TrimSpace(b.String()), "notes")
	}

	// Flat tasks / projects.
	if m := taskDoneRe.FindStringSubmatch(trimmed); m != nil {
		t, err := a.notesStore().CompleteTask(strings.TrimSpace(m[3]))
		if err != nil {
			return det("✅ "+err.Error(), "notes")
		}
		return det("✅ Hecha: "+t.Title, "notes")
	}
	if m := taskAddRe.FindStringSubmatch(trimmed); m != nil && !regexp.MustCompile(`(?i)\b(manana|mañana|hoy|a las \d|en \d+ (minutos|horas))\b`).MatchString(trimmed) {
		title := strings.TrimSpace(m[3])
		t, _, err := a.notesStore().AddTask(notes.TaskInput{Title: title})
		if err != nil {
			return det("✅ "+err.Error(), "notes")
		}
		return det("✅ Tarea creada: "+t.Title+" ("+t.ID+")", "notes")
	}
	if taskAskRe.MatchString(trimmed) {
		tasks, err := a.notesStore().Tasks(notes.TaskFilter{})
		if err != nil {
			return det("✅ "+err.Error(), "notes")
		}
		if len(tasks) == 0 {
			return det("✅ No tienes tareas abiertas. Dime «crea tarea revisar el lote».", "notes")
		}
		var b strings.Builder
		b.WriteString("✅ Tareas abiertas:\n")
		for _, t := range tasks {
			line := "• [" + string(t.Status) + "] " + t.Title
			if t.Due != "" {
				line += " (para " + t.Due + ")"
			}
			if t.LastProgress != "" {
				line += " — " + t.LastProgress
			}
			b.WriteString(line + "\n")
		}
		return det(strings.TrimSpace(b.String()), "notes")
	}

	// Morning summary / agenda (template, 0 tokens).
	if morningRe.MatchString(trimmed) && !regexp.MustCompile(`(?i)\ben (descargas|documentos|escritorio|la lista|mi carpeta)\b`).MatchString(trimmed) {
		weather := ""
		if w, err := a.dailyClient().Weather(a.ctxTurno(), a.city()); err == nil {
			weather = daily.FormatWeather(w)
		}
		var jobs []schedule.Job
		if a.Schedule != nil {
			jobs, _ = a.Schedule.List()
		}
		text := remind.MorningSummaryFromJobs(jobs, a.scheduleNow(), a.scheduleNow().Location(),
			remind.SummaryOptions{Lang: "es", Weather: weather})
		if tasks, err := a.notesStore().Tasks(notes.TaskFilter{}); err == nil && len(tasks) > 0 {
			text += "\n✅ Tareas abiertas: " + fmt.Sprint(len(tasks))
		}
		return det(text, "daily")
	}
	if weatherRe.MatchString(trimmed) && !regexp.MustCompile(`(?i)^(por que|por qué|que es|qué es|como funciona|cómo funciona)`).MatchString(trimmed) && !strings.Contains(low, "temperatura de") && !strings.Contains(low, "temperatura necesita") && len(strings.Fields(trimmed)) <= 10 && !strings.Contains(low, "laboral") && !strings.Contains(low, "organizacional") && !strings.Contains(low, "clima de") && !regexp.MustCompile(`(?i)\b(necesita|ideal|aguanta|para germinar|para cultivar)\b`).MatchString(low) {
		city := a.city()
		if i := strings.LastIndex(low, " en "); i >= 0 {
			city = strings.Trim(strings.TrimSpace(trimmed[i+4:]), " ?¿")
		}
		w, err := a.dailyClient().Weather(a.ctxTurno(), city)
		if err != nil {
			return det("🌦️ No pude consultar el clima ahora ("+err.Error()+"). Lo demás sigue funcionando a 0 tokens.", "daily")
		}
		return det(daily.FormatWeather(w), "daily")
	}
	if headlinesRe.MatchString(trimmed) && len(strings.Fields(trimmed)) <= 6 && !regexp.MustCompile(`(?i)^(noticias|titulares) (del|de la|de) \S`).MatchString(trimmed) {
		res, err := a.dailyClient().FetchHeadlines(a.ctxTurno(), 5)
		if err != nil || len(res.Headlines) == 0 {
			return det("📰 No pude traer titulares ahora. Prueba «busca noticias de hoy» y lo busco en la web.", "daily")
		}
		return det(daily.FormatHeadlines(res.Headlines), "daily")
	}
	if rateRe.MatchString(trimmed) && !regexp.MustCompile(`(?i)^(que es|qué es|por que|por qué)`).MatchString(trimmed) && !strings.Contains(low, "canadiense") && !strings.Contains(low, "en euros") && !regexp.MustCompile(`(?i)\b(historia|coleccionable|de plata|de oro)\b`).MatchString(low) && len(strings.Fields(trimmed)) <= 10 && (strings.Contains(low, "precio") || strings.Contains(low, "trm") || strings.Contains(low, "cuanto") || strings.Contains(low, "hoy") || strings.Contains(low, "vale") || len(strings.Fields(trimmed)) <= 3) {
		r, err := a.dailyClient().USDToCOP(a.ctxTurno())
		if err != nil {
			return det("💵 No pude consultar la TRM ahora. Prueba «busca precio del dólar».", "daily")
		}
		return det(daily.FormatRate(r), "daily")
	}

	// One-phrase backup.
	if backupRe.MatchString(trimmed) {
		path, err := a.backupZip()
		if err != nil {
			return det("💾 No pude hacer la copia: "+err.Error(), "daily")
		}
		return det("💾 Copia lista y verificada en "+path+" (cerebro, notas, agenda, automatizaciones, metas, planes y recordatorios; sin credenciales ni sesiones, con manifiesto SHA-256).", "daily")
	}

	// Office file typed by path (spaces/accents included): read
	// it, answer the question, keep it in the thread. A named
	// tool or a web search is never hijacked by this route; a
	// typed PDF belongs to pdfAnswer and its allowed roots.
	if !namedToolUse(trimmed) && !webScopedSearch(trimmed) {
		resolve := func(p string) string {
			if got := existingPath(p); got != "" {
				return got
			}
			// "lee el archivo datos.csv" means the file in
			// Chase's own space (cerebro first, then the state
			// dir), not whatever directory the process started in.
			if !filepath.IsAbs(p) {
				for _, dir := range []string{a.Cerebro, filepath.Dir(a.LedgerPath)} {
					if dir == "" {
						continue
					}
					if got := existingPath(filepath.Join(dir, p)); got != "" {
						return got
					}
				}
			}
			return ""
		}
		for _, path := range typedFilePaths(trimmed, resolve) {
			if strings.EqualFold(filepath.Ext(path), ".pdf") {
				continue
			}
			doc, err := office.NewReader(office.Limits{SearchQuery: trimmed}).Extract(path)
			if err != nil {
				return det("📄 "+err.Error(), "office")
			}
			// Queda en el hilo: «busca en ese documento» y el
			// resumen en orden resuelven sin volver a teclearlo.
			var docText strings.Builder
			docText.WriteString(doc.Text)
			for _, sh := range doc.Sheets {
				fmt.Fprintf(&docText, "\n[hoja %s]\n", sh.Name)
				for _, row := range sh.Rows {
					docText.WriteString(strings.Join(row, " | ") + "\n")
				}
			}
			if a.Sessions == nil {
				a.Sessions = session.New("")
			}
			a.Sessions.SetDocument(chatID, filepath.Base(path), strings.TrimSpace(docText.String()))

			text := doc.FichaCompact()
			if ans, ok := doc.AnswerQuestion(trimmed); ok {
				text += "\n\n" + ans
				return det(text, "office")
			}
			q := searchQueryIn(trimmed)
			if q == "" {
				q = trimmed
			}
			if mentionsOwner(normLow(trimmed)) && searchQueryIn(trimmed) == "" {
				q = "Lucas Mateo"
			}
			var frags []string
			if summaryAskRe.MatchString(trimmed) {
				frags = summaryFragments(doc.Text, 8)
			}
			if len(frags) == 0 {
				// Row-level evidence, in document order.
				frags = relevantFragments(doc.Text, q, 5)
			}
			if len(frags) == 0 && len(doc.Hits) > 0 {
				for i, h := range doc.Hits {
					if i >= 5 {
						break
					}
					frags = append(frags, h.Text)
				}
			}
			if len(frags) > 0 {
				text += "\n🔎 Según el archivo:"
				for _, f := range frags {
					text += "\n• " + f
				}
			}
			return det(text, "office")
		}
	}
	return Reply{}, false
}

func splitEntityTopic(text string) (entity, topic string) {
	low := normLow(text)
	// "la clave del wifi es X" -> entity wifi, topic clave
	if i := strings.Index(low, " es "); i > 0 {
		head := strings.TrimSpace(text[:i])
		words := strings.Fields(head)
		if len(words) >= 2 {
			return words[len(words)-1], strings.Join(words[:len(words)-1], " ")
		}
		return head, ""
	}
	if i := strings.Index(text, ":"); i > 0 && i < 40 {
		return strings.TrimSpace(text[:i]), ""
	}
	return "", ""
}

func splitItems(s string) []string {
	s = strings.ReplaceAll(s, " y ", ",")
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}

func joinItems(items []notes.ListItem) string {
	var names []string
	for _, it := range items {
		names = append(names, it.Text)
	}
	return strings.Join(names, ", ")
}

func searchQueryIn(msg string) string {
	low := normLow(msg)
	for _, p := range []string{"busca ", "buscar ", "encuentra "} {
		if i := strings.Index(low, p); i >= 0 {
			rest := strings.TrimSpace(msg[i+len(p):])
			rest = officePathRe.ReplaceAllString(rest, "")
			return strings.Trim(rest, " en:?¿")
		}
	}
	return ""
}

// backupEntry is one line of the backup manifest.
type backupEntry struct {
	Name   string `json:"nombre"`
	Size   int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type backupManifest struct {
	CreatedAt string        `json:"creada_en"`
	Entries   []backupEntry `json:"archivos"`
	Excluded  []string      `json:"excluidos"`
	Missing   []string      `json:"ausentes"`
	Note      string        `json:"nota"`
}

// backupForbiddenName reports whether a file name must never enter
// a backup: credentials, keys, sessions, ledger, env files.
func backupForbiddenName(name string) bool {
	low := strings.ToLower(filepath.Base(name))
	if strings.HasPrefix(low, ".env") || strings.Contains(low, ".env.") {
		return true
	}
	for _, frag := range []string{"credential", "credencial", "secret", "secreto", "token",
		"password", "contrasena", "session", "sesion", "ledger", "id_rsa", "id_ed25519",
		".key", ".pem", ".p12", ".pfx", "api-key", "apikey"} {
		if strings.Contains(low, frag) {
			return true
		}
	}
	return false
}

// backupZip packs the cerebro (.md only) plus the known state
// stores into a verified zip next to the ledger. Rules (M-04):
// allowlist of state files, credentials/sessions/ledger never
// enter, symlinks are never followed, secret-looking paragraphs
// are redacted, the zip is 0600 with a SHA-256 manifest, and any
// failure aborts with a visible error instead of a false
// "Copia lista" over a partial file.
func (a *Agent) backupZip() (string, error) {
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = filepath.Join(os.TempDir(), "chase-state") // never pollute cwd/repo
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", err
		}
	}
	cerebro := a.Cerebro
	if cerebro == "" && a.Store != nil {
		cerebro = a.Store.Dir()
	}
	if cerebro == "" {
		return "", fmt.Errorf("no hay cerebro configurado para respaldar")
	}
	if info, err := os.Stat(cerebro); err != nil || !info.IsDir() {
		return "", fmt.Errorf("el cerebro %q no es una carpeta legible", cerebro)
	}

	type item struct{ path, name string }
	var items []item
	var excluded []string
	walkErr := filepath.WalkDir(cerebro, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != cerebro && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(cerebro, path)
		rel = filepath.ToSlash(rel)
		if d.Type()&os.ModeSymlink != 0 {
			excluded = append(excluded, "cerebro/"+rel+" (enlace, no se sigue)")
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(rel), ".md") || backupForbiddenName(rel) {
			excluded = append(excluded, "cerebro/"+rel)
			return nil
		}
		items = append(items, item{path, "cerebro/" + rel})
		return nil
	})
	if walkErr != nil {
		return "", fmt.Errorf("leyendo el cerebro: %w", walkErr)
	}

	// Known state stores (allowlist). Sessions and the ledger are
	// deliberately absent: a backup must not carry credentials or
	// live conversation state.
	notesPath := notes.FromEnv(a.LedgerPath).Path
	if a.Notes != nil {
		notesPath = a.Notes.Path
	}
	stateFiles := []item{
		{notesPath, "estado/notas.json"},
		{agenda.FromEnv(a.LedgerPath).Path, "estado/agenda.json"},
		{automations.FromEnv(a.LedgerPath).Path, "estado/automatizaciones.json"},
		{goal.FromEnv(a.LedgerPath).Path, "estado/meta.json"},
		{plan.FromEnv(a.LedgerPath).Path, "estado/planes.json"},
		{project.FromEnv(a.LedgerPath).Path, "estado/proyectos.json"},
		{filepath.Join(dir, "reminders-active.json"), "estado/recordatorios-activos.json"},
	}
	if a.Schedule != nil {
		stateFiles = append(stateFiles, item{a.Schedule.Path, "estado/recordatorios.json"})
	}
	var missing []string
	for _, it := range stateFiles {
		if backupForbiddenName(it.path) {
			excluded = append(excluded, it.name)
			continue
		}
		if _, err := os.Lstat(it.path); err != nil {
			missing = append(missing, it.name)
			continue
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		return "", fmt.Errorf("no encontré nada que respaldar en el cerebro ni en el estado")
	}
	sort.Slice(items, func(i, j int) bool { return items[i].name < items[j].name })

	out := filepath.Join(dir, "chase-copia-"+time.Now().Format("20060102-150405.000")+".zip")
	f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	fail := func(err error) (string, error) {
		f.Close()
		os.Remove(out) // never leave a partial copy pretending to be whole
		return "", err
	}
	zw := zip.NewWriter(f)
	manifest := backupManifest{
		CreatedAt: time.Now().Format(time.RFC3339),
		Excluded:  excluded,
		Missing:   missing,
		Note:      "Sin credenciales, sesiones ni ledger. Secretos en el texto van redactados. Verifica cada sha256 contra el manifiesto.",
	}
	for _, it := range items {
		info, err := os.Lstat(it.path)
		if err != nil {
			return fail(fmt.Errorf("respaldando %s: %w", it.name, err))
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			manifest.Excluded = append(manifest.Excluded, it.name+" (enlace o no regular)")
			continue
		}
		data, err := os.ReadFile(it.path)
		if err != nil {
			return fail(fmt.Errorf("leyendo %s: %w", it.name, err))
		}
		data = []byte(memory.RedactSecrets(string(data)))
		hdr := &zip.FileHeader{Name: it.name, Method: zip.Deflate}
		hdr.SetMode(0o600)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return fail(err)
		}
		if _, err := w.Write(data); err != nil {
			return fail(fmt.Errorf("escribiendo %s: %w", it.name, err))
		}
		sum := sha256.Sum256(data)
		manifest.Entries = append(manifest.Entries, backupEntry{
			Name: it.name, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:]),
		})
	}
	rawManifest, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fail(err)
	}
	hdr := &zip.FileHeader{Name: "MANIFIESTO.json", Method: zip.Deflate}
	hdr.SetMode(0o600)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return fail(err)
	}
	if _, err := w.Write(rawManifest); err != nil {
		return fail(err)
	}
	if err := zw.Close(); err != nil {
		return fail(err)
	}
	if err := f.Sync(); err != nil {
		return fail(err)
	}
	if err := f.Close(); err != nil {
		os.Remove(out)
		return "", err
	}
	if err := os.Chmod(out, 0o600); err != nil {
		os.Remove(out)
		return "", err
	}
	// Verify what we just wrote against the manifest before
	// claiming the copy exists.
	if err := verifyBackupZip(out, manifest); err != nil {
		os.Remove(out)
		return "", fmt.Errorf("la copia no verificó y se descartó: %w", err)
	}
	return out, nil
}

func verifyBackupZip(path string, manifest backupManifest) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer r.Close()
	want := map[string]backupEntry{}
	for _, e := range manifest.Entries {
		want[e.Name] = e
	}
	seen := map[string]bool{}
	for _, file := range r.File {
		if file.Name == "MANIFIESTO.json" {
			seen[file.Name] = true
			continue
		}
		e, ok := want[file.Name]
		if !ok {
			return fmt.Errorf("entrada inesperada %s", file.Name)
		}
		rc, err := file.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if int64(len(data)) != e.Size || hex.EncodeToString(sum[:]) != e.SHA256 {
			return fmt.Errorf("%s no coincide con el manifiesto", file.Name)
		}
		seen[file.Name] = true
	}
	for name := range want {
		if !seen[name] {
			return fmt.Errorf("falta %s en la copia", name)
		}
	}
	if !seen["MANIFIESTO.json"] {
		return fmt.Errorf("falta MANIFIESTO.json en la copia")
	}
	return nil
}

// AnswerVoice transcribes a voice note and feeds the transcript to the
// normal natural flow (router first, 0 model tokens for frequent asks).
func (a *Agent) AnswerVoice(ctx context.Context, sessionID string, note voice.Note) (Reply, error) {
	text, err := a.voiceClient().Transcribe(ctx, note)
	if err != nil {
		return Reply{Text: "🎙️ " + err.Error() + " Escríbemelo y lo hago igual.", Route: "voice"}, nil
	}
	rep, err := a.AnswerInSessionContext(ctx, sessionID, text, false)
	if err != nil {
		return rep, err
	}
	rep.Text = voice.Echo(text) + "\n" + rep.Text
	return rep, nil
}

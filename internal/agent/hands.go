package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/agenda"
	"github.com/iglm/chase/internal/automations"
	"github.com/iglm/chase/internal/documents"
	"github.com/iglm/chase/internal/mailbox"
	"github.com/iglm/chase/internal/onboarding"
	"github.com/iglm/chase/internal/project"
)

// handsAnswer: documentos, proyecto, agenda, correo local,
// automatizaciones seguras y onboarding. Todo local, 0 tokens,
// sin shell y sin enviar correo nunca.
func (a *Agent) handsAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	trim := strings.TrimSpace(msg)
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	// Onboarding / primera carpeta
	if strings.Contains(low, "primera carpeta") || low == "como empiezo" || low == "cómo empiezo" || strings.Contains(low, "checklist") {
		st := onboarding.State{FirstFolder: a.Cerebro, MemoryReady: a.Cerebro != "",
			APIKeyConfigured: os.Getenv("OPENROUTER_API_KEY") != "" || os.Getenv("CHASE_API_KEY") != "" || os.Getenv("SEVENAPI_API_KEY") != "",
			ModelConfigured:  true, TelegramConfigured: os.Getenv("CHASE_TELEGRAM_TOKEN") != "",
			OwnerKnown: os.Getenv("CHASE_TELEGRAM_OWNER_IDS") != ""}
		return det(onboarding.Render(onboarding.ES, st))
	}

	// Proyecto
	if strings.HasPrefix(low, "crea el proyecto ") || strings.HasPrefix(low, "crea proyecto ") || strings.HasPrefix(low, "crea un proyecto ") || strings.HasPrefix(low, "nuevo proyecto ") {
		rest := trim[strings.Index(low, "proyecto")+len("proyecto"):]
		rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), ":"))
		if strings.HasPrefix(normLow(rest), "llamado ") {
			rest = strings.TrimSpace(rest[len("llamado "):])
		}
		if strings.HasPrefix(normLow(rest), "que se llame ") {
			rest = strings.TrimSpace(rest[len("que se llame "):])
		}
		name, goal := rest, ""
		if i := strings.Index(normLow(rest), " objetivo "); i >= 0 {
			name, goal = strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+len(" objetivo "):])
		}
		if goal == "" {
			// "crea un proyecto llamado X" is a complete natural
			// request; refusing for a missing goal was the bug.
			// Create it and ask for the goal in the same breath.
			goal = "por definir"
		}
		p, err := a.projectStore().Create(name, goal)
		if err != nil {
			return det("No pude crear el proyecto: " + err.Error())
		}
		return det(fmt.Sprintf("Proyecto activo creado 🐶: %s\nObjetivo: %s\nDime «agrega la tarea …» o «en qué va el proyecto».", p.Name, p.Goal))
	}
	if strings.Contains(low, "en que va el proyecto") || strings.Contains(low, "en qué va el proyecto") || low == "resumen del proyecto" || low == "estado del proyecto" {
		s, err := a.projectStore().Summary("")
		if err != nil {
			return det("Todavía no hay proyecto activo. Dime «crea el proyecto X objetivo Y».")
		}
		return det(s.Text)
	}
	if strings.Contains(low, "que proyectos tengo") || strings.Contains(low, "qué proyectos tengo") || low == "proyectos" {
		ps, err := a.projectStore().List()
		if err != nil || len(ps) == 0 {
			return det("No tienes proyectos todavía. Dime «crea el proyecto X objetivo Y».")
		}
		var b strings.Builder
		b.WriteString("Proyectos:\n")
		for _, p := range ps {
			fmt.Fprintf(&b, "• %s (%s) — %s\n", p.Name, p.Status, p.Goal)
		}
		return det(strings.TrimSpace(b.String()))
	}
	if strings.HasPrefix(low, "agrega la tarea ") || strings.HasPrefix(low, "agrega tarea ") {
		title := strings.TrimSpace(trim[strings.Index(low, "tarea")+5:])
		title = strings.TrimSuffix(title, " al proyecto")
		t, err := a.projectStore().AddTask("", title)
		if err != nil {
			return det("No pude agregar la tarea: " + err.Error())
		}
		return det(fmt.Sprintf("Tarea %s agregada al proyecto activo: %s", t.ID, t.Title))
	}
	if strings.HasPrefix(low, "marca la tarea ") || strings.HasPrefix(low, "marca tarea ") {
		ref := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(trim[strings.Index(low, "tarea")+5:], " como hecha"), " hecha"))
		t, err := a.projectStore().CompleteTask("", ref)
		if err != nil {
			return det("No pude marcarla: " + err.Error())
		}
		return det(fmt.Sprintf("Tarea %s hecha ✅: %s", t.ID, t.Title))
	}
	if low == "cierra el proyecto" || low == "pausa el proyecto" {
		var p project.Project
		var err error
		if strings.HasPrefix(low, "cierra") {
			p, err = a.projectStore().Close("")
		} else {
			p, err = a.projectStore().Pause("")
		}
		if err != nil {
			return det("No pude: " + err.Error())
		}
		return det(fmt.Sprintf("Proyecto %s quedó %s.", p.Name, p.Status))
	}
	if strings.HasPrefix(low, "el siguiente paso es ") || strings.HasPrefix(low, "siguiente paso:") {
		step := strings.TrimSpace(trim[strings.Index(low, "paso")+4:])
		step = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(step, "es "), ":"))
		if _, err := a.projectStore().SetNextStep("", step); err != nil {
			return det("No pude guardar el siguiente paso: " + err.Error())
		}
		return det("Siguiente paso guardado: " + step)
	}

	// Documentos
	if m := regexp.MustCompile(`(?i)^crea (una |un )?(carta|informe|acta|documento)\s*:?\s*(.*)$`).FindStringSubmatch(trim); m != nil {
		kind, rest := normLow(m[2]), strings.TrimSpace(m[3])
		title, content := rest, ""
		if i := strings.Index(rest, ":"); i >= 0 {
			title, content = strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+1:])
		}
		if title == "" {
			title = kind
		}
		in := documents.CreateInput{Title: title, Content: content}
		if kind != "documento" {
			tpl, _ := documents.ParseTemplate(kind)
			in.Template = tpl
		}
		d, err := a.docStore().Create(in)
		if err != nil {
			return det("No pude crear el documento: " + err.Error())
		}
		return det(fmt.Sprintf("Documento creado 📄 %s (%d palabras). Dime «abre el documento %s», «resume el documento %s» o «exporta el documento %s a html».", d.Name, d.Words, d.Name, d.Name, d.Name))
	}
	if strings.Contains(low, "que documentos tengo") || strings.Contains(low, "qué documentos tengo") || strings.Contains(low, "que documentos tienes") || low == "documentos" || low == "lista documentos" || low == "muestra mis documentos" || low == "mis documentos" {
		ds, err := a.docStore().List()
		if err != nil || len(ds) == 0 {
			return det("No tienes documentos todavía. Dime «crea una carta …» o «crea un informe …».")
		}
		var b strings.Builder
		b.WriteString("Documentos:\n")
		for _, d := range ds {
			fmt.Fprintf(&b, "• %s — %s (%d palabras)\n", d.Name, d.Title, d.Words)
		}
		return det(strings.TrimSpace(b.String()))
	}
	if strings.HasPrefix(low, "busca en documentos ") || strings.HasPrefix(low, "busca en mis documentos ") {
		q := strings.TrimSpace(trim[strings.LastIndex(low, "documentos")+10:])
		hits, err := a.docStore().Search(q, 10)
		if err != nil || len(hits) == 0 {
			return det("No encontré eso en tus documentos.")
		}
		var b strings.Builder
		for _, h := range hits {
			fmt.Fprintf(&b, "• %s: %s\n", h.Document.Name, h.Snippet)
		}
		return det(strings.TrimSpace(b.String()))
	}
	if m := regexp.MustCompile(`(?i)^(abre|resume|exporta) (el |la )?(documento|carta|informe|acta)\s+(.+)$`).FindStringSubmatch(trim); m != nil {
		verb, ref := normLow(m[1]), strings.TrimSpace(m[4])
		format := documents.ExportHTML
		if i := strings.Index(normLow(ref), " a html"); i >= 0 {
			ref = strings.TrimSpace(ref[:i])
		} else if i := strings.Index(normLow(ref), " a txt"); i >= 0 {
			ref, format = strings.TrimSpace(ref[:i]), documents.ExportText
		} else if i := strings.Index(normLow(ref), " a docx"); i >= 0 {
			ref, format = strings.TrimSpace(ref[:i]), documents.ExportWord
		} else if i := strings.Index(normLow(ref), " a word"); i >= 0 {
			ref, format = strings.TrimSpace(ref[:i]), documents.ExportWord
		}
		switch verb {
		case "abre":
			d, err := a.docStore().Get(ref)
			if err != nil {
				return det("No lo encontré: " + err.Error())
			}
			return det(d.Content)
		case "resume":
			s, err := a.docStore().Summarize(ref, 3)
			if err != nil {
				return det("No pude resumirlo: " + err.Error())
			}
			return det("Resumen extractivo (tus propias frases, 0 tokens):\n" + s.Text)
		case "exporta":
			r, err := a.docStore().WriteExport(ref, format)
			if err != nil {
				return det("No pude exportarlo: " + err.Error())
			}
			if format == documents.ExportWord {
				a.pendingFiles = append(a.pendingFiles, ReplyFile{Path: r.Path, Name: filepath.Base(r.Path), Caption: ref})
				return det(fmt.Sprintf("Exportado a Word (.docx) y adjunto a la respuesta: %s", r.Path))
			}
			return det(fmt.Sprintf("Exportado a %s: %s", format, r.Path))
		}
	}

	// Agenda
	if low == "agenda hoy" || low == "que hay en mi agenda" || low == "que tengo en la agenda hoy" || low == "que tengo en la agenda" || strings.Contains(low, "que tengo hoy en la agenda") || strings.Contains(low, "qué tengo hoy en la agenda") {
		evs, _ := a.agendaStore().Today()
		return det(describeEvents("Hoy", evs))
	}
	if low == "agenda semana" || strings.Contains(low, "agenda de la semana") {
		evs, _ := a.agendaStore().ThisWeek()
		return det(describeEvents("Esta semana", evs))
	}
	if strings.HasPrefix(low, "crea evento ") || strings.HasPrefix(low, "agenda evento ") || strings.HasPrefix(low, "nuevo evento ") || strings.HasPrefix(low, "agenda manana") || strings.HasPrefix(low, "agenda mañana") || strings.HasPrefix(low, "agenda hoy") || strings.HasPrefix(low, "agenda:") || strings.HasPrefix(low, "agenda una ") || strings.HasPrefix(low, "agenda un ") || strings.HasPrefix(low, "agenda el ") || strings.HasPrefix(low, "agenda la ") {
		rest := ""
		if i := strings.Index(low, "evento"); i >= 0 {
			rest = strings.TrimSpace(trim[i+6:])
		} else {
			rest = strings.TrimSpace(trim[len("agenda"):])
		}
		rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
		start, title := parseWhen(rest)
		if title == "" {
			title = rest
		}
		ev, _, err := a.agendaStore().Create(agenda.EventInput{Title: title, Start: start})
		if err != nil {
			return det("No pude crear el evento: " + err.Error())
		}
		return det(fmt.Sprintf("Evento creado 🗓️ %s — %s (%s).", ev.Title, ev.Start.Format("2006-01-02 15:04"), ev.ID))
	}
	if strings.HasPrefix(low, "cancela el evento ") || strings.HasPrefix(low, "cancela evento ") {
		ref := strings.TrimSpace(trim[strings.Index(low, "evento")+6:])
		ev, err := a.agendaStore().Cancel(ref)
		if err != nil {
			return det("No pude cancelarlo: " + err.Error())
		}
		return det("Evento cancelado: " + ev.Title)
	}

	// Correo local: borradores y lectura .eml/.mbox, nunca enviar
	if strings.Contains(low, "permisos de correo") || strings.Contains(low, "permisos del correo") {
		return det(mailbox.PermissionsText())
	}
	if low == "borradores" || strings.Contains(low, "que borradores tengo") {
		ds, _ := a.mailStore().ListDrafts("")
		if len(ds) == 0 {
			return det("No tienes borradores. Dime «crea borrador asunto: … cuerpo: …». Nunca envío correo sin tu sí explícito por otra vía.")
		}
		var b strings.Builder
		b.WriteString("Borradores (nunca se envían solos):\n")
		for _, d := range ds {
			fmt.Fprintf(&b, "• %s — %s\n", d.ID, d.Subject)
		}
		return det(strings.TrimSpace(b.String()))
	}
	if strings.HasPrefix(low, "crea borrador") || strings.HasPrefix(low, "nuevo borrador") {
		rest := trim
		subject, body := "", rest
		if m := regexp.MustCompile(`(?is)asunto:\s*(.*?)(?:\s+cuerpo:\s*(.*))?$`).FindStringSubmatch(rest); m != nil {
			subject, body = strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		}
		d, err := a.mailStore().CreateDraft(mailbox.DraftInput{Subject: subject, Body: body})
		if err != nil {
			return det("No pude crear el borrador: " + err.Error())
		}
		return det(fmt.Sprintf("Borrador guardado ✉️ %s — %s. No se envió nada.", d.ID, d.Subject))
	}
	if m := regexp.MustCompile(`(?i)^lee (el )?(correo|archivo de correo)\s+(\S+\.(eml|mbox))(?:\s+busca\s+(.+))?$`).FindStringSubmatch(trim); m != nil {
		msgs, err := mailbox.ReadFile(m[3])
		if err != nil {
			return det("No pude leer ese correo local: " + err.Error())
		}
		if m[5] != "" {
			msgs = mailbox.SearchMessages(msgs, m[5])
		}
		if len(msgs) == 0 {
			return det("Ese archivo no trae mensajes que coincidan.")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d mensaje(s) locales:\n", len(msgs))
		for i, mm := range msgs {
			if i >= 10 {
				break
			}
			fmt.Fprintf(&b, "• %s — %s (%s)\n", mm.From, mm.Subject, mm.Date.Format("2006-01-02"))
		}
		return det(strings.TrimSpace(b.String()))
	}

	// Automatizaciones seguras sin shell
	if low == "automatizaciones" || strings.Contains(low, "que automatizaciones tengo") {
		rs, _ := a.autoStore().List(automations.RuleFilter{})
		if len(rs) == 0 {
			return det("No tienes automatizaciones. Ejemplo: «crea automatización diaria a las 7 clima». " + automations.PermissionsText())
		}
		var b strings.Builder
		b.WriteString("Automatizaciones (lista cerrada, sin shell):\n")
		for _, r := range rs {
			fmt.Fprintf(&b, "• %s\n", automations.Describe(r))
		}
		return det(strings.TrimSpace(b.String()))
	}
	if strings.HasPrefix(low, "crea automatizacion") || strings.HasPrefix(low, "crea automatización") || strings.HasPrefix(low, "nueva automatizacion") {
		action := automations.ActionEstado
		for _, w := range []string{"clima", "trm", "dolar", "dólar", "rss", "titulares", "nota", "recordatorio", "resumen de proyecto", "estado"} {
			if strings.Contains(low, w) {
				if k, err := automations.ParseActionKind(w); err == nil {
					action = k
				}
				break
			}
		}
		trig := automations.Trigger{Kind: automations.TriggerManual}
		if m := regexp.MustCompile(`a las (\d{1,2})(?::(\d{2}))?`).FindStringSubmatch(low); m != nil {
			h, _ := strconv.Atoi(m[1])
			min := 0
			if m[2] != "" {
				min, _ = strconv.Atoi(m[2])
			}
			trig = automations.Trigger{Kind: automations.TriggerHora, Time: fmt.Sprintf("%02d:%02d", h, min)}
		}
		name := "auto-" + string(action)
		if trig.Time != "" {
			name += "-" + strings.ReplaceAll(trig.Time, ":", "")
		}
		params := map[string]string{}
		switch action {
		case automations.ActionRecordatorio, automations.ActionNota:
			params["texto"] = trim
		case automations.ActionClima:
			if a.City != "" {
				params["ciudad"] = a.City
			}
		}
		r, _, err := a.autoStore().CreateRule(automations.RuleInput{Name: name, Trigger: trig, Action: action, Params: params})
		if err != nil {
			return det("No pude crear la automatización: " + err.Error())
		}
		return det("Automatización creada ⚙️ " + automations.Describe(r))
	}
	if m := regexp.MustCompile(`(?i)^(activa|desactiva|ejecuta|borra) (la )?automatizaci[oó]n\s+(.+)$`).FindStringSubmatch(trim); m != nil {
		verb, ref := normLow(m[1]), strings.TrimSpace(m[3])
		switch verb {
		case "activa":
			r, err := a.autoStore().EnableRule(ref)
			if err != nil {
				return det("No pude: " + err.Error())
			}
			return det("Activada: " + automations.Describe(r))
		case "desactiva":
			r, err := a.autoStore().DisableRule(ref)
			if err != nil {
				return det("No pude: " + err.Error())
			}
			return det("Desactivada: " + automations.Describe(r))
		case "ejecuta":
			ex, err := a.autoStore().Execute(ref)
			if err != nil {
				return det("No pude: " + err.Error())
			}
			return det("Automatización ejecutada (descripción segura, sin shell): " + ex.Description)
		case "borra":
			r, err := a.autoStore().DeleteRule(ref)
			if err != nil {
				return det("No pude: " + err.Error())
			}
			return det("Automatización borrada: " + r.Name)
		}
	}
	return Reply{}, false
}

func describeEvents(label string, evs []agenda.Event) string {
	if len(evs) == 0 {
		return label + " no tienes eventos en la agenda local 🗓️."
	}
	var b strings.Builder
	b.WriteString(label + ":\n")
	for _, e := range evs {
		fmt.Fprintf(&b, "• %s %s (%s)\n", e.Start.Format("2006-01-02 15:04"), e.Title, e.ID)
	}
	return strings.TrimSpace(b.String())
}

func parseWhen(rest string) (time.Time, string) {
	loc, _ := time.LoadLocation(envOrTZ())
	now := time.Now().In(loc)
	low := normLow(rest)
	day := now
	title := rest
	if strings.Contains(low, "manana") || strings.Contains(low, "mañana") {
		day = now.AddDate(0, 0, 1)
		title = regexp.MustCompile(`(?i)\b(mañana|manana)\b`).ReplaceAllString(title, "")
	} else if strings.Contains(low, "hoy") {
		title = regexp.MustCompile(`(?i)\bhoy\b`).ReplaceAllString(title, "")
	}
	hour, min := 9, 0
	if m := regexp.MustCompile(`a las (\d{1,2})(?::(\d{2}))?`).FindStringSubmatch(low); m != nil {
		hour, _ = strconv.Atoi(m[1])
		if m[2] != "" {
			min, _ = strconv.Atoi(m[2])
		}
		title = regexp.MustCompile(`(?i)a las \d{1,2}(:\d{2})?`).ReplaceAllString(title, "")
	}
	title = strings.TrimSpace(strings.Join(strings.Fields(title), " "))
	return time.Date(day.Year(), day.Month(), day.Day(), hour, min, 0, 0, loc), title
}

func (a *Agent) docStore() *documents.Store {
	if a.Documents == nil {
		a.Documents = documents.FromEnv(a.LedgerPath)
	}
	return a.Documents
}
func (a *Agent) projectStore() *project.Store {
	if a.Projects == nil {
		a.Projects = project.FromEnv(a.LedgerPath)
	}
	return a.Projects
}
func (a *Agent) agendaStore() *agenda.Store {
	if a.Agenda == nil {
		a.Agenda = agenda.FromEnv(a.LedgerPath)
		// El reloj de la agenda lleva la zona del dueño, igual que
		// parseWhen: si no, en un servidor UTC el domingo en la
		// tarde en Bogotá ya es lunes en UTC y «agenda semana»
		// busca en la semana equivocada (CI en rojo 2026-12-20).
		if loc, err := time.LoadLocation(envOrTZ()); err == nil {
			a.Agenda.Now = func() time.Time { return time.Now().In(loc) }
		}
	}
	return a.Agenda
}
func (a *Agent) mailStore() *mailbox.Store {
	if a.Mailbox == nil {
		a.Mailbox = mailbox.FromEnv(a.LedgerPath)
	}
	return a.Mailbox
}
func (a *Agent) autoStore() *automations.Store {
	if a.Automations == nil {
		a.Automations = automations.FromEnv(a.LedgerPath)
	}
	return a.Automations
}

package agent

// Cableado ola 1 + casework (0 tokens, local, determinista):
//   expediente en /ruta · cronología del expediente en /ruta
//   plazos del expediente en /ruta · evidencias de <término> en /ruta
//   contradicciones del expediente en /ruta
//   cola de misiones · agrega misión S|M|L <título> · siguiente misión
//   verifica doi 10.xxxx/yyyy
//   estado de continuidad · respaldos de memoria
//   hash de /ruta/archivo
// Sin ruta, el expediente usa CHASE_CASEWORK_DIR; si tampoco existe,
// Chase explica el uso en vez de adivinar una carpeta. Nunca lee
// fuera de la carpeta autorizada (casework.Scan no sigue enlaces
// que escapen) y la continuidad solo reporta existencia, sin volcar
// contenido privado al chat.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/casework"
	"github.com/iglm/chase/internal/missionqueue"
	"github.com/iglm/chase/internal/opsverify"
	"github.com/iglm/chase/internal/recovery"
	"github.com/iglm/chase/internal/research"
)

var ola1PathRe = regexp.MustCompile(`(?i)(?:^|\s)(~/[\w./~-]+|/[\w./~-]+|\./[\w./~-]+)`)

func ola1Path(msg string) string {
	m := ola1PathRe.FindStringSubmatch(msg)
	if m == nil {
		return ""
	}
	p := strings.TrimRight(m[1], ".,;:)")
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(h, p[2:])
		}
	}
	return p
}

func (a *Agent) ola1Answer(msg string) (Reply, bool) {
	low := normLow(msg)
	switch {
	case strings.Contains(low, "expediente") || strings.HasPrefix(low, "cronologia") ||
		strings.HasPrefix(low, "plazos del caso") || strings.HasPrefix(low, "evidencias de "):
		return a.caseworkAnswer(msg, low)
	case low == "cola de misiones" || low == "misiones" || strings.HasPrefix(low, "agrega mision") ||
		strings.HasPrefix(low, "agregar mision") || low == "siguiente mision" ||
		low == "plan de la cola" || low == "cola inteligente" || low == "organiza la cola" ||
		low == "organizar la cola" || low == "que sigue" || low == "que sigue en la cola":
		return a.missionQueueAnswer(msg, low)
	case strings.Contains(low, "verifica doi") || strings.Contains(low, "verificar doi") ||
		strings.HasPrefix(low, "doi "):
		return a.doiAnswer(msg, low)
	case low == "estado de continuidad" || low == "respaldos de memoria" ||
		low == "orden de reanudacion":
		return a.recoveryAnswer(low)
	case strings.HasPrefix(low, "hash de ") || strings.HasPrefix(low, "sha256 de "):
		return a.opsVerifyAnswer(msg)
	}
	return Reply{}, false
}

func (a *Agent) caseworkAnswer(msg, low string) (Reply, bool) {
	root := ola1Path(msg)
	if root == "" {
		root = os.Getenv("CHASE_CASEWORK_DIR")
	}
	if root == "" {
		return det("🗂 Expediente local (0 tokens): dime la carpeta autorizada, por ejemplo «expediente en /ruta/del/caso», «cronología del expediente en /ruta», «plazos del expediente en /ruta» o «evidencias de radicado en /ruta». También puedes fijar CHASE_CASEWORK_DIR. No leo ninguna carpeta que no me indiques.", "casework")
	}
	idx, err := casework.Scan(root)
	if err != nil {
		return det("🗂 No pude leer la carpeta del expediente "+root+": "+shortErr(err), "casework")
	}
	var b strings.Builder
	switch {
	case strings.Contains(low, "cronologia"):
		evs := idx.Timeline()
		fmt.Fprintf(&b, "🗂 Cronología del expediente (%d hechos fechados, 0 tokens):\n", len(evs))
		for i, e := range evs {
			if i >= 60 {
				fmt.Fprintf(&b, "… y %d más.\n", len(evs)-60)
				break
			}
			fmt.Fprintf(&b, "- %s %s:%d %s\n", e.Date.Format("2006-01-02"), e.Doc, e.Line, e.Text)
		}
	case strings.Contains(low, "plazos"):
		dl := idx.Deadlines(time.Now())
		fmt.Fprintf(&b, "🗂 Plazos próximos del expediente (%d, 0 tokens):\n", len(dl))
		for _, d := range dl {
			fmt.Fprintf(&b, "- %s (en %d días) %s:%d %s\n", d.Date.Format("2006-01-02"), d.DaysLeft, d.Doc, d.Line, d.Text)
		}
	case strings.Contains(low, "contradicciones"):
		cf := idx.Conflicts()
		fmt.Fprintf(&b, "🗂 Contradicciones del expediente (%d claves, no escojo una en silencio):\n", len(cf))
		for _, c := range cf {
			fmt.Fprintf(&b, "- %s: %d valores distintos\n", c.Key, len(c.Values))
			for v, evs := range c.Values {
				for _, e := range evs {
					fmt.Fprintf(&b, "  · %q en %s:%d\n", v, e.Doc, e.Line)
				}
			}
		}
	case strings.HasPrefix(low, "evidencias de "):
		term := strings.TrimSpace(msg[len("evidencias de "):])
		if p := ola1Path(msg); p != "" {
			term = strings.TrimSpace(strings.Replace(term, "en "+p, "", 1))
			term = strings.TrimSpace(strings.TrimSuffix(term, " en"))
		}
		hits := idx.Find(strings.Fields(term)...)
		fmt.Fprintf(&b, "🗂 Evidencias de «%s» (%d líneas con fuente exacta, 0 tokens):\n", term, len(hits))
		for i, h := range hits {
			if i >= 40 {
				fmt.Fprintf(&b, "… y %d más.\n", len(hits)-40)
				break
			}
			fmt.Fprintf(&b, "- %s:%d %s\n", h.Doc, h.Line, h.Text)
		}
	default:
		b.WriteString("🗂 " + idx.Summary(time.Now()))
	}
	return det(strings.TrimSpace(b.String()), "casework")
}

func (a *Agent) missionQueuePath() string {
	if p := os.Getenv("CHASE_MISSION_QUEUE"); p != "" {
		return p
	}
	if a.LedgerPath != "" {
		return filepath.Join(filepath.Dir(a.LedgerPath), "cola-misiones.json")
	}
	if a.Cerebro != "" {
		return filepath.Join(a.Cerebro, "cola-misiones.json")
	}
	return "cola-misiones.json"
}

func (a *Agent) missionQueueAnswer(msg, low string) (Reply, bool) {
	q := &missionqueue.Queue{Path: a.missionQueuePath()}
	if strings.HasPrefix(low, "agrega mision") || strings.HasPrefix(low, "agregar mision") {
		rest := strings.Fields(msg)
		// agrega misión S|M|L título...
		if len(rest) < 4 {
			return det("🧭 Uso: «agrega misión S título corto» (S, M o L según tamaño). Queda registrada antes de ejecutarse, 0 tokens.", "missionqueue")
		}
		size := missionqueue.Size(strings.ToUpper(rest[2]))
		if !size.Valid() {
			return det("🧭 El tamaño debe ser S, M o L. Ejemplo: «agrega misión M revisar el informe».", "missionqueue")
		}
		m, err := q.Enqueue(strings.Join(rest[3:], " "), size)
		if err != nil {
			return det("🧭 No pude registrar la misión: "+shortErr(err), "missionqueue")
		}
		return det(fmt.Sprintf("🧭 Misión %s registrada (%s, %s): %s. Verificada releyendo la cola.", m.ID, m.Size, m.State, m.Title), "missionqueue")
	}
	if low == "plan de la cola" || low == "cola inteligente" ||
		low == "organiza la cola" || low == "organizar la cola" {
		plan, err := q.Plan()
		if err != nil {
			return det("🧭 No pude organizar la cola: "+shortErr(err), "missionqueue")
		}
		return det(plan.Explain(), "missionqueue")
	}
	if low == "siguiente mision" || low == "que sigue" || low == "que sigue en la cola" {
		step, ok, err := q.NextSmart()
		if err == nil && ok {
			m := step.Mission
			return det(fmt.Sprintf("🧭 Siguiente misión: %s (%s, %s) %s — %s. Dime «plan de la cola» y te muestro el orden completo con el porqué.", m.ID, m.Size, m.State, m.Title, step.Reason), "missionqueue")
		}
		m, ok, err := q.Next()
		if err != nil {
			return det("🧭 No pude leer la cola: "+shortErr(err), "missionqueue")
		}
		if !ok {
			return det("🧭 No hay misión siguiente: la cola está vacía o todo está completado/bloqueado.", "missionqueue")
		}
		return det(fmt.Sprintf("🧭 Siguiente misión: %s (%s, %s) %s", m.ID, m.Size, m.State, m.Title), "missionqueue")
	}
	counts, err := q.Counts()
	if err != nil {
		return det("🧭 No pude leer la cola: "+shortErr(err), "missionqueue")
	}
	ms, err := q.List("")
	if err != nil {
		return det("🧭 No pude listar la cola: "+shortErr(err), "missionqueue")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🧭 Cola de misiones S/M/L (0 tokens): %d pendiente(s), %d en progreso, %d pausada(s), %d completada(s), %d bloqueada(s).\n",
		counts[missionqueue.Pendiente], counts[missionqueue.EnProgreso], counts[missionqueue.Pausada],
		counts[missionqueue.Completada], counts[missionqueue.Bloqueada])
	for i, m := range ms {
		if i >= 30 {
			fmt.Fprintf(&b, "… y %d más.\n", len(ms)-30)
			break
		}
		fmt.Fprintf(&b, "- %s [%s/%s] %s\n", m.ID, m.Size, m.State, m.Title)
	}
	return det(strings.TrimSpace(b.String()), "missionqueue")
}

func (a *Agent) doiAnswer(msg, low string) (Reply, bool) {
	fields := strings.Fields(msg)
	raw := ""
	for _, f := range fields {
		if strings.Contains(f, "10.") && strings.Contains(f, "/") {
			raw = strings.Trim(f, "¿?¡!.,;()")
		}
	}
	if raw == "" {
		return det("🔬 Uso: «verifica doi 10.xxxx/yyyy». Normalizo el DOI localmente (0 tokens); la verificación contra Crossref/editorial se hace con red y nunca cito de memoria.", "research")
	}
	doi, err := research.NormalizeDOI(raw)
	if err != nil {
		return det("🔬 DOI inválido: "+shortErr(err)+". No lo cito hasta corregirlo y verificarlo contra la fuente.", "research")
	}
	return det(fmt.Sprintf("🔬 DOI normalizado: %s\nEnlace canónico: https://doi.org/%s\nEstado: formato válido, aún sin verificar contra Crossref/editorial en esta corrida local (0 tokens). No lo presentes como cita verificada hasta contrastar título, autores y año con el registro real.", doi, doi), "research")
}

func (a *Agent) recoveryAnswer(low string) (Reply, bool) {
	root := os.Getenv("CHASE_MEMORY_DIR")
	if root == "" {
		if h, err := os.UserHomeDir(); err == nil {
			root = filepath.Join(h, "memory")
		}
	}
	layout := recovery.Layout{Root: root, Instance: os.Getenv("MUSE_INSTANCE")}
	var b strings.Builder
	b.WriteString("♻️ Continuidad (solo existencia, sin volcar contenido; 0 tokens):\n")
	for _, p := range layout.ResumeOrder() {
		mark := "presente"
		if _, err := os.Stat(p); err != nil {
			mark = "ausente"
		}
		fmt.Fprintf(&b, "- %s: %s\n", p, mark)
	}
	backups, err := layout.ListBackups()
	if err == nil {
		fmt.Fprintf(&b, "Respaldos inmutables: %d", len(backups))
		if len(backups) > 0 {
			fmt.Fprintf(&b, " (último: %s)", backups[len(backups)-1])
		}
		b.WriteString(".\n")
	}
	return det(strings.TrimSpace(b.String()), "recovery")
}

func (a *Agent) opsVerifyAnswer(msg string) (Reply, bool) {
	p := ola1Path(msg)
	if p == "" {
		return det("🔐 Uso: «hash de /ruta/archivo». Calculo el SHA-256 local (0 tokens) como evidencia verificable.", "opsverify")
	}
	ev, err := opsverify.EvidenceFor(p, "hash pedido en chat")
	if err != nil {
		return det("🔐 No pude leer "+p+": "+shortErr(err), "opsverify")
	}
	return det(fmt.Sprintf("🔐 SHA-256 de %s:\n%s\nEvidencia lista para adjuntar a una misión; quien produce no se aprueba a sí mismo.", ev.Path, ev.SHA256), "opsverify")
}

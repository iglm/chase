// Package meeting is Chase's local meeting mode, harvesting the
// method (not the program) of local meeting notes: no bot joins
// the call, recording is visible and consent-based, transcription
// is a separate local auxiliary step, and the acta is produced
// locally with deterministic rules or the already-configured
// model. Nothing is uploaded or shared automatically.
package meeting

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

type Session struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Started   time.Time `json:"started"`
	Consent   bool      `json:"consent"`
	Recording bool      `json:"recording"`
	Chunks    []string  `json:"chunks"`
	Closed    bool      `json:"closed"`
}

type Store struct{ Dir string }

func NewStore(cerebro string) Store {
	if cerebro == "" {
		cerebro = "."
	}
	return Store{Dir: filepath.Join(cerebro, "reuniones")}
}

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else if b.Len() > 0 {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "reunion"
	}
	if len(out) > 48 {
		out = out[:48]
	}
	return out
}

func (s Store) path(id string) string   { return filepath.Join(s.Dir, id+".json") }
func (s Store) mdPath(id string) string { return filepath.Join(s.Dir, id+".md") }
func (s Store) activePath() string      { return filepath.Join(s.Dir, ".activa.json") }

func (s Store) save(sess Session) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path(sess.ID), data, 0o600); err != nil {
		return err
	}
	if sess.Recording && !sess.Closed {
		return os.WriteFile(s.activePath(), data, 0o600)
	}
	_ = os.Remove(s.activePath())
	return nil
}

func (s Store) Active() (Session, bool) {
	data, err := os.ReadFile(s.activePath())
	if err != nil {
		return Session{}, false
	}
	var sess Session
	if json.Unmarshal(data, &sess) != nil || sess.Closed {
		return Session{}, false
	}
	return sess, true
}

// Start requires explicit consent. Recording state is visible in
// every reply and in the .activa.json marker; never hidden.
func (s Store) Start(title string, consent bool, now time.Time) (Session, error) {
	if !consent {
		return Session{}, fmt.Errorf("no empiezo a grabar sin consentimiento claro de las personas presentes; dime «empieza reunión con consentimiento de todos» cuando lo tengas")
	}
	if title == "" {
		title = "Reunión"
	}
	sess := Session{
		ID:    now.Format("20060102-150405") + "-" + slug(title),
		Title: title, Started: now, Consent: true, Recording: true,
	}
	return sess, s.save(sess)
}

func (s Store) AddChunk(text string) (Session, error) {
	sess, ok := s.Active()
	if !ok {
		return Session{}, fmt.Errorf("no hay reunión activa; empieza con «empieza reunión con consentimiento de todos»")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return sess, fmt.Errorf("transcripción vacía; pega o dicta el fragmento")
	}
	sess.Chunks = append(sess.Chunks, text)
	return sess, s.save(sess)
}

var (
	agreeRe = regexp.MustCompile(`(?i)\b(acordamos|acuerdo|decidimos|queda definido|se aprueba)\b`)
	taskRe  = regexp.MustCompile(`(?i)\b(tarea|pendiente|hay que|debe|encargad[oa]|responsable)\b`)
	dateRe  = regexp.MustCompile(`(?i)\b(\d{1,2}[/-]\d{1,2}([/-]\d{2,4})?|mañana|hoy|el lunes|el martes|el miércoles|el jueves|el viernes|el sábado|el domingo|esta semana|la próxima semana)\b`)
	ownerRe = regexp.MustCompile(`(?i)\b(responsable|encargad[oa])\s*[:\-]?\s*([A-ZÁÉÍÓÚÑ][\p{L}]+(?:\s+[A-ZÁÉÍÓÚÑ][\p{L}]+)?)`)
)

// Acta builds the local acta deterministically from transcript
// chunks: summary, agreements, owners, dates and tasks. A model
// may polish later, but the acta never depends on cloud.
func Acta(sess Session) string {
	transcript := strings.Join(sess.Chunks, "\n")
	sentences := splitSentences(transcript)
	var agreements, tasks, dates, owners []string
	seenOwner := map[string]bool{}
	for _, sent := range sentences {
		if agreeRe.MatchString(sent) {
			agreements = append(agreements, sent)
		}
		if taskRe.MatchString(sent) {
			tasks = append(tasks, sent)
		}
		if m := dateRe.FindString(sent); m != "" {
			dates = append(dates, m+" — "+sent)
		}
		if m := ownerRe.FindStringSubmatch(sent); len(m) == 3 && !seenOwner[m[2]] {
			seenOwner[m[2]] = true
			owners = append(owners, m[2])
		}
	}
	summary := "Sin transcripción todavía."
	if len(sentences) > 0 {
		n := 3
		if len(sentences) < n {
			n = len(sentences)
		}
		summary = strings.Join(sentences[:n], " ")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Acta — %s\n\nFecha: %s\nConsentimiento: sí, declarado al empezar. Grabación local visible; sin bot en la llamada y sin nube.\n\n", sess.Title, sess.Started.Format("2006-01-02 15:04"))
	b.WriteString("## Resumen\n\n" + summary + "\n\n")
	writeList(&b, "Acuerdos", agreements, "Sin acuerdos detectados en la transcripción.")
	writeList(&b, "Responsables", owners, "Sin responsables nombrados en la transcripción.")
	writeList(&b, "Fechas", dates, "Sin fechas detectadas en la transcripción.")
	writeList(&b, "Tareas", tasks, "Sin tareas detectadas en la transcripción.")
	b.WriteString("## Transcripción local\n\n" + transcript + "\n")
	return b.String()
}

func writeList(b *strings.Builder, title string, items []string, empty string) {
	b.WriteString("## " + title + "\n\n")
	if len(items) == 0 {
		b.WriteString(empty + "\n\n")
		return
	}
	for _, it := range items {
		b.WriteString("- " + it + "\n")
	}
	b.WriteString("\n")
}

func splitSentences(text string) []string {
	parts := regexp.MustCompile(`[.\n;]+`).Split(text, -1)
	out := []string{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if len([]rune(p)) >= 8 {
			out = append(out, p)
		}
	}
	return out
}

func (s Store) Close() (Session, string, error) {
	sess, ok := s.Active()
	if !ok {
		return Session{}, "", fmt.Errorf("no hay reunión activa para cerrar")
	}
	sess.Recording = false
	sess.Closed = true
	acta := Acta(sess)
	if err := s.save(sess); err != nil {
		return sess, "", err
	}
	if err := os.WriteFile(s.mdPath(sess.ID), []byte(acta), 0o600); err != nil {
		return sess, "", err
	}
	return sess, acta, nil
}

// Search queries local meeting memory (Markdown actas) only.
func (s Store) Search(query string) ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	terms := strings.Fields(strings.ToLower(query))
	var hits []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.Dir, e.Name()))
		if err != nil {
			continue
		}
		low := strings.ToLower(string(data))
		ok := true
		for _, t := range terms {
			if !strings.Contains(low, t) {
				ok = false
				break
			}
		}
		if ok {
			hits = append(hits, e.Name())
		}
	}
	sort.Strings(hits)
	return hits, nil
}

func Transparency() string {
	return "Modo reunión local: no entra ningún bot a la llamada, no grabo a escondidas y no subo nada a la nube. La grabación solo empieza con consentimiento claro y queda indicada como activa. La transcripción es un paso auxiliar separado: dictado del dispositivo, transcripción local si tu equipo la trae, o fragmentos que pegues; en celular no prometo transcripción en vivo sin medirla, así que el camino honesto es por lotes. El acta se arma en tu equipo con reglas deterministas o con el modelo que ya tengas configurado, y queda guardada local y portable en tu carpeta de reuniones."
}

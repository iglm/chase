// Package mailbox is Chase's LOCAL mail desk, with hard limits the
// owner can read in Permissions:
//
//   - It only reads .eml/.mbox files that already exist on this
//     machine and that the caller names explicitly (see parse.go).
//   - Drafts and templates live in one local JSON file.
//   - It NEVER sends mail: there is no send function, no SMTP, no
//     network code and no credential field anywhere in the package.
//     A draft stays a draft until the owner copies it into their
//     own mail app and sends it themselves.
//
// Persistence mirrors internal/notes: one JSON document guarded by
// statefile (cross-process file lock, atomic temp+rename write at
// 0600, schema_version stamp; a file from a newer Chase fails
// closed). Every operation is deterministic and costs 0 tokens.
package mailbox

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/statefile"
)

// SchemaVersion is the on-disk format version this package writes.
const SchemaVersion = 1

// Permissions is the package's contract in one owner-readable
// sentence. The agent should relay it verbatim when the owner asks
// what Chase can do with mail.
const Permissions = "Correo local de Chase: solo lee archivos .eml/.mbox locales que el dueño indique; " +
	"los borradores y las plantillas viven en un JSON local; nunca envía correo, " +
	"no pide ni guarda credenciales y no usa la red. Un borrador nunca se convierte en envío desde este paquete."

// PermissionsText returns Permissions (a function so callers do not
// have to know whether it is a const or computed).
func PermissionsText() string { return Permissions }

// Sentinel errors; wrap-check with errors.Is. Messages are in
// Spanish because the agent can relay them almost verbatim.
var (
	ErrNotFound  = errors.New("mailbox: no encontrado")
	ErrAmbiguous = errors.New("mailbox: referencia ambigua")
	ErrInvalid   = errors.New("mailbox: dato inválido")
)

const (
	maxDrafts       = 2000
	maxTemplates    = 500
	maxSubjectRunes = 300
	maxBodyRunes    = 20000
	maxNameRunes    = 120
	maxRecipients   = 50
)

// DraftStatus has exactly one value. There is no "enviado" state
// because this package cannot send; inventing the state would be a
// lie waiting to happen.
type DraftStatus string

const DraftBorrador DraftStatus = "borrador"

// Draft is one local draft. To/Cc are validated addresses kept as
// text; nothing here can deliver them anywhere.
type Draft struct {
	ID         string      `json:"id"`
	To         []string    `json:"para,omitempty"`
	Cc         []string    `json:"cc,omitempty"`
	Subject    string      `json:"asunto,omitempty"`
	Body       string      `json:"cuerpo,omitempty"`
	TemplateID string      `json:"plantilla_id,omitempty"`
	Status     DraftStatus `json:"estado"` // always borrador
	CreatedAt  time.Time   `json:"creado"`
	UpdatedAt  time.Time   `json:"actualizado"`
	Seq        int64       `json:"seq"`
}

// DraftInput is what CreateDraft needs. A draft may be incomplete
// (no recipients yet), but not completely empty: subject or body
// must carry something.
type DraftInput struct {
	To         []string
	Cc         []string
	Subject    string
	Body       string
	TemplateID string
}

// DraftPatch edits a draft; nil fields stay untouched.
type DraftPatch struct {
	To      *[]string
	Cc      *[]string
	Subject *string
	Body    *string
}

// Template is a reusable subject/body pair with {{placeholders}},
// e.g. "Hola {{nombre}}, la visita queda para el {{fecha}}".
type Template struct {
	ID        string    `json:"id"`
	Name      string    `json:"nombre"`
	Subject   string    `json:"asunto,omitempty"`
	Body      string    `json:"cuerpo,omitempty"`
	CreatedAt time.Time `json:"creada"`
	UpdatedAt time.Time `json:"actualizada"`
	Seq       int64     `json:"seq"`
}

// TemplateInput is what CreateTemplate needs. Name is unique
// (accent/case-insensitive).
type TemplateInput struct {
	Name    string
	Subject string
	Body    string
}

// Rendered is a template with its placeholders filled. Missing
// lists the placeholders that had no value; they are left intact in
// Subject/Body so the owner sees exactly what still needs filling.
type Rendered struct {
	Subject string
	Body    string
	Missing []string
}

// Store is the mailbox handle. Path is the JSON file with drafts
// and templates; Now is injectable for tests. Reading .eml/.mbox
// files does not need a Store (see ReadFile). Safe for concurrent
// use, including from several Chase processes sharing the file.
type Store struct {
	Path string
	Now  func() time.Time

	mu sync.Mutex
}

// New returns a Store persisting at path (created on first write).
func New(path string) *Store { return &Store{Path: path} }

// FromEnv mirrors notes.FromEnv: CHASE_MAILBOX_PATH wins, otherwise
// mailbox.json next to the given state file (e.g. the ledger).
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_MAILBOX_PATH")
	if p == "" {
		p = filepath.Join(filepath.Dir(statePath), "mailbox.json")
	}
	return New(p)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

type document struct {
	Drafts    []Draft    `json:"borradores"`
	Templates []Template `json:"plantillas"`
	NextSeq   int64      `json:"siguiente_seq"`
}

func (d *document) normalize() {
	if d.Drafts == nil {
		d.Drafts = []Draft{}
	}
	if d.Templates == nil {
		d.Templates = []Template{}
	}
	for _, dr := range d.Drafts {
		if dr.Seq >= d.NextSeq {
			d.NextSeq = dr.Seq + 1
		}
	}
	for _, tp := range d.Templates {
		if tp.Seq >= d.NextSeq {
			d.NextSeq = tp.Seq + 1
		}
	}
	if d.NextSeq < 1 {
		d.NextSeq = 1
	}
}

func (d *document) seq() int64 {
	n := d.NextSeq
	d.NextSeq++
	return n
}

func (d *document) validate() error {
	seen := map[string]bool{}
	for _, dr := range d.Drafts {
		if dr.ID == "" || seen[dr.ID] {
			return fmt.Errorf("%w: borrador con id vacío o duplicado %q", ErrInvalid, dr.ID)
		}
		seen[dr.ID] = true
		if dr.Status != DraftBorrador {
			return fmt.Errorf("%w: borrador %s con estado desconocido %q (solo existe borrador: este paquete nunca envía)", ErrInvalid, dr.ID, dr.Status)
		}
	}
	names := map[string]bool{}
	for _, tp := range d.Templates {
		if tp.ID == "" || seen[tp.ID] {
			return fmt.Errorf("%w: plantilla con id vacío o duplicado %q", ErrInvalid, tp.ID)
		}
		seen[tp.ID] = true
		if strings.TrimSpace(tp.Name) == "" || names[normalize(tp.Name)] {
			return fmt.Errorf("%w: plantilla con nombre vacío o duplicado %q", ErrInvalid, tp.Name)
		}
		names[normalize(tp.Name)] = true
	}
	return nil
}

func (s *Store) load() (*document, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		d := &document{}
		d.normalize()
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		d := &document{}
		d.normalize()
		return d, nil
	}
	if err := statefile.EnsureSupportedSchema(b, SchemaVersion); err != nil {
		return nil, fmt.Errorf("mailbox.json: %w", err)
	}
	d := &document{}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("mailbox.json corrupto: %w", err)
	}
	d.normalize()
	if err := d.validate(); err != nil {
		return nil, fmt.Errorf("mailbox.json: %w", err)
	}
	return d, nil
}

func (s *Store) save(d *document) error {
	d.normalize()
	b, err := statefile.MarshalWithSchemaVersion(SchemaVersion, d)
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

func (s *Store) mutate(fn func(d *document) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		d, err := s.load()
		if err != nil {
			return err
		}
		before, _ := json.Marshal(d)
		if err := fn(d); err != nil {
			return err
		}
		after, _ := json.Marshal(d)
		if string(before) == string(after) {
			return nil
		}
		return s.save(d)
	})
}

func (s *Store) read() (*document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func newID(prefix string, taken func(string) bool) string {
	for {
		var buf [6]byte
		if _, err := rand.Read(buf[:]); err != nil {
			id := fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
			if !taken(id) {
				return id
			}
			continue
		}
		id := prefix + "-" + hex.EncodeToString(buf[:])
		if !taken(id) {
			return id
		}
	}
}

func (d *document) idTaken(id string) bool {
	for _, dr := range d.Drafts {
		if dr.ID == id {
			return true
		}
	}
	for _, tp := range d.Templates {
		if tp.ID == id {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Text normalization and validation
// ---------------------------------------------------------------------

var accentFold = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
)

// normalize folds a string for comparison: lowercase, accents
// stripped, punctuation turned into spaces, whitespace collapsed.
func normalize(s string) string {
	folded := accentFold.Replace(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	space := false
	for _, r := range folded {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			space = false
		} else if !space && b.Len() > 0 {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// cleanHeader rejects CR/LF: a subject or address must never smuggle
// extra headers into a message the owner later pastes into their
// mail app.
func cleanHeader(field, s string, maxRunes int) (string, error) {
	if strings.ContainsAny(s, "\r\n") {
		return "", fmt.Errorf("%w: %s no puede llevar saltos de línea", ErrInvalid, field)
	}
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > maxRunes {
		return "", fmt.Errorf("%w: %s demasiado largo (máx %d caracteres)", ErrInvalid, field, maxRunes)
	}
	return s, nil
}

func cleanBody(s string) (string, error) {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"))
	if len([]rune(s)) > maxBodyRunes {
		return "", fmt.Errorf("%w: cuerpo demasiado largo (máx %d caracteres)", ErrInvalid, maxBodyRunes)
	}
	return s, nil
}

// cleanAddresses validates recipients as real mail addresses and
// returns them in canonical "Nombre <correo>" / "correo" form,
// deduplicated by address.
func cleanAddresses(field string, in []string) ([]string, error) {
	if len(in) > maxRecipients {
		return nil, fmt.Errorf("%w: demasiados destinatarios en %s (máx %d)", ErrInvalid, field, maxRecipients)
	}
	var out []string
	seen := map[string]bool{}
	for _, raw := range in {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if strings.ContainsAny(raw, "\r\n") {
			return nil, fmt.Errorf("%w: destinatario en %s con salto de línea", ErrInvalid, field)
		}
		addr, err := mail.ParseAddress(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: destinatario inválido en %s: %q", ErrInvalid, field, raw)
		}
		key := strings.ToLower(addr.Address)
		if seen[key] {
			continue
		}
		seen[key] = true
		if addr.Name == "" {
			out = append(out, addr.Address)
		} else {
			out = append(out, addr.String())
		}
	}
	return out, nil
}

func validateDraftInput(in DraftInput) (DraftInput, error) {
	to, err := cleanAddresses("para", in.To)
	if err != nil {
		return DraftInput{}, err
	}
	cc, err := cleanAddresses("cc", in.Cc)
	if err != nil {
		return DraftInput{}, err
	}
	subject, err := cleanHeader("asunto", in.Subject, maxSubjectRunes)
	if err != nil {
		return DraftInput{}, err
	}
	body, err := cleanBody(in.Body)
	if err != nil {
		return DraftInput{}, err
	}
	if subject == "" && body == "" {
		return DraftInput{}, fmt.Errorf("%w: el borrador necesita asunto o cuerpo", ErrInvalid)
	}
	tpl := strings.TrimSpace(in.TemplateID)
	if strings.ContainsAny(tpl, "\r\n") {
		return DraftInput{}, fmt.Errorf("%w: plantilla_id inválido", ErrInvalid)
	}
	return DraftInput{To: to, Cc: cc, Subject: subject, Body: body, TemplateID: tpl}, nil
}

var placeholderRe = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.\-]+)\s*\}\}`)

// Placeholders lists the {{keys}} a text uses, in first-seen order.
func Placeholders(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range placeholderRe.FindAllStringSubmatch(text, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

func validatePlaceholders(field, text string) error {
	// Every "{{" must open a well-formed placeholder; a dangling one
	// would reach the owner as literal braces in their mail.
	if strings.Count(text, "{{") != len(placeholderRe.FindAllString(text, -1)) {
		return fmt.Errorf("%w: %s lleva un marcador {{...}} mal cerrado (usa {{nombre}})", ErrInvalid, field)
	}
	return nil
}

func validateTemplateInput(in TemplateInput) (TemplateInput, error) {
	name, err := cleanHeader("nombre de plantilla", in.Name, maxNameRunes)
	if err != nil {
		return TemplateInput{}, err
	}
	if name == "" {
		return TemplateInput{}, fmt.Errorf("%w: la plantilla necesita nombre", ErrInvalid)
	}
	subject, err := cleanHeader("asunto", in.Subject, maxSubjectRunes)
	if err != nil {
		return TemplateInput{}, err
	}
	body, err := cleanBody(in.Body)
	if err != nil {
		return TemplateInput{}, err
	}
	if subject == "" && body == "" {
		return TemplateInput{}, fmt.Errorf("%w: la plantilla necesita asunto o cuerpo", ErrInvalid)
	}
	if err := validatePlaceholders("el asunto", subject); err != nil {
		return TemplateInput{}, err
	}
	if err := validatePlaceholders("el cuerpo", body); err != nil {
		return TemplateInput{}, err
	}
	return TemplateInput{Name: name, Subject: subject, Body: body}, nil
}

// ---------------------------------------------------------------------
// Drafts
// ---------------------------------------------------------------------

// CreateDraft stores a new local draft (estado borrador, always).
// It does not and cannot send anything.
func (s *Store) CreateDraft(in DraftInput) (Draft, error) {
	clean, err := validateDraftInput(in)
	if err != nil {
		return Draft{}, err
	}
	var out Draft
	err = s.mutate(func(d *document) error {
		if clean.TemplateID != "" {
			found := false
			for _, tp := range d.Templates {
				if tp.ID == clean.TemplateID {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%w: plantilla %q", ErrNotFound, clean.TemplateID)
			}
		}
		if len(d.Drafts) >= maxDrafts {
			return fmt.Errorf("%w: demasiados borradores (máx %d); borra los viejos", ErrInvalid, maxDrafts)
		}
		now := s.now()
		out = Draft{
			ID: newID("b", d.idTaken), To: clean.To, Cc: clean.Cc,
			Subject: clean.Subject, Body: clean.Body, TemplateID: clean.TemplateID,
			Status: DraftBorrador, CreatedAt: now, UpdatedAt: now, Seq: d.seq(),
		}
		d.Drafts = append(d.Drafts, out)
		return nil
	})
	return out, err
}

// findDraft resolves an id or unambiguous subject fragment.
func findDraft(d *document, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia del borrador", ErrInvalid)
	}
	for i, dr := range d.Drafts {
		if dr.ID == ref {
			return i, nil
		}
	}
	want := normalize(ref)
	var exact, partial []int
	for i, dr := range d.Drafts {
		switch {
		case normalize(dr.Subject) == want && want != "":
			exact = append(exact, i)
		case want != "" && strings.Contains(normalize(dr.Subject+" "+dr.Body), want):
			partial = append(partial, i)
		}
	}
	pick := exact
	if len(pick) == 0 {
		pick = partial
	}
	switch len(pick) {
	case 1:
		return pick[0], nil
	case 0:
		return -1, fmt.Errorf("%w: ningún borrador coincide con %q", ErrNotFound, ref)
	default:
		var names []string
		for _, i := range pick {
			names = append(names, fmt.Sprintf("%s (%s)", d.Drafts[i].ID, preview(d.Drafts[i].Subject)))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d borradores: %s", ErrAmbiguous, ref, len(pick), strings.Join(names, "; "))
	}
}

func preview(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return string(r)
}

// GetDraft returns one draft by id or unambiguous fragment.
func (s *Store) GetDraft(ref string) (Draft, error) {
	d, err := s.read()
	if err != nil {
		return Draft{}, err
	}
	i, err := findDraft(d, ref)
	if err != nil {
		return Draft{}, err
	}
	return d.Drafts[i], nil
}

// ListDrafts returns drafts newest-first. A non-empty query filters
// by accent/case-insensitive substring over subject, body and
// recipients ("busca el borrador de la cotización").
func (s *Store) ListDrafts(query string) ([]Draft, error) {
	d, err := s.read()
	if err != nil {
		return nil, err
	}
	want := normalize(query)
	out := []Draft{}
	for _, dr := range d.Drafts {
		if want != "" {
			hay := normalize(dr.Subject + " " + dr.Body + " " +
				strings.Join(dr.To, " ") + " " + strings.Join(dr.Cc, " "))
			if !strings.Contains(hay, want) {
				continue
			}
		}
		out = append(out, dr)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		}
		return out[i].Seq > out[j].Seq
	})
	return out, nil
}

// UpdateDraft applies a patch to one draft (id or unique fragment).
// The merged result is validated as a whole, so a patch cannot
// empty the draft or smuggle a bad address in.
func (s *Store) UpdateDraft(ref string, patch DraftPatch) (Draft, error) {
	var out Draft
	err := s.mutate(func(d *document) error {
		i, err := findDraft(d, ref)
		if err != nil {
			return err
		}
		merged := DraftInput{
			To: d.Drafts[i].To, Cc: d.Drafts[i].Cc,
			Subject: d.Drafts[i].Subject, Body: d.Drafts[i].Body,
			TemplateID: d.Drafts[i].TemplateID,
		}
		if patch.To != nil {
			merged.To = *patch.To
		}
		if patch.Cc != nil {
			merged.Cc = *patch.Cc
		}
		if patch.Subject != nil {
			merged.Subject = *patch.Subject
		}
		if patch.Body != nil {
			merged.Body = *patch.Body
		}
		clean, err := validateDraftInput(merged)
		if err != nil {
			return err
		}
		dr := &d.Drafts[i]
		if fmt.Sprint(dr.To) == fmt.Sprint(clean.To) && fmt.Sprint(dr.Cc) == fmt.Sprint(clean.Cc) &&
			dr.Subject == clean.Subject && dr.Body == clean.Body {
			out = *dr
			return nil // no-op: do not churn UpdatedAt or the file
		}
		dr.To, dr.Cc, dr.Subject, dr.Body = clean.To, clean.Cc, clean.Subject, clean.Body
		dr.UpdatedAt = s.now()
		dr.Seq = d.seq()
		out = *dr
		return nil
	})
	return out, err
}

// DeleteDraft removes a draft outright and returns what went.
func (s *Store) DeleteDraft(ref string) (Draft, error) {
	var out Draft
	err := s.mutate(func(d *document) error {
		i, err := findDraft(d, ref)
		if err != nil {
			return err
		}
		out = d.Drafts[i]
		d.Drafts = append(d.Drafts[:i], d.Drafts[i+1:]...)
		return nil
	})
	return out, err
}

// ---------------------------------------------------------------------
// Templates
// ---------------------------------------------------------------------

// CreateTemplate stores a template. Re-creating the identical
// template (same name, subject and body) returns the existing one
// with created=false; the same name with different content is an
// error, never a silent overwrite.
func (s *Store) CreateTemplate(in TemplateInput) (template Template, created bool, err error) {
	clean, err := validateTemplateInput(in)
	if err != nil {
		return Template{}, false, err
	}
	err = s.mutate(func(d *document) error {
		for _, tp := range d.Templates {
			if normalize(tp.Name) == normalize(clean.Name) {
				if tp.Subject == clean.Subject && tp.Body == clean.Body {
					template, created = tp, false
					return nil
				}
				return fmt.Errorf("%w: ya existe una plantilla %q con otro contenido; bórrala o usa otro nombre", ErrInvalid, tp.Name)
			}
		}
		if len(d.Templates) >= maxTemplates {
			return fmt.Errorf("%w: demasiadas plantillas (máx %d)", ErrInvalid, maxTemplates)
		}
		now := s.now()
		template = Template{
			ID: newID("p", d.idTaken), Name: clean.Name,
			Subject: clean.Subject, Body: clean.Body,
			CreatedAt: now, UpdatedAt: now, Seq: d.seq(),
		}
		d.Templates = append(d.Templates, template)
		created = true
		return nil
	})
	return template, created, err
}

func findTemplate(d *document, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia de la plantilla", ErrInvalid)
	}
	for i, tp := range d.Templates {
		if tp.ID == ref {
			return i, nil
		}
	}
	want := normalize(ref)
	var exact, partial []int
	for i, tp := range d.Templates {
		switch {
		case normalize(tp.Name) == want && want != "":
			exact = append(exact, i)
		case want != "" && strings.Contains(normalize(tp.Name), want):
			partial = append(partial, i)
		}
	}
	pick := exact
	if len(pick) == 0 {
		pick = partial
	}
	switch len(pick) {
	case 1:
		return pick[0], nil
	case 0:
		return -1, fmt.Errorf("%w: ninguna plantilla coincide con %q", ErrNotFound, ref)
	default:
		var names []string
		for _, i := range pick {
			names = append(names, fmt.Sprintf("%s (%s)", d.Templates[i].ID, d.Templates[i].Name))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d plantillas: %s", ErrAmbiguous, ref, len(pick), strings.Join(names, "; "))
	}
}

// GetTemplate returns one template by id or unambiguous name fragment.
func (s *Store) GetTemplate(ref string) (Template, error) {
	d, err := s.read()
	if err != nil {
		return Template{}, err
	}
	i, err := findTemplate(d, ref)
	if err != nil {
		return Template{}, err
	}
	return d.Templates[i], nil
}

// ListTemplates returns templates by name. A non-empty query
// filters by accent/case-insensitive substring over name, subject
// and body.
func (s *Store) ListTemplates(query string) ([]Template, error) {
	d, err := s.read()
	if err != nil {
		return nil, err
	}
	want := normalize(query)
	out := []Template{}
	for _, tp := range d.Templates {
		if want != "" && !strings.Contains(normalize(tp.Name+" "+tp.Subject+" "+tp.Body), want) {
			continue
		}
		out = append(out, tp)
	}
	sort.Slice(out, func(i, j int) bool {
		return normalize(out[i].Name) < normalize(out[j].Name)
	})
	return out, nil
}

// DeleteTemplate removes a template. Drafts made from it keep their
// text and their plantilla_id as history.
func (s *Store) DeleteTemplate(ref string) (Template, error) {
	var out Template
	err := s.mutate(func(d *document) error {
		i, err := findTemplate(d, ref)
		if err != nil {
			return err
		}
		out = d.Templates[i]
		d.Templates = append(d.Templates[:i], d.Templates[i+1:]...)
		return nil
	})
	return out, err
}

// RenderTemplate fills a template's {{placeholders}} from vars
// (keys match accent/case-insensitively, so "fecha" fills
// {{Fecha}}). Values may not contain CR/LF in the subject line:
// a value with a newline is rejected rather than smuggled into a
// header. Missing placeholders stay visible and are reported.
func (s *Store) RenderTemplate(ref string, vars map[string]string) (Rendered, error) {
	tp, err := s.GetTemplate(ref)
	if err != nil {
		return Rendered{}, err
	}
	return Render(tp, vars)
}

// Render is RenderTemplate over an already-loaded template (pure).
func Render(tp Template, vars map[string]string) (Rendered, error) {
	byKey := map[string]string{}
	for k, v := range vars {
		byKey[normalize(k)] = v
	}
	missing := map[string]bool{}
	fill := func(text string, header bool) (string, error) {
		var fillErr error
		out := placeholderRe.ReplaceAllStringFunc(text, func(m string) string {
			key := placeholderRe.FindStringSubmatch(m)[1]
			val, ok := byKey[normalize(key)]
			if !ok {
				missing[key] = true
				return m
			}
			if header && strings.ContainsAny(val, "\r\n") {
				fillErr = fmt.Errorf("%w: el valor de {{%s}} lleva salto de línea y va en el asunto", ErrInvalid, key)
				return m
			}
			return val
		})
		return out, fillErr
	}
	subject, err := fill(tp.Subject, true)
	if err != nil {
		return Rendered{}, err
	}
	body, err := fill(tp.Body, false)
	if err != nil {
		return Rendered{}, err
	}
	out := Rendered{Subject: subject, Body: body}
	for k := range missing {
		out.Missing = append(out.Missing, k)
	}
	sort.Strings(out.Missing)
	return out, nil
}

// CreateDraftFromTemplate renders a template into a new local draft
// addressed to `to`/`cc`, reporting any placeholders left unfilled.
// The result is a borrador like any other: sending it is the
// owner's manual step in their own mail app, never this package's.
func (s *Store) CreateDraftFromTemplate(ref string, vars map[string]string, to, cc []string) (Draft, []string, error) {
	tp, err := s.GetTemplate(ref)
	if err != nil {
		return Draft{}, nil, err
	}
	rendered, err := Render(tp, vars)
	if err != nil {
		return Draft{}, nil, err
	}
	draft, err := s.CreateDraft(DraftInput{
		To: to, Cc: cc, Subject: rendered.Subject, Body: rendered.Body,
		TemplateID: tp.ID,
	})
	if err != nil {
		return Draft{}, nil, err
	}
	return draft, rendered.Missing, nil
}

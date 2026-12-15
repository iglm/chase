// Package automations is Chase's safe if-then rules: "si son las
// 7:00, entonces dime el clima", "si digo «resumen», entonces
// resume el proyecto café". Safety is structural, not a promise:
//
//   - Actions come from a CLOSED list (recordatorio, nota,
//     resumen_proyecto, clima, rss, trm, estado). There is no
//     "run a command" action and no way to add one by data.
//   - This package imports no os/exec and no shell, and rule
//     parameters are inert text: a texto of "$(rm -rf /)" is stored
//     and quoted back as data, never interpreted.
//   - Execute does not perform the action itself; it stamps the
//     rule as run and returns a Description the agent carries out
//     with its existing deterministic tools (remind, notes, daily).
//
// Rules persist in one local JSON file guarded by statefile
// (cross-process file lock, atomic temp+rename write at 0600,
// schema_version stamp; a file from a newer Chase fails closed).
// Every operation is deterministic and costs 0 tokens.
package automations

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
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
// what an automation can do.
const Permissions = "Automatizaciones seguras de Chase: solo acciones de una lista cerrada " +
	"(recordatorio, nota, resumen de proyecto, clima, rss, trm, estado); " +
	"nunca ejecuta shell ni comandos, y los parámetros son texto inerte que jamás se interpreta."

// PermissionsText returns Permissions.
func PermissionsText() string { return Permissions }

// Sentinel errors; wrap-check with errors.Is. Messages are in
// Spanish because the agent can relay them almost verbatim.
var (
	ErrNotFound  = errors.New("automations: no encontrado")
	ErrAmbiguous = errors.New("automations: referencia ambigua")
	ErrInvalid   = errors.New("automations: dato inválido")
	ErrDisabled  = errors.New("automations: regla desactivada")
)

const (
	maxRules      = 500
	maxNameRunes  = 120
	maxParamRunes = 500
)

// ---------------------------------------------------------------------
// Closed action list
// ---------------------------------------------------------------------

// ActionKind is one of the seven things a rule may ask for. Nothing
// else validates, by construction.
type ActionKind string

const (
	ActionRecordatorio    ActionKind = "recordatorio"
	ActionNota            ActionKind = "nota"
	ActionResumenProyecto ActionKind = "resumen_proyecto"
	ActionClima           ActionKind = "clima"
	ActionRSS             ActionKind = "rss"
	ActionTRM             ActionKind = "trm"
	ActionEstado          ActionKind = "estado"
)

// Actions returns the closed action list, in help-text order.
func Actions() []ActionKind {
	return []ActionKind{
		ActionRecordatorio, ActionNota, ActionResumenProyecto,
		ActionClima, ActionRSS, ActionTRM, ActionEstado,
	}
}

func (a ActionKind) valid() bool {
	for _, x := range Actions() {
		if a == x {
			return true
		}
	}
	return false
}

// ParseActionKind maps owner/agent words onto an ActionKind
// ("resumen de proyecto", "titulares", "dólar"...). Anything
// outside the closed list — "shell", "comando", "borrar archivos" —
// is an error naming the allowed actions.
func ParseActionKind(s string) (ActionKind, error) {
	switch strings.ReplaceAll(normalize(s), " ", "_") {
	case "recordatorio", "recordar", "recuerdame":
		return ActionRecordatorio, nil
	case "nota", "anotar", "apuntar":
		return ActionNota, nil
	case "resumen_proyecto", "resumen_de_proyecto", "proyecto":
		return ActionResumenProyecto, nil
	case "clima", "tiempo", "pronostico":
		return ActionClima, nil
	case "rss", "titulares", "noticias":
		return ActionRSS, nil
	case "trm", "dolar", "tasa_de_cambio":
		return ActionTRM, nil
	case "estado", "resumen_general", "como_vamos":
		return ActionEstado, nil
	}
	return "", fmt.Errorf("%w: acción %q no permitida (lista cerrada: recordatorio, nota, resumen_proyecto, clima, rss, trm, estado)", ErrInvalid, s)
}

// actionParams is the closed parameter schema per action: the only
// keys a rule may carry, and which of them are required.
var actionParams = map[ActionKind]struct {
	allowed  map[string]bool
	required []string
}{
	ActionRecordatorio:    {map[string]bool{"texto": true, "cuando": true}, []string{"texto"}},
	ActionNota:            {map[string]bool{"texto": true, "entidad": true, "tema": true}, []string{"texto"}},
	ActionResumenProyecto: {map[string]bool{"proyecto": true}, []string{"proyecto"}},
	ActionClima:           {map[string]bool{"lugar": true}, nil},
	ActionRSS:             {map[string]bool{"tema": true, "fuente": true}, nil},
	ActionTRM:             {map[string]bool{"moneda": true}, nil},
	ActionEstado:          {map[string]bool{"ambito": true}, nil},
}

// ambitos is the closed list for estado's ambito parameter.
var ambitos = map[string]bool{
	"general": true, "agenda": true, "notas": true,
	"correo": true, "automatizaciones": true,
}

// ValidateActionParams cleans and checks params against the closed
// schema for kind, filling defaults (trm moneda=USD, estado
// ambito=general). Unknown keys, missing required values and
// control characters are errors. Values are data: shell-looking
// text passes through untouched because nothing ever interprets it.
func ValidateActionParams(kind ActionKind, params map[string]string) (map[string]string, error) {
	parsed, err := ParseActionKind(string(kind))
	if err != nil {
		return nil, err
	}
	schema := actionParams[parsed]
	out := map[string]string{}
	for key, value := range params {
		key = strings.ReplaceAll(normalize(key), " ", "_")
		if !schema.allowed[key] {
			allowed := make([]string, 0, len(schema.allowed))
			for k := range schema.allowed {
				allowed = append(allowed, k)
			}
			sort.Strings(allowed)
			return nil, fmt.Errorf("%w: parámetro %q no permitido para %s (permitidos: %s)",
				ErrInvalid, key, parsed, strings.Join(allowed, ", "))
		}
		clean, err := cleanParam(key, value)
		if err != nil {
			return nil, err
		}
		if clean != "" {
			out[key] = clean
		}
	}
	for _, required := range schema.required {
		if out[required] == "" {
			return nil, fmt.Errorf("%w: la acción %s necesita el parámetro %q", ErrInvalid, parsed, required)
		}
	}
	switch parsed {
	case ActionTRM:
		moneda := strings.ToUpper(out["moneda"])
		if moneda == "" {
			moneda = "USD"
		}
		if len(moneda) != 3 || !isLetters(moneda) {
			return nil, fmt.Errorf("%w: moneda %q (usa el código de 3 letras, ej. USD)", ErrInvalid, out["moneda"])
		}
		out["moneda"] = moneda
	case ActionEstado:
		ambito := normalize(out["ambito"])
		if ambito == "" {
			ambito = "general"
		}
		if !ambitos[ambito] {
			return nil, fmt.Errorf("%w: ambito %q (usa general, agenda, notas, correo o automatizaciones)", ErrInvalid, out["ambito"])
		}
		out["ambito"] = ambito
	case ActionRSS:
		if fuente := out["fuente"]; fuente != "" {
			u, err := url.Parse(fuente)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
				return nil, fmt.Errorf("%w: fuente RSS %q (usa una URL http/https sin credenciales)", ErrInvalid, fuente)
			}
		}
	}
	return out, nil
}

func isLetters(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return s != ""
}

func cleanParam(key, value string) (string, error) {
	for _, r := range value {
		if r < 0x20 && r != '\t' {
			return "", fmt.Errorf("%w: el parámetro %q lleva caracteres de control", ErrInvalid, key)
		}
	}
	value = strings.Join(strings.Fields(value), " ")
	if len([]rune(value)) > maxParamRunes {
		return "", fmt.Errorf("%w: el parámetro %q es demasiado largo (máx %d caracteres)", ErrInvalid, key, maxParamRunes)
	}
	return value, nil
}

// ---------------------------------------------------------------------
// Closed trigger list ("si...")
// ---------------------------------------------------------------------

// TriggerKind is one of the closed "si" conditions.
type TriggerKind string

const (
	TriggerManual    TriggerKind = "manual"     // only when the owner asks
	TriggerPalabra   TriggerKind = "palabra"    // owner says the keyword phrase
	TriggerHora      TriggerKind = "hora"       // every day at HH:MM
	TriggerDiaSemana TriggerKind = "dia_semana" // one weekday at HH:MM
	TriggerIntervalo TriggerKind = "intervalo"  // every duration since last run
	TriggerFecha     TriggerKind = "fecha"      // once, at/after an instant
)

// Triggers returns the closed trigger list, in help-text order.
func Triggers() []TriggerKind {
	return []TriggerKind{
		TriggerManual, TriggerPalabra, TriggerHora,
		TriggerDiaSemana, TriggerIntervalo, TriggerFecha,
	}
}

func (t TriggerKind) valid() bool {
	for _, x := range Triggers() {
		if t == x {
			return true
		}
	}
	return false
}

// ParseTriggerKind maps owner/agent words onto a TriggerKind.
func ParseTriggerKind(s string) (TriggerKind, error) {
	switch strings.ReplaceAll(normalize(s), " ", "_") {
	case "manual", "a_mano", "cuando_yo_diga":
		return TriggerManual, nil
	case "palabra", "palabra_clave", "frase":
		return TriggerPalabra, nil
	case "hora", "diaria", "diario", "cada_dia":
		return TriggerHora, nil
	case "dia_semana", "semanal", "cada_semana":
		return TriggerDiaSemana, nil
	case "intervalo", "cada", "periodica", "periodico":
		return TriggerIntervalo, nil
	case "fecha", "una_vez", "vez":
		return TriggerFecha, nil
	}
	return "", fmt.Errorf("%w: condición %q no permitida (lista cerrada: manual, palabra, hora, dia_semana, intervalo, fecha)", ErrInvalid, s)
}

// Trigger is the "si" half of a rule. Only the fields its Kind uses
// may be set; ValidateTrigger rejects the rest so a rule never
// carries a condition nobody reads.
type Trigger struct {
	Kind    TriggerKind `json:"tipo"`
	Time    string      `json:"hora,omitempty"`          // "07:00", for hora/dia_semana
	Weekday string      `json:"dia_semana,omitempty"`    // "lunes".."domingo", for dia_semana
	Every   string      `json:"cada,omitempty"`          // Go duration "6h", for intervalo
	Keyword string      `json:"palabra_clave,omitempty"` // for palabra
	At      *time.Time  `json:"en,omitempty"`            // for fecha
}

var weekdayNames = map[time.Weekday]string{
	time.Monday: "lunes", time.Tuesday: "martes", time.Wednesday: "miércoles",
	time.Thursday: "jueves", time.Friday: "viernes", time.Saturday: "sábado",
	time.Sunday: "domingo",
}

// WeekdayName returns the Spanish name of a weekday ("miércoles").
func WeekdayName(w time.Weekday) string { return weekdayNames[w] }

// ParseWeekday maps "lunes", "mié", "sabado"... onto a time.Weekday.
func ParseWeekday(s string) (time.Weekday, error) {
	switch normalize(s) {
	case "lunes", "lun":
		return time.Monday, nil
	case "martes", "mar":
		return time.Tuesday, nil
	case "miercoles", "mie":
		return time.Wednesday, nil
	case "jueves", "jue":
		return time.Thursday, nil
	case "viernes", "vie":
		return time.Friday, nil
	case "sabado", "sab":
		return time.Saturday, nil
	case "domingo", "dom":
		return time.Sunday, nil
	}
	return 0, fmt.Errorf("%w: día de semana %q (usa lunes, martes, miércoles, jueves, viernes, sábado o domingo)", ErrInvalid, s)
}

func cleanClock(s string) (string, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return "", fmt.Errorf("%w: hora %q (usa HH:MM, ej. 07:00)", ErrInvalid, s)
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return "", fmt.Errorf("%w: hora %q (usa HH:MM, ej. 07:00)", ErrInvalid, s)
	}
	return fmt.Sprintf("%02d:%02d", h, m), nil
}

// ValidateTrigger cleans and checks a trigger against the closed
// list, normalizing hora to HH:MM, dia_semana to its full Spanish
// name and cada to canonical duration form.
func ValidateTrigger(t Trigger) (Trigger, error) {
	kind, err := ParseTriggerKind(string(t.Kind))
	if err != nil {
		return Trigger{}, err
	}
	out := Trigger{Kind: kind}
	// Fields this kind does not use must be empty.
	unused := func(name string, set bool) error {
		if set {
			return fmt.Errorf("%w: la condición %s no usa %s", ErrInvalid, kind, name)
		}
		return nil
	}
	switch kind {
	case TriggerManual:
		for _, check := range []error{
			unused("hora", t.Time != ""), unused("dia_semana", t.Weekday != ""),
			unused("cada", t.Every != ""), unused("palabra_clave", t.Keyword != ""),
			unused("en", t.At != nil),
		} {
			if check != nil {
				return Trigger{}, check
			}
		}
	case TriggerPalabra:
		keyword, err := cleanParam("palabra_clave", t.Keyword)
		if err != nil {
			return Trigger{}, err
		}
		if normalize(keyword) == "" {
			return Trigger{}, fmt.Errorf("%w: la condición palabra necesita palabra_clave", ErrInvalid)
		}
		out.Keyword = keyword
	case TriggerHora, TriggerDiaSemana:
		clock, err := cleanClock(t.Time)
		if err != nil {
			return Trigger{}, err
		}
		out.Time = clock
		if kind == TriggerDiaSemana {
			weekday, err := ParseWeekday(t.Weekday)
			if err != nil {
				return Trigger{}, err
			}
			out.Weekday = WeekdayName(weekday)
		} else if err := unused("dia_semana", t.Weekday != ""); err != nil {
			return Trigger{}, err
		}
	case TriggerIntervalo:
		every, err := time.ParseDuration(strings.TrimSpace(t.Every))
		if err != nil || every < time.Minute || every > 30*24*time.Hour {
			return Trigger{}, fmt.Errorf("%w: cada %q (usa una duración entre 1m y 720h, ej. 6h)", ErrInvalid, t.Every)
		}
		out.Every = every.String()
	case TriggerFecha:
		if t.At == nil || t.At.IsZero() {
			return Trigger{}, fmt.Errorf("%w: la condición fecha necesita el instante en", ErrInvalid)
		}
		at := *t.At
		out.At = &at
	}
	// Cross-check the fields no branch above consumed.
	if kind != TriggerPalabra {
		if err := unused("palabra_clave", t.Keyword != ""); err != nil {
			return Trigger{}, err
		}
	}
	if kind != TriggerIntervalo {
		if err := unused("cada", t.Every != ""); err != nil {
			return Trigger{}, err
		}
	}
	if kind != TriggerFecha {
		if err := unused("en", t.At != nil); err != nil {
			return Trigger{}, err
		}
	}
	if kind != TriggerHora && kind != TriggerDiaSemana {
		if err := unused("hora", t.Time != ""); err != nil {
			return Trigger{}, err
		}
		if err := unused("dia_semana", t.Weekday != ""); err != nil {
			return Trigger{}, err
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------
// Rules
// ---------------------------------------------------------------------

// Rule is one si-entonces automation.
type Rule struct {
	ID        string            `json:"id"`
	Name      string            `json:"nombre"`
	Trigger   Trigger           `json:"si"`
	Action    ActionKind        `json:"entonces"`
	Params    map[string]string `json:"parametros,omitempty"`
	Enabled   bool              `json:"activa"`
	CreatedAt time.Time         `json:"creada"`
	UpdatedAt time.Time         `json:"actualizada"`
	LastRunAt *time.Time        `json:"ultima_ejecucion,omitempty"`
	RunCount  int               `json:"ejecuciones,omitempty"`
	Seq       int64             `json:"seq"`
}

// RuleInput is what CreateRule needs. Enabled nil means activa:
// a rule the owner just dictated should work without a second step.
type RuleInput struct {
	Name    string
	Trigger Trigger
	Action  ActionKind
	Params  map[string]string
	Enabled *bool
}

// RuleFilter selects rules for List. Enabled nil means both states.
type RuleFilter struct {
	Enabled *bool
	Action  ActionKind
	Query   string // substring over nombre/acción/parámetros
}

// Event is what the scheduler/agent observed: the current instant
// and, for palabra rules, what the owner just said.
type Event struct {
	Now     time.Time
	Keyword string
}

// Execution is the result of executing a rule: a description for
// the agent to carry out with its safe tools, plus the rule's
// bookkeeping stamp. Nothing was run by this package.
type Execution struct {
	RuleID      string
	RuleName    string
	Action      ActionKind
	Params      map[string]string
	Description string
	ExecutedAt  time.Time
}

// ValidateRule cleans and checks a whole rule input without
// touching the store, so the agent can fail fast on a parsed phrase.
func ValidateRule(in RuleInput) (RuleInput, error) {
	name, err := cleanParam("nombre", in.Name)
	if err != nil {
		return RuleInput{}, err
	}
	if name == "" || len([]rune(name)) > maxNameRunes {
		return RuleInput{}, fmt.Errorf("%w: la regla necesita un nombre de máx %d caracteres", ErrInvalid, maxNameRunes)
	}
	trigger, err := ValidateTrigger(in.Trigger)
	if err != nil {
		return RuleInput{}, err
	}
	action, err := ParseActionKind(string(in.Action))
	if err != nil {
		return RuleInput{}, err
	}
	params, err := ValidateActionParams(action, in.Params)
	if err != nil {
		return RuleInput{}, err
	}
	return RuleInput{Name: name, Trigger: trigger, Action: action, Params: params, Enabled: in.Enabled}, nil
}

// Describe renders what a rule asks for, in Spanish the agent can
// relay or act on. Parameter values are quoted as data («...»);
// they are never shell, never a command, never interpreted.
func Describe(rule Rule) string {
	p := rule.Params
	switch rule.Action {
	case ActionRecordatorio:
		text := "Crear un recordatorio: «" + p["texto"] + "»"
		if p["cuando"] != "" {
			text += " (cuando: " + p["cuando"] + ")"
		} else {
			text += " (sin hora indicada; pedirla si hace falta)"
		}
		return text + "."
	case ActionNota:
		text := "Guardar una nota: «" + p["texto"] + "»"
		if p["entidad"] != "" || p["tema"] != "" {
			text += " (entidad: " + p["entidad"] + ", tema: " + p["tema"] + ")"
		}
		return text + "."
	case ActionResumenProyecto:
		return "Resumir el proyecto «" + p["proyecto"] + "» con sus tareas y su último avance."
	case ActionClima:
		if p["lugar"] != "" {
			return "Consultar el clima de " + p["lugar"] + " y resumirlo."
		}
		return "Consultar el clima del lugar configurado y resumirlo."
	case ActionRSS:
		text := "Traer titulares RSS"
		if p["tema"] != "" {
			text += " sobre «" + p["tema"] + "»"
		}
		if p["fuente"] != "" {
			text += " de " + p["fuente"]
		}
		return text + " y resumirlos."
	case ActionTRM:
		moneda := p["moneda"]
		if moneda == "" || moneda == "USD" {
			return "Consultar la TRM del dólar (USD/COP) y decirla."
		}
		return "Consultar la tasa de cambio " + moneda + "/COP y decirla."
	case ActionEstado:
		ambito := p["ambito"]
		if ambito == "" {
			ambito = "general"
		}
		return "Resumir el estado " + ambito + "."
	default:
		return "Acción no permitida: " + string(rule.Action) + " (lista cerrada; no ejecutar nada)."
	}
}

// Matches reports whether a rule's "si" holds for an event. It is
// pure and does not check Enabled (Due does). Time-based rules are
// idempotent within their minute: a rule already run in the same
// calendar minute does not match again, so a scheduler polling
// every few seconds cannot fire it twice.
func Matches(rule Rule, ev Event) bool {
	switch rule.Trigger.Kind {
	case TriggerPalabra:
		keyword := normalize(rule.Trigger.Keyword)
		return keyword != "" && strings.Contains(normalize(ev.Keyword), keyword)
	case TriggerHora, TriggerDiaSemana:
		if ev.Now.IsZero() || ev.Now.Format("15:04") != rule.Trigger.Time {
			return false
		}
		if rule.Trigger.Kind == TriggerDiaSemana {
			weekday, err := ParseWeekday(rule.Trigger.Weekday)
			if err != nil || ev.Now.Weekday() != weekday {
				return false
			}
		}
		return !ranInSameMinute(rule, ev.Now)
	case TriggerIntervalo:
		if ev.Now.IsZero() {
			return false
		}
		every, err := time.ParseDuration(rule.Trigger.Every)
		if err != nil || every <= 0 {
			return false
		}
		return rule.LastRunAt == nil || !ev.Now.Before(rule.LastRunAt.Add(every))
	case TriggerFecha:
		if ev.Now.IsZero() || rule.Trigger.At == nil {
			return false
		}
		if ev.Now.Before(*rule.Trigger.At) {
			return false
		}
		return rule.LastRunAt == nil || rule.LastRunAt.Before(*rule.Trigger.At)
	default: // manual and anything unknown never auto-fire
		return false
	}
}

func ranInSameMinute(rule Rule, now time.Time) bool {
	if rule.LastRunAt == nil {
		return false
	}
	last := rule.LastRunAt.In(now.Location())
	return last.Year() == now.Year() && last.YearDay() == now.YearDay() &&
		last.Hour() == now.Hour() && last.Minute() == now.Minute()
}

// ---------------------------------------------------------------------
// Store
// ---------------------------------------------------------------------

// Store is the automations handle. Path is the JSON file; Now is
// injectable for tests and carries the owner's timezone for
// time-based triggers (nil means time.Now). Safe for concurrent
// use, including from several Chase processes sharing the file.
type Store struct {
	Path string
	Now  func() time.Time

	mu sync.Mutex
}

// New returns a Store persisting at path (created on first write).
func New(path string) *Store { return &Store{Path: path} }

// FromEnv mirrors notes.FromEnv: CHASE_AUTOMATIONS_PATH wins,
// otherwise automations.json next to the given state file.
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_AUTOMATIONS_PATH")
	if p == "" {
		p = filepath.Join(filepath.Dir(statePath), "automations.json")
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
	Rules   []Rule `json:"reglas"`
	NextSeq int64  `json:"siguiente_seq"`
}

func (d *document) normalize() {
	if d.Rules == nil {
		d.Rules = []Rule{}
	}
	for _, r := range d.Rules {
		if r.Seq >= d.NextSeq {
			d.NextSeq = r.Seq + 1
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

// validate fails closed on a hand-corrupted file: a rule whose
// action or trigger left the closed lists (someone edited the JSON
// to add "shell") makes the whole store refuse to load rather than
// quietly carrying the poisoned rule.
func (d *document) validate() error {
	seen := map[string]bool{}
	names := map[string]bool{}
	for _, r := range d.Rules {
		if r.ID == "" || seen[r.ID] {
			return fmt.Errorf("%w: regla con id vacío o duplicado %q", ErrInvalid, r.ID)
		}
		seen[r.ID] = true
		if strings.TrimSpace(r.Name) == "" || names[normalize(r.Name)] {
			return fmt.Errorf("%w: regla con nombre vacío o duplicado %q", ErrInvalid, r.Name)
		}
		names[normalize(r.Name)] = true
		if !r.Action.valid() {
			return fmt.Errorf("%w: regla %s con acción fuera de la lista cerrada %q", ErrInvalid, r.ID, r.Action)
		}
		if _, err := ValidateTrigger(r.Trigger); err != nil {
			return fmt.Errorf("regla %s: %w", r.ID, err)
		}
		if _, err := ValidateActionParams(r.Action, r.Params); err != nil {
			return fmt.Errorf("regla %s: %w", r.ID, err)
		}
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
		return nil, fmt.Errorf("automations.json: %w", err)
	}
	d := &document{}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("automations.json corrupto: %w", err)
	}
	d.normalize()
	if err := d.validate(); err != nil {
		return nil, fmt.Errorf("automations.json: %w", err)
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

func newID(taken func(string) bool) string {
	for {
		var buf [6]byte
		if _, err := rand.Read(buf[:]); err != nil {
			id := fmt.Sprintf("a-%d", time.Now().UnixNano())
			if !taken(id) {
				return id
			}
			continue
		}
		id := "a-" + hex.EncodeToString(buf[:])
		if !taken(id) {
			return id
		}
	}
}

func (d *document) idTaken(id string) bool {
	for _, r := range d.Rules {
		if r.ID == id {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Text normalization (Spanish-friendly, deterministic)
// ---------------------------------------------------------------------

var accentFold = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
)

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

// ---------------------------------------------------------------------
// Rule operations
// ---------------------------------------------------------------------

func triggersEqual(a, b Trigger) bool {
	if a.Kind != b.Kind || a.Time != b.Time || a.Weekday != b.Weekday ||
		a.Every != b.Every || a.Keyword != b.Keyword {
		return false
	}
	if (a.At == nil) != (b.At == nil) {
		return false
	}
	return a.At == nil || a.At.Equal(*b.At)
}

func paramsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// CreateRule stores a new rule (activa unless Enabled points at
// false). Re-creating the identical rule returns the existing one
// with created=false; the same name with a different definition is
// an error, never a silent overwrite.
func (s *Store) CreateRule(in RuleInput) (rule Rule, created bool, err error) {
	clean, err := ValidateRule(in)
	if err != nil {
		return Rule{}, false, err
	}
	enabled := clean.Enabled == nil || *clean.Enabled
	err = s.mutate(func(d *document) error {
		for _, r := range d.Rules {
			if normalize(r.Name) == normalize(clean.Name) {
				if triggersEqual(r.Trigger, clean.Trigger) && r.Action == clean.Action &&
					paramsEqual(r.Params, clean.Params) && r.Enabled == enabled {
					rule, created = r, false
					return nil
				}
				return fmt.Errorf("%w: ya existe una regla %q con otra definición; bórrala o usa otro nombre", ErrInvalid, r.Name)
			}
		}
		if len(d.Rules) >= maxRules {
			return fmt.Errorf("%w: demasiadas reglas (máx %d)", ErrInvalid, maxRules)
		}
		now := s.now()
		rule = Rule{
			ID: newID(d.idTaken), Name: clean.Name, Trigger: clean.Trigger,
			Action: clean.Action, Params: clean.Params, Enabled: enabled,
			CreatedAt: now, UpdatedAt: now, Seq: d.seq(),
		}
		d.Rules = append(d.Rules, rule)
		created = true
		return nil
	})
	return rule, created, err
}

func findRule(d *document, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia de la regla", ErrInvalid)
	}
	for i, r := range d.Rules {
		if r.ID == ref {
			return i, nil
		}
	}
	want := normalize(ref)
	var exact, partial []int
	for i, r := range d.Rules {
		switch {
		case normalize(r.Name) == want && want != "":
			exact = append(exact, i)
		case want != "" && strings.Contains(normalize(r.Name), want):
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
		return -1, fmt.Errorf("%w: ninguna regla coincide con %q", ErrNotFound, ref)
	default:
		var names []string
		for _, i := range pick {
			names = append(names, fmt.Sprintf("%s (%s)", d.Rules[i].ID, d.Rules[i].Name))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d reglas: %s", ErrAmbiguous, ref, len(pick), strings.Join(names, "; "))
	}
}

// GetRule returns one rule by id or unambiguous name fragment.
func (s *Store) GetRule(ref string) (Rule, error) {
	d, err := s.read()
	if err != nil {
		return Rule{}, err
	}
	i, err := findRule(d, ref)
	if err != nil {
		return Rule{}, err
	}
	return d.Rules[i], nil
}

// List returns rules matching the filter, by name.
func (s *Store) List(f RuleFilter) ([]Rule, error) {
	var action ActionKind
	if f.Action != "" {
		parsed, err := ParseActionKind(string(f.Action))
		if err != nil {
			return nil, err
		}
		action = parsed
	}
	d, err := s.read()
	if err != nil {
		return nil, err
	}
	want := normalize(f.Query)
	out := []Rule{}
	for _, r := range d.Rules {
		if f.Enabled != nil && r.Enabled != *f.Enabled {
			continue
		}
		if action != "" && r.Action != action {
			continue
		}
		if want != "" {
			var values []string
			for _, v := range r.Params {
				values = append(values, v)
			}
			hay := normalize(r.Name + " " + string(r.Action) + " " + strings.Join(values, " "))
			if !strings.Contains(hay, want) {
				continue
			}
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return normalize(out[i].Name) < normalize(out[j].Name)
	})
	return out, nil
}

// SetEnabled activates or deactivates one rule (id or unique name
// fragment). Setting the state it already has is a no-op success.
func (s *Store) SetEnabled(ref string, enabled bool) (Rule, error) {
	var out Rule
	err := s.mutate(func(d *document) error {
		i, err := findRule(d, ref)
		if err != nil {
			return err
		}
		r := &d.Rules[i]
		if r.Enabled != enabled {
			r.Enabled = enabled
			r.UpdatedAt = s.now()
			r.Seq = d.seq()
		}
		out = *r
		return nil
	})
	return out, err
}

// EnableRule is SetEnabled(ref, true): "activa la regla del clima".
func (s *Store) EnableRule(ref string) (Rule, error) { return s.SetEnabled(ref, true) }

// DisableRule is SetEnabled(ref, false): "apaga la regla del clima".
// A disabled rule never matches Due and Execute refuses it.
func (s *Store) DisableRule(ref string) (Rule, error) { return s.SetEnabled(ref, false) }

// DeleteRule removes a rule outright and returns what went.
func (s *Store) DeleteRule(ref string) (Rule, error) {
	var out Rule
	err := s.mutate(func(d *document) error {
		i, err := findRule(d, ref)
		if err != nil {
			return err
		}
		out = d.Rules[i]
		d.Rules = append(d.Rules[:i], d.Rules[i+1:]...)
		return nil
	})
	return out, err
}

// Due returns the activa rules whose "si" holds for the event, by
// name. A zero ev.Now means the store clock. This is the
// scheduler's poll: cheap, deterministic, 0 tokens.
func (s *Store) Due(ev Event) ([]Rule, error) {
	if ev.Now.IsZero() {
		ev.Now = s.now()
	}
	d, err := s.read()
	if err != nil {
		return nil, err
	}
	out := []Rule{}
	for _, r := range d.Rules {
		if r.Enabled && Matches(r, ev) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return normalize(out[i].Name) < normalize(out[j].Name)
	})
	return out, nil
}

func executionFor(rule Rule, now time.Time) Execution {
	params := make(map[string]string, len(rule.Params))
	for k, v := range rule.Params {
		params[k] = v
	}
	return Execution{
		RuleID: rule.ID, RuleName: rule.Name, Action: rule.Action,
		Params: params, Description: Describe(rule), ExecutedAt: now,
	}
}

// Execute stamps one rule as run (ultima_ejecucion, ejecuciones+1)
// and returns its Execution description for the agent to carry out
// with safe tools. It runs no shell and no command, ever. A
// disabled rule refuses with ErrDisabled. Manual rules exist for
// this entry point: "corre la regla del resumen".
func (s *Store) Execute(ref string) (Execution, error) {
	var out Execution
	err := s.mutate(func(d *document) error {
		i, err := findRule(d, ref)
		if err != nil {
			return err
		}
		r := &d.Rules[i]
		if !r.Enabled {
			return fmt.Errorf("%w: %q está desactivada; actívala antes de ejecutarla", ErrDisabled, r.Name)
		}
		now := s.now()
		r.LastRunAt = &now
		r.RunCount++
		r.UpdatedAt = now
		r.Seq = d.seq()
		out = executionFor(*r, now)
		return nil
	})
	return out, err
}

// ExecuteDue executes every activa rule due for the event in one
// locked write and returns their descriptions, by rule name. The
// scheduler polls Due/ExecuteDue; the agent performs each
// Description with its deterministic tools and relays the results.
func (s *Store) ExecuteDue(ev Event) ([]Execution, error) {
	if ev.Now.IsZero() {
		ev.Now = s.now()
	}
	out := []Execution{}
	err := s.mutate(func(d *document) error {
		var due []int
		for i, r := range d.Rules {
			if r.Enabled && Matches(r, ev) {
				due = append(due, i)
			}
		}
		sort.Slice(due, func(a, b int) bool {
			return normalize(d.Rules[due[a]].Name) < normalize(d.Rules[due[b]].Name)
		})
		for _, i := range due {
			r := &d.Rules[i]
			now := ev.Now
			r.LastRunAt = &now
			r.RunCount++
			r.UpdatedAt = now
			r.Seq = d.seq()
			out = append(out, executionFor(*r, now))
		}
		return nil
	})
	return out, err
}

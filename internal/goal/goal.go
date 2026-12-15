// Package goal guarda LA meta actual del dueño ("modo meta"): un
// solo objetivo activo a la vez, con el plan que internal/planner
// arma al crearlo, sus pasos marcables y sus criterios de
// cumplimiento, para que un trabajo de varios días sobreviva entre
// chats y canales sin vivir solo en la conversación.
//
// Persistencia igual que internal/project: cada mutación es un ciclo
// leer-modificar-escribir bajo el bloqueo entre procesos de
// internal/statefile, guardado atómico (temporal + rename, 0600) y
// con schema_version. Un archivo de un Chase más nuevo falla cerrado
// en vez de degradarse en silencio. Todo determinista, 0 tokens: el
// plan se arma por reglas, no con modelo.
package goal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/iglm/chase/internal/planner"
	"github.com/iglm/chase/internal/statefile"
)

// SchemaVersion es la versión del formato en disco que escribe este
// paquete.
const SchemaVersion = 1

// Errores centinela; se comprueban con errors.Is. Los mensajes van en
// español porque el agente puede repetírselos al dueño casi tal cual.
var (
	// ErrNotFound: no hay ninguna meta guardada cuando se necesitaba una.
	ErrNotFound = errors.New("goal: no hay meta")
	// ErrInvalid: validación fallida (texto vacío, paso fuera de
	// rango, operación sobre una meta completada, tope superado...).
	ErrInvalid = errors.New("goal: dato inválido")
)

// Topes de tamaño: el archivo se reescribe en cada mutación, así que
// se mantiene pequeño a propósito.
const (
	maxTextoRunes    = 2000
	maxCriterioRunes = 500
	maxCriterios     = 50
)

// Status es el ciclo de vida de la meta.
type Status string

const (
	StatusActivo     Status = "activo"
	StatusPausado    Status = "pausado"
	StatusCompletado Status = "completado"
)

func (s Status) valid() bool {
	return s == StatusActivo || s == StatusPausado || s == StatusCompletado
}

// Step es un paso del plan con su marca de hecho. El número que usa
// el dueño es la posición en la lista empezando en 1 ("marca el paso
// 2 como hecho"), igual que en el resumen.
type Step struct {
	Texto string `json:"texto"`
	Hecha bool   `json:"hecha"`
}

// Goal es la meta guardada: el texto tal como se pidió, su estado,
// el plan completo del planificador, los pasos marcables (nacen de
// plan.Pasos), los criterios de cumplimiento y las fechas.
type Goal struct {
	Texto       string       `json:"texto"`
	Estado      Status       `json:"estado"`
	Plan        planner.Plan `json:"plan"`
	Pasos       []Step       `json:"pasos"`
	Criterios   []string     `json:"criterios"`
	Creada      time.Time    `json:"creada"`
	Actualizada time.Time    `json:"actualizada"`
	Completada  *time.Time   `json:"completada,omitempty"`
}

// Store es el mango del archivo de la meta. Path es el JSON; Now es
// inyectable para pruebas (nil significa time.Now). Seguro para uso
// concurrente, incluso desde varios procesos de Chase compartiendo
// el archivo.
type Store struct {
	Path string
	Now  func() time.Time

	mu sync.Mutex // serializa este proceso; el bloqueo de statefile hace el resto
}

// New devuelve un Store que persiste en path (se crea al primer guardado).
func New(path string) *Store { return &Store{Path: path} }

// FromEnv sigue el patrón de project.FromEnv: manda
// CHASE_GOAL_PATH; si no, meta.json junto al archivo de estado dado
// (por ejemplo el libro de cuentas).
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_GOAL_PATH")
	if p == "" {
		p = filepath.Join(filepath.Dir(statePath), "meta.json")
	}
	return New(p)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// file es el documento completo en disco (schema_version lo estampa
// statefile.MarshalWithSchemaVersion, no es un campo aquí). Solo hay
// una meta: la activa, la pausada o la última completada.
type file struct {
	Meta *Goal `json:"meta,omitempty"`
}

func (f *file) normalize() {
	if f.Meta == nil {
		return
	}
	if f.Meta.Pasos == nil {
		f.Meta.Pasos = []Step{}
	}
	if f.Meta.Criterios == nil {
		f.Meta.Criterios = []string{}
	}
}

// validate falla cerrado ante un archivo dañado a mano (estado
// desconocido, texto vacío) en vez de adivinar y re-guardar el daño.
func (f *file) validate() error {
	if f.Meta == nil {
		return nil
	}
	if strings.TrimSpace(f.Meta.Texto) == "" {
		return fmt.Errorf("%w: meta con texto vacío", ErrInvalid)
	}
	if !f.Meta.Estado.valid() {
		return fmt.Errorf("%w: meta con estado desconocido %q", ErrInvalid, f.Meta.Estado)
	}
	for i, paso := range f.Meta.Pasos {
		if strings.TrimSpace(paso.Texto) == "" {
			return fmt.Errorf("%w: paso %d con texto vacío", ErrInvalid, i+1)
		}
	}
	return nil
}

func (s *Store) load() (*file, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return &file{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return &file{}, nil
	}
	if err := statefile.EnsureSupportedSchema(b, SchemaVersion); err != nil {
		return nil, fmt.Errorf("meta.json: %w", err)
	}
	f := &file{}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, fmt.Errorf("meta.json corrupto: %w", err)
	}
	f.normalize()
	if err := f.validate(); err != nil {
		return nil, fmt.Errorf("meta.json: %w", err)
	}
	return f, nil
}

// save escribe el archivo atómicamente (temporal + rename, 0600) con
// su schema_version. Quien llama ya tiene el bloqueo.
func (s *Store) save(f *file) error {
	f.normalize()
	b, err := statefile.MarshalWithSchemaVersion(SchemaVersion, f)
	if err != nil {
		return err
	}
	// Con sangría, para que el dueño pueda abrir e inspeccionar el archivo.
	var pretty json.RawMessage = b
	if indented, err := json.MarshalIndent(pretty, "", "  "); err == nil {
		b = indented
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

// mutate corre un ciclo leer-modificar-escribir bajo el bloqueo entre
// procesos. Si fn devuelve error no se escribe nada; una mutación sin
// cambios no reescribe el archivo.
func (s *Store) mutate(fn func(f *file) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(s.Path) == "" {
		return fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		f, err := s.load()
		if err != nil {
			return err
		}
		before, _ := json.Marshal(f)
		if err := fn(f); err != nil {
			return err
		}
		after, _ := json.Marshal(f)
		if string(before) == string(after) {
			return nil
		}
		return s.save(f)
	})
}

func (s *Store) read() (*file, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func checkText(field, value string, maxRunes int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%w: falta %s", ErrInvalid, field)
	}
	if utf8.RuneCountInString(value) > maxRunes {
		return "", fmt.Errorf("%w: %s demasiado largo (máx. %d caracteres)", ErrInvalid, field, maxRunes)
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", fmt.Errorf("%w: %s contiene caracteres de control", ErrInvalid, field)
		}
	}
	return value, nil
}

// clone devuelve una copia profunda para que quien recibe la meta no
// pueda mutar por accidente lo que otro goroutine está leyendo.
func clone(g Goal) Goal {
	out := g
	out.Pasos = append([]Step{}, g.Pasos...)
	out.Criterios = append([]string{}, g.Criterios...)
	out.Plan.Pasos = append([]string{}, g.Plan.Pasos...)
	out.Plan.Herramientas = append([]string{}, g.Plan.Herramientas...)
	out.Plan.Riesgos = append([]string{}, g.Plan.Riesgos...)
	out.Plan.Verificacion = append([]string{}, g.Plan.Verificacion...)
	out.Plan.Preguntas = append([]string{}, g.Plan.Preguntas...)
	if g.Completada != nil {
		t := *g.Completada
		out.Completada = &t
	}
	return out
}

// Set crea la meta activa a partir del texto pedido, ya con su plan
// (internal/planner, 0 tokens) y sus pasos marcables. Como solo hay
// una meta, Set reemplaza la anterior sea cual sea su estado: pedir
// una meta nueva es, en el chat, dar por cerrada la de antes.
func (s *Store) Set(texto string) (Goal, error) {
	texto, err := checkText("el texto de la meta", texto, maxTextoRunes)
	if err != nil {
		return Goal{}, err
	}
	var creada Goal
	err = s.mutate(func(f *file) error {
		plan := planner.Build(texto)
		pasos := make([]Step, len(plan.Pasos))
		for i, paso := range plan.Pasos {
			pasos[i] = Step{Texto: paso}
		}
		now := s.now()
		creada = Goal{
			Texto:       texto,
			Estado:      StatusActivo,
			Plan:        plan,
			Pasos:       pasos,
			Criterios:   []string{},
			Creada:      now,
			Actualizada: now,
		}
		g := creada
		f.Meta = &g
		return nil
	})
	if err != nil {
		return Goal{}, err
	}
	return clone(creada), nil
}

// Current devuelve la meta guardada; ok=false cuando todavía no hay
// ninguna. La meta devuelta puede estar activa, pausada o completada:
// el estado va en Goal.Estado.
func (s *Store) Current() (Goal, bool, error) {
	f, err := s.read()
	if err != nil {
		return Goal{}, false, err
	}
	if f.Meta == nil {
		return Goal{}, false, nil
	}
	return clone(*f.Meta), true, nil
}

// update aplica fn a la meta guardada y marca la fecha de
// actualización. Sin meta es ErrNotFound.
func (s *Store) update(fn func(g *Goal) error) (Goal, error) {
	var updated Goal
	err := s.mutate(func(f *file) error {
		if f.Meta == nil {
			return fmt.Errorf("%w: crea una meta primero", ErrNotFound)
		}
		if err := fn(f.Meta); err != nil {
			return err
		}
		f.Meta.Actualizada = s.now()
		updated = clone(*f.Meta)
		return nil
	})
	if err != nil {
		return Goal{}, err
	}
	return updated, nil
}

// Complete marca la meta como completada y sella la fecha. No marca
// los pasos como hechos por su cuenta: lo que no se hizo, no se finge
// hecho. Completar una ya completada la devuelve tal cual (repetir
// "ya terminé" en el chat no es un error).
func (s *Store) Complete() (Goal, error) {
	return s.update(func(g *Goal) error {
		if g.Estado != StatusCompletado {
			now := s.now()
			g.Estado = StatusCompletado
			g.Completada = &now
		}
		return nil
	})
}

// Pause pasa la meta activa a pausada. Pausar una ya pausada la
// devuelve tal cual; pausar una completada es ErrInvalid.
func (s *Store) Pause() (Goal, error) {
	return s.update(func(g *Goal) error {
		if g.Estado == StatusCompletado {
			return fmt.Errorf("%w: la meta ya está completada (crea una nueva con Set)", ErrInvalid)
		}
		g.Estado = StatusPausado
		return nil
	})
}

// Resume devuelve la meta pausada a activa. Reanudar una ya activa la
// devuelve tal cual; reanudar una completada es ErrInvalid.
func (s *Store) Resume() (Goal, error) {
	return s.update(func(g *Goal) error {
		if g.Estado == StatusCompletado {
			return fmt.Errorf("%w: la meta ya está completada (crea una nueva con Set)", ErrInvalid)
		}
		g.Estado = StatusActivo
		return nil
	})
}

// AddCriterion agrega un criterio de cumplimiento ("¿cómo sabremos
// que quedó bien?"). Un criterio repetido (sin importar mayúsculas ni
// acentos) se ignora y devuelve la meta tal cual.
func (s *Store) AddCriterion(texto string) (Goal, error) {
	texto, err := checkText("el criterio", texto, maxCriterioRunes)
	if err != nil {
		return Goal{}, err
	}
	return s.update(func(g *Goal) error {
		if g.Estado == StatusCompletado {
			return fmt.Errorf("%w: la meta ya está completada (crea una nueva con Set)", ErrInvalid)
		}
		for _, existente := range g.Criterios {
			if planner.Normalize(existente) == planner.Normalize(texto) {
				return nil
			}
		}
		if len(g.Criterios) >= maxCriterios {
			return fmt.Errorf("%w: la meta ya tiene %d criterios (máx.)", ErrInvalid, maxCriterios)
		}
		g.Criterios = append(g.Criterios, texto)
		return nil
	})
}

// MarkStep marca el paso n (empezando en 1, como lo numera el
// resumen) como hecho o pendiente. Un n fuera de rango es
// ErrInvalid con el rango válido en el mensaje.
func (s *Store) MarkStep(n int, hecha bool) (Goal, error) {
	return s.update(func(g *Goal) error {
		if g.Estado == StatusCompletado {
			return fmt.Errorf("%w: la meta ya está completada (crea una nueva con Set)", ErrInvalid)
		}
		if n < 1 || n > len(g.Pasos) {
			return fmt.Errorf("%w: no hay paso %d (la meta tiene %d pasos, del 1 al %d)", ErrInvalid, n, len(g.Pasos), len(g.Pasos))
		}
		g.Pasos[n-1].Hecha = hecha
		return nil
	})
}

// Summary devuelve el estado de la meta en texto en español, listo
// para repetir en el chat. Sin meta no es un error: devuelve el texto
// que lo dice, para que el agente lo repita tal cual.
func (s *Store) Summary() (string, error) {
	g, ok, err := s.Current()
	if err != nil {
		return "", err
	}
	if !ok {
		return "Todavía no hay ninguna meta. Dime qué quieres lograr y la dejo guardada con su plan.", nil
	}
	return Summarize(g), nil
}

// Summarize arma el resumen de una meta. Función pura.
func Summarize(g Goal) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Meta (%s): %s\n", g.Estado, g.Texto)
	fmt.Fprintf(&b, "Tipo: %s\n", g.Plan.Tipo)
	if g.Plan.PresupuestoTokens == 0 {
		b.WriteString("Presupuesto: 0 tokens (lo resuelve una herramienta local)\n")
	} else {
		fmt.Fprintf(&b, "Presupuesto: hasta %d tokens\n", g.Plan.PresupuestoTokens)
	}
	hechas := 0
	for _, paso := range g.Pasos {
		if paso.Hecha {
			hechas++
		}
	}
	if len(g.Pasos) == 0 {
		b.WriteString("Pasos: ninguno\n")
	} else {
		fmt.Fprintf(&b, "Avance: %d/%d pasos hechos (%d%%)\n", hechas, len(g.Pasos), hechas*100/len(g.Pasos))
		for i, paso := range g.Pasos {
			marca := " "
			if paso.Hecha {
				marca = "x"
			}
			fmt.Fprintf(&b, "%d. [%s] %s\n", i+1, marca, paso.Texto)
		}
		for i, paso := range g.Pasos {
			if !paso.Hecha && g.Estado != StatusCompletado {
				fmt.Fprintf(&b, "Siguiente paso: %d. %s\n", i+1, paso.Texto)
				break
			}
		}
	}
	if len(g.Criterios) > 0 {
		b.WriteString("Criterios de cumplimiento:\n")
		for _, criterio := range g.Criterios {
			fmt.Fprintf(&b, "- %s\n", criterio)
		}
	}
	if len(g.Plan.Preguntas) > 0 && g.Estado == StatusActivo {
		b.WriteString("Preguntas por aclarar:\n")
		for _, pregunta := range g.Plan.Preguntas {
			fmt.Fprintf(&b, "- %s\n", pregunta)
		}
	}
	if g.Estado == StatusCompletado && g.Completada != nil {
		fmt.Fprintf(&b, "Completada: %s\n", g.Completada.Format("2006-01-02 15:04"))
	}
	return strings.TrimRight(b.String(), "\n")
}

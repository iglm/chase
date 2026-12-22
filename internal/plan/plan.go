// Package plan es el motor de planificación y ejecución de Chase:
// convierte un pedido en un plan estructurado de 5 campos (objetivo
// verificable, pasos atómicos, ruta local vs. modelo, criterio de
// parada/fallo cerrado y verificación), lo persiste paso a paso con
// evidencia, y ejecuta en lote los pasos deterministas a 0 tokens.
// El modelo solo entra donde un paso declara ruta "modelo"; ordenar,
// numerar, filtrar estados y verificar cierre es trabajo de Go puro.
//
// Se apoya en internal/planner (clasificación y pasos por tipo) sin
// reemplazarlo: planner piensa el plan en texto, plan lo vuelve
// estado ejecutable que sobrevive entre chats y canales. Persistencia
// igual que internal/goal: leer-modificar-escribir bajo el bloqueo de
// internal/statefile, guardado atómico 0600 y schema_version; un
// archivo de un Chase más nuevo falla cerrado.
package plan

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/iglm/chase/internal/planner"
	"github.com/iglm/chase/internal/statefile"
)

const SchemaVersion = 1

var (
	ErrNotFound = errors.New("plan: no hay plan activo")
	ErrInvalid  = errors.New("plan: dato inválido")
)

const (
	maxObjetivoRunes  = 2000
	maxEvidenciaRunes = 2000
	maxPasos          = 100
	maxPlanes         = 50
	// MaxIntentosPaso es la guardia anti-bucle: un paso local que
	// falla 3 veces queda bloqueado pidiendo el dato que falta, en
	// vez de reintentar ciegamente lo mismo quemando tiempo.
	MaxIntentosPaso = 3
)

// Ruta dice quién ejecuta un paso. Local = herramienta Go a 0 tokens;
// Modelo = justifica llamada (redacción/criterio); Pregunta = falta
// un dato del dueño y nada se inventa.
type Ruta string

const (
	RutaLocal    Ruta = "local"
	RutaModelo   Ruta = "modelo"
	RutaPregunta Ruta = "pregunta"
)

// EstadoPaso es el ciclo de vida de un paso.
type EstadoPaso string

const (
	PasoPendiente EstadoPaso = "pendiente"
	PasoListo     EstadoPaso = "listo"
	PasoEnCurso   EstadoPaso = "en_curso"
	PasoHecho     EstadoPaso = "hecho"
	PasoBloqueado EstadoPaso = "bloqueado"
	PasoOmitido   EstadoPaso = "omitido"
	PasoObsoleto  EstadoPaso = "obsoleto"
)

// Step es un paso atómico: entrada, acción, salida esperada, ruta,
// dependencias (números de paso, base 1), estado y evidencia. Un paso
// no se marca hecho sin evidencia concreta.
type Step struct {
	Num           int               `json:"num"`
	ID            string            `json:"id,omitempty"`
	Herramienta   string            `json:"herramienta,omitempty"`
	Args          map[string]string `json:"args,omitempty"`
	Accion        string            `json:"accion"`
	Entrada       string            `json:"entrada,omitempty"`
	Salida        string            `json:"salida_esperada,omitempty"`
	Ruta          Ruta              `json:"ruta"`
	DependeDe     []int             `json:"depende_de,omitempty"`
	Estado        EstadoPaso        `json:"estado"`
	Evidencia     string            `json:"evidencia,omitempty"`
	Intentos      int               `json:"intentos,omitempty"`
	Optional      bool              `json:"optional,omitempty"`
	Weight        int               `json:"weight,omitempty"`
	MaxAttempts   int               `json:"max_attempts,omitempty"`
	LastInputHash string            `json:"last_input_hash,omitempty"`
	Output        string            `json:"output,omitempty"`
	Verify        []VerifyRule      `json:"verify,omitempty"`
	BlockKind     FailureKind       `json:"block_kind,omitempty"`
	MissingField  string            `json:"missing_field,omitempty"`
	TokensUsed    int               `json:"tokens_used,omitempty"`
	// EfectoExterno declara que el paso produce un efecto fuera
	// de la máquina registrado en internal/efectos (EfectoID es
	// su identidad en el WAL). Un paso así en_curso al reiniciar
	// NO vuelve a pendiente: pudo haber salido ya y reintentarlo
	// a ciegas duplicaría el efecto (Frente B).
	EfectoExterno bool   `json:"efecto_externo,omitempty"`
	EfectoID      string `json:"efecto_id,omitempty"`
}

// Plan es el esquema fijo de 5 campos más identidad y estado.
type Plan struct {
	ID                string            `json:"plan_id"`
	Objetivo          string            `json:"objetivo_verificable"` // campo 1
	Tamano            string            `json:"tamano"`               // S, M o L
	Pasos             []Step            `json:"pasos"`                // campo 2 (+ ruta, campo 3)
	PresupuestoTokens int               `json:"presupuesto_tokens"`
	CriterioParada    string            `json:"criterio_parada"` // campo 4
	Verificacion      []string          `json:"verificacion"`    // campo 5
	Preguntas         []string          `json:"preguntas,omitempty"`
	Estado            string            `json:"estado"` // borrador, activo, pausado, bloqueado, completado, cancelado
	TokensSpent       int               `json:"tokens_spent,omitempty"`
	ContextVars       map[string]string `json:"context_vars,omitempty"`
	History           []Transition      `json:"history,omitempty"`
	Creado            time.Time         `json:"creado"`
	Actualizado       time.Time         `json:"actualizado"`
}

// Build arma el plan desde un pedido, 0 tokens. Pedido vacío o con
// preguntas del planner => primer paso ruta pregunta: se pide el dato
// antes de ejecutar nada (fallo cerrado, no improvisación).
func Build(request string, now time.Time) Plan {
	base := planner.Build(request)
	p := Plan{
		ID:                fmt.Sprintf("PLAN-%s", now.UTC().Format("20060102T150405")),
		Objetivo:          base.Objetivo,
		PresupuestoTokens: base.PresupuestoTokens,
		Verificacion:      base.Verificacion,
		Preguntas:         base.Preguntas,
		Estado:            "activo",
		Creado:            now, Actualizado: now,
	}
	if p.Objetivo == "" {
		p.Objetivo = "(sin objetivo todavía)"
	}
	// Campo 4: parada explícita, con presupuesto como techo duro.
	if p.PresupuestoTokens == 0 {
		p.CriterioParada = "Si falta un dato o un paso local falla 3 veces, parar y pedir solo ese dato; presupuesto 0 tokens: ningún paso llama al modelo."
	} else {
		p.CriterioParada = fmt.Sprintf("Si falta un dato, un paso falla 3 veces o el gasto se acerca a %d tokens, parar, degradar a determinista y pedir solo la decisión que falta.", p.PresupuestoTokens)
	}
	num := 1
	if len(base.Preguntas) > 0 {
		p.Pasos = append(p.Pasos, Step{Num: num, Accion: "Resolver antes de ejecutar: " + strings.Join(base.Preguntas, " "),
			Salida: "Dato o decisión del dueño registrada", Ruta: RutaPregunta, Estado: PasoPendiente})
		num++
	}
	pasosBase := base.Pasos
	if tpl := plantilla(request); tpl != nil && len(base.Preguntas) == 0 {
		pasosBase = nil
		for _, t := range tpl {
			pasosBase = append(pasosBase, t.Accion)
		}
	}
	for i, texto := range pasosBase {
		st := Step{Num: num, Accion: texto, Ruta: rutaDe(texto, base), Estado: PasoPendiente}
		if i > 0 || len(base.Preguntas) > 0 {
			st.DependeDe = []int{num - 1} // cadena: cada paso espera al anterior
		}
		p.Pasos = append(p.Pasos, st)
		num++
	}
	for i := range p.Pasos {
		if p.Pasos[i].ID == "" {
			p.Pasos[i].ID = fmt.Sprintf("paso-%d", p.Pasos[i].Num)
		}
		if p.Pasos[i].Herramienta == "" {
			p.Pasos[i].Herramienta = string(p.Pasos[i].Ruta)
		}
	}
	p.Tamano = tamanoDe(p)
	return p
}

// rutaDe: verbos mecánicos y pasos de revisión/compilación son
// locales; redactar/explicar/recomendar justifica modelo solo si el
// presupuesto del plan lo permite; con presupuesto 0 todo es local.
func rutaDe(texto string, base planner.Plan) Ruta {
	if base.PresupuestoTokens == 0 {
		return RutaLocal
	}
	norm := planner.Normalize(texto)
	for _, v := range []string{"redactar", "extraer o redactar", "recomendacion", "responder con", "presentar el resultado", "dar el formato"} {
		if strings.Contains(norm, planner.Normalize(v)) {
			return RutaModelo
		}
	}
	return RutaLocal
}

func tamanoDe(p Plan) string {
	switch {
	case len(p.Pasos) <= 3 && p.PresupuestoTokens == 0:
		return "S"
	case len(p.Pasos) <= 6 && p.PresupuestoTokens <= 1000:
		return "M"
	default:
		return "L"
	}
}

// Avance devuelve hechos/total y porcentaje, sin narrar de más.
func (p Plan) Avance() (hechos, total, pct int) {
	total = len(p.Pasos)
	for _, s := range p.Pasos {
		if s.Estado == PasoHecho {
			hechos++
		}
	}
	if total > 0 {
		pct = hechos * 100 / total
	}
	return
}

// Next devuelve el siguiente paso elegible: pendiente/listo/en_curso
// con dependencias hechas u omitidas; entre elegibles manda primero
// la ruta local (0 tokens) y luego el mayor peso.
func (p Plan) Next() *Step {
	cerrados := map[int]bool{}
	for _, s := range p.Pasos {
		if s.Estado == PasoHecho || s.Estado == PasoOmitido {
			cerrados[s.Num] = true
		}
	}
	var best *Step
	bestScore := -1
	for i := range p.Pasos {
		s := &p.Pasos[i]
		if s.Estado != PasoPendiente && s.Estado != PasoListo && s.Estado != PasoEnCurso {
			continue
		}
		ok := true
		for _, d := range s.DependeDe {
			if !cerrados[d] {
				ok = false
			}
		}
		if !ok {
			continue
		}
		score := s.Weight * 10
		if s.Ruta == RutaLocal {
			score += 50
		}
		if score > bestScore {
			bestScore, best = score, s
		}
	}
	return best
}

// DoneCheck es el verificador de cierre: no basta "parece listo";
// exige todos los pasos hechos CON evidencia y devuelve qué falta.
func (p Plan) DoneCheck() (bool, []string) {
	var faltan []string
	for _, s := range p.Pasos {
		if s.Estado == PasoObsoleto || (s.Estado == PasoOmitido && s.Optional) {
			continue
		}
		if s.Estado != PasoHecho {
			faltan = append(faltan, fmt.Sprintf("paso %d está %s: %s", s.Num, s.Estado, s.Accion))
		} else if strings.TrimSpace(s.Evidencia) == "" {
			faltan = append(faltan, fmt.Sprintf("paso %d hecho sin evidencia", s.Num))
		}
	}
	if len(p.Pasos) == 0 {
		faltan = append(faltan, "plan sin pasos")
	}
	return len(faltan) == 0, faltan
}

// Summary es el estado compacto para retomar sesión a 0 tokens: qué
// va hecho, qué sigue exactamente y qué está bloqueado, sin re-leer
// todo el historial.
func (p Plan) Summary() string {
	hechos, total, pct := p.Avance()
	var b strings.Builder
	fmt.Fprintf(&b, "Plan %s [%s] %s — %d/%d pasos (%d%%), presupuesto %d tokens, estado %s\nObjetivo: %s\n",
		p.ID, p.Tamano, p.Estado, hechos, total, pct, p.PresupuestoTokens, p.Estado, p.Objetivo)
	for _, s := range p.Pasos {
		marca := map[EstadoPaso]string{PasoHecho: "✅", PasoBloqueado: "⛔", PasoEnCurso: "▶️", PasoPendiente: "⬜", PasoListo: "🟢", PasoOmitido: "⏭️", PasoObsoleto: "🗑️"}[s.Estado]
		fmt.Fprintf(&b, "%s %d. [%s] %s", marca, s.Num, s.Ruta, s.Accion)
		if s.Evidencia != "" {
			fmt.Fprintf(&b, " — evidencia: %s", recortar(s.Evidencia, 160))
		}
		b.WriteByte('\n')
	}
	if next := p.Next(); next != nil {
		fmt.Fprintf(&b, "Siguiente paso exacto: %d. [%s] %s\n", next.Num, next.Ruta, next.Accion)
	} else if ok, _ := p.DoneCheck(); ok {
		b.WriteString("Siguiente paso exacto: ninguno; cierre verificado con evidencia en todos los pasos.\n")
	} else {
		b.WriteString("Siguiente paso exacto: ninguno elegible; hay pasos bloqueados o dependencias sin cumplir.\n")
	}
	fmt.Fprintf(&b, "Parada: %s\nVerificación: %s", p.CriterioParada, strings.Join(p.Verificacion, "; "))
	return b.String()
}

func recortar(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max]) + "…"
}

// --- Persistencia ---

type file struct {
	Activo string `json:"activo,omitempty"`
	Planes []Plan `json:"planes"`
}

type Store struct {
	Path string
	Now  func() time.Time
	mu   sync.Mutex
}

func New(path string) *Store { return &Store{Path: path} }

// FromEnv: CHASE_PLAN_PATH manda; si no, planes.json junto al estado.
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_PLAN_PATH")
	if p == "" {
		p = filepath.Join(filepath.Dir(statePath), "planes.json")
	}
	return New(p)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Store) load() (*file, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) || len(strings.TrimSpace(string(b))) == 0 {
		return &file{Planes: []Plan{}}, nil
	}
	if err != nil {
		return nil, err
	}
	if err := statefile.EnsureSupportedSchema(b, SchemaVersion); err != nil {
		return nil, fmt.Errorf("planes.json: %w", err)
	}
	f := &file{}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, fmt.Errorf("planes.json corrupto: %w", err)
	}
	if f.Planes == nil {
		f.Planes = []Plan{}
	}
	for _, p := range f.Planes {
		if p.ID == "" || len(p.Pasos) == 0 {
			return nil, fmt.Errorf("%w: planes.json con plan sin id o sin pasos", ErrInvalid)
		}
	}
	return f, nil
}

func (s *Store) save(f *file) error {
	b, err := statefile.MarshalWithSchemaVersion(SchemaVersion, f)
	if err != nil {
		return err
	}
	var pretty json.RawMessage = b
	if indented, err := json.MarshalIndent(pretty, "", "  "); err == nil {
		b = indented
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

// mutate: leer-modificar-escribir bajo lock entre procesos.
func (s *Store) mutate(fn func(*file) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WithFileLock(s.Path, 5*time.Second, 30*time.Second, func() error {
		f, err := s.load()
		if err != nil {
			return err
		}
		if err := fn(f); err != nil {
			return err
		}
		return s.save(f)
	})
}

func activo(f *file) *Plan {
	for i := range f.Planes {
		if f.Planes[i].ID == f.Activo {
			return &f.Planes[i]
		}
	}
	return nil
}

// Create planifica, guarda y deja el plan como activo.
func (s *Store) Create(request string) (Plan, error) {
	if utf8.RuneCountInString(request) > maxObjetivoRunes {
		return Plan{}, fmt.Errorf("%w: objetivo demasiado largo", ErrInvalid)
	}
	p := Build(request, s.now())
	err := s.mutate(func(f *file) error {
		// IDs únicos aunque se creen dos planes en el mismo segundo.
		base, n := p.ID, 2
		for existe(f, p.ID) {
			p.ID = fmt.Sprintf("%s-%d", base, n)
			n++
		}
		f.Planes = append(f.Planes, p)
		if len(f.Planes) > maxPlanes { // sin acumular basura: fuera los completados viejos
			f.Planes = f.Planes[len(f.Planes)-maxPlanes:]
		}
		f.Activo = p.ID
		return nil
	})
	return p, err
}

func existe(f *file, id string) bool {
	for _, p := range f.Planes {
		if p.ID == id {
			return true
		}
	}
	return false
}

// Active devuelve el plan activo.
func (s *Store) Active() (Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.load()
	if err != nil {
		return Plan{}, err
	}
	if p := activo(f); p != nil {
		return *p, nil
	}
	return Plan{}, ErrNotFound
}

// AddStep agrega un paso atómico al final (depende del anterior).
// Ruta local por defecto: es el paso que ExecuteLocalBatch puede
// correr con una herramienta Go a 0 tokens.
func (s *Store) AddStep(accion string, ruta Ruta) (Plan, error) {
	accion = strings.TrimSpace(accion)
	if accion == "" || utf8.RuneCountInString(accion) > maxObjetivoRunes {
		return Plan{}, fmt.Errorf("%w: paso vacío o demasiado largo", ErrInvalid)
	}
	if ruta != RutaModelo && ruta != RutaPregunta {
		ruta = RutaLocal
	}
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		if len(p.Pasos) >= maxPasos {
			return fmt.Errorf("%w: plan con %d pasos, pártelo en otro plan", ErrInvalid, maxPasos)
		}
		num := len(p.Pasos) + 1
		st := Step{Num: num, ID: fmt.Sprintf("paso-%d", num), Herramienta: string(ruta), Accion: accion, Ruta: ruta, Estado: PasoPendiente}
		if num > 1 {
			st.DependeDe = []int{num - 1}
		}
		p.Pasos = append(p.Pasos, st)
		p.Tamano = tamanoDe(*p)
		p.Actualizado = s.now()
		out = *p
		return nil
	})
	return out, err
}

// MarkDone marca un paso hecho SOLO con evidencia concreta.
func (s *Store) MarkDone(num int, evidencia string) (Plan, error) {
	evidencia = strings.TrimSpace(evidencia)
	if evidencia == "" {
		return Plan{}, fmt.Errorf("%w: paso hecho exige evidencia (conteo, valor, ruta, hash o cita)", ErrInvalid)
	}
	if utf8.RuneCountInString(evidencia) > maxEvidenciaRunes {
		evidencia = recortar(evidencia, maxEvidenciaRunes)
	}
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		st := paso(p, num)
		if st == nil {
			return fmt.Errorf("%w: no existe el paso %d", ErrInvalid, num)
		}
		evidencia = Sanitize(evidencia)
		st.Output = evidencia
		st.Evidencia = evidencia
		p.transition(st, PasoHecho, "evidencia del dueño", s.now())
		p.Actualizado = s.now()
		if ok, _ := p.DoneCheck(); ok {
			p.Estado = "completado"
		}
		out = *p
		return nil
	})
	return out, err
}

// Block bloquea un paso con el motivo/dato que falta.
func (s *Store) Block(num int, motivo string) (Plan, error) {
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		st := paso(p, num)
		if st == nil {
			return fmt.Errorf("%w: no existe el paso %d", ErrInvalid, num)
		}
		st.BlockKind = FailMissingInput
		st.Evidencia = "Bloqueado: " + Sanitize(strings.TrimSpace(motivo))
		p.transition(st, PasoBloqueado, motivo, s.now())
		p.Estado = "bloqueado"
		p.Actualizado = s.now()
		out = *p
		return nil
	})
	return out, err
}

func paso(p *Plan, num int) *Step {
	for i := range p.Pasos {
		if p.Pasos[i].Num == num {
			return &p.Pasos[i]
		}
	}
	return nil
}

// RecordModelStep cierra un paso RutaModelo con la respuesta del
// modelo como evidencia y suma su gasto real al plan (audit C3: el
// paso modelo por fin se ejecuta, fuera del lock, y queda contable).
// Falla cerrado si el paso no es modelo o el gasto rompe el techo.
func (s *Store) RecordModelStep(num int, evidencia string, tokens int) (Plan, error) {
	evidencia = strings.TrimSpace(evidencia)
	if evidencia == "" {
		return Plan{}, fmt.Errorf("%w: paso modelo hecho exige la respuesta como evidencia", ErrInvalid)
	}
	if tokens < 0 {
		tokens = 0
	}
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		st := paso(p, num)
		if st == nil {
			return fmt.Errorf("%w: no existe el paso %d", ErrInvalid, num)
		}
		if st.Ruta != RutaModelo {
			return fmt.Errorf("%w: el paso %d no es ruta modelo", ErrInvalid, num)
		}
		if p.PresupuestoTokens > 0 && p.TokensSpent+tokens > p.PresupuestoTokens {
			return fmt.Errorf("%w: gasto del paso (%d) rompe el presupuesto del plan (%d/%d)", ErrInvalid, tokens, p.TokensSpent, p.PresupuestoTokens)
		}
		st.Output = Sanitize(recortar(evidencia, maxEvidenciaRunes))
		st.Evidencia = st.Output
		st.TokensUsed += tokens
		p.TokensSpent += tokens
		p.transition(st, PasoHecho, "modelo dentro de presupuesto", s.now())
		p.Actualizado = s.now()
		if ok, _ := p.DoneCheck(); ok {
			p.Estado = "completado"
		}
		out = *p
		return nil
	})
	return out, err
}

// Runner ejecuta un paso local y devuelve (evidencia, ok). Lo inyecta
// el agente con sus herramientas Go; plan no conoce herramientas.
type Runner func(Step) (string, bool)

// ExecuteLocalBatch corre en una sola pasada los pasos locales
// elegibles seguidos, sin narrar intermedios: para en el primer paso
// de modelo/pregunta/bloqueado o que la herramienta no resuelva.
// Anti-bucle: cada fallo suma un intento; a MaxIntentosPaso el paso
// queda bloqueado pidiendo el dato. Devuelve el plan y el reporte.
func (s *Store) ExecuteLocalBatch(run Runner) (Plan, string, error) {
	var out Plan
	var reporte []string
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		if p.Estado == PlanPausado || p.Estado == PlanCancelado {
			return fmt.Errorf("%w: plan %s; reanúdalo antes de ejecutar", ErrInvalid, p.Estado)
		}
		for corridos := 0; corridos < MaxStepsPerTurn; corridos++ {
			next := p.Next()
			if next == nil {
				reporte = append(reporte, "Sin paso elegible: terminado o bloqueado.")
				break
			}
			if next.Ruta == RutaModelo {
				if !p.BudgetAllowsModel(500) {
					next.BlockKind = FailBudgetExceeded
					p.Estado = PlanBloqueado
					reporte = append(reporte, fmt.Sprintf("Paro en el paso %d [modelo]: fuera de presupuesto (%d/%d tokens); lo local ya quedó hecho a 0 tokens.", next.Num, p.TokensSpent, p.PresupuestoTokens))
				} else {
					reporte = append(reporte, fmt.Sprintf("Paro en el paso %d [modelo]: justifica llamada dentro de presupuesto (%d/%d); contexto mínimo: objetivo + salidas de dependencias.", next.Num, p.TokensSpent, p.PresupuestoTokens))
				}
				break
			}
			if next.Ruta != RutaLocal {
				next.BlockKind = FailMissingInput
				p.Estado = PlanBloqueado
				reporte = append(reporte, fmt.Sprintf("Paro en el paso %d [%s]: %s — dime el dato que falta y sigo sin repetir lo hecho.", next.Num, next.Ruta, next.Accion))
				break
			}
			entrada := p.ResolveInput(next.Accion)
			hash := inputHash(next.Accion, entrada)
			if next.LastInputHash == hash && next.Output != "" {
				next.Evidencia = next.Output
				p.transition(next, PasoHecho, "caché: misma entrada, sin re-ejecutar", s.now())
				reporte = append(reporte, fmt.Sprintf("✅ Paso %d reutilizado de caché a 0 tokens.", next.Num))
				continue
			}
			next.LastInputHash = hash
			p.transition(next, PasoEnCurso, "", s.now())
			evidencia, ok := run(Step{Num: next.Num, ID: next.ID, Herramienta: next.Herramienta, Args: next.Args, Accion: entrada, Ruta: next.Ruta, DependeDe: next.DependeDe})
			if ok {
				if fails := VerifyStepOutput(*next, evidencia); len(fails) > 0 {
					ok = false
					evidencia = "verificación fallida: " + strings.Join(fails, "; ")
					next.BlockKind = FailVerifyFailed
				}
			}
			if !ok {
				next.Intentos++
				maxIntentos := next.MaxAttempts
				if maxIntentos < 1 {
					maxIntentos = MaxIntentosPaso
				}
				if next.Intentos >= maxIntentos {
					next.Estado = PasoBloqueado
					next.BlockKind = FailLoopDetected
					next.Evidencia = fmt.Sprintf("Bloqueado tras %d intentos: ninguna herramienta local lo resolvió; dime el dato o la decisión que falta.", next.Intentos)
					p.Estado = "bloqueado"
					reporte = append(reporte, fmt.Sprintf("Paso %d bloqueado tras %d intentos (anti-bucle).", next.Num, next.Intentos))
				} else {
					next.Estado = PasoPendiente
					reporte = append(reporte, fmt.Sprintf("Paso %d no resuelto por herramienta local (intento %d/%d): %s", next.Num, next.Intentos, MaxIntentosPaso, next.Accion))
				}
				break // no reintentar ciegamente en la misma pasada
			}
			next.Output = Sanitize(recortar(strings.TrimSpace(evidencia), maxEvidenciaRunes))
			next.Evidencia = next.Output
			p.transition(next, PasoHecho, "herramienta local 0 tokens", s.now())
			reporte = append(reporte, fmt.Sprintf("✅ Paso %d hecho a 0 tokens — evidencia: %s", next.Num, recortar(next.Evidencia, 200)))
		}
		p.Actualizado = s.now()
		if ok, _ := p.DoneCheck(); ok {
			p.Estado = "completado"
		}
		out = *p
		return nil
	})
	return out, strings.Join(reporte, "\n"), err
}

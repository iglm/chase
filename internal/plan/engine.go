package plan

// Capa de arquitectura (docs/arquitectura-planificador-ejecutor-go.md):
// máquina de estados completa, DAG sin ciclos, plantillas
// deterministas, puertas de verificación, presupuesto, reanudación
// quirúrgica con el dato faltante y doctor. Todo Go stdlib, 0 tokens;
// el modelo nunca ordena, numera ni verifica estados.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/planner"
)

// Estados de plan (draft/active/paused/blocked/completed/cancelled
// en la arquitectura; en disco, español como el resto de Chase).
const (
	PlanBorrador   = "borrador"
	PlanActivo     = "activo"
	PlanPausado    = "pausado"
	PlanBloqueado  = "bloqueado"
	PlanCompletado = "completado"
	PlanCancelado  = "cancelado"
)

// FailureKind clasifica por qué un paso se detuvo, sin inventar.
type FailureKind string

const (
	FailNone           FailureKind = ""
	FailMissingInput   FailureKind = "falta_dato"
	FailInvalidInput   FailureKind = "entrada_invalida"
	FailPermissionDeny FailureKind = "sin_permiso"
	FailBudgetExceeded FailureKind = "fuera_de_presupuesto"
	FailLoopDetected   FailureKind = "bucle_detectado"
	FailVerifyFailed   FailureKind = "verificacion_fallida"
	FailExternalError  FailureKind = "error_externo"
)

// VerifyRule es una regla determinista de verificación de salida.
type VerifyRule struct {
	Type     string   `json:"type"` // non_empty, has_numbers, contains_keys, citations_valid
	Params   []string `json:"params,omitempty"`
	Required bool     `json:"required"`
}

// Transition audita cada cambio de estado de un paso.
type Transition struct {
	At     time.Time  `json:"at"`
	Paso   int        `json:"paso"`
	From   EstadoPaso `json:"from"`
	To     EstadoPaso `json:"to"`
	Reason string     `json:"reason,omitempty"`
}

const MaxStepsPerTurn = 12

// ValidateDAG rechaza ciclos, dependencias inexistentes y duplicados.
func ValidateDAG(steps []Step) error {
	seen := map[int]bool{}
	byNum := map[int]Step{}
	for _, s := range steps {
		if seen[s.Num] {
			return fmt.Errorf("%w: paso duplicado %d", ErrInvalid, s.Num)
		}
		seen[s.Num] = true
		byNum[s.Num] = s
	}
	state := map[int]int{} // 0 sin visitar, 1 visitando, 2 listo
	var dfs func(int) error
	dfs = func(n int) error {
		state[n] = 1
		for _, d := range byNum[n].DependeDe {
			if !seen[d] {
				return fmt.Errorf("%w: dependencia inexistente %d", ErrInvalid, d)
			}
			if state[d] == 1 {
				return fmt.Errorf("%w: ciclo en dependencias alrededor del paso %d", ErrInvalid, d)
			}
			if state[d] == 0 {
				if err := dfs(d); err != nil {
					return err
				}
			}
		}
		state[n] = 2
		return nil
	}
	for _, s := range steps {
		if state[s.Num] == 0 {
			if err := dfs(s.Num); err != nil {
				return err
			}
		}
	}
	return nil
}

// CriticalPath: cadena de pesos más larga entre pasos no cerrados.
func (p Plan) CriticalPath() int {
	byNum := map[int]Step{}
	for _, s := range p.Pasos {
		byNum[s.Num] = s
	}
	memo := map[int]int{}
	var depth func(int) int
	depth = func(n int) int {
		if v, ok := memo[n]; ok {
			return v
		}
		s := byNum[n]
		if s.Estado == PasoHecho || s.Estado == PasoOmitido || s.Estado == PasoObsoleto {
			memo[n] = 0
			return 0
		}
		w := s.Weight
		if w < 1 {
			w = 1
		}
		best := 0
		for _, d := range s.DependeDe {
			if v := depth(d); v > best {
				best = v
			}
		}
		memo[n] = best + w
		return memo[n]
	}
	max := 0
	for _, s := range p.Pasos {
		if v := depth(s.Num); v > max {
			max = v
		}
	}
	return max
}

// plantilla determinista según dominio; nil = pasos del planner.
func plantilla(request string) []Step {
	n := planner.Normalize(request)
	mk := func(acciones ...string) []Step {
		var out []Step
		for i, a := range acciones {
			st := Step{Accion: a, Ruta: RutaLocal, Estado: PasoPendiente, Weight: 1,
				Verify: []VerifyRule{{Type: "non_empty", Required: true}}}
			if i > 0 {
				st.DependeDe = []int{i} // se renumera en Build con offset
			}
			out = append(out, st)
		}
		return out
	}
	switch {
	case strings.Contains(n, "csv") || strings.Contains(n, "tabla") || strings.Contains(n, "datos"):
		return mk("Perfilar estructura, tipos y nulos de los datos",
			"Limpiar, normalizar y detectar anomalías",
			"Calcular métricas y agrupaciones con cifras exactas",
			"Presentar resultado con cifras verificadas y advertencias")
	case strings.Contains(n, "documento") || strings.Contains(n, "informe") || strings.Contains(n, "carta") || strings.Contains(n, "revisa el texto"):
		return mk("Analizar legibilidad y estructura del documento",
			"Verificar citas, enlaces y consistencia interna",
			"Generar lista de mejoras y diff propuesto")
	case strings.Contains(n, "vpn") || strings.Contains(n, "tir") || strings.Contains(n, "inversion") || strings.Contains(n, "credito") || strings.Contains(n, "financier"):
		return mk("Validar parámetros y flujos (montos, tasa, plazos)",
			"Calcular VPN, TIR, payback y escenarios",
			"Presentar resumen con supuestos y advertencias")
	case strings.Contains(n, "repo") || strings.Contains(n, "codigo") || strings.Contains(n, "github"):
		return mk("Inspeccionar archivos y configuración del repo",
			"Escanear secretos y políticas de seguridad",
			"Verificar criterios de cierre con checklist y evidencia")
	}
	return nil
}

var (
	rePlaceholder = regexp.MustCompile(`\{\{\s*(?:paso|step)-(\d+)\.output\s*\}\}|\{\{\s*var\.([A-Za-z0-9_]+)\s*\}\}`)
	reCitation    = regexp.MustCompile(`\[(\d+)\]`)
	reSecret      = regexp.MustCompile(`(?i)(api[_-]?key|secret|password|token|clave)\s*[:=]\s*\S+`)
	reANSI        = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

// Sanitize quita ANSI y enmascara asignaciones de secretos antes de
// persistir salidas/evidencia: nunca se guardan claves en disco.
func Sanitize(s string) string {
	s = reANSI.ReplaceAllString(s, "")
	return reSecret.ReplaceAllString(s, "$1=<oculto>")
}

// ResolveInput sustituye {{paso-N.output}} y {{var.x}}; placeholder
// sin resolver queda declarado, no inventado.
func (p Plan) ResolveInput(text string) string {
	return rePlaceholder.ReplaceAllStringFunc(text, func(m string) string {
		parts := rePlaceholder.FindStringSubmatch(m)
		if parts[1] != "" {
			n, _ := strconv.Atoi(parts[1])
			for _, s := range p.Pasos {
				if s.Num == n && s.Output != "" {
					return s.Output
				}
			}
			return "[sin salida del paso " + parts[1] + "]"
		}
		if v, ok := p.ContextVars[parts[2]]; ok {
			return v
		}
		return "[falta var." + parts[2] + "]"
	})
}

func inputHash(accion, entrada string) string {
	h := sha256.Sum256([]byte(accion + "\x00" + entrada))
	return hex.EncodeToString(h[:8])
}

// VerifyStepOutput aplica las reglas; devuelve fallos legibles.
func VerifyStepOutput(s Step, output string) []string {
	var fails []string
	for _, r := range s.Verify {
		switch r.Type {
		case "non_empty":
			if strings.TrimSpace(output) == "" || strings.HasPrefix(strings.ToLower(strings.TrimSpace(output)), "error") {
				fails = append(fails, "salida vacía o de error")
			}
		case "has_numbers":
			if !strings.ContainsAny(output, "0123456789") {
				fails = append(fails, "salida sin cifras calculadas")
			}
		case "contains_keys":
			for _, k := range r.Params {
				if !strings.Contains(output, k) {
					fails = append(fails, "falta sección obligatoria: "+k)
				}
			}
		case "citations_valid":
			max := 0
			if len(r.Params) > 0 {
				max, _ = strconv.Atoi(r.Params[0])
			}
			for _, m := range reCitation.FindAllStringSubmatch(output, -1) {
				n, _ := strconv.Atoi(m[1])
				if max == 0 || n < 1 || n > max {
					fails = append(fails, "cita ["+m[1]+"] sin fuente recolectada")
				}
			}
		}
	}
	return fails
}

// DoneGateMetrics: auditoría de cierre a 0 tokens.
func (p Plan) DoneGateMetrics() string {
	locales, hechos := 0, 0
	for _, s := range p.Pasos {
		if s.Estado == PasoHecho {
			hechos++
			if s.Ruta == RutaLocal && s.TokensUsed == 0 {
				locales++
			}
		}
	}
	pct := 0
	if hechos > 0 {
		pct = locales * 100 / hechos
	}
	return fmt.Sprintf("Auditoría de cierre: %d/%d pasos hechos a 0 tokens (%d%%), tokens usados %d de presupuesto %d, camino crítico restante %d.",
		locales, hechos, pct, p.TokensSpent, p.PresupuestoTokens, p.CriticalPath())
}

// BudgetAllowsModel: puerta de presupuesto antes de un paso modelo.
func (p Plan) BudgetAllowsModel(estimado int) bool {
	return p.PresupuestoTokens > 0 && p.TokensSpent+estimado <= p.PresupuestoTokens
}

func (p *Plan) transition(st *Step, to EstadoPaso, reason string, now time.Time) {
	p.History = append(p.History, Transition{At: now, Paso: st.Num, From: st.Estado, To: to, Reason: reason})
	if len(p.History) > 200 {
		p.History = p.History[len(p.History)-200:]
	}
	st.Estado = to
}

// SetPlanState pausa/cancela/reactiva el plan activo.
func (s *Store) SetPlanState(estado string) (Plan, error) {
	if estado != PlanPausado && estado != PlanCancelado && estado != PlanActivo {
		return Plan{}, fmt.Errorf("%w: estado de plan no permitido %q", ErrInvalid, estado)
	}
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		p.Estado = estado
		p.Actualizado = s.now()
		out = *p
		return nil
	})
	return out, err
}

// SkipStep omite un paso (opcional o confirmado por el dueño) y
// desbloquea dependientes; queda justificado en evidencia.
func (s *Store) SkipStep(num int, motivo string) (Plan, error) {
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
		if st.Estado == PasoHecho {
			return fmt.Errorf("%w: el paso %d ya está hecho", ErrInvalid, num)
		}
		st.Optional = true
		st.Evidencia = "Omitido por el dueño: " + strings.TrimSpace(motivo)
		p.transition(st, PasoOmitido, motivo, s.now())
		p.Actualizado = s.now()
		if ok, _ := p.DoneCheck(); ok {
			p.Estado = PlanCompletado
		}
		out = *p
		return nil
	})
	return out, err
}

// SupplyMissingInput inyecta el dato que faltaba, desbloquea el paso
// y deja el plan listo para reanudar la racha sin repetir lo hecho.
func (s *Store) SupplyMissingInput(clave, valor string) (Plan, error) {
	clave, valor = strings.TrimSpace(clave), strings.TrimSpace(valor)
	if clave == "" || valor == "" {
		return Plan{}, fmt.Errorf("%w: falta clave o valor del dato", ErrInvalid)
	}
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		if p.ContextVars == nil {
			p.ContextVars = map[string]string{}
		}
		p.ContextVars[clave] = Sanitize(recortar(valor, maxEvidenciaRunes))
		for i := range p.Pasos {
			st := &p.Pasos[i]
			if st.Estado == PasoBloqueado && (st.MissingField == clave || st.MissingField == "") {
				st.MissingField, st.BlockKind = "", FailNone
				st.Intentos = 0
				p.transition(st, PasoPendiente, "dato recibido: "+clave, s.now())
			}
		}
		if p.Estado == PlanBloqueado {
			p.Estado = PlanActivo
		}
		p.Actualizado = s.now()
		out = *p
		return nil
	})
	return out, err
}

// Doctor audita integridad del archivo de planes a 0 tokens.
func (s *Store) Doctor() string {
	var b strings.Builder
	fi, err := os.Stat(s.Path)
	if err != nil {
		return "Plan doctor 🩺: sin archivo de planes todavía (" + s.Path + "); nada corrupto, crea uno con «crea plan: <objetivo>»."
	}
	fmt.Fprintf(&b, "Plan doctor 🩺: %s, %d bytes, permisos %o", s.Path, fi.Size(), fi.Mode().Perm())
	if fi.Mode().Perm() != 0o600 {
		b.WriteString(" ⚠️ debería ser 0600")
	}
	s.mu.Lock()
	f, err := s.load()
	s.mu.Unlock()
	if err != nil {
		return b.String() + "\n⛔ No se pudo leer: " + err.Error()
	}
	bloqueados, huerfanos := 0, 0
	for _, p := range f.Planes {
		if err := ValidateDAG(p.Pasos); err != nil {
			huerfanos++
			fmt.Fprintf(&b, "\n⛔ %s: %v", p.ID, err)
		}
		for _, st := range p.Pasos {
			if st.Estado == PasoBloqueado {
				bloqueados++
			}
		}
	}
	fmt.Fprintf(&b, "\nPlanes: %d (activo %s), pasos bloqueados: %d, DAG inválidos: %d.", len(f.Planes), f.Activo, bloqueados, huerfanos)
	if huerfanos == 0 {
		b.WriteString("\n✅ Integridad OK a 0 tokens.")
	}
	return b.String()
}

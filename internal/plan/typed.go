package plan

// Pasos tipados DAG (Fase 2): nodos {id, herramienta, args,
// depends_on, estado} validados sin regex, persistidos en el mismo
// planes.json y compatibles con el plan en prosa: un nodo tipado se
// materializa como Step con ID/Herramienta/Args y DependeDe numérico,
// así Next/ExecuteLocalBatch/DoneCheck siguen mandando sin cambios.

import (
	"fmt"
	"strings"
)

// TypedNode es un nodo del DAG tipado. Ruta se deriva de la
// herramienta si viene vacía: "modelo" y "pregunta" son especiales,
// cualquier otra herramienta es local a 0 tokens.
type TypedNode struct {
	ID          string            `json:"id"`
	Herramienta string            `json:"herramienta"`
	Args        map[string]string `json:"args,omitempty"`
	DependsOn   []string          `json:"depends_on,omitempty"`
	Estado      EstadoPaso        `json:"estado,omitempty"`
	Accion      string            `json:"accion,omitempty"`
	Ruta        Ruta              `json:"ruta,omitempty"`
	Optional    bool              `json:"optional,omitempty"`
	Weight      int               `json:"weight,omitempty"`
	// EfectoExterno/EfectoID: ver Step. Un nodo externo se
	// registra en internal/efectos antes de despachar.
	EfectoExterno bool   `json:"efecto_externo,omitempty"`
	EfectoID      string `json:"efecto_id,omitempty"`
}

func rutaDeHerramienta(h string, r Ruta) Ruta {
	if r == RutaModelo || r == RutaPregunta || r == RutaLocal {
		return r
	}
	switch strings.ToLower(strings.TrimSpace(h)) {
	case "modelo", "model":
		return RutaModelo
	case "pregunta", "ask":
		return RutaPregunta
	default:
		return RutaLocal
	}
}

// ValidateTypedDAG rechaza ids vacíos/duplicados, herramientas
// vacías, dependencias inexistentes, auto-dependencias y ciclos.
func ValidateTypedDAG(nodes []TypedNode) error {
	return validateTypedDAG(nodes, nil)
}

// validateTypedDAG acepta dependencias externas vivas (pasos ya
// existentes del plan) para el replanteo local.
func validateTypedDAG(nodes []TypedNode, external map[string]bool) error {
	if len(nodes) == 0 {
		return fmt.Errorf("%w: DAG tipado sin nodos", ErrInvalid)
	}
	if len(nodes) > maxPasos {
		return fmt.Errorf("%w: DAG tipado con %d nodos, máximo %d", ErrInvalid, len(nodes), maxPasos)
	}
	byID := map[string]TypedNode{}
	for _, n := range nodes {
		id := strings.TrimSpace(n.ID)
		if id == "" {
			return fmt.Errorf("%w: nodo sin id", ErrInvalid)
		}
		if _, dup := byID[id]; dup {
			return fmt.Errorf("%w: id duplicado %q", ErrInvalid, id)
		}
		if strings.TrimSpace(n.Herramienta) == "" {
			return fmt.Errorf("%w: nodo %q sin herramienta", ErrInvalid, id)
		}
		byID[id] = n
	}
	state := map[string]int{}
	var dfs func(string) error
	dfs = func(id string) error {
		state[id] = 1
		for _, d := range byID[id].DependsOn {
			d = strings.TrimSpace(d)
			if d == id {
				return fmt.Errorf("%w: nodo %q depende de sí mismo", ErrInvalid, id)
			}
			if _, ok := byID[d]; !ok {
				if external[d] {
					continue
				}
				return fmt.Errorf("%w: nodo %q depende de %q inexistente", ErrInvalid, id, d)
			}
			if state[d] == 1 {
				return fmt.Errorf("%w: ciclo en el DAG alrededor de %q", ErrInvalid, d)
			}
			if state[d] == 0 {
				if err := dfs(d); err != nil {
					return err
				}
			}
		}
		state[id] = 2
		return nil
	}
	for _, n := range nodes {
		if state[n.ID] == 0 {
			if err := dfs(n.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// nodesToSteps materializa nodos como Steps numerados desde startNum,
// resolviendo depends_on por id contra idToNum (nodos previos ya
// existentes más los nuevos). Args se sanean: ningún secreto a disco.
func nodesToSteps(nodes []TypedNode, startNum int, idToNum map[string]int) []Step {
	for i, n := range nodes {
		idToNum[n.ID] = startNum + i
	}
	var out []Step
	for i, n := range nodes {
		accion := strings.TrimSpace(n.Accion)
		if accion == "" {
			accion = n.Herramienta
			if len(n.Args) > 0 {
				var parts []string
				for k, v := range n.Args {
					parts = append(parts, k+"="+v)
				}
				accion += " " + strings.Join(parts, " ")
			}
		}
		args := map[string]string{}
		for k, v := range n.Args {
			args[k] = Sanitize(v)
		}
		if len(args) == 0 {
			args = nil
		}
		estado := n.Estado
		if estado == "" {
			estado = PasoPendiente
		}
		st := Step{
			Num: startNum + i, ID: n.ID, Herramienta: n.Herramienta, Args: args,
			Accion: accion, Ruta: rutaDeHerramienta(n.Herramienta, n.Ruta),
			Estado: estado, Optional: n.Optional, Weight: n.Weight,
			EfectoExterno: n.EfectoExterno, EfectoID: n.EfectoID,
		}
		for _, d := range n.DependsOn {
			st.DependeDe = append(st.DependeDe, idToNum[strings.TrimSpace(d)])
		}
		out = append(out, st)
	}
	return out
}

// CreateTyped crea un plan activo desde un DAG tipado validado.
func (s *Store) CreateTyped(objetivo string, nodes []TypedNode, presupuestoTokens int) (Plan, error) {
	objetivo = strings.TrimSpace(objetivo)
	if objetivo == "" {
		return Plan{}, fmt.Errorf("%w: objetivo vacío", ErrInvalid)
	}
	if err := ValidateTypedDAG(nodes); err != nil {
		return Plan{}, err
	}
	now := s.now()
	p := Plan{
		ID:       fmt.Sprintf("PLAN-%s", now.UTC().Format("20060102T150405")),
		Objetivo: objetivo, PresupuestoTokens: presupuestoTokens,
		Verificacion: []string{"Cada paso hecho con evidencia; DAG sin ciclos"},
		Estado:       PlanActivo, Creado: now, Actualizado: now,
	}
	if presupuestoTokens == 0 {
		p.CriterioParada = "Presupuesto 0 tokens: ningún paso llama al modelo; si falta un dato, parar y pedir solo ese dato."
	} else {
		p.CriterioParada = fmt.Sprintf("Si el gasto se acerca a %d tokens o un paso falla 3 veces, parar y degradar a determinista.", presupuestoTokens)
	}
	p.Pasos = nodesToSteps(nodes, 1, map[string]int{})
	if err := ValidateDAG(p.Pasos); err != nil {
		return Plan{}, err
	}
	p.Tamano = tamanoDe(p)
	err := s.mutate(func(f *file) error {
		base, n := p.ID, 2
		for existe(f, p.ID) {
			p.ID = fmt.Sprintf("%s-%d", base, n)
			n++
		}
		f.Planes = append(f.Planes, p)
		if len(f.Planes) > maxPlanes {
			f.Planes = f.Planes[len(f.Planes)-maxPlanes:]
		}
		f.Activo = p.ID
		return nil
	})
	return p, err
}

// Resume reanuda exacta tras reinicio: los pasos en_curso (corte a
// mitad de ejecución) vuelven a pendiente y los hechos NO se tocan,
// así nada ya pagado se repaga. Excepción Frente B: un paso con
// efecto externo despachado sin confirmar NO vuelve a pendiente
// (eso sería el reintento ciego que duplica el efecto): queda
// bloqueado en cuarentena hasta que el registro de efectos o el
// dueño lo resuelvan. Sin consulta al WAL, todo paso externo
// en_curso se trata como incierto. Devuelve el plan y el
// siguiente paso elegible (los dependientes del bloqueado no son
// elegibles; las ramas independientes sí avanzan).
func (s *Store) Resume() (Plan, *Step, error) {
	return s.resume(nil)
}

// ReplanSubgraph replantea localmente el subgrafo fallido: el nodo
// fallido y sus descendientes no hechos quedan obsoletos (historia
// intacta) y los nodos de reemplazo entran dependiendo de lo ya
// hecho. Los pasos hechos nunca se tocan ni se repagan. Los
// reemplazos pueden depender por id de pasos existentes hechos o
// entre sí; depender de un obsoleto se rechaza.
func (s *Store) ReplanSubgraph(failedID string, replacements []TypedNode) (Plan, error) {
	if len(replacements) == 0 {
		return Plan{}, fmt.Errorf("%w: replanteo sin nodos de reemplazo", ErrInvalid)
	}
	var out Plan
	err := s.mutate(func(f *file) error {
		p := activo(f)
		if p == nil {
			return ErrNotFound
		}
		byID := map[string]*Step{}
		byNum := map[int]*Step{}
		for i := range p.Pasos {
			byID[p.Pasos[i].ID] = &p.Pasos[i]
			byNum[p.Pasos[i].Num] = &p.Pasos[i]
		}
		failed, ok := byID[failedID]
		if !ok {
			return fmt.Errorf("%w: no existe el nodo %q", ErrInvalid, failedID)
		}
		if failed.Estado == PasoHecho {
			return fmt.Errorf("%w: el nodo %q ya está hecho, no se replantea", ErrInvalid, failedID)
		}
		// Descendientes del fallido (transitivo por DependeDe).
		affected := map[int]bool{failed.Num: true}
		for changed := true; changed; {
			changed = false
			for _, st := range p.Pasos {
				if affected[st.Num] {
					continue
				}
				for _, d := range st.DependeDe {
					if affected[d] {
						affected[st.Num] = true
						changed = true
					}
				}
			}
		}
		// Validar reemplazos contra el plan: ids nuevos, deps vivas.
		idToNum := map[string]int{}
		for _, st := range p.Pasos {
			if !affected[st.Num] && st.Estado != PasoObsoleto {
				idToNum[st.ID] = st.Num
			}
		}
		external := map[string]bool{}
		for id := range idToNum {
			external[id] = true
		}
		if err := validateTypedDAG(replacements, external); err != nil {
			return err
		}
		for _, n := range replacements {
			if _, exists := byID[n.ID]; exists {
				return fmt.Errorf("%w: id de reemplazo %q ya existe en el plan", ErrInvalid, n.ID)
			}
			for _, d := range n.DependsOn {
				if _, inNew := map[string]bool{}[d]; inNew {
					continue
				}
				if _, live := idToNum[d]; live {
					continue
				}
				foundInNew := false
				for _, m := range replacements {
					if m.ID == d {
						foundInNew = true
					}
				}
				if !foundInNew {
					return fmt.Errorf("%w: reemplazo %q depende de %q obsoleto o inexistente", ErrInvalid, n.ID, d)
				}
			}
		}
		if len(p.Pasos)+len(replacements) > maxPasos {
			return fmt.Errorf("%w: el replanteo supera %d pasos", ErrInvalid, maxPasos)
		}
		for i := range p.Pasos {
			st := &p.Pasos[i]
			if affected[st.Num] && st.Estado != PasoHecho && st.Estado != PasoObsoleto {
				st.Evidencia = Sanitize("Obsoleto por replanteo local desde " + failedID)
				p.transition(st, PasoObsoleto, "replanteo local del subgrafo fallido", s.now())
			}
		}
		// DoneCheck ignora obsoletos; los reemplazos heredan el cierre.
		p.Pasos = append(p.Pasos, nodesToSteps(replacements, len(p.Pasos)+1, idToNum)...)
		if err := ValidateDAG(p.Pasos); err != nil {
			return err
		}
		if p.Estado == PlanBloqueado || p.Estado == PlanCompletado {
			p.Estado = PlanActivo
		}
		p.Tamano = tamanoDe(*p)
		p.Actualizado = s.now()
		out = *p
		return nil
	})
	return out, err
}

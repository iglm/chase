# Arquitectura y Diseño en Go (`stdlib`): Motor Determinista de Planificación y Ejecución (`internal/plan`)

**Autor:** Lucas Mateo Tabares Franco & Gemini (Arquitectura)  
**Repositorio:** `github.com/iglm/chase`  
**Paquete:** `internal/plan` (100% Biblioteca Estándar de Go `stdlib`, `CGO_ENABLED=0`)  
**Norte:** Planificar con estructura mínima, ejecutar rachas deterministas a **`0 tokens`**, persistir estado atómicamente, detenerse con precisión quirúrgica ante datos faltantes o límites de seguridad, y verificar cada criterio de cierre antes de dar por terminada una tarea.

---

## 1. Filosofía Operativa: El Planificador como Máquina de Estados Determinista

En la mayoría de agentes de IA, planificar y ejecutar se delega al modelo de lenguaje en cada turno: el modelo re-lee todo el historial, re-inventa pasos, repite trabajo ya hecho o narra cada micro-paso quemando miles de tokens.

En **Chase**, el paquete `internal/plan` separa radicalmente:
1. **Orquestación, estado, dependencias, verificación y pasos locales (`Go stdlib`, `0 tokens`)**: viven dentro del binario y avanzan en racha sin tocar el modelo.
2. **Razonamiento abierto o síntesis final (`internal/model`, bajo presupuesto)**: se invoca **únicamente** en los pasos etiquetados como `StepModeModel`, recibiendo exclusivamente el objetivo, los artefactos previos estrictamente necesarios y la instrucción del paso actual.

---

## 2. Arquitectura del Paquete `internal/plan`

```text
internal/plan/
├── types.go        # Estructuras de Plan, Step, Artifact, Transition y FailureKind
├── store.go        # Persistencia atómica (temp + fsync + rename), locks y permisos 0600
├── templates.go    # Generadores deterministas de planes frecuentes a 0 tokens
├── scheduler.go    # Resolución de grafo (depends_on), camino crítico y selección de paso
├── executor.go     # Motor de ejecución por rachas (0 tokens), reintentos, anti-bucle y batching
├── verify.go       # Puertas de verificación por paso (StepVerify) y cierre de plan (DoneGate)
├── router.go       # Intenciones naturales ("planifica:", "sigue", "paso N hecho", "estado plan")
└── plan_test.go    # Batería determinista de pruebas unitarias, concurrencia y recuperación
```

---

## 3. Modelo de Datos y Máquina de Estados (`types.go`)

### 3.1 Estados del Plan y del Paso

* **Estados de `Plan`**: `draft` (borrador), `active` (en ejecución), `paused` (pausado por usuario), `blocked` (detenido por dato faltante, permiso o presupuesto), `completed` (verificado y cerrado), `cancelled` (cancelado).
* **Estados de `Step`**: `pending` (pendiente), `ready` (dependencias cumplidas), `running` (en curso), `done` (completado y verificado), `blocked` (detenido con causa explícita), `skipped` (omitido con justificación), `obsolete` (invalidado por replanificación parcial).

### 3.2 Tipos Principales en Go

```go
package plan

import "time"

type PlanStatus string

const (
	PlanDraft     PlanStatus = "draft"
	PlanActive    PlanStatus = "active"
	PlanPaused    PlanStatus = "paused"
	PlanBlocked   PlanStatus = "blocked"
	PlanCompleted PlanStatus = "completed"
	PlanCancelled PlanStatus = "cancelled"
)

type StepStatus string

const (
	StepPending  StepStatus = "pending"
	StepReady    StepStatus = "ready"
	StepRunning  StepStatus = "running"
	StepDone     StepStatus = "done"
	StepBlocked  StepStatus = "blocked"
	StepSkipped  StepStatus = "skipped"
	StepObsolete StepStatus = "obsolete"
)

type ExecutionMode string

const (
	ModeLocalZeroToken ExecutionMode = "LOCAL_0T" // Herramienta local, memoria o regla determinista
	ModeModelBudgeted  ExecutionMode = "MODEL"    // Síntesis o razonamiento abierto bajo presupuesto
	ModeHumanConfirm   ExecutionMode = "CONFIRM"  // Requiere confirmación explícita del dueño
)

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

type PlanSize string

const (
	SizeXS PlanSize = "XS" // 1 paso local directo
	SizeS  PlanSize = "S"  // 2-3 pasos en un turno
	SizeM  PlanSize = "M"  // 4-8 pasos con dependencias
	SizeL  PlanSize = "L"  // >8 pasos o múltiples hitos
)

type VerifyRule struct {
	Type       string   `json:"type"`        // "non_empty", "has_numbers", "contains_keys", "file_exists", "citations_valid"
	Params     []string `json:"params"`      // Parámetros deterministas de verificación
	Required   bool     `json:"required"`    // Si es true, bloquea el cierre si falla
}

type Step struct {
	ID            string            `json:"id"`             // ej. "step-1"
	Order         int               `json:"order"`
	Title         string            `json:"title"`
	Action        string            `json:"action"`         // Nombre de herramienta local o instrucción acotada
	InputTemplate string            `json:"input_template"` // Puede referenciar {{step-1.output}}
	Mode          ExecutionMode     `json:"mode"`
	DependsOn     []string          `json:"depends_on"`
	Optional      bool              `json:"optional"`
	Weight        int               `json:"weight"`         // Peso para avance ponderado (1..5)
	Status        StepStatus        `json:"status"`
	Attempts      int               `json:"attempts"`
	MaxAttempts   int               `json:"max_attempts"`   // Por defecto 2 (anti-bucle)
	LastInputHash string            `json:"last_input_hash"`
	Output        string            `json:"output"`
	Evidence      string            `json:"evidence"`       // Prueba verificable (fórmula, conteo, SHA-256, cita)
	Verify        []VerifyRule      `json:"verify"`
	BlockReason   string            `json:"block_reason,omitempty"`
	BlockKind     FailureKind       `json:"block_kind,omitempty"`
	MissingField  string            `json:"missing_field,omitempty"`
	TokensUsed    int               `json:"tokens_used"`
	DurationMs    int64             `json:"duration_ms"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type Transition struct {
	Timestamp time.Time  `json:"timestamp"`
	StepID    string     `json:"step_id"`
	From      StepStatus `json:"from"`
	To        StepStatus `json:"to"`
	Reason    string     `json:"reason"`
}

// Plan representa el esquema de 5 campos fundamentales + estado persistente.
type Plan struct {
	ID              string            `json:"id"`
	ChatID          string            `json:"chat_id"`
	Title           string            `json:"title"`
	Size            PlanSize          `json:"size"`
	Status          PlanStatus        `json:"status"`
	// 1. Objetivo verificable
	Objective       string            `json:"objective"`
	// 2. Pasos atómicos y 3. Ruta local vs modelo
	Steps           []Step            `json:"steps"`
	// 4. Condición de parada / presupuesto
	MaxTokensBudget int               `json:"max_tokens_budget"`
	TokensSpent     int               `json:"tokens_spent"`
	StopCondition   string            `json:"stop_condition"`
	// 5. Criterios globales de cierre
	DoneCriteria    []VerifyRule      `json:"done_criteria"`
	ContextVars     map[string]string `json:"context_vars"` // Artefactos y parámetros del plan (sin secretos)
	History         []Transition      `json:"history"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}
```

---

## 4. Persistencia Atómica y Seguridad (`store.go`)

Para garantizar cero corrupción ante apagones, reinicios o concurrencia entre chat y cron:

1. **Aislamiento por Chat / Espacio de Trabajo**: Cada plan reside en `<state_dir>/plans/<chat_hash>/<plan_id>.json`, más un puntero `active_plan.txt` por chat.
2. **Escritura Atómica (`WriteAtomicJSON`)**:
   * Serializar con `json.MarshalIndent`.
   * Escribir en `<archivo>.tmp.<pid>.<ns>` con permisos `0600`.
   * Ejecutar `f.Sync()` y `f.Close()`.
   * Ejecutar `os.Rename(tmp, dst)` (operación atómica POSIX/Windows).
3. **Lock de Coordinación**: Bloqueo por archivo `.lock` exclusivo durante transiciones de estado para evitar carreras entre mensajes simultáneos y tareas programadas.
4. **Sanitización Anti-Secretos**: Antes de persistir `Output`, `Evidence` o `ContextVars`, pasar por `SanitizeControlAndANSI` y el escáner de patrones de credenciales para impedir guardar claves o tokens en disco.

```go
package plan

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Store struct {
	BaseDir string
}

func (s *Store) SavePlan(p *Plan) error {
	if err := os.MkdirAll(s.BaseDir, 0700); err != nil {
		return err
	}
	p.UpdatedAt = time.Now().UTC()
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	dst := filepath.Join(s.BaseDir, p.ID+".json")
	tmp := fmt.Sprintf("%s.tmp.%d.%d", dst, os.Getpid(), time.Now().UnixNano())

	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
```

---

## 5. Planificador Determinista y Grafo de Dependencias (`templates.go` & `scheduler.go`)

### 5.1 Plantillas Deterministas a `0 tokens` (`templates.go`)

Cuando el usuario escribe *"planifica: <objetivo>"*, el motor evalúa primero plantillas locales antes de gastar tokens en un LLM:

* **Plantilla Análisis de Datos / CSV**: `1. Perfilar estructura y nulos (LOCAL_0T)` $\rightarrow$ `2. Limpiar/normalizar y detectar anomalías (LOCAL_0T)` $\rightarrow$ `3. Calcular métricas estadísticas/agrupaciones (LOCAL_0T)` $\rightarrow$ `4. Síntesis ejecutiva con cifras verificadas (MODEL o LOCAL_0T)`.
* **Plantilla Edición / Revisión Documental**: `1. Analizar legibilidad y estructura (LOCAL_0T)` $\rightarrow$ `2. Verificar citas, enlaces y consistencia (LOCAL_0T)` $\rightarrow$ `3. Generar diff y lista de mejoras (LOCAL_0T)`.
* **Plantilla Evaluación Financiera**: `1. Validar parámetros y flujos (LOCAL_0T)` $\rightarrow$ `2. Calcular VPN, TIR, Payback y escenarios (LOCAL_0T)` $\rightarrow$ `3. Generar resumen con advertencias (LOCAL_0T)`.
* **Plantilla Técnica / Código / Repo**: `1. Inspeccionar archivos y AST/configuración (LOCAL_0T)` $\rightarrow$ `2. Escanear secretos y políticas de seguridad (LOCAL_0T)` $\rightarrow$ `3. Verificar criterios de cierre y checklist (LOCAL_0T)`.

### 5.2 Resolución de Dependencias y Selección del Siguiente Paso (`scheduler.go`)

El planificador implementa:
1. **Detección de Ciclos (DFS con 3 colores)**: Rechaza cualquier plan cuya lista `depends_on` forme un ciclo.
2. **Cálculo de Camino Crítico (`CriticalPath`)**: Calcula la cadena más larga de pesos entre pasos pendientes para priorizar los pasos que desbloquean más trabajo posterior.
3. **Selección de Pasos Elegibles (`NextRunnableSteps`)**:
   * Un paso `S` pasa de `pending` a `ready` si y solo si **todos** los IDs en `S.DependsOn` están en estado `done` o `skipped` (si eran opcionales).
   * Entre varios pasos `ready`, se priorizan primero los `LOCAL_0T` con mayor impacto en el camino crítico.

```go
package plan

import "errors"

// ValidateDAG garantiza que no existan ciclos ni referencias a pasos inexistentes.
func ValidateDAG(steps []Step) error {
	index := make(map[string]Step, len(steps))
	for _, s := range steps {
		if _, dup := index[s.ID]; dup {
			return errors.New("id de paso duplicado: " + s.ID)
		}
		index[s.ID] = s
	}
	// 0 = no visitado, 1 = visitando, 2 = visitado
	state := make(map[string]int, len(steps))
	var dfs func(id string) error
	dfs = func(id string) error {
		state[id] = 1
		for _, dep := range index[id].DependsOn {
			if _, ok := index[dep]; !ok {
				return errors.New("dependencia inexistente: " + dep)
			}
			if state[dep] == 1 {
				return errors.New("ciclo detectado en dependencias alrededor de: " + dep)
			}
			if state[dep] == 0 {
				if err := dfs(dep); err != nil {
					return err
				}
			}
		}
		state[id] = 2
		return nil
	}
	for _, s := range steps {
		if state[s.ID] == 0 {
			if err := dfs(s.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// NextEligibleStep devuelve el índice del próximo paso listo para ejecutarse.
func NextEligibleStep(p *Plan) int {
	statusByID := make(map[string]StepStatus, len(p.Steps))
	for _, s := range p.Steps {
		statusByID[s.ID] = s.Status
	}
	bestIdx := -1
	bestScore := -1
	for i, s := range p.Steps {
		if s.Status != StepPending && s.Status != StepReady {
			continue
		}
		ready := true
		for _, dep := range s.DependsOn {
			st := statusByID[dep]
			if st != StepDone && st != StepSkipped {
				ready = false
				break
			}
		}
		if !ready {
			continue
		}
		score := s.Weight * 10
		if s.Mode == ModeLocalZeroToken {
			score += 50 // Prioridad absoluta a ejecución a 0 tokens
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	return bestIdx
}
```

---

## 6. Motor de Ejecución por Rachas y Guardias (`executor.go`)

El ejecutor sigue un ciclo determinista estricto por turno (`RunTurn`):

1. **Inyección de Artefactos (`ResolveInputTemplate`)**: Sustituye placeholders como `{{step-1.output}}` o `{{var.archivo}}` en la entrada del paso.
2. **Caché de Paso Idéntico**: Calcula `SHA-256` de `(step.Action + resolvedInput)`. Si el paso ya se ejecutó con ese mismo hash y sigue vigente, reutiliza su resultado sin re-ejecutar.
3. **Ejecución en Racha (`MaxStepsPerTurn = 12`)**:
   * Mientras el siguiente paso elegible sea `LOCAL_0T`, lo ejecuta en Go puro, valida sus reglas `VerifyRule`, guarda `Output` + `Evidence`, registra la transición y salta inmediatamente al siguiente paso sin detenerse a narrar.
   * Si encuentra un paso `ModeHumanConfirm`, detiene la racha, marca el plan `blocked` (`sin_permiso`) y pide confirmación explícita al dueño.
   * Si encuentra un paso `ModeModelBudgeted`:
     * Verifica `p.TokensSpent + estimatedTurnTokens <= p.MaxTokensBudget`.
     * Si no alcanza el presupuesto, degrada limpiamente (`fuera_de_presupuesto`), entrega todo lo resuelto a `0 tokens` y declara qué paso requiere presupuesto.
     * Si alcanza, empaqueta **solo** `Objective` + salidas de `DependsOn` + `Step.Action` (contexto mínimo suficiente) y llama al modelo una sola vez.
4. **Anti-Bucle (`MaxAttempts = 2`)**:
   * Si un paso falla dos veces con el mismo `LastInputHash` o sin progreso, pasa a `StepBlocked` con `FailLoopDetected` y explica exactamente qué dato o corrección necesita.
5. **Inyección Quirúrgica de Dato Faltante (`SupplyMissingInput`)**:
   * Cuando el usuario responde al bloqueo (ej. *"la tasa es 1.5%"* o *"usa reporte.csv"*), el motor inyecta el valor en `ContextVars` / `InputTemplate`, cambia el paso de `blocked` $\rightarrow$ `ready` y reanuda la racha desde ese punto exacto sin tocar los pasos ya `done`.

---

## 7. Puertas de Verificación y Cierre (`verify.go`)

Ningún paso ni plan se cierra por simple intuición:

1. **Verificación a Nivel de Paso (`VerifyStepOutput`)**:
   * `non_empty`: salida no vacía y sin prefijos de error.
   * `has_numbers`: confirma presencia de valores numéricos calculados.
   * `contains_keys`: verifica que el reporte contenga secciones obligatorias (ej. `Resultado`, `Fórmula`).
   * `citations_valid`: comprueba que cada referencia `[n]` en la síntesis corresponda a una fuente real recolectada en pasos previos.
2. **Puerta de Cierre del Plan (`EvaluateDoneGate`)**:
   * Comprueba que **todos** los pasos con `Optional == false` estén en estado `done`.
   * Calcula métricas finales de auditoría:
     * `% de pasos resueltos a 0 tokens`.
     * `Tokens totales usados vs. presupuesto`.
     * `Lista de supuestos y límites honestos` (qué no se ejecutó o qué pasos opcionales se omitieron).

---

## 8. Integración con el Router de Chase (`router.go`)

El router intercepta en lenguaje natural a **`0 tokens`** antes de cualquier llamada al modelo:

| Intención Natural del Usuario | Acción Determinista en `internal/plan` (`0 tokens`) |
| :--- | :--- |
| `"planifica: <objetivo>"` | Genera el plan en modo `draft` (sin efectos secundarios), estima pasos `LOCAL_0T` vs `MODEL` y lo muestra para aprobación o ajuste. |
| `"planifica y ejecuta: <objetivo>"` / `"haz un plan para <objetivo> y ejecútalo"` | Construye el DAG, valida precondiciones, corre toda la racha `LOCAL_0T` y entrega avance/resultado. |
| `"sigue"` / `"continúa el plan"` / `"ejecuta el siguiente paso"` | Carga el plan activo desde `Store`, resuelve `NextEligibleStep` y avanza hasta completar o encontrar bloqueo. |
| `"paso 2 hecho"` / `"marca paso 2 como completado"` | Actualiza `step-2` a `done` con transición auditada, recalcula elegibles y continúa la racha. |
| `"salta paso 3"` / `"omite paso 3"` | Marca `step-3` como `skipped` (si es opcional o confirmado) y desbloquea dependientes. |
| `"en qué va el plan"` / `"estado del plan"` / `"/plan"` | Renderiza avance ponderado (`%`), pasos hechos, paso actual, bloqueos y tokens consumidos (`0 tokens`). |
| `"pausa el plan"` / `"cancela el plan"` | Cambia estado del plan atómicamente y libera foco activo. |
| `"plan doctor"` | Audita integridad de archivos JSON en `<state_dir>/plans/`, detecta bloqueos huérfanos y reporta salud a `0 tokens`. |

---

## 9. Criterios de Aceptación y Pruebas (`plan_test.go`)

Antes de integrar en producción, `go test ./internal/plan/...` debe validar como mínimo:

1. **Validación DAG**: rechazo determinista de ciclos (`A -> B -> A`) y dependencias inexistentes.
2. **Ejecución en racha a `0 tokens`**: plan de 5 pasos locales encadenados donde `step-3` consume `{{step-1.output}}` y `{{step-2.output}}` en una sola invocación sin tocar el modelo.
3. **Bloqueo quirúrgico y reanudación**: plan que se detiene en `step-2` por `falta_dato`, persiste estado en disco, recibe el dato en el siguiente turno y termina `step-2` $\rightarrow$ `step-3` $\rightarrow$ `completed` sin repetir `step-1`.
4. **Respeto estricto de presupuesto**: plan que completa 3 pasos `LOCAL_0T` y se detiene limpiamente antes de un paso `MODEL` si `TokensSpent >= MaxTokensBudget`.
5. **Persistencia atómica**: verificación de permisos `0600`, ausencia de archivos `.tmp` residuales y recuperación íntegra tras recargar desde disco.
6. **Puerta de cierre (`DoneGate`)**: bloqueo de cierre si un paso obligatorio quedó `blocked` o no superó su `VerifyRule`.
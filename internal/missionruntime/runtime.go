package missionruntime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// Runtime une las piezas en la API que usa la capa agent. Un Runtime es una
// misión: sobre del turno, estado, traza, catálogo, aprobaciones, ledger,
// cuota, memoria y evidencia comparten el mismo ciclo de vida.
type Runtime struct {
	Envelope  TurnEnvelope
	Mission   *Mission
	Tracer    *Tracer
	Registry  *Registry
	Approvals *ApprovalStore
	Ledger    *Ledger
	Budget    *Budget
	Memory    *MemoryStore
	Evidence  *EvidenceStore
	// Efectos es el WAL durable de efectos externos (Frente B).
	// Toda herramienta cuya ficha declara EfectoExterno pasa por
	// ahí antes de despachar; sin WAL, un efecto externo no corre
	// (fallo cerrado, nunca despacho ciego).
	Efectos *efectos.Store
	// Sondas de solo lectura por id de herramienta.
	Sondas map[string]efectos.Sonda
}

// NewRuntime crea el runtime de una misión a partir del texto crudo del
// usuario, que queda protegido verbatim en el sobre del turno.
func NewRuntime(missionID, rawUserText string, budgetLimit float64) *Runtime {
	r := &Runtime{
		Envelope:  NewTurnEnvelope(missionID, rawUserText, time.Now()),
		Mission:   NewMission(missionID),
		Tracer:    NewTracer(),
		Registry:  NewRegistry(),
		Approvals: NewApprovalStore(),
		Ledger:    NewLedger(),
		Budget:    NewBudget(budgetLimit),
		Memory:    NewMemoryStore(),
		Evidence:  NewEvidenceStore(),
	}
	_ = r.Tracer.Record(StageUserMessage, "mensaje recibido", map[string]string{
		"envelope_hash": r.Envelope.Hash(),
	})
	return r
}

// CheckFastPath comprueba la lista blanca cerrada sobre el texto crudo y deja
// el veredicto en la traza. Si coincide, la misión puede resolverse en local
// sin gastar modelo; si no, el modelo piensa con el texto verbatim.
func (r *Runtime) CheckFastPath() FastPathResult {
	result := CheckFastPath(r.Envelope.Raw())
	detail := result.Reason
	if result.Matched {
		detail = "resuelto en local: " + string(result.Kind)
	}
	_ = r.Tracer.Record(StageFastPathCheck, detail, nil)
	return result
}

// Interpret marca la misión como interpretada.
func (r *Runtime) Interpret() error {
	return r.Mission.Transition(StateInterpretada, "mensaje interpretado")
}

// Plan marca la misión como planificada.
func (r *Runtime) Plan() error {
	return r.Mission.Transition(StatePlanificada, "plan construido")
}

// BuildContext construye el contexto con el presupuesto del 20 % y su
// reparto 30/25/20/15/10, eligiendo memoria por autoridad descendente.
func (r *Runtime) BuildContext(totalWindow int) (ContextAllocation, []MemoryRecord) {
	alloc := AllocateContext(totalWindow)
	selected := r.Memory.SelectForContext(alloc.UserMemory + alloc.ProjectContext)
	_ = r.Tracer.Record(StageContextBuild, "contexto construido", map[string]string{
		"cap_tokens": fmt.Sprint(alloc.Cap),
		"records":    fmt.Sprint(len(selected)),
	})
	return alloc, selected
}

// BuildToolCatalog selecciona las candidatas del turno, máximo doce y una
// línea cada una, y deja la selección en la traza.
func (r *Runtime) BuildToolCatalog(query string) DiscoveryResult {
	discovery := r.Registry.Discover(query)
	_ = r.Tracer.Record(StageToolCatalogBuild, "catálogo construido", map[string]string{
		"candidates": fmt.Sprint(len(discovery.Candidates)),
		"total":      fmt.Sprint(discovery.TotalTools),
	})
	return discovery
}

// Decide registra la decisión del modelo y pasa a ejecutando.
func (r *Runtime) Decide(detail string) error {
	_ = r.Tracer.Record(StageModelDecision, detail, nil)
	if r.Mission.State() == StatePlanificada {
		return r.Mission.Transition(StateEjecutando, "el modelo decidió el siguiente paso")
	}
	return nil
}

// ToolCall describe una llamada concreta a una herramienta.
type ToolCall struct {
	ToolID     string
	Args       json.RawMessage
	Scope      string
	ApprovalID string // obligatorio si el manifiesto exige aprobación
	// PasoID es la identidad estable del paso para el registro de
	// efectos: el mismo paso reintentado tras un reinicio trae el
	// mismo PasoID y no se duplica. Vacío = se deriva de la clave
	// de idempotencia (mismos argumentos, mismo paso).
	PasoID string
	// ErrorDefinitivo declara que si fn falla, el destino rechazó
	// sin actuar (absent). Sin declarar, un fallo es incierto y
	// pasa por sonda/cuarentena: nunca reintento ciego.
	ErrorDefinitivo bool
}

// ExecuteTool ejecuta una herramienta respetando, en este orden, el
// manifiesto, la aprobación atada por hash, la cuota con tope duro y el
// ledger de idempotencia. Si la cuota se agota, la misión se pausa en vez de
// seguir gastando; si el efecto ya se hizo, no se repite.
func (r *Runtime) ExecuteTool(call ToolCall, fn func() (string, error)) (string, bool, error) {
	manifest, ok := r.Registry.Get(call.ToolID)
	if !ok {
		return "", false, fmt.Errorf("missionruntime: herramienta %q no registrada", call.ToolID)
	}
	if !r.Budget.CanAfford(manifest.Cost.QuotaUnits) {
		_ = r.Mission.Transition(StatePausadaPresupuesto, "cuota de la tarea agotada")
		return "", false, ErrBudgetExceeded
	}
	if manifest.Permission != PermissionNone {
		if call.ApprovalID == "" {
			_ = r.Mission.Transition(StateEsperandoAprobacion, "la herramienta exige aprobación")
			return "", false, fmt.Errorf("missionruntime: %s exige aprobación antes de ejecutar", call.ToolID)
		}
		req := ApprovalRequest{
			ToolID: manifest.ID, ToolVersion: manifest.Version,
			ToolHash: manifest.Hash(), Args: call.Args, Scope: call.Scope,
		}
		if err := r.Approvals.Consume(call.ApprovalID, req, time.Now()); err != nil {
			return "", false, err
		}
	}
	if err := r.Budget.Charge(manifest.Cost.QuotaUnits); err != nil {
		if errors.Is(err, ErrBudgetExceeded) {
			_ = r.Mission.Transition(StatePausadaPresupuesto, "cuota de la tarea agotada")
		}
		return "", false, err
	}
	key, err := IdempotencyKey(manifest.ID, manifest.Version, call.Args)
	if err != nil {
		return "", false, err
	}
	_ = r.Tracer.Record(StageToolExecution, manifest.ID, map[string]string{
		"version": manifest.Version, "idempotency_key": key,
	})
	if manifest.EfectoExterno {
		return r.executeExternal(manifest, call, key, fn)
	}
	if manifest.Idempotency == IdempotencyUnsafe {
		result, err := fn()
		return result, true, err
	}
	return r.Ledger.ExecuteOnce(key, manifest.ID, call.Args, fn)
}

// executeExternal es el cableado del punto de estrangulamiento
// con el registro durable de efectos: la clave se persiste en
// prepared antes de despachar, lo confirmado no se repite, lo
// incierto pasa por la sonda o a cuarentena, y lo irreversible
// sin sonda solo corre con la aprobación del dueño ya consumida.
func (r *Runtime) executeExternal(manifest ToolManifest, call ToolCall, key string, fn func() (string, error)) (string, bool, error) {
	if r.Efectos == nil {
		return "", false, fmt.Errorf("missionruntime: %s declara efecto externo pero no hay registro de efectos (WAL); no se despacha a ciegas", manifest.ID)
	}
	argsHash, err := ArgsHash(call.Args)
	if err != nil {
		return "", false, err
	}
	pasoID := call.PasoID
	if pasoID == "" {
		pasoID = "mr-" + key[:16]
	}
	var sonda efectos.Sonda
	if r.Sondas != nil {
		sonda = r.Sondas[manifest.ID]
	}
	ficha := efectos.Ficha{
		ID: pasoID, Herramienta: manifest.ID, Destino: call.Scope,
		Resumen:           manifest.Summary,
		ClaveIdempotencia: key, ClaveNativa: manifest.ClaveNativa,
		ArgsHash: argsHash, Irreversible: manifest.Irreversible,
		TieneSonda: manifest.TieneSonda && sonda != nil,
		// La aprobación atada por hash ya se consumió arriba si la
		// ficha la exigía: eso es la confirmación exacta del dueño.
		ManualConfirmado: manifest.Permission != PermissionNone,
	}
	var crudo string
	res, err := r.Efectos.Execute(context.Background(), ficha,
		func(_ context.Context, _ string) (string, error) {
			result, ferr := fn()
			crudo = result
			if ferr != nil && call.ErrorDefinitivo {
				return "", efectos.Definitivo(ferr)
			}
			return result, ferr
		}, sonda)
	if err != nil {
		return "", res.Ejecutado, err
	}
	if res.Ejecutado {
		return crudo, true, nil
	}
	// Ya estaba confirmado: recibo guardado, sin repetir el efecto.
	return res.Efecto.Resultado, false, nil
}

// RequestApproval emite la aprobación de una llamada y pausa la misión en
// esperando_aprobacion hasta que el usuario responda.
func (r *Runtime) RequestApproval(call ToolCall, ttl time.Duration) (Approval, error) {
	manifest, ok := r.Registry.Get(call.ToolID)
	if !ok {
		return Approval{}, fmt.Errorf("missionruntime: herramienta %q no registrada", call.ToolID)
	}
	approval, err := r.Approvals.Issue(ApprovalRequest{
		ToolID: manifest.ID, ToolVersion: manifest.Version,
		ToolHash: manifest.Hash(), Args: call.Args, Scope: call.Scope,
	}, ttl)
	if err != nil {
		return Approval{}, err
	}
	if r.Mission.State() == StateEjecutando || r.Mission.State() == StatePlanificada {
		_ = r.Mission.Transition(StateEsperandoAprobacion, "esperando aprobación del usuario")
	}
	return approval, nil
}

// ResumeAfterApproval reanuda la misión tras la aprobación. La aprobación
// en sí se consume al ejecutar, atada a los argumentos exactos.
func (r *Runtime) ResumeAfterApproval() error {
	return r.Mission.Transition(StateEjecutando, "aprobación recibida; se reanuda")
}

// ResumeAfterTopUp amplía la cuota con autorización y reanuda la misión.
func (r *Runtime) ResumeAfterTopUp(extra float64) error {
	r.Budget.TopUp(extra)
	return r.Mission.Transition(StateEjecutando, "cuota ampliada; se reanuda")
}

// Observe registra la compactación de la observación de una herramienta.
func (r *Runtime) Observe(summary string) {
	_ = r.Tracer.Record(StageObservationCompaction, summary, nil)
}

// Review pasa a verificando y registra la revisión del modelo.
func (r *Runtime) Review(detail string) error {
	_ = r.Tracer.Record(StageModelReview, detail, nil)
	return r.Mission.Transition(StateVerificando, "revisión antes de entregar")
}

// Deliver registra la respuesta final, entrega la misión y cierra la traza
// con TRACE_AND_LEARN.
func (r *Runtime) Deliver() error {
	_ = r.Tracer.Record(StageFinalResponse, "respuesta final", nil)
	if err := r.Mission.Transition(StateEntregada, "respuesta entregada"); err != nil {
		return err
	}
	return r.Tracer.Record(StageTraceAndLearn, "traza guardada para aprender", nil)
}

// Fail marca la misión como fallida con su motivo.
func (r *Runtime) Fail(reason string) error {
	return r.Mission.Transition(StateFallida, reason)
}

// Cancel cancela la misión con su motivo.
func (r *Runtime) Cancel(reason string) error {
	return r.Mission.Transition(StateCancelada, reason)
}

// Degrade marca la misión como degradada: se entrega algo menor que lo
// pedido, declarado como tal, en vez de fingir el resultado completo.
func (r *Runtime) Degrade(reason string) error {
	return r.Mission.Transition(StateDegradada, reason)
}

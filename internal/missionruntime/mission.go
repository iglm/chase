// Package missionruntime implementa el núcleo determinista de una misión de
// Chase bajo la doctrina «modelo primero para pensar, local primero para
// ejecutar, reglas para proteger y caché para ahorrar».
//
// El paquete no llama a ningún modelo ni a la red. Ofrece a la capa agent
// estados explícitos con transiciones guardadas, una traza ordenada, un
// fast-path de lista blanca cerrada, un manifiesto único de herramientas,
// aprobaciones reanudables de un solo uso, un ledger de idempotencia, cuota
// por tarea con tope duro, memoria por capas con procedencia, un almacén de
// evidencia citable, la escalera de coste web con clasificación de bloqueos
// sin evasión y una suite de evaluación común.
package missionruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// MissionState es el estado explícito de una misión. Los valores son
// estables porque se persisten y se muestran al usuario.
type MissionState string

const (
	StateRecibida            MissionState = "recibida"
	StateInterpretada        MissionState = "interpretada"
	StatePlanificada         MissionState = "planificada"
	StateEjecutando          MissionState = "ejecutando"
	StateEsperandoAprobacion MissionState = "esperando_aprobacion"
	StatePausadaPresupuesto  MissionState = "pausada_presupuesto"
	StateVerificando         MissionState = "verificando"
	StateEntregada           MissionState = "entregada"
	StateFallida             MissionState = "fallida"
	StateDegradada           MissionState = "degradada"
	StateCancelada           MissionState = "cancelada"
)

// AllMissionStates devuelve todos los estados en orden de ciclo de vida.
func AllMissionStates() []MissionState {
	return []MissionState{
		StateRecibida, StateInterpretada, StatePlanificada, StateEjecutando,
		StateEsperandoAprobacion, StatePausadaPresupuesto, StateVerificando,
		StateEntregada, StateFallida, StateDegradada, StateCancelada,
	}
}

// IsTerminal indica si el estado cierra la misión sin salida posible.
func (s MissionState) IsTerminal() bool {
	return s == StateEntregada || s == StateFallida || s == StateCancelada
}

// allowedTransitions es la tabla guardada de transiciones. Ninguna
// transición fuera de esta tabla es válida, aunque parezca conveniente.
var allowedTransitions = map[MissionState][]MissionState{
	StateRecibida:            {StateInterpretada, StateCancelada, StateFallida},
	StateInterpretada:        {StatePlanificada, StateCancelada, StateFallida},
	StatePlanificada:         {StateEjecutando, StateEsperandoAprobacion, StateCancelada, StateFallida},
	StateEjecutando:          {StateEsperandoAprobacion, StatePausadaPresupuesto, StateVerificando, StateDegradada, StateCancelada, StateFallida},
	StateEsperandoAprobacion: {StateEjecutando, StateCancelada, StateFallida},
	StatePausadaPresupuesto:  {StateEjecutando, StateCancelada, StateFallida},
	StateVerificando:         {StateEntregada, StateEjecutando, StateDegradada, StateCancelada, StateFallida},
	StateDegradada:           {StateEjecutando, StateVerificando, StateEntregada, StateCancelada, StateFallida},
	StateEntregada:           {},
	StateFallida:             {},
	StateCancelada:           {},
}

// CanTransition indica si la transición está permitida por la tabla.
func CanTransition(from, to MissionState) bool {
	for _, candidate := range allowedTransitions[from] {
		if candidate == to {
			return true
		}
	}
	return false
}

// ErrInvalidTransition se devuelve cuando una transición no está guardada.
var ErrInvalidTransition = errors.New("missionruntime: transición de misión no permitida")

// StateChange registra una transición con su motivo y su instante.
type StateChange struct {
	From   MissionState `json:"from"`
	To     MissionState `json:"to"`
	Reason string       `json:"reason,omitempty"`
	At     time.Time    `json:"at"`
}

// Mission es una misión con estado explícito e historial de transiciones.
type Mission struct {
	mu      sync.Mutex
	ID      string
	state   MissionState
	history []StateChange
	now     func() time.Time
}

// NewMission crea una misión en estado recibida.
func NewMission(id string) *Mission {
	return &Mission{ID: id, state: StateRecibida, now: time.Now}
}

// State devuelve el estado actual.
func (m *Mission) State() MissionState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// History devuelve una copia del historial de transiciones.
func (m *Mission) History() []StateChange {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]StateChange, len(m.history))
	copy(out, m.history)
	return out
}

// Transition mueve la misión al estado destino si la tabla lo permite. Si no
// lo permite, el estado queda intacto y se devuelve ErrInvalidTransition.
func (m *Mission) Transition(to MissionState, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !CanTransition(m.state, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, m.state, to)
	}
	m.history = append(m.history, StateChange{From: m.state, To: to, Reason: reason, At: m.now()})
	m.state = to
	return nil
}

// TraceStage es una etapa de la traza de un turno. Los valores son estables
// porque alimentan paneles, registros y la suite de evaluación.
type TraceStage string

const (
	StageUserMessage           TraceStage = "USER_MESSAGE"
	StageFastPathCheck         TraceStage = "FAST_PATH_CHECK"
	StageContextBuild          TraceStage = "CONTEXT_BUILD"
	StageToolCatalogBuild      TraceStage = "TOOL_CATALOG_BUILD"
	StageModelDecision         TraceStage = "MODEL_DECISION"
	StageToolExecution         TraceStage = "TOOL_EXECUTION"
	StageObservationCompaction TraceStage = "OBSERVATION_COMPACTION"
	StageModelReview           TraceStage = "MODEL_REVIEW"
	StageFinalResponse         TraceStage = "FINAL_RESPONSE"
	StageTraceAndLearn         TraceStage = "TRACE_AND_LEARN"
)

// AllTraceStages devuelve las etapas en el orden canónico de un turno.
func AllTraceStages() []TraceStage {
	return []TraceStage{
		StageUserMessage, StageFastPathCheck, StageContextBuild,
		StageToolCatalogBuild, StageModelDecision, StageToolExecution,
		StageObservationCompaction, StageModelReview, StageFinalResponse,
		StageTraceAndLearn,
	}
}

func isKnownStage(s TraceStage) bool {
	for _, known := range AllTraceStages() {
		if known == s {
			return true
		}
	}
	return false
}

// TraceEvent es un evento de traza con secuencia monótona.
type TraceEvent struct {
	Seq    int               `json:"seq"`
	Stage  TraceStage        `json:"stage"`
	Detail string            `json:"detail,omitempty"`
	Fields map[string]string `json:"fields,omitempty"`
	At     time.Time         `json:"at"`
}

// Tracer acumula la traza de un turno de forma segura para concurrencia.
type Tracer struct {
	mu     sync.Mutex
	events []TraceEvent
	now    func() time.Time
}

// NewTracer crea un trazador vacío.
func NewTracer() *Tracer { return &Tracer{now: time.Now} }

// Record añade un evento de una etapa conocida. Una etapa desconocida se
// rechaza para que la traza nunca contenga vocabulario inventado.
func (t *Tracer) Record(stage TraceStage, detail string, fields map[string]string) error {
	if !isKnownStage(stage) {
		return fmt.Errorf("missionruntime: etapa de traza desconocida %q", stage)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var copied map[string]string
	if len(fields) > 0 {
		copied = make(map[string]string, len(fields))
		for k, v := range fields {
			copied[k] = v
		}
	}
	t.events = append(t.events, TraceEvent{
		Seq: len(t.events) + 1, Stage: stage, Detail: detail, Fields: copied, At: t.now(),
	})
	return nil
}

// Events devuelve una copia de los eventos registrados.
func (t *Tracer) Events() []TraceEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]TraceEvent, len(t.events))
	copy(out, t.events)
	return out
}

// Stages devuelve solo las etapas, en orden de registro.
func (t *Tracer) Stages() []TraceStage {
	events := t.Events()
	out := make([]TraceStage, len(events))
	for i, e := range events {
		out[i] = e.Stage
	}
	return out
}

// TurnEnvelope protege el texto crudo del usuario. El texto se guarda
// verbatim, sin recortes ni normalización, y viaja con su hash para que
// cualquier alteración posterior sea detectable. Los campos son privados:
// nadie puede reescribir el mensaje original una vez creado el sobre.
type TurnEnvelope struct {
	id       string
	raw      string
	hash     string
	received time.Time
}

// NewTurnEnvelope crea el sobre del turno con el texto tal cual llegó.
func NewTurnEnvelope(id, raw string, received time.Time) TurnEnvelope {
	if received.IsZero() {
		received = time.Now()
	}
	return TurnEnvelope{id: id, raw: raw, hash: HashText(raw), received: received}
}

// ID devuelve el identificador del turno.
func (e TurnEnvelope) ID() string { return e.id }

// Raw devuelve el texto crudo verbatim, exactamente como llegó.
func (e TurnEnvelope) Raw() string { return e.raw }

// Hash devuelve el hash SHA-256 hexadecimal del texto crudo.
func (e TurnEnvelope) Hash() string { return e.hash }

// ReceivedAt devuelve el instante de recepción.
func (e TurnEnvelope) ReceivedAt() time.Time { return e.received }

// Verify comprueba que el texto sigue coincidiendo con su hash.
func (e TurnEnvelope) Verify() bool { return e.hash == HashText(e.raw) }

// HashText calcula el SHA-256 hexadecimal de un texto.
func HashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type envelopeJSON struct {
	ID       string    `json:"id"`
	Raw      string    `json:"raw"`
	Hash     string    `json:"hash"`
	Received time.Time `json:"received_at"`
}

// MarshalJSON serializa el sobre con su hash.
func (e TurnEnvelope) MarshalJSON() ([]byte, error) {
	return json.Marshal(envelopeJSON{ID: e.id, Raw: e.raw, Hash: e.hash, Received: e.received})
}

// UnmarshalJSON reconstruye el sobre y rechaza cualquier texto cuyo hash no
// coincida, de modo que un sobre manipulado nunca entra en silencio.
func (e *TurnEnvelope) UnmarshalJSON(data []byte) error {
	var wire envelopeJSON
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if wire.Hash != HashText(wire.Raw) {
		return errors.New("missionruntime: el hash del sobre no coincide con el texto crudo")
	}
	e.id, e.raw, e.hash, e.received = wire.ID, wire.Raw, wire.Hash, wire.Received
	return nil
}

// normalizeSpace colapsa espacios solo para comparaciones internas; nunca se
// aplica al texto crudo guardado en el sobre.
func normalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

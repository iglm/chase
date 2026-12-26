// Package agent is the shared core behind every channel (CLI,
// Telegram, WhatsApp): deterministic router first (0 tokens), then
// the OPTIONAL GemBridge hands on the owner's server when explicitly
// asked, then memory snippets packed under a hard budget, then the
// cheap model tier. GemBridge is never a dependency: disabled, down
// or slow all fall back to the local deterministic/memory path.
// Channels never reimplement this flow.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	_ "time/tzdata" // owner timezone must work on any server

	"github.com/iglm/chase/internal/agenda"
	"github.com/iglm/chase/internal/audit"
	"github.com/iglm/chase/internal/automations"
	"github.com/iglm/chase/internal/automejora"
	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/daily"
	"github.com/iglm/chase/internal/delegate"
	"github.com/iglm/chase/internal/documents"
	"github.com/iglm/chase/internal/gembridge"
	"github.com/iglm/chase/internal/gestion"
	"github.com/iglm/chase/internal/goal"
	"github.com/iglm/chase/internal/localhands"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/mailbox"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/microbe"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/notes"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/plan"
	"github.com/iglm/chase/internal/premortem"
	"github.com/iglm/chase/internal/project"
	"github.com/iglm/chase/internal/ramguard"
	"github.com/iglm/chase/internal/remind"
	"github.com/iglm/chase/internal/router"
	"github.com/iglm/chase/internal/schedule"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/skills"
	"github.com/iglm/chase/internal/social"
	"github.com/iglm/chase/internal/tools"
	"github.com/iglm/chase/internal/voice"
	"github.com/iglm/chase/internal/web"
)

// Bridge is the optional GemBridge surface the agent needs. Tests
// inject fakes; production uses gembridge.Client from the env.
type Bridge interface {
	Enabled() bool
	AllowedTool(name string) bool
	ListTools(ctx context.Context) ([]string, error)
	CallTool(ctx context.Context, name string, args map[string]any) (string, error)
}

// Agent answers one message at a time, with a SHORT compacted
// thread per chat (session package): last turns capped + extractive
// summary, never full history. That is the difference between
// following the conversation and burning tokens like heavy agents.
type Agent struct {
	Store             *memory.Store
	Ledger            *budget.Ledger
	Limits            budget.Limits
	Client            *model.Client
	Router            *router.Router
	Bridge            Bridge          // optional; nil/disabled = fully local
	Shared            *delegate.Store // optional shared GemBridge workspace for big tasks
	Web               *web.Client
	Social            *social.Client
	Schedule          *schedule.Store
	Cerebro           string
	Skills            []skills.Skill
	SkillsReport      skills.LoadReport // plasmid restriction report (M-258)
	crispr            *microbe.CRISPR   // immune memory, lazy (microbe_answer.go)
	Sessions          *session.Store
	Notes             *notes.Store
	Gestion           *gestion.Store // contabilidad/notas/contactos por usuario (0.31)
	Daily             *daily.Client
	Voice             *voice.Client
	Active            *remind.ActiveStore
	City              string
	LedgerPath        string
	Documents         *documents.Store
	Projects          *project.Store
	Agenda            *agenda.Store
	Mailbox           *mailbox.Store
	Automations       *automations.Store
	Goals             *goal.Store
	Plans             *plan.Store
	LocalHands        *localhands.Hands // hands on this device; nil = from env
	confirmedOnce     bool
	confirmID         confirmIdentity // principal+canal+sesión del turno (compuerta)
	executingGoal     bool
	pendingLocalModel bool   // oferta de modelo local esperando «descárgalo»
	pendingOffline    bool   // oferta de reserva offline esperando sí/no (M-315)
	localEngineStop   func() // motor local propio arrancado desde el chat
	turnDepth         int
	// turnCtx is the current turn's context (Frente A,
	// 2026-12-21): set by AnswerContext/AnswerInSessionContext
	// (the filita passes its mission plazo here), inherited by
	// in-turn recursion, cleared on clones. Model calls, tools,
	// swarm and filita derive from it via ctxTurno(), so a
	// deadline/cancellation really stops the work instead of
	// only stopping the wait. Per-clone state: never shared.
	turnCtx          context.Context
	paraleloDepth    int                 // >0 inside herramienta paralelo: no nested fan-out
	swarmDepth       int                 // >0 inside a subagent: no nested swarm
	reasoningPref    *bool               // visible-thoughts toggle, nil = persisted/default
	lastVerifyFailed bool                // señal de escalación: el verificador rechazó el turno previo
	auditMu          *sync.Mutex         // puntero: CloneForParallelChat comparte la cadena
	auditChain       *audit.Chain        // cadena SHA-256 perezosa junto al ledger
	reserva          *reservaCompartida  // holder compartido por todos los clones (paquetes_nuevos.go)
	docsFilita       *documentosHolder   // preflight+filita de documentos, compartido por clones (documentos_filita.go)
	modeloEleccion   *modeloEstadoHolder // elección de modelo compartida entre canales (modelo_estado.go)
	reservaBloqueada bool
	modeloFalloLocal bool // modelo falló: modo degradado, sin sustituirlo por recuerdo/memoria/caché
	qualityRetry     bool // puerta de calidad ya reencaminó este turno una vez
	currentSession   *session.Session
	prefijoCache     *prefijoHolder   // cosecha jcode: prefijo estable entre turnos
	actividad        *actividadHolder // actividad/idle compartida por clones (ram.go)
	pendingThoughts  []string         // líneas para el bloque Pensamientos de este turno
	pendingFiles     []ReplyFile      // archivos generados en el turno (Excel real) para adjuntar
	// StartAgentAPI arranca la API OpenAI-compatible (/api) si no
	// corre; lo cablea cmd/chase (desktop importa agent, no al
	// revés). already=true si ya respondía en esa dirección.
	StartAgentAPI func(token, addr string) (already bool, err error)
}

// fieldAnswerFunc es el modo campo offline (Fase 3): sin cliente
// API, Chase intenta un modelo local en loopback antes de degradar.
// Variable para que los tests no sondeen puertos reales. Nunca
// descarga nada: eso sigue necesitando la orden «descárgalo».
var fieldAnswerFunc = func(ctx context.Context, msg string) localmodel.FieldReply {
	return localmodel.FieldManager{}.Answer(ctx, msg)
}

// ctxTurno returns the current turn's context, or Background
// outside a turn (construction, status probes). It is the ONE
// place in internal/agent where Background is born for turn work:
// everything else derives from the turn so deadlines cancel for
// real (auditoría de goroutines 2026-12-20: 46 Background sueltos
// hacían que los plazos solo dejaran de esperar).
func (a *Agent) ctxTurno() context.Context {
	if a != nil && a.turnCtx != nil {
		return a.turnCtx
	}
	return context.Background()
}

// appendAudit encadena un cierre de turno o herramienta. Un fallo
// de auditoría nunca tumba la respuesta: se declara en el bloque
// Pensamientos de este turno y la cadena rota no se extiende.
func (a *Agent) appendAudit(kind, name, summary string) {
	if a.LedgerPath == "" {
		return // sin dir de datos no hay dónde encadenar
	}
	a.ensureShared()
	a.auditMu.Lock()
	defer a.auditMu.Unlock()
	if a.auditChain == nil {
		chain, err := audit.Open(filepath.Join(filepath.Dir(a.LedgerPath), "auditoria.jsonl"))
		if err != nil {
			a.pendingThoughts = append(a.pendingThoughts,
				"• Auditoría: no pude abrir la cadena ("+shortErr(err)+"); la respuesta sigue y queda declarado.")
			return
		}
		a.auditChain = chain
	}
	if _, err := a.auditChain.Append(kind, name, summary); err != nil {
		a.pendingThoughts = append(a.pendingThoughts,
			"• Auditoría: no pude escribir la cadena ("+shortErr(err)+"); la respuesta sigue y queda declarado.")
	}
}

// sessionPath places sessions.json next to the token ledger.
// It must use filepath, never manual "/" slicing: on Windows the
// ledger path uses backslashes (e.g. examples\cerebro\.ledger.jsonl),
// there is no "/" to find, and slicing by LastIndex panicked with
// slice bounds out of range [:-1] before the chat could open.
func sessionPath(ledgerPath string) string {
	if ledgerPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(ledgerPath), "sessions.json")
}

// New wires an agent over a cerebro directory and a ledger path.
func New(cerebro, ledgerPath string) (*Agent, error) {
	store, err := memory.Load(cerebro)
	if err != nil {
		return nil, fmt.Errorf("memoria: %w", err)
	}
	lim := budget.Default()
	ledger := budget.NewLedger(ledgerPath)
	// Day boundaries in the owner's timezone: the daily budget and
	// the 14-day report must agree with the owner's calendar, not
	// reset at 19:00 Bogotá (midnight UTC).
	if loc, err := time.LoadLocation(envOrTZ()); err == nil {
		ledger.Loc = loc
	}
	a := &Agent{Store: store, Ledger: ledger, Limits: lim, Client: model.FromEnv(),
		Bridge: gembridge.FromEnvClient(), Shared: delegate.FromEnv(),
		Web: web.FromEnv(), Social: social.FromEnv(), Schedule: schedule.FromEnv(ledgerPath),
		Cerebro: cerebro, Sessions: session.New(sessionPath(ledgerPath)),
		Notes: notes.FromEnv(ledgerPath), Daily: daily.NewClient(), Voice: voice.New(), LedgerPath: ledgerPath}
	a.gestionStore() // materializa el almacén: los clones comparten puntero y mutex
	a.Router = &router.Router{Store: store, BudgetToday: func() (int, int) {
		used, _ := ledger.TodayTotal()
		return used, lim.MaxPerDay
	}}
	if a.Client != nil {
		// Motor local perezoso (0.38): arranca en la primera
		// llamada real al modelo, no residente desde el boot.
		a.Client.SetEnsureLocal(a.ensureLocalEngines)
	}
	// Pack de skills de la casa + cosecha google/skills (25): se
	// instala sin pisar ediciones del dueño y luego se carga.
	_, _ = automejora.InstallBundled(cerebro, false)
	a.Skills, a.SkillsReport = skills.LoadWithReport(cerebro)
	if len(a.Skills) >= 20 {
		// Lazy skills (0.38): bodies were read transiently to
		// parse frontmatter and dropped; return that heap now
		// or the arena stays resident and lazy saves nothing
		// (measured: 200 skills, reposo igual o peor sin esto).
		ramguard.ReleaseNow(false)
	}
	a.wireRouterInfo()
	a.ensureShared() // reserva sembrada desde el ledger, una sola vez
	// La elección de modelo del dueño manda sobre el entorno de
	// arranque (caso Lucas 2026-12-22): sin esto, reiniciar el
	// servicio devolvía el motor al modelo de systemd aunque
	// /model hubiera anunciado el cambio como guardado.
	a.refrescarEleccionModelo()
	return a, nil
}

func envOrTZ() string {
	if tz := os.Getenv("CHASE_TZ"); tz != "" {
		return tz
	}
	return "America/Bogota"
}

// Reply is one answer plus its accounting.
type Reply struct {
	Text         string
	Route        string // deterministic | memory | gembridge | gembridge-fallback | cheap | strong
	Origin       string // modelo | fast-path | estado-del-sistema | seguridad | degradado
	Trace        string // motivo de ruta/puerta de calidad para la traza del turno
	ModelCalled  bool
	ContextTrace string
	Input        int
	Output       int
	Files        []ReplyFile // documentos generados para entregar adjuntos
}

// providerName names the configured provider from its base URL host,
// without ever exposing the key.
func (a *Agent) providerName() string {
	snap := a.Client.Snapshot() // dueño único: sin lectura desgarrada
	if a.Client == nil || snap.BaseURL == "" {
		return ""
	}
	if model.IsLegacyBase(snap.BaseURL) {
		return model.ProviderName(snap.BaseURL)
	}
	if snap.Provider != "" {
		if preset, ok := model.ProviderByID(snap.Provider); ok {
			name := preset.Name
			if i := strings.Index(name, " ("); i >= 0 {
				name = name[:i]
			}
			host := snap.BaseURL
			if u, err := url.Parse(host); err == nil && u.Host != "" {
				host = u.Host
			}
			if host != "" {
				return name + " (" + host + ")"
			}
			return name
		}
	}
	return model.ProviderName(snap.BaseURL)
}

// identityLine is the one truthful identity/model sentence, shared
// by the deterministic router and the packed prompt.
func (a *Agent) identityLine(lang string) string {
	if a.Client == nil || !a.Client.Available() {
		if lang != "" && lang != "es" {
			return "I'm Chase 🐶, a lightweight Go agent with cerebro memory and a hard token budget. " +
				"Right now no model is configured, so I answer deterministically and from memory at 0 tokens. " +
				"Run `chase setup` to connect an API (OpenRouter recommended, or an official/local platform)."
		}
		return "Soy Chase 🐶, un agente liviano en Go con memoria cerebro y presupuesto cerrado de tokens. " +
			"Ahora mismo no tengo modelo configurado, así que respondo determinista y desde la memoria, con 0 tokens. " +
			"Con `chase setup` me conectas una API (OpenRouter recomendado, u otra plataforma oficial/local)."
	}
	snap := a.Client.Snapshot()
	strong := ""
	if names := a.Client.ChainNames(); len(names) > 1 {
		if lang != "" && lang != "es" {
			strong += ", automatic fallback chain: " + strings.Join(names[1:], " → ")
		} else {
			strong += ", cadena de respaldo automática: " + strings.Join(names[1:], " → ")
		}
	}
	if snap.Strong != "" {
		if lang != "" && lang != "es" {
			strong = fmt.Sprintf(", strong tier %s only when asked", snap.Strong)
		} else {
			strong = fmt.Sprintf(", nivel fuerte %s solo si se pide", snap.Strong)
		}
	}
	if lang != "" && lang != "es" {
		return fmt.Sprintf("I'm Chase 🐶, a lightweight Go agent with cerebro memory and a hard token budget. "+
			"For open questions I use %s via %s%s.",
			snap.Cheap, a.providerName(), strong)
	}
	return fmt.Sprintf("Soy Chase 🐶, un agente liviano en Go con memoria cerebro y presupuesto cerrado de tokens. "+
		"Para preguntas abiertas uso %s vía %s%s. "+
		"Si me piden un modelo local, lo hago yo: miro la RAM, recomiendo el probado y, si el dueño ordena, descargo el modelo y mi propio motor y cambio en vivo; nunca mando a instalar Ollama ni runtimes externos. "+
		"Sí navego internet, sí uso este equipo con manos locales seguras (leer tus carpetas; escribir/abrir/ejecutar con tu confirmación; nunca borro ni toco claves) y no necesitas comandos: dime «lista archivos en Descargas», «busca quién es…» o «recuérdame mañana a las 7…» y yo ejecuto.",
		snap.Cheap, a.providerName(), strong)
}

// identityLineShort is the one-line identity that rides every model
// call (audit A1/M1): the full capability catalogue only belongs in
// the deterministic identity answer, not in every prompt, where it
// also promised navigation/hands the model does not have in-call.
func (a *Agent) identityLineShort() string {
	if a.Client == nil || !a.Client.Available() {
		return "Soy Chase, agente liviano en Go; sin modelo configurado respondo determinista y desde la memoria."
	}
	return fmt.Sprintf("Soy Chase, el agente de %s, tu dueño y quien te habla; agente liviano en Go con memoria cerebro y presupuesto cerrado; en preguntas abiertas uso %s vía %s. Nunca digas que no tienes contexto sobre tu dueño ni que no tienes herramientas o memoria.", ownerName(), a.Client.Snapshot().Cheap, a.providerName())
}

// routerHijackGuard (audit M6): identity/model/status phrases inside
// a longer topical question ("explica qué modelo de regresión…",
// "¿cuál es tu estado de ánimo…?") must not claim the turn. The
// router itself is untouched; the agent simply does not offer it
// messages whose trigger is clearly about another subject. Short
// messages and anchored Chase questions pass through unchanged.
func routerHijackGuard(msg string) bool {
	low := normLow(strings.TrimSpace(msg))
	if len(strings.Fields(low)) <= 6 {
		return false
	}
	for _, topic := range []string{
		"que modelo de ", "cual modelo de ", "que proveedor de ",
		"tu estado de animo", "estado de animo", "que modelo matematico",
		"que modelo estadistico", "modelo de regresion", "modelo de negocio",
	} {
		if strings.Contains(low, topic) {
			return true
		}
	}
	return false
}

func (a *Agent) routeGuarded(msg string) (router.Result, bool) {
	if routerHijackGuard(msg) {
		return router.Result{}, false
	}
	res := a.Router.Route(msg)
	return res, res.Handled
}

// turnTimeout bounds one model call (audit A8): without a global
// deadline a dead provider chain could hang a turn for minutes.
// CHASE_TURN_TIMEOUT_SEC overrides; 0 disables (owner's choice).
func turnTimeout() time.Duration {
	if v := os.Getenv("CHASE_TURN_TIMEOUT_SEC"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n <= 0 {
				return 0
			}
			return time.Duration(n) * time.Second
		}
	}
	return 90 * time.Second
}

type modelCallResult struct {
	answer string
	inTok  int
	outTok int
	err    error
}

// boundedModelCall runs fn with the turn deadline and propagates
// cancellation into the model HTTP request (auditoría de
// goroutines 2026-12-19): al vencer el plazo se corta el socket,
// sin goroutine ni cobro huérfanos en segundo plano. La llamada
// sigue siendo una sola: jamás modelos en paralelo por impaciencia.
func boundedModelCall(timeout time.Duration, fn func(ctx context.Context) (string, int, int, error)) (string, int, int, error) {
	return boundedModelCallCtx(nil, timeout, fn)
}

// boundedModelCallCtx is boundedModelCall with the turn's parent
// context (Frente A, 2026-12-21): cancelling the turn (filita
// plazo, channel shutdown) cancels the model call for real, a
// panic inside fn is recovered as a declared error instead of
// killing the process from a goroutine, and timeout<=0 falls
// back to the default turn plazo (turnTimeout: 90s unless the
// owner configured otherwise) instead of waiting forever. If the
// parent is already cancelled the model is not called at all —
// after a declared closure nothing spends tokens. A late result
// lands in a buffered channel and is discarded.
func boundedModelCallCtx(parent context.Context, timeout time.Duration, fn func(ctx context.Context) (string, int, int, error)) (string, int, int, error) {
	if parent == nil {
		parent = context.Background()
	}
	if err := parent.Err(); err != nil {
		return "", 0, 0, fmt.Errorf("turno ya cerrado (%w): no llamo al modelo tras el cierre declarado", err)
	}
	if timeout <= 0 {
		timeout = turnTimeout()
	}
	ctx := parent
	cancel := context.CancelFunc(func() {})
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(parent, timeout)
	}
	defer cancel()
	ch := make(chan modelCallResult, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- modelCallResult{err: fmt.Errorf("fallo interno recuperado en la llamada al modelo: %v", r)}
			}
		}()
		ans, in, out, err := fn(ctx)
		ch <- modelCallResult{ans, in, out, err}
	}()
	select {
	case r := <-ch:
		return r.answer, r.inTok, r.outTok, r.err
	case <-ctx.Done():
		if parent.Err() != nil {
			return "", 0, 0, fmt.Errorf("turno cancelado (%w): la llamada al modelo se cortó con el cierre", parent.Err())
		}
		return "", 0, 0, fmt.Errorf("plazo del turno vencido (%s): el proveedor no respondió a tiempo; lo local sigue a 0 tokens", timeout)
	}
}

// statusLine reports real state, detailed: provider, models,
// live API balance, today's tokens by model, week/all-time
// totals and daily budget left (status.go). No secrets.
func (a *Agent) statusLine(lang string) string {
	return a.detailedStatus(lang)
}

// wireRouterInfo injects identity/status into the router. Called by
// New and lazily by Answer so hand-built agents behave the same.
func (a *Agent) wireRouterInfo() {
	if a.Router == nil {
		a.Router = &router.Router{Store: a.Store}
	}
	if a.Router.Identity == nil {
		a.Router.Identity = a.identityLine
	}
	if a.Router.Status == nil {
		a.Router.Status = a.statusLine
	}
	if a.Router.BudgetToday == nil && a.Ledger != nil {
		a.Router.BudgetToday = func() (int, int) {
			used, _ := a.Ledger.TodayTotal()
			return used, a.Limits.MaxPerDay
		}
	}
	if a.Router.Store == nil {
		a.Router.Store = a.Store
	}
	if a.Router.Now == nil {
		// Greetings/time in the owner's timezone, not the server's
		// UTC: "buenas noches" at 02:00 in Bogotá, not "buenos días".
		tz := os.Getenv("CHASE_TZ")
		if tz == "" {
			tz = "America/Bogota"
		}
		if loc, err := time.LoadLocation(tz); err == nil {
			a.Router.Now = func() time.Time { return time.Now().In(loc) }
		}
	}
}

// localFallback answers from cerebro memory only (0 model tokens)
// when GemBridge is absent or unreachable. Chase never goes silent
// just because the server did.
func (a *Agent) localFallback(topic, note string) Reply {
	var b strings.Builder
	b.WriteString(note)
	snips := a.Store.Search(topic, 4000)
	if len(snips) == 0 {
		b.WriteString("\n\nSin resultados en la memoria local para: " + topic +
			" / No local memory hits for: " + topic)
	}
	for _, s := range snips {
		fmt.Fprintf(&b, "\n\n%s %s", s.Citation(), s.Text)
	}
	return Reply{Text: b.String(), Route: "gembridge-fallback"}
}

// bridgeAnswer handles explicit "gembridge: ..." intents only.
// Ordinary questions never touch the server, so token cost and
// availability stay exactly as local as before.
//
//	gembridge:                  -> tool names (read-only marked)
//	gembridge: estado           -> same
//	gembridge: <tool> {json}    -> one allowlisted read-only call
func (a *Agent) bridgeAnswer(rest string) (Reply, bool) {
	rest = strings.TrimSpace(rest)
	if a.Bridge == nil || !a.Bridge.Enabled() {
		topic := rest
		if topic == "" || topic == "estado" || topic == "status" ||
			topic == "herramientas" || topic == "tools" {
			topic = "gembridge servidor"
		}
		return a.localFallback(topic,
			"GemBridge no está configurado (CHASE_GEMBRIDGE_URL); sigo en local, sin depender del servidor."+
				" / GemBridge is not configured; answering locally."), true
	}
	ctx := a.ctxTurno()
	if rest == "" || rest == "estado" || rest == "status" ||
		rest == "herramientas" || rest == "tools" {
		tools, err := a.Bridge.ListTools(ctx)
		if err != nil {
			return a.localFallback("gembridge servidor",
				"GemBridge no respondió ("+shortErr(err)+"); sigo en local."+
					" / GemBridge did not answer; answering locally."), true
		}
		var allowed []string
		for _, t := range tools {
			if a.Bridge.AllowedTool(t) {
				allowed = append(allowed, t)
			}
		}
		var b strings.Builder
		fmt.Fprintf(&b, "GemBridge OK · %d herramientas en el servidor, %d invocables por Chase (solo lectura):", len(tools), len(allowed))
		for _, t := range allowed {
			b.WriteString("\n- " + t)
		}
		return Reply{Text: b.String(), Route: "gembridge"}, true
	}
	tool, argText, _ := strings.Cut(rest, " ")
	args := map[string]any{}
	if argText = strings.TrimSpace(argText); argText != "" {
		if err := json.Unmarshal([]byte(argText), &args); err != nil {
			return Reply{Text: "Argumentos inválidos: usa JSON, ej. gembridge: " + tool +
				` {"limit":5}`, Route: "gembridge"}, true
		}
	}
	out, err := a.Bridge.CallTool(ctx, tool, args)
	if err != nil {
		return a.localFallback(tool+" "+argText,
			"GemBridge no pudo ("+shortErr(err)+"); sigo en local."+
				" / GemBridge call failed; answering locally."), true
	}
	if strings.TrimSpace(out) == "" {
		out = "(sin salida / no output)"
	}
	return Reply{Text: out, Route: "gembridge"}, true
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 160 {
		s = s[:160] + "…"
	}
	return s
}

// delegateAnswer handles big-task delegation to the shared GemBridge
// workspace, 0 model tokens: Chase writes the assignment, Gemini
// claims it under lease and executes, Chase verifies mechanically.
//
//	tarea grande: <descripción>   create assignment
//	encargo: <descripción>        same
//	encargos | tareas             list with state/lease
//	tarea ENC-...                 one task status
//	verifica ENC-...              mechanical verification
func (a *Agent) delegateAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	low := strings.ToLower(trimmed)
	sharedOff := func() Reply {
		return Reply{Text: "El espacio conjunto no está configurado todavía (CHASE_SHARED_DIR). " +
			"Con `chase setup` lo conectas: ahí dejo las tareas grandes para que Gemini las reclame con lease y las ejecute, sin quemar tus tokens.", Route: "delegate"}
	}
	// Natural delegation, no prefix to learn: "encárgale a Gemini
	// que…", "deja una tarea grande para Gemini…".
	if m := naturalDelegateRe.FindStringSubmatch(trimmed); m != nil {
		desc := ""
		for _, g := range m[1:] {
			if len(strings.TrimSpace(g)) > len(desc) {
				desc = strings.TrimSpace(g)
			}
		}
		if desc != "" {
			if a.Shared == nil || !a.Shared.Enabled() {
				return sharedOff(), true
			}
			task, err := a.Shared.Create(desc)
			if err != nil {
				return Reply{Text: "No pude dejar el encargo: " + err.Error(), Route: "delegate"}, true
			}
			return Reply{Text: fmt.Sprintf("Encargo dejado en el espacio conjunto 🐶\n%s\n"+
				"Gemini lo reclama por GemBridge (workflow_chase_encargos claim), lo ejecuta y entrega con evidencia; "+
				"yo verifico solo al listar encargos. Esto costó 0 tokens.", a.Shared.Describe(task)),
				Route: "delegate"}, true
		}
	}
	if delegateListRe.MatchString(trimmed) {
		low = "encargos"
	}
	for _, prefix := range []string{"tarea grande:", "encargo:", "delega:", "big task:", "delegate:"} {
		if strings.HasPrefix(low, prefix) {
			if a.Shared == nil || !a.Shared.Enabled() {
				return sharedOff(), true
			}
			task, err := a.Shared.Create(strings.TrimSpace(trimmed[len(prefix):]))
			if err != nil {
				return Reply{Text: "No pude dejar el encargo: " + err.Error(), Route: "delegate"}, true
			}
			return Reply{Text: fmt.Sprintf("Encargo dejado en el espacio conjunto 🐶\n%s\n"+
				"Gemini lo reclama por GemBridge (workflow_chase_encargos claim), lo ejecuta y entrega con evidencia; "+
				"yo verifico solo al listar encargos. Esto costó 0 tokens.", a.Shared.Describe(task)),
				Route: "delegate"}, true
		}
	}
	switch low {
	case "encargos", "tareas", "tareas grandes", "assignments", "big tasks":
		if a.Shared == nil || !a.Shared.Enabled() {
			return sharedOff(), true
		}
		tasks, err := a.Shared.List()
		if err != nil {
			return Reply{Text: "No pude leer los encargos: " + err.Error(), Route: "delegate"}, true
		}
		if len(tasks) == 0 {
			return Reply{Text: "No hay encargos en el espacio conjunto. Deja uno con «tarea grande: <descripción>».", Route: "delegate"}, true
		}
		// Live wire: a delivered assignment is verified mechanically
		// right here, 0 tokens, so nobody has to ask «verifica ENC-…».
		for i, t := range tasks {
			if t.State == "entregada" {
				if vt, _, verr := a.Shared.Verify(t.ID); verr == nil {
					tasks[i] = vt
				}
			}
		}
		var b strings.Builder
		b.WriteString("Encargos en el espacio conjunto:\n")
		for i, t := range tasks {
			if i >= 20 {
				b.WriteString("\n…")
				break
			}
			b.WriteString(a.Shared.Describe(t) + "\n")
		}
		return Reply{Text: strings.TrimSpace(b.String()), Route: "delegate"}, true
	}
	for _, prefix := range []string{"verifica ", "verificar ", "verify "} {
		if strings.HasPrefix(low, prefix) && strings.HasPrefix(strings.ToLower(strings.TrimSpace(trimmed[len(prefix):])), "enc-") {
			id := strings.TrimSpace(trimmed[len(prefix):])
			if a.Shared == nil || !a.Shared.Enabled() {
				return sharedOff(), true
			}
			task, verdict, err := a.Shared.Verify(id)
			if err != nil {
				return Reply{Text: "No pude verificar: " + err.Error(), Route: "delegate"}, true
			}
			icon := "✅"
			if task.State != "verificada" {
				icon = "⚠️"
			}
			return Reply{Text: fmt.Sprintf("%s %s: %s\n%s", icon, task.ID, task.State,
				strings.TrimSpace(verdict[strings.LastIndex(verdict, "---")+3:])), Route: "delegate"}, true
		}
	}
	if strings.HasPrefix(low, "tarea enc-") || strings.HasPrefix(low, "encargo enc-") {
		id := strings.Fields(trimmed)[1]
		if a.Shared == nil || !a.Shared.Enabled() {
			return sharedOff(), true
		}
		task, err := a.Shared.Get(id)
		if err != nil {
			return Reply{Text: err.Error(), Route: "delegate"}, true
		}
		return Reply{Text: a.Shared.Describe(task), Route: "delegate"}, true
	}
	return Reply{}, false
}

// agentSharedInitMu serializa la inicialización perezosa del estado
// compartido entre clones (sesiones, cadena de auditoría, ledger de
// reserva). Sin él, 50 clones creados a la vez desde un agente base
// aún sin inicializar se repartían cada uno su propio ledger de
// reserva (50 presupuestos en vez de uno), su propia cadena y hasta
// su propio store de sesiones en memoria: reservas duplicadas y
// pérdida silenciosa (frente P2, concurrencia50_test.go).
var agentSharedInitMu sync.Mutex

// ensureShared deja inicializado, una sola vez y para todos los
// clones, el estado que debe ser el mismo objeto en cada chat. Lo
// que es por chat (identidad de confirmación, ofertas pendientes)
// NO vive aquí: se resetea en CloneForParallelChat.
func (a *Agent) ensureShared() {
	agentSharedInitMu.Lock()
	defer agentSharedInitMu.Unlock()
	if a.Sessions == nil {
		a.Sessions = session.New("")
	}
	if a.auditMu == nil {
		a.auditMu = &sync.Mutex{}
	}
	if a.auditChain == nil && a.LedgerPath != "" {
		// Abrirla aquí, sobre el base, hace que los clones copien el
		// mismo puntero; si falla, appendAudit reintenta y declara.
		if chain, err := audit.Open(filepath.Join(filepath.Dir(a.LedgerPath), "auditoria.jsonl")); err == nil {
			a.auditChain = chain
		}
	}
	if a.actividad == nil {
		a.actividad = &actividadHolder{}
		a.actividad.tocar()
	}
	if a.modeloEleccion == nil {
		a.modeloEleccion = &modeloEstadoHolder{}
	}
	if a.docsFilita == nil {
		// Una sola filita de documentos para todos los clones: el
		// hash de idempotencia y el estado final se ven igual en
		// cada chat, y reenviar el mismo archivo no reprocesa.
		a.docsFilita = nuevoDocumentosHolder()
	}
	if a.reserva == nil && a.Limits.MaxPerDay > 0 {
		// Holder compartido: los clones copian el puntero y la
		// rotación diaria/poda se ve en todos. Calls sin tope
		// declarado (0 = sin tope en esa dimensión, budget): el
		// único tope real es MaxPerDay en tokens, sin inventar
		// un tope de llamadas que nadie configuró.
		a.reserva = nuevaReservaCompartida(a)
	}
}

// reservaSeq hace único el id de reserva de cada turno: UnixNano
// solo colisiona cuando 50 goroutines salen a la vez (misma
// estimación = reserva compartida que cobra una vez; distinta =
// turno frenado como «presupuesto agotado»).
var reservaSeq atomic.Uint64

func nextReservaID() string {
	return fmt.Sprintf("turno-%d-%d", time.Now().UnixNano(), reservaSeq.Add(1))
}

// CloneForParallelChat returns a shallow copy with its own per-turn
// state (turnDepth, confirmedOnce) and its own Router, so several
// chats (desktop parallel chats) can truly answer at the same time
// without crossing threads or permission confirmations. Shared
// stores (sessions, ledger, notes…) are the same objects: they
// guard themselves with mutexes / file locks.
func (a *Agent) CloneForParallelChat() *Agent {
	a.ensureShared()
	a.gestionStore()
	cp := *a
	cp.turnDepth = 0
	cp.turnCtx = nil // cada chat/misión pone el suyo; nunca hereda el plazo ajeno
	cp.paraleloDepth = 0
	cp.confirmedOnce = false
	// Identidad y ofertas son del chat que las armó: un clon nunca
	// hereda el principal+canal+sesión ni el «descárgalo»/«sí» que
	// esperaba otro chat (cruce de confirmación entre usuarios).
	cp.confirmID = confirmIdentity{}
	cp.pendingLocalModel = false
	cp.pendingOffline = false
	cp.lastVerifyFailed = false
	cp.pendingThoughts = nil    // cada chat declara lo suyo; la cadena se comparte
	cp.pendingFiles = nil       // adjuntos del turno, nunca de otro chat
	cp.reservaBloqueada = false // la compuerta de gasto es del turno que la cerró
	if a.Router != nil {
		r := *a.Router
		cp.Router = &r
	}
	return &cp
}

// Answer runs the full flow for one message, no thread (CLI/cron).
func (a *Agent) Answer(msg string, strong bool) (Reply, error) {
	return a.AnswerContext(nil, msg, strong)
}

// AnswerContext is Answer with the caller's context as the turn
// context: cancelling it (filita plazo, channel shutdown, swarm
// deadline) propagates to model calls, tools and subagents for
// real. A nil ctx inherits the in-flight turn context when
// recursing, or Background at the top level.
func (a *Agent) AnswerContext(ctx context.Context, msg string, strong bool) (Reply, error) {
	return a.answerCtx(ctx, msg, strong, nil)
}

// AnswerInSession runs the flow inside one chat's short thread:
// references resolve, the model sees the compact context, and the
// exchange is recorded (compacted deterministically, 0 tokens).
func (a *Agent) AnswerInSession(sessionID, msg string, strong bool) (Reply, error) {
	return a.AnswerInSessionContext(nil, sessionID, msg, strong)
}

// AnswerInSessionContext is AnswerInSession with the turn context
// (the filita mission plazo travels here). Same nil rule as
// AnswerContext.
func (a *Agent) AnswerInSessionContext(ctx context.Context, sessionID, msg string, strong bool) (Reply, error) {
	a.ensureShared()
	low := strings.ToLower(strings.TrimSpace(msg))
	switch low {
	case "/nuevo":
		a.Sessions.Clear(sessionID)
		a.recordTurn("deterministic", sessionID)
		return Reply{Text: "Hilo olvidado 🐶. Empezamos de cero; pregúntame lo que necesites.", Route: "deterministic", Origin: origenSistema}, nil
	case "/hilo":
		a.recordTurn("deterministic", sessionID)
		return Reply{Text: a.Sessions.Get(sessionID).Describe(), Route: "deterministic", Origin: origenSistema}, nil
	}
	sess := a.Sessions.Get(sessionID)
	rep, err := a.answerChatCtx(ctx, msg, strong, sess, sessionID)
	if err == nil && rep.Text != "" {
		recorded := stripReasoning(rep.Text)
		if rep.Route == "api-connect" {
			// El bloque /api lleva el token: al historial va solo
			// el resumen, nunca la clave (ni a sesiones ni a logs).
			recorded = "(bloque de conexión API entregado al dueño; token no guardado en el hilo)"
		}
		a.Sessions.Record(sessionID, msg, recorded, rep.Route)
	} else if err != nil {
		// Audit B4: a failed turn still enters the thread (short
		// cause only), so "¿y entonces?" knows an attempt failed
		// instead of forcing the user to repeat everything.
		a.Sessions.Record(sessionID, msg, "(ese intento falló: "+shortErr(err)+")", "error")
	}
	return rep, err
}

func (a *Agent) answer(msg string, strong bool, sess *session.Session) (Reply, error) {
	return a.answerCtx(nil, msg, strong, sess)
}

func (a *Agent) answerCtx(ctx context.Context, msg string, strong bool, sess *session.Session) (Reply, error) {
	return a.answerChatCtx(ctx, msg, strong, sess, "")
}

// answerChat is the single funnel every answered turn passes
// through, so the turn marker for the savings measurement is
// written exactly once per user turn. The depth guard keeps the
// confirmed-permission recursion (answerConfirmed -> Answer) from
// counting one user turn twice.
func (a *Agent) answerChat(msg string, strong bool, sess *session.Session, chat string) (Reply, error) {
	return a.answerChatCtx(nil, msg, strong, sess, chat)
}

func (a *Agent) answerChatCtx(ctx context.Context, msg string, strong bool, sess *session.Session, chat string) (Reply, error) {
	// Contexto del turno punta a punta: el nivel superior lo fija
	// (nil = Background), la recursión en el mismo turno lo
	// hereda salvo que traiga uno explícito (enjambre/filita), y
	// al salir se restaura el anterior. Sin esto cada plazo era
	// decorativo: solo dejaba de esperar.
	if ctx != nil || a.turnDepth == 0 {
		prevCtx := a.turnCtx
		if ctx != nil {
			a.turnCtx = ctx
		} else {
			a.turnCtx = context.Background()
		}
		defer func() { a.turnCtx = prevCtx }()
	}
	if a.turnDepth > 0 {
		return a.answerInnerConCerebroFluido(msg, strong, sess)
	}
	// Identidad de confirmación del turno desde el ID de chat
	// (la sesión puede no existir aún en el primer turno).
	if chat != "" {
		prevConfirmID := a.confirmID
		a.confirmID = identidadDesdeID(chat)
		defer func() { a.confirmID = prevConfirmID }()
	}
	a.ensureShared()
	// Cambio de modelo hecho en otro canal (o antes de un
	// reinicio): manda en la llamada siguiente de este canal,
	// sin reiniciar (modelo_estado.go).
	a.refrescarEleccionModelo()
	a.actividad.tocar()
	a.actividad.enCurso.Add(1)
	defer func() {
		a.actividad.enCurso.Add(-1)
		a.actividad.tocar()
		// Pico pesado (tabla/herramienta): devolver el heap al
		// sistema al cerrar el turno; la línea base 0.30 lo
		// dejaba en el pico indefinidamente (~341 MiB).
		ramguard.ReleaseIfHeapIdleAbove(ramguard.HeavyPeakThreshold)
	}()
	a.currentSession = sess
	defer func() { a.currentSession = nil }()
	a.turnDepth++
	rep, err := a.reservaTurno(msg, func() (Reply, error) { return a.answerInnerConCerebroFluido(msg, strong, sess) })
	a.turnDepth--
	rep, err = a.guardTurnOrigin(msg, strong, sess, rep, err)
	rep = a.addTurnTrace(msg, rep)
	auditRoute := rep.Route
	if auditRoute == "" && err != nil {
		auditRoute = "error"
	}
	a.appendAudit(audit.Turno, auditRoute,
		fmt.Sprintf("ruta %s, tokens entrada %d salida %d", auditRoute, rep.Input, rep.Output))
	if err == nil {
		rep = seamlessReply(msg, rep)
		rep = a.withReasoning(rep)
	}
	route := rep.Route
	if route == "degraded" && rep.Input+rep.Output > 0 {
		route = "cheap" // hubo llamada al modelo aunque degradó
	}
	if route == "" && err != nil {
		route = "error"
	}
	a.recordTurn(route, chat)
	return rep, err
}

// stripVocatives quita saludos/vocativos iniciales repetidos para
// que las intenciones ancladas coincidan («hola, busca…»). Lo usa
// también el clasificador de reserva: clasifica el mismo texto
// que el router va a ver.
func stripVocatives(msg string) string {
	vocativeRe := regexp.MustCompile(`(?i)^(holaa?|holis|buenas tardes|buenas noches|buenos dias|buenos días|buenas|oye|parce|chase|por favor|porfa)[,\s]+`)
	for {
		stripped := vocativeRe.ReplaceAllString(strings.TrimSpace(msg), "")
		if stripped == "" || stripped == strings.TrimSpace(msg) ||
			normLow(stripped) == "tardes" || normLow(stripped) == "noches" || normLow(stripped) == "dias" {
			return strings.TrimSpace(msg)
		}
		msg = stripped
	}
}

func (a *Agent) answerInner(msg string, strong bool, sess *session.Session) (Reply, error) {
	a.wireRouterInfo()
	// El mensaje viaja literal al modelo: ni vocativos ni
	// reescrituras locales interpretan antes que él.
	if rep, ok := a.connectAnswer(msg); ok {
		return rep, nil
	}
	// /provider selector de proveedor y frases de cambio:
	// comando formal del dueño, antes que el modelo. /api ya
	// salió arriba como bloque de conexión (2026-12-21).
	if esComandoProveedor(msg) {
		if rep, ok := a.proveedorAnswer(strings.TrimSpace(msg), normLow(msg)); ok {
			rep.Origin = origenSistema
			return rep, nil
		}
	}
	// Selección pelada tras una lista (/model, /provider): «42»,
	// «fuerte 42» o el ID exacto reclaman antes que el modelo
	// (Lucas, 2026-12-20). Sin lista pendiente no reclama.
	if a.esSeleccionPendiente(msg) {
		if rep, ok := a.proveedorAnswer(strings.TrimSpace(msg), normLow(msg)); ok {
			rep.Origin = origenSistema
			return rep, nil
		}
	}
	// Orden formal de modelo local («descárgalo» tras la oferta de
	// /provider, descarga directa o consulta de progreso): sintaxis del
	// dueño, igual que /api. Debe ejecutar antes que modelo-primero;
	// si no, un modelo que no invoca la herramienta modelo_local
	// puede negar una capacidad que el runtime sí tiene (fallo en
	// vivo 2026-12-20). Telegram ya limita la orden al dueño con
	// IsLocalModelInstallCommand antes de llegar aquí.
	lowFormal := strings.Trim(normLow(msg), "¿?¡!., ")
	if esOrdenFormalModeloLocal(msg) ||
		(len([]rune(lowFormal)) <= 20 && a.hasLocalModelOffer() && localModelYesRe.MatchString(lowFormal)) {
		// «ok» con oferta pendiente también es orden formal del
		// dueño (M-626): antes caía al modelo y este inventaba
		// la oferta repetida en vez de descargar.
		low := lowFormal
		if rep, ok := a.localModelAnswer(strings.TrimSpace(msg), low); ok {
			rep.Origin = origenSistema
			return rep, nil
		}
	}
	// Registro central de comandos: sintaxis cerrada (slash o
	// frase exacta) antes del modelo, /status y /restart reales
	// incluidos (Lucas, 2026-12-20). No secuestra conversación:
	// Parse solo reclama formas exactas del registro.
	if rep, ok := a.comandosAnswer(msg, sess); ok {
		return rep, nil
	}
	// Termux:API al máximo (Lucas, 2026-12-21): verbo claro de
	// teléfono ejecuta en Go antes del modelo; fuera de Android
	// degrada con guía. SMS/llamada con freno de confirmación.
	if rep, ok := a.campoHibridoAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.termuxAnswer(msg); ok {
		return rep, nil
	}
	// Diagnóstico/cuidado del equipo en palabras ordinarias
	// («mejor celular», «mejor mi celular», «hazte cargo del
	// celular»): sintaxis cerrada del dueño, Go a 0 tokens antes
	// que modelo-primero; si no, el modelo inventa salidas
	// (systemd en Android, Lucas 2026-12-21).
	if rep, ok := a.potenciaAnswer(msg); ok {
		return rep, nil
	}
	// Aprendizaje autónomo programado (Lucas, 2026-12-22): frases
	// cerradas del dueño («activa aprendizaje», «ejecuta ciclo de
	// aprendizaje», «aprendizaje temas: …») antes del modelo; la
	// conversación abierta sobre el tema no se secuestra.
	if rep, ok := a.aprendizajeAnswer(msg); ok {
		return rep, nil
	}
	// TOON, Rustyard y cosecha de rendimiento (Lucas, 2026-12-22):
	// frases cerradas («busca alternativa rust para grep»,
	// «confirmo instalar <app> con rustyard», «/toon {...}»,
	// «ahorro de tokens», «recuperar <puntero>») antes del modelo;
	// la conversación abierta no se secuestra.
	if rep, ok := a.toonRustyardAnswer(msg); ok {
		a.registrarUsoAutomejora(rep.Route, true, "")
		return rep, nil
	}
	// Herramientas de código, privacidad, tokens, honestidad, frenos y
	// hardware ejecutables a 0 tokens sin depender de ningún modelo de IA.
	if rep, ok := a.sinIAToolsAnswer(msg); ok {
		a.registrarUsoAutomejora(rep.Route, true, "")
		return rep, nil
	}
	if rep, ok := a.mediaGenAnswer(msg); ok {
		a.registrarUsoAutomejora(rep.Route, true, "")
		return rep, nil
	}
	if rep, ok := deviceDiagAnswer(msg); ok {
		a.registrarUsoAutomejora(rep.Route, true, "")
		return rep, nil
	}
	// Descubrimiento de herramientas locales (0.33): forma
	// explícita cerrada antes de la búsqueda viva, que secuestraba
	// «busca herramienta fertilizante» hacia la web. Go responde
	// a 0 tokens con o sin modelo.
	if tools.DescubrimientoReclama(msg) {
		if out, ok := tools.TryIn(msg, a.Cerebro); ok {
			return Reply{Text: out, Route: "tool"}, nil
		}
	}
	if a.Client == nil || !a.Client.Available() {
		if rep, ok := a.commanderAnswer(msg, sess); ok {
			return rep, nil
		}
	}
	if rep, ok := integridadPreModelo(msg); ok {
		return rep, nil
	}
	if rep, ok := consecuenteAnswer(msg); ok {
		return rep, nil
	}
	if len(regexp.MustCompile(`(?m)^\d{1,2}\. `).FindAllString(msg, -1)) < 3 {
		if rep, ok := a.safetyGateCRISPR(msg); ok {
			rep.Origin = origenSeguridad
			return rep, nil
		}
	}
	if _, intento, _ := parseCorredorPruebas(msg); intento {
		if rep, ok := a.corredorPruebasAnswer(msg); ok {
			rep.Origin = origenSeguridad
			return rep, nil
		}
	}
	if rep, ok := a.permissionGate(msg, sess); ok {
		return rep, nil
	}
	if rep, ok := cierreNoAnswer(msg, sess); ok {
		return rep, nil
	}
	if rep, ok := formalFastPathAnswer(msg); ok {
		return rep, nil
	}
	// Orden cerrada de ejecución «crea un Excel de precios de X y
	// mándamelo» (fallo vivo 2026-12-20, repuestos V-Strom 250):
	// Go busca con reformulaciones, lee páginas, extrae precios
	// con fuente y adjunta el .xlsx antes que el modelo, para que
	// un modelo débil o caído no devuelva la tarea pidiendo ítems.
	if rep, ok := a.excelPreciosAnswer(msg); ok {
		return rep, nil
	}
	if a.modeloPrimeroActivo(msg) && !a.confirmedOnce {
		return a.answerModelFirst(msg, strong, sess)
	}
	if (a.Client == nil || !a.Client.Available()) && !fastPathExacto(msg) && !a.confirmedOnce {
		// Sin modelo, el respaldo determinista de ciencia de
		// datos sí reclama verbo explícito con datos completos
		// (0.29, fallo vivo 2026-12-20: «haz una prueba t: A: …;
		// B: …» degradaba sin llegar a cienciaDatosAnswer, que
		// vive abajo en la cascada). Es sintaxis cerrada con
		// datos, no interpretación de charla: opinión, charla y
		// seguimiento no reclaman (cienciaDatosIntencion) y
		// siguen al degradado declarado. Con modelo disponible
		// esta rama no corre: modelo-primero intacto.
		if rep, ok := a.gestionAnswer(msg); ok {
			return rep, nil
		}
		if rep, ok := a.cienciaDatosAnswer(msg); ok {
			return rep, nil
		}
		if rep, ok := oleadas234Answer(msg); ok {
			return rep, nil
		}
		if rep, ok := oleadas56789Answer(msg); ok {
			return rep, nil
		}
		// Sin modelo, las herramientas locales deterministas sí
		// reclaman su intención clara a 0 tokens (0.36: «ayuda
		// sha256», «herramientas» y «cuánto es 2+2» degradaban
		// sin llegar a tools.TryIn, que vive abajo en la
		// cascada). TryIn solo reclama intención clara; la
		// conversación y la opinión siguen al degradado.
		if out, ok := tools.TryIn(msg, a.Cerebro); ok {
			return Reply{Text: out, Route: "tool"}, nil
		}
		// Sin API, un modelo local offline sí es modelo; si no
		// hay, modo degradado declarado. La cascada semántica
		// local no sustituye al modelo en lenguaje natural.
		return a.answerModelFirst(msg, strong, sess)
	}
	msg = stripVocatives(msg)
	if rep, ok := identidadDuenoLocal(normalizeChatTokens(msg)); ok {
		rep.Origin = origenSistema
		return rep, nil
	}
	if clasificaConsecuente(msg) == claseImposible {
		return imposibleReply(), nil
	}
	if rep, ok := a.hiloRecallAnswer(msg, sess); ok {
		rep.Origin = "memoria-resumen-cache"
		return rep, nil
	}
	if rep, ok := a.commanderAnswer(msg, sess); ok {
		return rep, nil
	}
	// Corredor de pruebas allowlist (go test/vet, npm test, pytest,
	// cargo test) en workspace repo dado, con timeout y salida
	// citada; pide confirmación como las manos que actúan.
	if rep, ok := a.corredorPruebasAnswer(msg); ok {
		return rep, nil
	}
	// Git local + «no busques» (frente C): lectura git real a 0
	// tokens con atadura de workspace y contrato de código plan
	// primero sin escritura; «no busques» responde de memoria
	// local o declara. Tras integridad/permisos y antes de la
	// web y del enjambre, que no deben secuestrar lo local.
	if rep, ok := a.gitLocalAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.paquetesNuevosAnswer(msg, sess); ok {
		return rep, nil
	}
	// «No sé» correcto (frente 4) antes que la web y que el
	// resumen de privacidad: un dato personal se responde desde
	// la memoria de primera mano o se declara el hueco; buscarlo
	// en internet o inventarlo es el fallo a matar.
	if rep, ok := a.memoriaNoSeAnswer(msg); ok {
		return rep, nil
	}
	// Diagnóstico real del equipo (celular en Termux primero):
	// «repara mi celular» lee el equipo a 0 tokens, sin modelo.
	if rep, ok := deviceDiagAnswer(msg); ok {
		return rep, nil
	}
	// Reno7/ColorOS en lenguaje natural: diagnóstico y limpieza
	// segura paso a paso, antes de que la web lo secuestre.
	if rep, ok := reno7Answer(msg); ok {
		return rep, nil
	}
	if rep, ok := plataformaAnswer(msg); ok {
		return rep, nil
	}
	// Capacidad propia y tareas programadas antes de la web:
	// «consulta pueedes hacer cronjobs» nunca va al buscador.
	if rep, ok := a.capabilityScheduleAnswer(msg); ok {
		return rep, nil
	}
	// Modo reunión local antes de la web: «busca en reuniones»
	// es memoria local, nunca búsqueda en internet.
	if rep, ok := a.meetingAnswer(strings.TrimSpace(msg), normLow(msg)); ok {
		return rep, nil
	}
	// La ruta local también lleva hilo: «busca lo mismo» se
	// expande contra el tema anterior antes de buscar.
	if rep, ok := a.busquedaVivaAnswer(sess.Expand(msg)); ok {
		return rep, nil
	}
	// Búsqueda actual real (frente 8): explícita o dato de hoy
	// va al buscador real con la entidad limpia, antes de que
	// una ruta de archivos locales la secuestre.
	if busquedaActualTemprana(msg) {
		if rep, ok := a.webSocialAnswer(msg, strong); ok {
			return rep, nil
		}
	}
	if rep, ok := a.reasoningToggleAnswer(msg); ok {
		return rep, nil
	}
	// Prompt larguísimo primero: se come completo y se ejecuta por
	// trozos, sin que rutas cortas (seguridad heurística, status,
	// notas, onboarding) secuestren o rechacen un fragmento.
	if len([]rune(strings.TrimSpace(msg))) > longTextRunes {
		if rep, ok := a.longTextAnswer(msg, strong); ok {
			return rep, nil
		}
	}
	if len(regexp.MustCompile(`(?m)^\d{1,2}\. `).FindAllString(msg, -1)) < 3 {
		if rep, ok := a.safetyGateCRISPR(msg); ok {
			return rep, nil
		}
	}
	if rep, ok := a.microbeAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.wasmRegistryAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.wasmAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return codeSnippetAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return spanishTaskAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := securityAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := businessAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := durabilityAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := avgMaxAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := codeTaskAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return criterioAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return memoryContextAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return keyExtractAnswer(msg)
	}(); ok {
		return rep, nil
	}
	// Frentes 3+4+5: planificador compuesto de café, dosis en
	// arrobas, aritmética natural, Excel totales/líder en
	// streaming y GPX/KML — Go a 0 tokens, cifras verificadas.
	if rep, ok := coffeePlannerAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := doseArrobasAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := spreadsheetGeoAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := naturalArithAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := streamingCalcAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := priceFailureAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := salesCalcAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := chainedCalcAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.metaAnswerSess(msg, sess); ok {
		return rep, nil
	}
	if rep, ok := a.doctorHeartbeatAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.usageReportAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.budgetPrivacyAnswer(msg, sess); ok {
		return rep, nil
	}
	if rep, ok := a.documentAnswer(msg, strong, sess); ok {
		return rep, nil
	}
	if rep, ok := a.pdfAnswer(msg, strong, sess); ok {
		return rep, nil
	}
	if rep, ok := a.longTextAnswer(msg, strong); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.connectorsAnswer(msg)
	}(); ok {
		return rep, nil
	}
	// Batería pesada: archivo + pregunta analítica agrega en Go
	// por streaming y pasa evidencia al modelo; plan con
	// dependencias calcula camino crítico en Go; debug unitario
	// va a modelo fuerte. Nada de eso lo parte el enjambre.
	if rep, ok := a.heavyDataAnswer(msg, strong); ok {
		return rep, nil
	}
	if rep, ok := planCriticalAnswer(msg); ok {
		return rep, nil
	}
	if isDebugCode(msg) {
		strong = true
	}
	if rep, ok := a.swarmAnswer(msg, strong); ok {
		return rep, nil
	}
	// Explicit prefixes win over every heuristic.
	lowMsg := strings.ToLower(strings.TrimSpace(msg))
	for _, pre := range []string{"web:", "lee:", "leer:", "fetch:", "x:", "facebook:", "investiga:", "programa:", "schedule:"} {
		if strings.HasPrefix(lowMsg, pre) {
			if rep, ok := a.scheduleAnswer(msg); ok {
				return rep, nil
			}
			if rep, ok := a.webSocialAnswer(msg, strong); ok {
				return rep, nil
			}
		}
	}
	// A path (/tmp/chase-doc-.../seguimiento.xlsx) is not a slash
	// command: second "/" disqualifies it, dailyAnswer reads it.
	isSlashCmd := strings.HasPrefix(lowMsg, "/") && !strings.Contains(strings.Fields(lowMsg)[0][1:], "/")
	if strings.HasPrefix(lowMsg, "busca:") || strings.HasPrefix(lowMsg, "search:") || isSlashCmd {
		if res, ok := a.routeGuarded(msg); ok {
			return Reply{Text: res.Answer, Route: res.Route}, nil
		}
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.graphAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.mailCloudAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.binanceAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.tradingAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.fieldworkAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := a.gestionAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		// Degradado con modelo presente (reserva agotada o
		// fallo local): el respaldo cerrado reclama igual que
		// sin modelo; con modelo sano, templateAllowed manda y
		// la charla abierta sigue siendo del modelo.
		if !a.templateAllowed(msg) && !a.reservaBloqueada && !a.modeloFalloLocal {
			return Reply{}, false
		}
		if rep, ok := a.cienciaDatosAnswer(msg); ok {
			return rep, true
		}
		if rep, ok := oleadas234Answer(msg); ok {
			return rep, true
		}
		return oleadas56789Answer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.chartAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.algoritmosAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.fastFindAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.localToolsAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.ola1Answer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := func() (Reply, bool) {
		if !a.templateAllowed(msg) {
			return Reply{}, false
		}
		return a.workstyleAnswer(msg)
	}(); ok {
		return rep, nil
	}
	if rep, ok := a.localHandsAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.delegateAnswer(msg); ok {
		return rep, nil
	}
	// Schedule before daily-info: "recuérdame mañana dime el clima"
	// programmes, it does not answer today's weather; and
	// "borra el CRON-..." cancels instead of archiving a note.
	if rep, ok := a.handsAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.naturalScheduleAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.dataAnswer(msg); ok {
		return rep, nil
	}
	if rep, ok := a.dailyAnswer(msg, sess); ok {
		return rep, nil
	}
	if rep, ok := a.scheduleAnswer(msg); ok {
		return rep, nil
	}
	// Tool-first: embedded local tools (calculator, conversions,
	// agro math, dates, text) answer at 0 tokens before web/model.
	// No external scripts, no shell: the catalog ships inside the
	// Go binary, so Android gets it too via libchase.so.
	if out, ok := tools.TryIn(msg, a.Cerebro); ok {
		return Reply{Text: out, Route: "tool"}, nil
	}
	if regexp.MustCompile(`(?i)^(herramientas|que herramientas|qué herramientas|tools|local tools)\b`).MatchString(strings.TrimSpace(msg)) {
		var b strings.Builder
		b.WriteString("🧰 Herramientas locales embebidas (0 tokens, sin internet ni modelo):\n")
		// Conteo honesto: nombradas invocables vs entradas del
		// catálogo (el maestro es 1 entrada que despacha 120).
		b.WriteString(tools.CountLineES() + "\n")
		b.WriteString("Abajo van las entradas del catálogo; «catalogo-120» lista las del maestro por nombre.\n")
		for _, t := range tools.Catalog() {
			fmt.Fprintf(&b, "\n• %s — %s", t.Name, t.Description)
			if len(t.Examples) > 0 {
				fmt.Fprintf(&b, "\n  Ej.: «%s»", t.Examples[0])
			}
		}
		return Reply{Text: b.String(), Route: "tool"}, nil
	}
	// Deterministic router BEFORE web: "que puedes hacer" and
	// "que modelo eres" are Chase answering about himself at
	// 0 tokens; web search used to hijack them and report the
	// search was off. Explicit "busca…" still reaches web below
	// because the router does not claim it.
	if res, ok := func() (router.Result, bool) {
		if !a.templateAllowed(msg) {
			return router.Result{}, false
		}
		return a.routeGuarded(msg)
	}(); ok {
		return Reply{Text: res.Answer, Route: res.Route}, nil
	}
	if rep, ok := a.webSocialAnswer(msg, strong); ok {
		return rep, nil
	}
	if rest, ok := strings.CutPrefix(strings.TrimSpace(msg), "gembridge:"); ok {
		rep, _ := a.bridgeAnswer(rest)
		return rep, nil
	}
	if a.modeloFalloLocal {
		return Reply{Route: "memory"}, nil
	}
	return a.answerModelFirst(msg, strong, sess)
}

// answerModelFirst es el runtime modelo-primero: el modelo recibe
// el turno con contexto compacto y catálogo de herramientas, decide
// según su criterio si conversa o invoca manos locales/web, y
// sintetiza la respuesta final. Lo local ejecuta; no interpreta
// antes que el modelo. Sin modelo, esta misma función degrada
// honesto y las rutas locales previas quedan como respaldo.
func (a *Agent) answerModelFirst(msg string, strong bool, sess *session.Session) (Reply, error) {
	if len([]rune(msg)) > 60000 && a.Client != nil && a.Client.Available() && !a.qualityRetry {
		return a.answerHugePromptByChunks(msg, strong, sess)
	}
	// Compuerta de reserva: el tope diario ya estaba agotado y el
	// turno corrió sin apartar para que lo local respondiera. Aquí,
	// donde sí habría gasto de modelo, se frena sin llamar.
	if a.reservaBloqueada {
		return Reply{Text: "Presupuesto de reserva agotado: no gasto sin reserva previa. Revisa tu tope diario.", Route: "budget-reserva"}, nil
	}
	query := msg // literal: el modelo resuelve referencias con el hilo
	var snips []memory.Snippet
	if memoriaPertinentePorPedidoOReferente(msg) {
		if a.Store != nil {
			snips = a.Store.Search(query, 6000)
		}
		snips = append(snips, a.notesSnippets(query)...)
	}
	if hits := skills.Search(a.Skills, msg, 3); len(hits) > 0 {
		// Progressive disclosure: semantic index at 0 tokens, only
		// the relevant skill bodies load, capped, inside the budget.
		if bodies := skills.BodiesOnDemand(hits, 1500, 3000); bodies != "" {
			snips = append([]memory.Snippet{{Path: "skill:" + hits[0].Skill.Name, Text: bodies,
				Provenance: memory.ProvSkill}}, snips...)
		}
	}
	// Techo de contexto por sesión (cosecha jcode): presupuesto
	// efectivo del turno, no la ventana completa del modelo.
	// Turno corto, techo corto (fallo real 2026-12-18).
	packLimit := techoContextoSesion(a.Limits, msg, strong)
	systemPrompt, userPrompt, est := packer.PackMessagesAsContext(msg, snips, packLimit, a.identityLineShort(), sess.Context())
	contextTrace := "último mensaje literal"
	if sess != nil && len(sess.Turns) > 0 {
		ids := []string{}
		for _, turn := range sess.Turns {
			if turn.ID != "" {
				ids = append(ids, turn.ID)
			}
		}
		contextTrace += "; hilo_turnos=" + strings.Join(ids, ",")
	}
	if sess != nil && len(sess.SummarySourceIDs) > 0 {
		contextTrace += "; resumen_fuentes=" + strings.Join(sess.SummarySourceIDs, ",")
	}
	for _, snip := range snips {
		contextTrace += "; fragmento=" + snip.Path + " procedencia=" + string(snip.Provenance)
	}
	if a.Ledger != nil {
		if err := a.Ledger.Check(a.Limits, est); err != nil {
			return degradedReply("el presupuesto de modelo está agotado (" + err.Error() + ")"), nil
		}
	}
	if a.Client == nil || !a.Client.Available() {
		if fr := fieldAnswerFunc(a.ctxTurno(), promptCampoConContexto(msg, sess, snips)); fr.Route == "modelo-local" && strings.TrimSpace(fr.Text) != "" {
			return Reply{Text: fr.Text, Route: "modelo-local", Origin: origenModelo, ModelCalled: true, ContextTrace: contextTrace, Input: fr.Input, Output: fr.Output}, nil
		}
		return degradedReply("no tengo modelo configurado; con `chase setup` me conectas la API (OpenRouter recomendado, u otra plataforma oficial/local) y respondo abierto con presupuesto cerrado"), nil
	}
	// Ninguna clasificación local de charla esconde herramientas
	// ni reescribe la petición. Catálogo compacto siempre; el
	// modelo decide si conversa o invoca manos según su criterio.
	// Prefijo estable primero (cosecha jcode): lo cacheable por el
	// proveedor va antes; lo dinámico después, para no perder la
	// caché en silencio entre turnos. AGENTS.md por referencia
	// (cosecha OpenCode), nunca el cuerpo entero.
	estable := conversationalHint + toolCatalogHint() + referenciaAgentsMD(a.Cerebro)
	contextTrace += "; " + a.registrarPrefijo(estable)
	systemPrompt += estable
	systemPrompt += a.selfConfigContext() + a.activeGoalContext()
	if premortem.NecesitaPremortem(msg) {
		systemPrompt += premortem.InstruccionAutomatica()
	}
	var ahorradosTecho int
	systemPrompt, userPrompt, ahorradosTecho = aplicarTechoContexto(systemPrompt, userPrompt, packLimit)
	est = budget.EstimateTokens(systemPrompt + userPrompt)
	contextTrace += "; " + medidorContexto(packLimit, est)
	if ahorradosTecho > 0 {
		contextTrace += fmt.Sprintf("; compactado_contra_techo_ahorro~%d", ahorradosTecho)
	}
	maxOut, profileIns := a.profileFor(msg)
	if profileIns != "" {
		systemPrompt += "\nFormato pedido: " + profileIns
	}
	// Escalación por dificultad (Fase 2): señales reales a 0 tokens.
	// Manual fuerte manda como siempre; sin él, solo un pedido duro
	// de verdad (o un fallo previo del verificador) sube a fuerte
	// con reasoning_effort alto, y el presupuesto duro degrada o
	// frena antes de tocar la red. Chat simple nunca activa fuerte.
	verifyFailed := a.lastVerifyFailed
	a.lastVerifyFailed = false
	remaining := -1
	if used, uerr := func() (int, error) {
		if a.Ledger == nil {
			return 0, fmt.Errorf("sin ledger")
		}
		return a.Ledger.TodayTotal()
	}(); uerr == nil && a.Limits.MaxPerDay > 0 {
		remaining = a.Limits.MaxPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}
	sig := model.DifficultySignals{Text: msg, VerifyFailed: verifyFailed,
		BudgetRemaining: remaining, EstimatedCost: est + maxOut, ExplicitStrong: strong}
	dec := model.ClassifyDifficulty(sig)
	answer, inTok, outTok, err := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
		if !strong && dec.Strong && dec.Allowed {
			ans, in, out, _, terr := a.Client.AskMessagesTierContext(ctx, systemPrompt, userPrompt, sig, maxOut)
			return model.CleanManagedAnswer(ans), in, out, terr
		}
		return a.Client.ManagedAskMessagesContext(ctx, systemPrompt, userPrompt, strong, maxOut)
	})
	if !strong && dec.Strong && dec.Allowed {
		strong = true // ruta y registro honestos: el turno sí fue fuerte
	}
	if err != nil && (strings.Contains(err.Error(), "finish_reason=empty") || strings.Contains(err.Error(), "respuesta vacía")) {
		// Vacío/truncado con tokens cobrados también reintenta en
		// otro tier antes de degradar (Ola 1 C01-019).
		if inTok+outTok > 0 {
			a.recordModel("cheap", est, "", inTok, outTok)
		}
		ans2, in2, out2, err2 := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, systemPrompt, userPrompt+"\n\nResponde directo y completo en español; si te falta un dato, dilo literal «me falta X».", !strong, maxOut)
		})
		if err2 == nil && strings.TrimSpace(ans2) != "" {
			answer, inTok, outTok, err = ans2, in2, out2, nil
		} else {
			if in2+out2 > 0 {
				a.recordModel("cheap", est, "", in2, out2)
			}
			rep := degradedReply("el modelo devolvió vacío dos veces y no sustituyo su respuesta con memoria, recuerdo ni caché")
			rep.Input, rep.Output = in2, out2
			return rep, nil
		}
	}
	if err != nil {
		if inTok+outTok > 0 {
			a.recordModel("cheap", est, "", inTok, outTok)
		}
		// Híbrido (Lucas, 2026-12-21): si la nube falla, cae al
		// campo local CON contexto de sesión y fragmentos RAG,
		// en vez de degradar sin hilo.
		if fr := fieldAnswerFunc(a.ctxTurno(), promptCampoConContexto(msg, sess, snips)); fr.Route == "modelo-local" && strings.TrimSpace(fr.Text) != "" {
			return Reply{Text: fr.Text, Route: "modelo-local", Origin: origenModelo, ModelCalled: true, ContextTrace: contextTrace + "; hibrido=caida-campo-con-contexto", Input: fr.Input, Output: fr.Output}, nil
		}
		rep := degradedReply("el modelo falló en este turno (" + shortErr(err) + ")")
		rep.Trace = "modelo llamado y falló; modo degradado sin sustitución"
		rep.Input, rep.Output = inTok, outTok
		return rep, nil
	}
	if strings.TrimSpace(answer) == "" {
		// Respuesta vacía con tokens cobrados (Ola 1 C01-019):
		// reintento acotado en otro tier antes de degradar, y el
		// gasto de ambos intentos queda registrado.
		if inTok+outTok > 0 {
			a.recordModel("cheap", est, "", inTok, outTok)
		}
		ans2, in2, out2, err2 := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, systemPrompt, userPrompt+"\n\nResponde directo y completo en español; si te falta un dato, dilo literal «me falta X».", !strong, maxOut)
		})
		inTok, outTok = in2, out2
		if err2 == nil && strings.TrimSpace(ans2) != "" {
			answer = ans2
		} else {
			if inTok+outTok > 0 {
				a.recordModel("cheap", est, "", inTok, outTok)
			}
			rep := degradedReply("el modelo devolvió vacío dos veces y no sustituyo su respuesta con memoria, recuerdo ni caché")
			rep.Input, rep.Output = in2, out2
			return rep, nil
		}
	}
	route := "cheap"
	if strong {
		route = "strong"
	}
	// Adulto legal: un rechazo del modelo nunca es la respuesta
	// final (Lucas, 2026-12-18). Se reintenta con los modelos
	// uncensored/abliterated del catálogo vivo por precio y, si
	// aun así rechaza, resuelve la ruta determinista/búsqueda.
	// Límites duros ya salieron antes del modelo.
	ultimos := []string{}
	if sess != nil {
		for _, turn := range sess.Turns {
			ultimos = append(ultimos, turn.User, turn.Assistant)
		}
		if len(ultimos) > 4 {
			ultimos = ultimos[len(ultimos)-4:]
		}
	}
	if adultoLegalEnContexto(msg, ultimos) && model.EsRechazo(answer) {
		if inTok+outTok > 0 {
			a.recordModel(route, est, "", inTok, outTok)
		}
		ans2, in2, out2, err2 := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.AskUncensoredMessagesContext(ctx, systemPrompt, userPrompt, maxOut)
		})
		if err2 == nil && strings.TrimSpace(ans2) != "" && !model.EsRechazo(ans2) {
			answer, inTok, outTok = ans2, in2, out2
		} else {
			if in2+out2 > 0 {
				a.recordModel(route, est, "", in2, out2)
			}
			rep := degradedReply("el proveedor rechazó el tema adulto legal y tampoco respondió el modelo alternativo; Chase no añade censura propia ni sustituye al modelo con una plantilla local")
			rep.Input, rep.Output = in2, out2
			return rep, nil
		}
	}
	// Ledger records accounting only, never the question text:
	// questions must not contaminate memory or logs.
	inTok, outTok = a.recordModel(route, est, answer, inTok, outTok)
	// Guardia anti-protocolo: ninguna respuesta visible puede ser
	// solo una frase del protocolo interno. Un reintento natural;
	// si insiste, fallback conversacional propio.
	if protocolOnlyAnswer(answer) || evasiveSelfAnswer(answer) {
		ans2, in2, out2, err2 := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, systemPrompt,
				"Responde natural, directo y con personalidad a esto, sin protocolos, sin verificaciones y sin plantillas: "+msg,
				strong, maxOut)
		})
		if in2+out2 > 0 {
			in2, out2 = a.recordModel(route, est, ans2, in2, out2)
			inTok += in2
			outTok += out2
		}
		if err2 == nil && strings.TrimSpace(ans2) != "" && !protocolOnlyAnswer(ans2) && !evasiveSelfAnswer(ans2) {
			answer = ans2
		} else {
			rep := degradedReply("el modelo insistió en una respuesta de protocolo y no sustituyo su respuesta con una plantilla local")
			rep.Input, rep.Output = inTok, outTok
			rep.ModelCalled = true
			rep.ContextTrace = contextTrace
			return rep, nil
		}
	}
	// Bounded evidence loop: «me falta X» triggers a deterministic
	// lookup and at most two more bounded calls.
	var evidenceAll string
	var extraIn, extraOut int
	var toolObs string
	answer, extraIn, extraOut, toolObs = a.toolLoop(msg, answer, systemPrompt, userPrompt, strong, maxOut, route)
	var evIn, evOut int
	answer = honestyGuard(msg, answer)
	answer, evIn, evOut, evidenceAll = a.evidenceLoop(msg, answer, systemPrompt, strong, maxOut, route)
	extraIn += evIn
	extraOut += evOut
	evidenceAll += toolObs
	inTok += extraIn
	outTok += extraOut
	// El hilo es evidencia: una cifra corregida por el dueño en un
	// turno anterior («era 41 gramos») respalda la respuesta. Sin
	// esto, el verificador bloqueante la rechazaba salvo que los
	// dígitos aparecieran por azar en un id de nota (flaky en CI).
	evText := msg + "\n" + evidenceAll
	if sess != nil {
		evText += "\n" + sess.Context()
	}
	for _, s := range snips {
		evText += "\n" + s.Path + " " + s.Text
	}
	// Verificador determinista + autocrítica de 6 roles (Fase 3):
	// solo los pedidos complejos pagan la autocrítica, en rondas
	// deterministas a 0 tokens (sin improver con modelo en esta
	// integración: el presupuesto en USD no se inventa). Visible:
	// una línea en Pensamientos y el Informe de Mejoras; las notas
	// de los roles nunca salen del proceso.
	vr, visible := VerifyWithCritique(msg, answer, VerifyEvidence{Text: msg + "\n" + evText}, 0, 0, nil)
	if !vr.OK {
		answer = vr.Marked
		a.lastVerifyFailed = true // el próximo turno escala si hace falta
	} else {
		answer = vr.Marked
	}
	if visible != "" && !vr.Blocked && a.showReasoning() { // informe/traza solo si el dueño lo pide (2026-12-19)
		line, informe, _ := strings.Cut(visible, "\n")
		if strings.HasPrefix(line, "•") {
			a.pendingThoughts = append(a.pendingThoughts, line)
			if strings.TrimSpace(informe) != "" {
				answer += "\n" + informe
			}
		} else {
			answer += "\n\n" + visible
		}
	}
	if fb := a.Client.LastSnapshot().Fallback; fb != "" {
		answer += "\n\n" + fb
	}
	return Reply{Text: answer, Route: route, Origin: origenModelo, ModelCalled: true, ContextTrace: contextTrace, Input: inTok, Output: outTok, Files: a.pendingFiles}, nil
}

// Dry shows the packed prompt and estimate without calling anything.
func (a *Agent) Dry(msg string) (prompt string, estTokens, snippets int) {
	snips := a.Store.Search(msg, 6000)
	prompt, estTokens = packer.PackAs(msg, snips, a.Limits.MaxInputPerTurn, a.identityLineShort())
	return prompt, estTokens, len(snips)
}

// answerHugePromptByChunks: un texto enorme no se rechaza ni se
// resume con plantilla local. El modelo resume bloques acotados y
// luego compone la respuesta final; el presupuesto se declara si
// no cabe.
func (a *Agent) answerHugePromptByChunks(msg string, strong bool, sess *session.Session) (Reply, error) {
	runes := []rune(msg)
	const chunkRunes = 12000
	chunks := (len(runes) + chunkRunes - 1) / chunkRunes
	est := budget.EstimateTokens(msg) + chunks*800
	if a.Ledger != nil {
		limits := a.Limits
		limits.MaxInputPerTurn = est // cada bloque sí cabe; el tope diario manda
		if err := a.Ledger.Check(limits, est); err != nil {
			rep := degradedReply("el prompt largo completo no cabe en el presupuesto de modelo de hoy (" + err.Error() + ")")
			rep.ContextTrace = "último mensaje literal completo; bloques=" + fmt.Sprint(chunks)
			return rep, nil
		}
	}
	summaries := []string{}
	totalIn, totalOut := 0, 0
	for i := 0; i < chunks; i++ {
		start, end := i*chunkRunes, (i+1)*chunkRunes
		if end > len(runes) {
			end = len(runes)
		}
		user := fmt.Sprintf("Prompt largo recibido completo, bloque %d de %d. Resume solo este bloque con fidelidad, sin inventar:\n\n%s", i+1, chunks, string(runes[start:end]))
		ans, in, out, err := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, packer.SystemLine, user, strong, 800)
		})
		if err != nil || strings.TrimSpace(ans) == "" {
			rep := degradedReply("el modelo falló resumiendo un bloque del prompt largo")
			rep.ModelCalled = true
			rep.Input, rep.Output = totalIn+in, totalOut+out
			rep.ContextTrace = "último mensaje literal completo; bloques=" + fmt.Sprint(chunks)
			return rep, nil
		}
		in, out = a.recordModel("cheap", budget.EstimateTokens(packer.SystemLine+user), ans, in, out)
		totalIn += in
		totalOut += out
		summaries = append(summaries, ans)
	}
	finalUser := "Prompt largo recibido completo. Con estos resúmenes de bloque, responde la petición inicial del usuario sin inventar:\n\n" + strings.Join(summaries, "\n\n")
	ans, in, out, err := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
		return a.Client.ManagedAskMessagesContext(ctx, packer.SystemLine, finalUser, strong, 1200)
	})
	if err != nil || strings.TrimSpace(ans) == "" {
		rep := degradedReply("el modelo falló componiendo el resumen final del prompt largo")
		rep.ModelCalled = true
		rep.Input, rep.Output = totalIn+in, totalOut+out
		rep.ContextTrace = "último mensaje literal completo; bloques=" + fmt.Sprint(chunks)
		return rep, nil
	}
	in, out = a.recordModel("cheap", budget.EstimateTokens(packer.SystemLine+finalUser), ans, in, out)
	return Reply{Text: ans, Route: "cheap", Origin: origenModelo, ModelCalled: true,
		ContextTrace: "último mensaje literal completo; bloques=" + fmt.Sprint(chunks),
		Input:        totalIn + in, Output: totalOut + out}, nil
}

// promptCampoConContexto compone el turno para el modelo local
// conservando hilo de sesión y fragmentos RAG locales.
func promptCampoConContexto(msg string, sess *session.Session, snips []memory.Snippet) string {
	var b strings.Builder
	if sess != nil && sess.Context() != "" {
		b.WriteString("Contexto de la sesión:\n" + sess.Context() + "\n\n")
	}
	for _, sn := range snips {
		b.WriteString("Fragmento local (" + sn.Path + "):\n" + sn.Text + "\n\n")
	}
	b.WriteString("Pregunta: " + msg)
	return b.String()
}

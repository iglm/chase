package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/missionqueue"
	"github.com/iglm/chase/internal/statefile"
	"github.com/iglm/chase/internal/tools"
)

// Filita tipo persona (Lucas, 2026-12-16): if the owner puts a task
// and, while Chase is doing it, puts another one, Chase must not
// block or go silent. Like a person it says "ando terminando tal
// misión; una vez terminada sigo con lo que me pides", puts the new
// request in a little FIFO queue (filita) per chat and resolves each
// one in order — without activating like crazy: subagents in parallel per chat (Lucas 2026-12-18: la filita es
// orden para arrancar, nunca secuestro serial). What can be resolved at
// once without stopping the process — a quick deterministic local
// tool, 0 tokens — is resolved at once, in the moment, and the
// running mission keeps going untouched.
//
// Channels (Telegram, WhatsApp) submit and return immediately, so
// polling/webhooks never wait for a long mission and the next
// message is always read and acknowledged. Different chats run in
// parallel on cloned agents (shared stores guard themselves);
// the same chat starts jobs in priority/arrival order, each on its own clone.
//
// Text jobs persist (0600, atomic) when a path is configured: a
// restart resumes the filita instead of losing what was queued.
// Voice/document jobs are ephemeral closures and are not persisted;
// that limit is declared in the docs, never hidden.

const filitaMaxQueued = 200 // por chat (M-328: la avalancha del dueño no se devuelve); más que eso se dice en claro, no se traga

// filitaMaxHuerfanos is the hard cap on missions that already
// closed declared (plazo/cancelación) but whose goroutine ignored
// the cancellation and is still alive (Frente A, 2026-12-21).
// Their slot is NOT recycled until they actually exit, so per
// chat they are already bounded by filitaParallel(); this global
// cap bounds the whole filita and new work is rejected declared
// instead of piling orphan work behind declared closures.
const filitaMaxHuerfanos = 32

// FilitaDeliver sends one reply (or ack, Route "filita") to a chat key.
type FilitaDeliver func(chat string, rep Reply)

type filitaJob struct {
	Chat     string                `json:"chat"`
	Session  string                `json:"session"`
	Msg      string                `json:"msg,omitempty"` // texto persistible; vacío = efímero
	Label    string                `json:"label"`
	Strong   bool                  `json:"strong,omitempty"`
	At       int64                 `json:"at,omitempty"`
	Priority missionqueue.Priority `json:"priority,omitempty"` // urgente|normal|baja, lenguaje natural
	Seq      int64                 `json:"seq,omitempty"`      // orden estable dentro de la prioridad
	Running  bool                  `json:"running,omitempty"`  // en curso al persistir: se retoma tras reinicio
	Descarga bool                  `json:"descarga,omitempty"` // descarga de modelo: latido con progreso real y plazo propio (M-626)

	run    func() (Reply, error)                    // efímero legacy (voz/documento), no se persiste
	runCtx func(ctx context.Context) (Reply, error) // efímero cancelable: recibe el plazo de la misión
	queued bool                                     // llegó mientras había misión en curso
	larga  bool                                     // misión larga real: solo ella recibe latido visible
	// huerfano: ya cerró declarado (plazo/cancelación) pero su
	// goroutine aún no sale; el cupo sigue ocupado hasta que
	// salga de verdad y su resultado tardío se descarta.
	huerfano bool `json:"-"`
}

type chatFilita struct {
	agent       *Agent // clon base del chat (rápido/local)
	runningJobs map[int64]filitaJob
	cancels     map[int64]context.CancelFunc // cancelación real de cada misión en curso
	queue       []filitaJob
}

func (cf *chatFilita) running() bool { return len(cf.runningJobs) > 0 }
func (cf *chatFilita) currentLabel() string {
	var best *filitaJob
	for _, j := range cf.runningJobs {
		jj := j
		if best == nil || jj.Seq < best.Seq {
			best = &jj
		}
	}
	if best == nil {
		return ""
	}
	return best.Label
}

const (
	filitaParallelDefecto = 8  // subagentes por chat
	filitaParallelMax     = 32 // cota dura de CHASE_FILITA_PARALLEL (M-450)
	filitaGlobalDefecto   = 16 // techo global entre chats (M-450)
	filitaGlobalMax       = 32 // cota dura del techo global
)

// filitaParallel: la filita es ORDEN para arrancar y desplegar
// subagentes en paralelo (Lucas 2026-12-18), nunca una fila
// serial que secuestra el chat. Defecto 8 subagentes por chat;
// CHASE_FILITA_PARALLEL lo ajusta con cota dura 32 (M-450: antes
// un valor enorme desplegaba goroutines sin techo por chat).
func filitaParallel() int {
	if v := os.Getenv("CHASE_FILITA_PARALLEL"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > filitaParallelMax {
				return filitaParallelMax
			}
			return n
		}
	}
	return filitaParallelDefecto
}

// filitaGlobalParallel es el techo GLOBAL de misiones en curso
// entre todos los chats de esta filita (M-450): defecto 16, y
// subir CHASE_FILITA_PARALLEL por encima del defecto por chat lo
// sube en la misma proporción (2× por chat) hasta la cota dura
// 32; bajarlo por chat no baja el techo global del defecto.
// Los huérfanos cuentan dentro: siguen en runningJobs ocupando
// su cupo hasta que su goroutine sale de verdad, así que el
// conteo global los incluye sin caso especial.
func filitaGlobalParallel() int {
	g := 2 * filitaParallel()
	if g < filitaGlobalDefecto {
		g = filitaGlobalDefecto
	}
	if g > filitaGlobalMax {
		g = filitaGlobalMax
	}
	return g
}

// runningTotalLocked cuenta las misiones en curso de todos los
// chats, huérfanas incluidas. Caller holds f.mu.
func (f *Filita) runningTotalLocked() int {
	n := 0
	for _, cf := range f.chats {
		n += len(cf.runningJobs)
	}
	return n
}

// puedeArrancarLocked: cupo por chat Y techo global, ambos.
// Caller holds f.mu.
func (f *Filita) puedeArrancarLocked(cf *chatFilita) bool {
	return len(cf.runningJobs) < filitaParallel() &&
		f.runningTotalLocked() < filitaGlobalParallel()
}

// Filita is the per-chat little queue. Safe for concurrent use.
type Filita struct {
	base    *Agent
	deliver FilitaDeliver
	path    string

	mu        sync.Mutex
	chats     map[string]*chatFilita
	seq       int64
	huerfanos int // misiones cerradas declaradas cuya goroutine aún vive

	// runText is injectable for tests (a mission that blocks).
	// ctx is the mission plazo: production passes it to
	// AnswerInSessionContext so the deadline cancels model,
	// tools and swarm for real, not only the wait.
	runText func(ctx context.Context, a *Agent, session, msg string, strong bool) (Reply, error)
}

// NewFilita wires the queue over an agent. persistPath may be ""
// (memory only). Any persisted text jobs resume immediately.
func NewFilita(a *Agent, persistPath string, deliver FilitaDeliver) *Filita {
	f := &Filita{base: a, deliver: deliver, path: persistPath, chats: map[string]*chatFilita{}}
	f.runText = func(ctx context.Context, cl *Agent, session, msg string, strong bool) (Reply, error) {
		return cl.AnswerInSessionContext(ctx, session, msg, strong)
	}
	f.resume()
	return f
}

var (
	filitaStatusRe = regexp.MustCompile(`^(filita|cola|/filita|/cola|que estas haciendo|qué estás haciendo|en que vas|en qué vas|que tienes pendiente|qué tienes pendiente|como va la filita|cómo va la filita|muestrame la filita|muéstrame la filita)[?.! ]*$`)
	filitaCancelRe = regexp.MustCompile(`^(cancela|borra|limpia|olvida)( la| lo| el)? (filita|cola|pendientes?|en cola)[?.! ]*$`)
	// /stop y «para/cancela la misión» sí cancelan lo que corre
	// (contexto de la misión), no solo lo pendiente.
	filitaStopRe = regexp.MustCompile(`^(/stop|/para|/detener|deten eso|para la mision|cancela la mision)[?.! ]*$`)
)

func filitaSummary(msg string) string {
	s := strings.TrimSpace(strings.SplitN(msg, "\n", 2)[0])
	r := []rune(s)
	if len(r) > 80 {
		s = string(r[:80]) + "…"
	}
	if s == "" {
		s = "tu petición"
	}
	return s
}

func (f *Filita) chatLocked(chat string) *chatFilita {
	cf := f.chats[chat]
	if cf == nil {
		cl := f.base.CloneForParallelChat()
		cl.wireRouterInfo() // una sola vez, antes de que corra el worker
		cf = &chatFilita{agent: cl, runningJobs: map[int64]filitaJob{}, cancels: map[int64]context.CancelFunc{}}
		f.chats[chat] = cf
	}
	return cf
}

// Submit accepts one text message for a chat and returns at once:
// idle chats start right away, busy chats acknowledge and queue
// (or resolve a quick local tool immediately without stopping).
func (f *Filita) Submit(chat, session, msg string, strong bool) {
	low := normLow(msg)
	if filitaStatusRe.MatchString(low) {
		f.deliver(chat, Reply{Text: f.Status(chat), Route: "filita"})
		return
	}
	if filitaStopRe.MatchString(low) {
		n, corriendo := f.CancelPending(chat), f.CancelRunning(chat)
		text := "🐶 No había misión corriendo ni nada pendiente en la filita."
		if corriendo > 0 || n > 0 {
			text = fmt.Sprintf("🐶 Cancelé de verdad: %d misión(es) en curso (su contexto quedó cancelado; si alguna ignora la cancelación, su cupo no se recicla hasta que salga y su resultado tardío se descarta) y %d pendiente(s) de la filita.", corriendo, n)
		}
		f.deliver(chat, Reply{Text: text, Route: "filita"})
		return
	}
	if filitaCancelRe.MatchString(low) {
		n := f.CancelPending(chat)
		text := "🐶 Filita limpia: no había nada pendiente; lo que ando haciendo sigue hasta terminar."
		if n > 0 {
			text = fmt.Sprintf("🐶 Cancelé %d petición(es) de la filita. La misión que ando haciendo sigue hasta terminar; esa no la paro a mitad de camino.", n)
		}
		f.deliver(chat, Reply{Text: text, Route: "filita"})
		return
	}
	if IsLocalModelInstallCommand(msg) {
		// Anti-duplicado de descarga (M-626): con 8 cupos en
		// paralelo, un segundo «descárgalo» arrancaba otro
		// trabajo igual. Ahora responde con el progreso real.
		if f.descargaActiva(chat) {
			f.deliver(chat, Reply{Text: "Ya estoy descargando, no arranco otra 🐶.\n" + textoProgresoDescarga(), Route: "tool"})
			return
		}
		// Acuse inmediato: descargar varios GB no puede parecer
		// silencio (fallo en vivo 2026-12-16). Latido cada
		// minuto con progreso real; «cómo va la descarga» en
		// cualquier momento.
		f.deliver(chat, Reply{Text: "Descargando el modelo local recomendado para tu RAM, mi motor propio y los auxiliares locales 🐶. Te muestro el progreso cada minuto y cuando me preguntes «cómo va la descarga»; al terminar queda probado y trabajando.", Route: "tool"})
	}
	f.enqueue(filitaJob{Chat: chat, Session: session, Msg: msg, Label: filitaSummary(msg), Strong: strong, At: time.Now().Unix(), Priority: missionqueue.DetectPriority(msg), larga: esMisionLarga(msg) || IsLocalModelInstallCommand(msg), Descarga: IsLocalModelInstallCommand(msg)}, true)
}

// descargaActiva: una descarga de modelo ya en curso o en filita
// para este chat (M-626).
func (f *Filita) descargaActiva(chat string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	cf := f.chats[chat]
	if cf == nil {
		return false
	}
	for _, j := range cf.runningJobs {
		if j.Descarga && !j.huerfano {
			return true
		}
	}
	for _, j := range cf.queue {
		if j.Descarga {
			return true
		}
	}
	return false
}

// SubmitJob accepts an ephemeral job (voice note, document) with a
// human label. Same filita rules, never persisted. The legacy
// closure receives no context, so at the plazo it can only be
// closed declared and counted as huérfano until it exits;
// SubmitJobContext is the cancellable form channels should use.
func (f *Filita) SubmitJob(chat, label string, run func() (Reply, error)) {
	f.enqueue(filitaJob{Chat: chat, Label: label, run: run, At: time.Now().Unix(), Priority: missionqueue.DetectPriority(label), larga: strings.Contains(label, "documento")}, false)
}

// SubmitJobContext is SubmitJob with the mission context handed to
// the job: cancelling the plazo cancels the job's model/tool work.
func (f *Filita) SubmitJobContext(chat, label string, run func(ctx context.Context) (Reply, error)) {
	f.enqueue(filitaJob{Chat: chat, Label: label, runCtx: run, At: time.Now().Unix(), Priority: missionqueue.DetectPriority(label), larga: strings.Contains(label, "documento")}, false)
}

// Huerfanos reports missions closed declared whose goroutine has
// not exited yet (observability/tests).
func (f *Filita) Huerfanos() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.huerfanos
}

func (f *Filita) enqueue(job filitaJob, text bool) {
	f.mu.Lock()
	if f.huerfanos >= filitaMaxHuerfanos {
		f.mu.Unlock()
		f.deliver(job.Chat, Reply{Text: fmt.Sprintf("🐶 No encolé eso: ya tengo %d misiones cerradas por plazo cuya goroutine aún no sale (mi cota dura de huérfanos), y no apilo trabajo nuevo detrás de cierres declarados. Cuando salgan te lo tomo de una; repítemelo en un momento.", filitaMaxHuerfanos), Route: "filita"})
		return
	}
	if job.Priority == "" {
		job.Priority = missionqueue.Normal
	}
	f.seq++
	job.Seq = f.seq
	cf := f.chatLocked(job.Chat)
	if f.puedeArrancarLocked(cf) {
		cf.runningJobs[job.Seq] = job
		f.persistLocked()
		f.mu.Unlock()
		// Sin acuse de filita: agente normal. El orden/paralelo
		// se ve en «filita» a demanda, no como ruido por mensaje.
		go f.work(job.Chat, job)
		return
	}
	current := cf.currentLabel()
	// Anti-duplicado: la misma petición ya en curso o en filita
	// no se encola otra vez (una misión repetida no secuestra).
	if text && job.Msg != "" {
		runningDup := false
		for _, rj := range cf.runningJobs {
			if rj.Msg == job.Msg {
				runningDup = true
			}
		}
		if runningDup {
			f.mu.Unlock()
			f.deliver(job.Chat, Reply{Text: "🐶 Eso ya lo ando haciendo: «" + current + "». No lo encolo dos veces; te entrego el resultado al terminar, con plazo y mensaje final siempre.", Route: "filita"})
			return
		}
		for i, q := range cf.queue {
			if q.Msg == job.Msg {
				f.mu.Unlock()
				f.deliver(job.Chat, Reply{Text: fmt.Sprintf("🐶 Eso ya está en tu filita en el puesto %d, no lo duplico. Al terminar lo anterior lo resuelvo y te entrego el final.", i+1), Route: "filita"})
				return
			}
		}
	}
	// Resolver de una sin parar el proceso: herramienta local
	// determinista (0 tokens), corta y no consecuente. Como una
	// persona que responde el dato rápido sin soltar la misión.
	if text && len([]rune(job.Msg)) <= 200 && !swarmConsequentialRe.MatchString(normLow(job.Msg)) {
		if out, ok := f.quickLocal(cf, job.Msg); ok {
			f.mu.Unlock()
			if f.base.Sessions != nil {
				f.base.Sessions.Record(job.Session, job.Msg, out, "tool")
			}
			f.base.recordTurn("tool", job.Session)
			f.deliver(job.Chat, Reply{Text: "Eso te lo resuelvo de una, sin parar lo que ando haciendo 🐶:\n" + out, Route: "tool"})
			return
		}
	}
	if len(cf.queue) >= filitaMaxQueued {
		f.mu.Unlock()
		ocupado := fmt.Sprintf("Ando terminando esta misión: «%s».", current)
		if current == "" {
			ocupado = fmt.Sprintf("Ya tengo %d misiones en curso entre todos los chats, que es mi techo global.", filitaGlobalParallel())
		}
		f.deliver(job.Chat, Reply{Text: fmt.Sprintf("🐶 %s Tu filita ya tiene %d peticiones esperando, que es mi tope para no perder el hilo: esta última no la encolé. Cuando baje la fila me la repites y la hago; pregúntame «filita» para ver cómo va.", ocupado, filitaMaxQueued), Route: "filita"})
		return
	}
	job.queued = true
	job.larga = true
	// Inserción estable por prioridad: urgente adelanta a normal y
	// baja, nunca a la misión en curso ni a otra urgente anterior;
	// dentro de cada prioridad manda el orden de llegada (Seq).
	pos := len(cf.queue)
	for i, q := range cf.queue {
		if job.Priority.Rank() < q.Priority.Rank() {
			pos = i
			break
		}
	}
	cf.queue = append(cf.queue, filitaJob{})
	copy(cf.queue[pos+1:], cf.queue[pos:])
	cf.queue[pos] = job
	pos++
	f.persistLocked()
	f.mu.Unlock()
	prioNote := ""
	if job.Priority == missionqueue.Urgente {
		prioNote = " La marqué urgente y va antes que lo normal y lo de baja prioridad, sin parar la misión en curso."
	} else if job.Priority == missionqueue.Baja {
		prioNote = " La marqué sin prisa: va después de lo urgente y lo normal."
	}
	ack := fmt.Sprintf("🐶 Ando terminando esta misión: «%s». Ya hay %d subagentes en paralelo; quedó en la filita en el puesto %d para arrancar en orden apenas se libere uno, no se pierde y no te bloqueo.", current, filitaParallel(), pos)
	if current == "" {
		// Chat libre pero techo global lleno: el acuse nombra el
		// techo real en vez de una misión inexistente en este chat.
		ack = fmt.Sprintf("🐶 Ya tengo %d misiones en curso entre todos los chats, que es mi techo global de subagentes; quedó en la filita en el puesto %d para arrancar en orden apenas se libere un cupo, no se pierde y no te bloqueo.", filitaGlobalParallel(), pos)
	}
	f.deliver(job.Chat, Reply{Text: ack + " Si me pides algo rápido y local te lo resuelvo de una sin parar el proceso; pregúntame «filita» para ver cómo va o dime «cancela la filita» para limpiar lo pendiente." + prioNote, Route: "filita"})
}

// quickLocal resolves what a person would answer on the spot
// without dropping the running mission: deterministic local tools
// and deterministic router intents (hora, fecha, estado, saludo…),
// always 0 tokens. Slash commands never take this path: /update and
// friends must queue and run whole, never be answered as unknown.
func (f *Filita) quickLocal(cf *chatFilita, msg string) (string, bool) {
	if out, ok := tools.TryIn(msg, f.base.Cerebro); ok {
		return out, true
	}
	if strings.HasPrefix(strings.TrimSpace(msg), "/") {
		return "", false
	}
	if res := cf.agent.Router.Route(msg); res.Handled && res.Answer != "" {
		return res.Answer, true
	}
	return "", false
}

// work runs one job as its own subagent (own clone), delivers its
// final message exactly once, then starts queued jobs in
// priority/arrival order filling parallel slots. One stuck job
// never blocks the rest — but its slot is not recycled until its
// goroutine actually exits: a mission closed declared at its
// plazo whose work ignores the cancellation stays counted as
// huérfano occupying its slot, and its late result is discarded
// (Frente A, 2026-12-21; antes el cupo se reciclaba y los
// huérfanos gastaban tokens sin cota tras el cierre declarado).
func (f *Filita) work(chat string, job filitaJob) {
	rep, done := f.runOne(chat, job)
	if rep.Text != "" {
		f.deliver(chat, rep)
	}
	select {
	case <-done:
		f.finishJob(chat, job)
	default:
		// Cerró declarado pero la goroutine sigue viva:
		// huérfano contado, cupo retenido hasta su salida.
		f.mu.Lock()
		cf := f.chatLocked(chat)
		job.huerfano = true
		cf.runningJobs[job.Seq] = job
		f.huerfanos++
		f.persistLocked()
		f.mu.Unlock()
		go func() {
			<-done
			f.mu.Lock()
			f.huerfanos--
			f.mu.Unlock()
			f.finishJob(chat, job)
		}()
	}
}

// finishJob frees a slot only on confirmed goroutine exit and
// starts queued jobs in priority/arrival order. With the global
// ceiling (M-450) the freed slot may belong to another chat's
// queue: the best eligible head across chats starts (priority,
// then arrival Seq), skipping chats already at their per-chat
// cap so one full chat never blocks the rest. Orphans keep their
// slot in runningJobs, so they count against the ceiling until
// this runs for them on real exit.
func (f *Filita) finishJob(chat string, job filitaJob) {
	f.mu.Lock()
	cf := f.chatLocked(chat)
	delete(cf.runningJobs, job.Seq)
	delete(cf.cancels, job.Seq)
	type arranque struct {
		chat string
		job  filitaJob
	}
	var start []arranque
	for f.runningTotalLocked() < filitaGlobalParallel() {
		var bestChat string
		var bestCF *chatFilita
		var best *filitaJob
		for c, q := range f.chats {
			if len(q.queue) == 0 || len(q.runningJobs) >= filitaParallel() {
				continue
			}
			j := q.queue[0]
			if best == nil || j.Priority.Rank() < best.Priority.Rank() ||
				(j.Priority.Rank() == best.Priority.Rank() && j.Seq < best.Seq) {
				jj := j
				best, bestChat, bestCF = &jj, c, q
			}
		}
		if best == nil {
			break
		}
		bestCF.queue = bestCF.queue[1:]
		bestCF.runningJobs[best.Seq] = *best
		start = append(start, arranque{bestChat, *best})
	}
	f.persistLocked()
	f.mu.Unlock()
	for _, next := range start {
		f.deliver(next.chat, Reply{Text: fmt.Sprintf("🐶 Se liberó un subagente; arranca de tu filita: «%s».", next.job.Label), Route: "filita"})
		go f.work(next.chat, next.job)
	}
}

// esMisionLarga marca el trabajo que de verdad tarda: investigar,
// auditar, informes extensos, enjambre. Un Excel, una cuenta o una
// pregunta simple jamás son misión larga aunque el modelo tarde.
func esMisionLarga(msg string) bool {
	low := normLow(msg)
	for _, s := range []string{"investiga", "audita", "auditoria", "informe completo", "informe extenso", "mision larga", "enjambre", "compara a fondo", "analiza a fondo", "revisa todo el repo", "revisa todo el repositorio"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return len([]rune(msg)) > 4000
}

// filitaHeartbeat: intervalo del latido en misión larga;
// CHASE_FILITA_HEARTBEAT_SECONDS=0 lo apaga del todo.
func filitaHeartbeat() time.Duration {
	if v := os.Getenv("CHASE_FILITA_HEARTBEAT_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 60 * time.Second
}

// filitaTimeout: ninguna misión es eterna. Plazo duro por misión
// (CHASE_FILITA_TIMEOUT_SECONDS, defecto 300 s): al vencer hay
// mensaje final declarado y la filita sigue con lo siguiente.
// Latido a los 60 s para que nunca parezca silencio.
// filitaTimeoutPara: la descarga de un modelo de varios GB no
// cabe en el plazo general de 300 s (4.943 MB a 10 MB/s ya son
// ~494 s). Su plazo es de 6 horas declarado y el vigilante de
// estancamiento de la descarga sigue cortando por dentro.
func filitaTimeoutPara(job filitaJob) time.Duration {
	if job.Descarga {
		return 6 * time.Hour
	}
	return filitaTimeout()
}

func filitaTimeout() time.Duration {
	if v := os.Getenv("CHASE_FILITA_TIMEOUT_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 300 * time.Second
}

// runOne runs one mission under its plazo context and returns
// the reply to deliver (exactly once) plus a channel closed when
// the mission goroutine actually exits. At the plazo the context
// is cancelled for real — model HTTP, tools and swarm derive
// from it — the closure is declared, and any late result is
// discarded unread.
func (f *Filita) runOne(chat string, job filitaJob) (Reply, <-chan struct{}) {
	type result struct {
		rep Reply
		err error
	}
	done := make(chan result, 1)
	exited := make(chan struct{})
	timeout := filitaTimeoutPara(job)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	f.mu.Lock()
	cf := f.chatLocked(chat)
	if cf.cancels == nil {
		cf.cancels = map[int64]context.CancelFunc{}
	}
	cf.cancels[job.Seq] = cancel
	f.mu.Unlock()
	go func() {
		defer close(exited)
		defer func() {
			if r := recover(); r != nil {
				done <- result{Reply{}, fmt.Errorf("fallo interno recuperado: %v", r)}
			}
		}()
		if job.runCtx != nil {
			r, e := job.runCtx(ctx)
			done <- result{r, e}
			return
		}
		if job.run != nil {
			r, e := job.run()
			done <- result{r, e}
			return
		}
		cl := f.base.CloneForParallelChat()
		cl.wireRouterInfo()
		r, e := f.runText(ctx, cl, job.Session, job.Msg, job.Strong)
		done <- result{r, e}
	}()
	// Latido solo en misión larga real (Lucas, 2026-12-19): un
	// pedido simple que espera al modelo no recibe mensajes de
	// subagente; su respuesta final llega dentro del plazo.
	heartbeat := time.NewTimer(filitaHeartbeat())
	if !job.larga || filitaHeartbeat() <= 0 {
		heartbeat.Stop()
	}
	defer heartbeat.Stop()
	for {
		select {
		case res := <-done:
			cancel()
			rep, err := res.rep, res.err
			if err != nil {
				rep = Reply{Text: "No pude responder eso: " + err.Error(), Route: "error"}
			}
			if strings.TrimSpace(rep.Text) == "" {
				// Final siempre: nunca silencio como resultado.
				rep = Reply{Text: "🐶 Terminé «" + job.Label + "» pero no salió respuesta útil; lo declaro en vez de dejarte esperando. Repítemelo y lo intento de otra forma.", Route: "filita-final"}
			}
			return rep, exited
		case <-heartbeat.C:
			if job.Descarga {
				f.deliver(chat, Reply{Text: textoProgresoDescarga(), Route: "filita"})
			} else {
				f.deliver(chat, Reply{Text: "🐶 Sigo trabajando en «" + job.Label + "»; te entrego el resultado al terminar.", Route: "filita"})
			}
			heartbeat.Reset(filitaHeartbeat())
		case <-ctx.Done():
			cancel()
			// ¿Entregó justo al vencer? Si ya está, manda su
			// resultado; si no, cierre declarado y el tardío
			// se descarta sin doble entrega.
			select {
			case res := <-done:
				rep, err := res.rep, res.err
				if err != nil {
					rep = Reply{Text: "No pude responder eso: " + err.Error(), Route: "error"}
				}
				if strings.TrimSpace(rep.Text) != "" {
					return rep, exited
				}
			default:
			}
			motivo := "venció su plazo de " + timeout.String() + " sin terminar, así que lo cancelé"
			if ctx.Err() == context.Canceled {
				motivo = "la cancelé como pediste"
			}
			return Reply{Text: "🐶 «" + job.Label + "» " + motivo + " y la cierro declarada en vez de dejarla eterna en la filita: su contexto quedó cancelado (modelo y herramientas se cortan con él), su cupo no se recicla hasta que la goroutine salga de verdad y un resultado tardío se descarta sin doble entrega. Los demás siguen en paralelo; si quieres, repítemelo y lo ataco por partes.", Route: "filita-final"}, exited
		}
	}
}

// Status describes the chat's filita in plain language, 0 tokens.
func (f *Filita) Status(chat string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	cf := f.chats[chat]
	if cf == nil || (!cf.running() && len(cf.queue) == 0) {
		return "🐶 Estoy libre, sin misión en curso y con la filita vacía. Pídeme lo que necesites."
	}
	var sb strings.Builder
	if cf.running() {
		fmt.Fprintf(&sb, "🐶 %d subagente(s) trabajando en paralelo:", len(cf.runningJobs))
		var jobs []filitaJob
		for _, j := range cf.runningJobs {
			jobs = append(jobs, j)
		}
		sort.Slice(jobs, func(i, k int) bool { return jobs[i].Seq < jobs[k].Seq })
		for _, j := range jobs {
			if j.huerfano {
				fmt.Fprintf(&sb, "\n▶ %s (cerrada por plazo; su goroutine aún no sale y el cupo sigue ocupado)", j.Label)
			} else {
				fmt.Fprintf(&sb, "\n▶ %s", j.Label)
			}
		}
	}
	if len(cf.queue) == 0 {
		sb.WriteString(" La filita está vacía: nada esperando detrás.")
		return sb.String()
	}
	fmt.Fprintf(&sb, "\nEn la filita, en orden, sin perder ninguna:")
	for i, j := range cf.queue {
		tag := ""
		if j.Priority == missionqueue.Urgente {
			tag = " [urgente]"
		} else if j.Priority == missionqueue.Baja {
			tag = " [sin prisa]"
		}
		fmt.Fprintf(&sb, "\n%d. %s%s", i+1, j.Label, tag)
	}
	sb.WriteString("\nArrancan en orden apenas se libera un subagente; ninguna secuestra a las demás.")
	return sb.String()
}

// CancelPending drops queued (not running) jobs for a chat.
func (f *Filita) CancelPending(chat string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	cf := f.chats[chat]
	if cf == nil {
		return 0
	}
	n := len(cf.queue)
	cf.queue = nil
	f.persistLocked()
	return n
}

// CancelRunning cancels the context of every running mission of
// a chat for real (model/tools/swarm derive from it). Missions
// that ignore the cancellation close declared, stay counted as
// huérfanos occupying their slot until they exit, and their late
// result is discarded. Returns how many were cancelled.
func (f *Filita) CancelRunning(chat string) int {
	f.mu.Lock()
	cf := f.chats[chat]
	var cancels []context.CancelFunc
	if cf != nil {
		for seq, cancel := range cf.cancels {
			if j, ok := cf.runningJobs[seq]; ok && !j.huerfano {
				cancels = append(cancels, cancel)
			}
		}
	}
	f.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	return len(cancels)
}

// WaitIdle blocks until a chat has no running mission and an empty
// filita, or the timeout passes. Tests and graceful shutdown use it;
// the chat path itself never waits.
func (f *Filita) WaitIdle(chat string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		f.mu.Lock()
		cf := f.chats[chat]
		idle := cf == nil || (!cf.running() && len(cf.queue) == 0)
		f.mu.Unlock()
		if idle {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Pending reports queued count for a chat (tests/observability).
func (f *Filita) Pending(chat string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if cf := f.chats[chat]; cf != nil {
		return len(cf.queue)
	}
	return 0
}

// persistLocked snapshots text jobs, running first per chat: a
// restart re-queues the interrupted mission (at-least-once, declared
// in the resume notice) instead of losing it. Ephemeral jobs cannot
// persist.
// Caller holds f.mu. Best-effort: a write failure never blocks chat.
func (f *Filita) persistLocked() {
	if f.path == "" {
		return
	}
	var jobs []filitaJob
	for _, cf := range f.chats {
		for _, rj := range cf.runningJobs {
			if rj.Msg != "" && !rj.huerfano { // huérfano ya cerró declarado: no revive tras reinicio
				j := rj
				j.Running = true
				jobs = append(jobs, j)
			}
		}
		for _, j := range cf.queue {
			if j.Msg != "" {
				j.Running = false
				jobs = append(jobs, j)
			}
		}
	}
	if len(jobs) == 0 {
		_ = os.Remove(f.path)
		return
	}
	data, err := json.Marshal(jobs)
	if err == nil {
		_ = statefile.WriteAtomic(f.path, data)
	}
}

// resume reloads persisted text jobs after a restart and keeps
// resolving them in order, announcing the resumption per chat.
func (f *Filita) resume() {
	if f.path == "" {
		return
	}
	data, err := os.ReadFile(f.path)
	if err != nil || len(data) == 0 {
		return
	}
	var jobs []filitaJob
	if json.Unmarshal(data, &jobs) != nil || len(jobs) == 0 {
		return
	}
	_ = os.Remove(f.path)
	byChat := map[string][]filitaJob{}
	var order []string
	for _, j := range jobs {
		if j.Msg == "" || j.Chat == "" {
			continue
		}
		if _, seen := byChat[j.Chat]; !seen {
			order = append(order, j.Chat)
		}
		if j.Priority == "" {
			j.Priority = missionqueue.Normal
		}
		if j.Seq > f.seq {
			f.seq = j.Seq
		}
		j.queued = true
		byChat[j.Chat] = append(byChat[j.Chat], j)
	}
	for chat := range byChat {
		pending := byChat[chat]
		// La interrumpida en curso retoma primero; el resto conserva
		// prioridad y orden estable de llegada.
		sort.SliceStable(pending, func(i, j int) bool {
			if pending[i].Running != pending[j].Running {
				return pending[i].Running
			}
			if pending[i].Running {
				return false
			}
			if pending[i].Priority.Rank() != pending[j].Priority.Rank() {
				return pending[i].Priority.Rank() < pending[j].Priority.Rank()
			}
			return pending[i].Seq < pending[j].Seq
		})
		byChat[chat] = pending
	}
	for _, chat := range order {
		pending := byChat[chat]
		f.deliver(chat, Reply{Text: fmt.Sprintf("🐶 Retomo tu filita donde quedó antes del reinicio: %d petición(es), desplegando subagentes en paralelo, sin perder ninguna.", len(pending)), Route: "filita"})
		for _, j := range pending {
			j.queued = false
			f.enqueue(j, true)
		}
	}
}

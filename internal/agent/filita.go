package agent

import (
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
// one in order — without activating like crazy: one mission at a
// time per chat (the swarm still parallelises INSIDE a mission when
// the task itself has independent parts). What can be resolved at
// once without stopping the process — a quick deterministic local
// tool, 0 tokens — is resolved at once, in the moment, and the
// running mission keeps going untouched.
//
// Channels (Telegram, WhatsApp) submit and return immediately, so
// polling/webhooks never wait for a long mission and the next
// message is always read and acknowledged. Different chats run in
// parallel on cloned agents (shared stores guard themselves);
// the same chat is strictly FIFO so threads never cross.
//
// Text jobs persist (0600, atomic) when a path is configured: a
// restart resumes the filita instead of losing what was queued.
// Voice/document jobs are ephemeral closures and are not persisted;
// that limit is declared in the docs, never hidden.

const filitaMaxQueued = 200 // por chat (M-328: la avalancha del dueño no se devuelve); más que eso se dice en claro, no se traga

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

	run    func() (Reply, error) // efímero (voz/documento), no se persiste
	queued bool                  // llegó mientras había misión en curso
}

type chatFilita struct {
	agent      *Agent // clon por chat: estado propio, tiendas compartidas
	running    bool
	current    string
	currentJob filitaJob
	queue      []filitaJob
}

// Filita is the per-chat little queue. Safe for concurrent use.
type Filita struct {
	base    *Agent
	deliver FilitaDeliver
	path    string

	mu    sync.Mutex
	chats map[string]*chatFilita
	seq   int64

	// runText is injectable for tests (a mission that blocks).
	runText func(a *Agent, session, msg string, strong bool) (Reply, error)
}

// NewFilita wires the queue over an agent. persistPath may be ""
// (memory only). Any persisted text jobs resume immediately.
func NewFilita(a *Agent, persistPath string, deliver FilitaDeliver) *Filita {
	f := &Filita{base: a, deliver: deliver, path: persistPath, chats: map[string]*chatFilita{}}
	f.runText = func(cl *Agent, session, msg string, strong bool) (Reply, error) {
		return cl.AnswerInSession(session, msg, strong)
	}
	f.resume()
	return f
}

var (
	filitaStatusRe = regexp.MustCompile(`^(filita|cola|/filita|/cola|que estas haciendo|qué estás haciendo|en que vas|en qué vas|que tienes pendiente|qué tienes pendiente|como va la filita|cómo va la filita|muestrame la filita|muéstrame la filita)[?.! ]*$`)
	filitaCancelRe = regexp.MustCompile(`^(cancela|borra|limpia|olvida)( la| lo| el)? (filita|cola|pendientes?|en cola)[?.! ]*$`)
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
		cf = &chatFilita{agent: cl}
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
		// Acuse inmediato: descargar ~1 GB no puede parecer
		// silencio (fallo en vivo 2026-12-16). El resultado
		// final llega al terminar; «cómo va la descarga» da
		// el progreso en cualquier momento.
		f.deliver(chat, Reply{Text: "Descargando el modelo local recomendado para tu RAM y mi motor propio 🐶. Puede tardar según tu internet; te aviso al quedar probado y trabajando. Pregúntame «cómo va la descarga» cuando quieras.", Route: "tool"})
	}
	f.enqueue(filitaJob{Chat: chat, Session: session, Msg: msg, Label: filitaSummary(msg), Strong: strong, At: time.Now().Unix(), Priority: missionqueue.DetectPriority(msg)}, true)
}

// SubmitJob accepts an ephemeral job (voice note, document) with a
// human label. Same filita rules, never persisted.
func (f *Filita) SubmitJob(chat, label string, run func() (Reply, error)) {
	f.enqueue(filitaJob{Chat: chat, Label: label, run: run, At: time.Now().Unix(), Priority: missionqueue.DetectPriority(label)}, false)
}

func (f *Filita) enqueue(job filitaJob, text bool) {
	f.mu.Lock()
	if job.Priority == "" {
		job.Priority = missionqueue.Normal
	}
	f.seq++
	job.Seq = f.seq
	cf := f.chatLocked(job.Chat)
	if !cf.running {
		cf.running = true
		cf.current = job.Label
		cf.currentJob = job
		f.persistLocked() // la misión en curso también sobrevive al reinicio
		f.mu.Unlock()
		go f.work(job.Chat, job)
		return
	}
	current := cf.current
	// Anti-duplicado: la misma petición ya en curso o en filita
	// no se encola otra vez (una misión repetida no secuestra).
	if text && job.Msg != "" {
		if cf.currentJob.Msg == job.Msg {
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
		f.deliver(job.Chat, Reply{Text: fmt.Sprintf("🐶 Ando terminando esta misión: «%s». Tu filita ya tiene %d peticiones esperando, que es mi tope para no perder el hilo: esta última no la encolé. Cuando baje la fila me la repites y la hago; pregúntame «filita» para ver cómo va.", current, filitaMaxQueued), Route: "filita"})
		return
	}
	job.queued = true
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
	f.deliver(job.Chat, Reply{Text: fmt.Sprintf("🐶 Ando terminando esta misión: «%s». Una vez terminada sigo con lo que me pides: quedó en la filita en el puesto %d, no se pierde y no te bloqueo. Si me pides algo rápido y local te lo resuelvo de una sin parar el proceso; pregúntame «filita» para ver cómo va o dime «cancela la filita» para limpiar lo pendiente.%s", current, pos, prioNote), Route: "filita"})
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

// work runs one job, then drains the chat's filita FIFO, one at a
// time. A panic or error in a job never kills the queue.
func (f *Filita) work(chat string, job filitaJob) {
	for {
		if job.queued {
			f.deliver(chat, Reply{Text: fmt.Sprintf("🐶 Terminé lo anterior; ahora sigo con lo tuyo de la filita: «%s».", job.Label), Route: "filita"})
		}
		rep, err := f.runOne(chat, job)
		if err != nil {
			rep = Reply{Text: "No pude responder eso: " + err.Error(), Route: "error"}
		}
		if rep.Text != "" {
			f.deliver(chat, rep)
		}
		f.mu.Lock()
		cf := f.chatLocked(chat)
		if len(cf.queue) == 0 {
			cf.running = false
			cf.current = ""
			cf.currentJob = filitaJob{}
			f.persistLocked()
			f.mu.Unlock()
			return
		}
		job = cf.queue[0]
		cf.queue = cf.queue[1:]
		cf.current = job.Label
		cf.currentJob = job
		f.persistLocked()
		f.mu.Unlock()
	}
}

// filitaTimeout: ninguna misión es eterna. Plazo duro por misión
// (CHASE_FILITA_TIMEOUT_SECONDS, defecto 300 s): al vencer hay
// mensaje final declarado y la filita sigue con lo siguiente.
// Latido a los 60 s para que nunca parezca silencio.
func filitaTimeout() time.Duration {
	if v := os.Getenv("CHASE_FILITA_TIMEOUT_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 300 * time.Second
}

func (f *Filita) runOne(chat string, job filitaJob) (rep Reply, err error) {
	type result struct {
		rep Reply
		err error
	}
	done := make(chan result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- result{Reply{}, fmt.Errorf("fallo interno recuperado: %v", r)}
			}
		}()
		if job.run != nil {
			r, e := job.run()
			done <- result{r, e}
			return
		}
		f.mu.Lock()
		cl := f.chatLocked(chat).agent
		f.mu.Unlock()
		r, e := f.runText(cl, job.Session, job.Msg, job.Strong)
		done <- result{r, e}
	}()
	timeout := filitaTimeout()
	heartbeat := time.NewTimer(60 * time.Second)
	defer heartbeat.Stop()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		select {
		case res := <-done:
			if res.err == nil && strings.TrimSpace(res.rep.Text) == "" {
				// Final siempre: nunca silencio como resultado.
				res.rep = Reply{Text: "🐶 Terminé «" + job.Label + "» pero no salió respuesta útil; lo declaro en vez de dejarte esperando. Repítemelo y lo intento de otra forma.", Route: "filita-final"}
			}
			return res.rep, res.err
		case <-heartbeat.C:
			f.deliver(chat, Reply{Text: "🐶 Sigo en «" + job.Label + "» (latido: no estoy trabado en silencio). Tiene plazo de " + timeout.String() + " y mensaje final siempre; lo de tu filita sigue detrás en orden.", Route: "filita"})
		case <-deadline.C:
			// Desbloquear el chat: clon fresco para lo siguiente,
			// la goroutine vencida ya no manda sobre la filita.
			f.mu.Lock()
			if cf := f.chats[chat]; cf != nil {
				cf.agent = f.base.CloneForParallelChat()
				cf.agent.wireRouterInfo()
			}
			f.mu.Unlock()
			return Reply{Text: "🐶 «" + job.Label + "» venció su plazo de " + timeout.String() + " sin terminar, así que lo cierro declarado en vez de dejarlo eterno en la filita. Sigo con lo siguiente de tu fila; si quieres, repítemelo y lo ataco por partes.", Route: "filita-final"}, nil
		}
	}
}

// Status describes the chat's filita in plain language, 0 tokens.
func (f *Filita) Status(chat string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	cf := f.chats[chat]
	if cf == nil || (!cf.running && len(cf.queue) == 0) {
		return "🐶 Estoy libre, sin misión en curso y con la filita vacía. Pídeme lo que necesites."
	}
	var sb strings.Builder
	if cf.running {
		fmt.Fprintf(&sb, "🐶 Ando terminando esta misión: «%s».", cf.current)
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
	sb.WriteString("\nCada una la resuelvo al terminar la anterior; lo rápido y local te lo resuelvo de una sin parar el proceso.")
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

// WaitIdle blocks until a chat has no running mission and an empty
// filita, or the timeout passes. Tests and graceful shutdown use it;
// the chat path itself never waits.
func (f *Filita) WaitIdle(chat string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		f.mu.Lock()
		cf := f.chats[chat]
		idle := cf == nil || (!cf.running && len(cf.queue) == 0)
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
		if cf.running && cf.currentJob.Msg != "" {
			j := cf.currentJob
			j.Running = true
			jobs = append(jobs, j)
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
		f.mu.Lock()
		cf := f.chatLocked(chat)
		cf.running = true
		cf.current = pending[0].Label
		cf.currentJob = pending[0]
		cf.queue = append(cf.queue, pending[1:]...)
		f.persistLocked()
		f.mu.Unlock()
		f.deliver(chat, Reply{Text: fmt.Sprintf("🐶 Retomo tu filita donde quedó antes del reinicio: %d petición(es) en orden, sin perder ninguna. Sigo con: «%s».", len(pending), pending[0].Label), Route: "filita"})
		pending[0].queued = false // la retoma ya se anunció; no es un avance normal
		go f.work(chat, pending[0])
	}
}

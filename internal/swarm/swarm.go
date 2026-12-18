// Package swarm runs several independent jobs at the same time
// instead of one after another: parallel local tools, subagents
// with a role each, and a small swarm that fans work out and
// gathers it back. It is deliberately generic (no import of the
// agent) so tools, subagents and future workers share one engine.
//
// Design rules, same house rules as the rest of Chase:
//   - Bounded always: workers, jobs and per-job time have hard
//     caps, so a humble machine is never flooded. Goroutines are
//     cheap; model calls are not, and the caller decides how many
//     jobs may spend.
//   - Failure isolation: one job failing (or panicking) never
//     kills its siblings, and the failure is declared in the
//     result, never hidden.
//   - Order preserved: results come back in job order, not in
//     finish order, so the owner reads a stable report.
//   - Honest synthesis: Render concatenates what each worker
//     actually produced, with ok/fail counts and wall time. It
//     invents nothing and spends 0 tokens.
package swarm

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Role is one of the six work roles Lucas defined for complex
// pieces. A subagent carries exactly one role, so a swarm covers
// the problem from several sides instead of repeating itself.
type Role string

const (
	RoleResearch     Role = "investigación"
	RoleStrategy     Role = "estrategia"
	RoleExecution    Role = "ejecución"
	RoleOpposition   Role = "oposición"
	RoleOptimization Role = "optimización"
	RoleQuality      Role = "control de calidad"
)

// Roles is the canonical rotation: subagent i gets Roles[i%len].
var Roles = []Role{RoleResearch, RoleStrategy, RoleExecution, RoleOpposition, RoleOptimization, RoleQuality}

// RoleHint is the one-line instruction that makes a subagent work
// from its role. It rides the same model call; it never adds one.
func RoleHint(r Role) string {
	switch r {
	case RoleResearch:
		return "Trabaja como investigación: busca hechos y fuentes, separa hecho de supuesto."
	case RoleStrategy:
		return "Trabaja como estrategia: compara opciones con pros, contras y recomendación."
	case RoleExecution:
		return "Trabaja como ejecución: resuelve directo, paso a paso, con resultado concreto."
	case RoleOpposition:
		return "Trabaja como oposición: busca fallos, riesgos y supuestos erróneos, sin complacencia."
	case RoleOptimization:
		return "Trabaja como optimización: la forma más simple y barata que logra lo mismo."
	case RoleQuality:
		return "Trabaja como control de calidad: verifica cifras, completitud y coherencia."
	}
	return ""
}

// Job is one unit of parallel work. Run must respect ctx: the
// engine enforces the per-job timeout through it (cooperative
// cancellation, the only honest kind in Go).
type Job struct {
	ID    string
	Title string
	Role  Role
	Run   func(ctx context.Context) (string, error)
}

// Result is what one job actually produced.
type Result struct {
	Index    int
	ID       string
	Title    string
	Role     Role
	Output   string
	Err      error
	Duration time.Duration
}

// Output classes that are a failure even with Err == nil: the
// worker returned, but produced nothing the owner can use. The
// class is what lets Render name a concrete cause instead of
// printing a nil error.
const (
	outOK      = ""
	outEmpty   = "vacia"
	outNoModel = "sin-modelo"
	outEvasive = "evasiva"
)

// noModelPhrases: the subagent itself declares it has no model
// configured, so the subtask was never actually worked. Specific
// on purpose: a real deterministic result may mention working
// "sin modelo" in passing and must stay OK.
var noModelPhrases = []string{
	"no tengo modelo configurado",
	"no hay modelo configurado",
	"sin modelo configurado",
	"no hay modelo conectado",
	"no tengo un modelo configurado",
	"no model is configured",
	"no model configured",
}

// evasivePhrases: refusals/deflections returned instead of the
// subtask's result.
var evasivePhrases = []string{
	"no despliego otro enjambre",
	"objetivo esta vacio",
	"falta la entrada",
	"no tengo herramientas para",
	"no puedo completar esta subtarea",
	"no pude completar esta subtarea",
	"como modelo de lenguaje",
}

var accentFold = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
)

func foldLow(s string) string {
	return accentFold.Replace(strings.ToLower(strings.TrimSpace(s)))
}

func containsAny(s string, phrases []string) bool {
	for _, p := range phrases {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// classifyOutput names why an output is unusable, or outOK.
func classifyOutput(out string) string {
	low := foldLow(out)
	if low == "" {
		return outEmpty
	}
	if containsAny(low, noModelPhrases) {
		return outNoModel
	}
	if containsAny(low, evasivePhrases) {
		return outEvasive
	}
	return outOK
}

// OK reports whether the job produced a usable result: no error
// and an output that is neither empty, evasive nor a no-model
// declaration.
func (r Result) OK() bool {
	if r.Err != nil {
		return false
	}
	return classifyOutput(r.Output) == outOK
}

// FailureCause is the concrete, human cause of a failed result:
// plazo agotado, sin modelo, salida evasiva, salida vacía, or the
// worker's own error text. It is "" for an OK result and NEVER
// empty (nor "<nil>") for a failed one, even when Err is nil and
// only the output gives the failure away.
func (r Result) FailureCause() string {
	if r.OK() {
		return ""
	}
	// Plazo/cancelación primero: es la causa raíz aunque la
	// salida haya quedado vacía o a medias.
	if r.Err != nil && (errors.Is(r.Err, context.DeadlineExceeded) ||
		containsAny(foldLow(r.Err.Error()), []string{"deadline exceeded", "plazo agotado", "timeout", "tiempo agotado"})) {
		cause := "plazo agotado: la subtarea no terminó dentro del tiempo asignado"
		if r.Duration > 0 {
			cause += fmt.Sprintf(" (corrió %s)", roundDur(r.Duration))
		}
		return cause + "; pídela sola o parte la subtarea en pedazos más cortos"
	}
	if r.Err != nil && errors.Is(r.Err, context.Canceled) {
		return "cancelada antes de terminar: no produjo resultado"
	}
	switch classifyOutput(r.Output) {
	case outNoModel:
		return "sin modelo: el subagente no tiene modelo configurado y no resolvió la subtarea; conecta uno con `chase setup` (API o modelo local) o pídela sola para resolverla en local"
	case outEvasive:
		cause := "salida evasiva: el subagente devolvió una negativa o un desvío en vez del resultado de la subtarea"
		if msg := errText(r.Err); msg != "" {
			cause += " (" + msg + ")"
		}
		return cause
	case outEmpty:
		if msg := errText(r.Err); msg != "" {
			if containsAny(foldLow(msg), noModelPhrases) {
				return "sin modelo: " + msg
			}
			return msg
		}
		return "salida vacía: el trabajador terminó sin producir texto, así que no hay resultado que sintetizar; pídela sola o revisa que haya modelo configurado"
	}
	// Salida aprovechable pero con error: manda el error real.
	if msg := errText(r.Err); msg != "" {
		return msg
	}
	return "fallo sin detalle del trabajador y sin salida aprovechable; pídela sola para ver el error completo"
}

// errText is the error's own text, or "" when there is none worth
// printing. A nil error, an empty message or a literal "<nil>"
// must never reach the owner.
func errText(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.TrimSpace(err.Error())
	if msg == "" || msg == "<nil>" {
		return ""
	}
	return msg
}

// Options bounds the swarm. Zero values get safe defaults.
type Options struct {
	Workers int           // concurrent jobs; default 4, hard cap 32 (machine bound)
	Timeout time.Duration // per job; default 90s
	MaxJobs int           // jobs accepted; default 64, hard cap 256
	// Sequential runs jobs strictly one by one IN DECLARED ORDER
	// (job i finishes before i+1 starts), for subtasks with an
	// explicit dependency on an earlier result. Workers:1 alone
	// does not guarantee that order: goroutines race for the
	// single semaphore slot.
	Sequential bool
}

func (o Options) normalized() Options {
	if o.Workers <= 0 {
		o.Workers = 4
	}
	if o.Workers > 32 {
		o.Workers = 32
	}
	if o.Timeout <= 0 {
		o.Timeout = 90 * time.Second
	}
	if o.MaxJobs <= 0 {
		o.MaxJobs = 64
	}
	if o.MaxJobs > 256 {
		o.MaxJobs = 256
	}
	return o
}

// Run executes jobs concurrently with bounded workers and returns
// one Result per job, in job order. Jobs beyond MaxJobs are not
// run and come back with an explicit error, never silently dropped.
func Run(ctx context.Context, jobs []Job, opts Options) []Result {
	opts = opts.normalized()
	results := make([]Result, len(jobs))
	// runOne executes one accepted job and stamps its result. A
	// job that blows its plazo and returns nothing usable gets
	// the deadline as its error, so the cause is plazo, not a
	// mysterious empty output with a nil error.
	runOne := func(i int, job Job) {
		start := time.Now()
		jctx, cancel := context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
		out, err := runSafe(jctx, job)
		if err == nil && classifyOutput(out) != outOK && jctx.Err() != nil {
			err = jctx.Err()
		}
		results[i].Output = out
		results[i].Err = err
		results[i].Duration = time.Since(start)
	}
	accept := func(i int, job Job) bool {
		results[i] = Result{Index: i, ID: job.ID, Title: job.Title, Role: job.Role}
		if i >= opts.MaxJobs {
			results[i].Err = fmt.Errorf("fuera del tope de %d trabajos del enjambre; no se ejecutó", opts.MaxJobs)
			return false
		}
		if job.Run == nil {
			results[i].Err = fmt.Errorf("trabajo sin función que ejecutar")
			return false
		}
		return true
	}
	if opts.Sequential {
		// Declared order, one at a time, inline: job i+1 only
		// starts after i finished, so a dependent subtask can
		// read its predecessors' real results.
		for i, job := range jobs {
			if !accept(i, job) {
				continue
			}
			if ctx.Err() != nil {
				results[i].Err = ctx.Err()
				continue
			}
			runOne(i, job)
		}
		return results
	}
	sem := make(chan struct{}, opts.Workers)
	var wg sync.WaitGroup
	for i, job := range jobs {
		if !accept(i, job) {
			continue
		}
		wg.Add(1)
		go func(i int, job Job) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[i].Err = ctx.Err()
				return
			}
			runOne(i, job)
		}(i, job)
	}
	wg.Wait()
	return results
}

// runSafe isolates panics: a worker that panics reports its panic
// as an error and the swarm carries on.
func runSafe(ctx context.Context, job Job) (out string, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			out = ""
			err = fmt.Errorf("el trabajo se cayó y fue aislado: %v", rec)
		}
	}()
	return job.Run(ctx)
}

// Stats summarizes a finished swarm.
type Stats struct {
	Total, OK, Failed int
	Wall              time.Duration // slowest job: the parallel wall time
	Serial            time.Duration // sum: what one-by-one would have cost
}

// Summarize computes ok/fail counts and parallel-vs-serial time.
func Summarize(results []Result) Stats {
	s := Stats{Total: len(results)}
	for _, r := range results {
		if r.OK() {
			s.OK++
		} else {
			s.Failed++
		}
		s.Serial += r.Duration
		if r.Duration > s.Wall {
			s.Wall = r.Duration
		}
	}
	return s
}

var (
	numberedRe = regexp.MustCompile(`^\s*(?:\d+[.)]|[-*•])\s+`)
)

// SplitTasks splits an owner's list into subtasks: one per line,
// or separated by semicolons, with numbering/bullets stripped.
// Empty pieces drop out; the caller caps the count.
func SplitTasks(text string) []string {
	var raw []string
	for _, line := range strings.Split(text, "\n") {
		raw = append(raw, strings.Split(line, ";")...)
	}
	var out []string
	for _, piece := range raw {
		piece = numberedRe.ReplaceAllString(strings.TrimSpace(piece), "")
		piece = strings.TrimSpace(piece)
		if piece != "" {
			out = append(out, piece)
		}
	}
	return out
}

// Quorum is the swarm vote, same idea as the bacterial quorum
// sensing in internal/microbe: independent workers that agree are
// a decision, one worker shouting is noise. It returns the output
// with the most identical (normalized) votes among successful
// results, its votes, and how many successful results voted.
// Callers decide the threshold; Quorum itself never fakes agreement.
func Quorum(results []Result) (winner string, votes, voters int) {
	counts := map[string]int{}
	original := map[string]string{}
	for _, r := range results {
		if !r.OK() {
			continue
		}
		key := normalizeVote(r.Output)
		if key == "" {
			continue
		}
		voters++
		counts[key]++
		if _, seen := original[key]; !seen {
			original[key] = strings.TrimSpace(r.Output)
		}
		if counts[key] > votes {
			votes = counts[key]
			winner = original[key]
		}
	}
	return winner, votes, voters
}

func normalizeVote(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

// Render is the deterministic, 0-token synthesis: header with
// counts and parallel-vs-serial time, then each worker's real
// output in order, failures declared in place.
func Render(title string, results []Result) string {
	return RenderOrdered(title, results, false)
}

// RenderOrdered is Render for a sequential run: the header says
// serie/orden declarado instead of claiming parallelism that
// never happened. A failure always renders its concrete
// FailureCause (plazo, sin modelo, evasiva, salida vacía or the
// real error) — never a nil error — and keeps whatever output
// the worker did return visible under the cause.
func RenderOrdered(title string, results []Result, sequential bool) string {
	s := Summarize(results)
	var b strings.Builder
	if sequential {
		fmt.Fprintf(&b, "🐝 %s: %d trabajos en serie en el orden declarado (dependencias explícitas, nada en paralelo ciego), %d bien, %d con fallo. Tiempo total %s.\n",
			title, s.Total, s.OK, s.Failed, roundDur(s.Serial))
	} else {
		fmt.Fprintf(&b, "🐝 %s: %d trabajos en paralelo, %d bien, %d con fallo. Tiempo del enjambre %s (uno por uno habrían sido %s).\n",
			title, s.Total, s.OK, s.Failed, roundDur(s.Wall), roundDur(s.Serial))
	}
	for _, r := range results {
		head := r.Title
		if head == "" {
			head = r.ID
		}
		role := ""
		if r.Role != "" {
			role = " · " + string(r.Role)
		}
		fmt.Fprintf(&b, "\n— %d. %s%s\n", r.Index+1, head, role)
		if r.OK() {
			b.WriteString(strings.TrimSpace(r.Output))
			b.WriteString("\n")
		} else {
			fmt.Fprintf(&b, "⚠️ No salió: %s\n", r.FailureCause())
			if out := strings.TrimSpace(r.Output); out != "" {
				fmt.Fprintf(&b, "Salida recibida: %s\n", truncateRunes(out, 400))
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func roundDur(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1f s", d.Seconds())
}

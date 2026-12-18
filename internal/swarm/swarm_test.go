package swarm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func sleepJob(title string, d time.Duration, out string) Job {
	return Job{Title: title, Run: func(ctx context.Context) (string, error) {
		select {
		case <-time.After(d):
			return out, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}}
}

// The whole point: N jobs at once take ~the slowest job, not the sum.
func TestParallelBeatsSerial(t *testing.T) {
	jobs := make([]Job, 6)
	for i := range jobs {
		jobs[i] = sleepJob(fmt.Sprintf("tarea %d", i), 120*time.Millisecond, "ok")
	}
	start := time.Now()
	results := Run(context.Background(), jobs, Options{Workers: 6})
	wall := time.Since(start)
	if wall > 400*time.Millisecond {
		t.Fatalf("6x120ms en paralelo tardó %v; secuencial serían 720ms", wall)
	}
	s := Summarize(results)
	if s.OK != 6 || s.Failed != 0 {
		t.Fatalf("stats: %+v", s)
	}
	if s.Serial < 700*time.Millisecond {
		t.Fatalf("serial sum should be ~720ms, got %v", s.Serial)
	}
}

// Workers cap is real: never more than Workers running at once.
func TestWorkerCapRespected(t *testing.T) {
	var running, peak atomic.Int32
	jobs := make([]Job, 10)
	for i := range jobs {
		jobs[i] = Job{Run: func(ctx context.Context) (string, error) {
			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(30 * time.Millisecond)
			running.Add(-1)
			return "ok", nil
		}}
	}
	Run(context.Background(), jobs, Options{Workers: 3})
	if peak.Load() > 3 {
		t.Fatalf("peak concurrency %d > cap 3", peak.Load())
	}
	if peak.Load() < 2 {
		t.Fatalf("peak concurrency %d: not actually parallel", peak.Load())
	}
}

// Results keep job order even when later jobs finish first.
func TestOrderPreserved(t *testing.T) {
	jobs := []Job{
		sleepJob("lenta", 90*time.Millisecond, "primera"),
		sleepJob("rapida", 10*time.Millisecond, "segunda"),
		sleepJob("media", 40*time.Millisecond, "tercera"),
	}
	results := Run(context.Background(), jobs, Options{Workers: 3})
	want := []string{"primera", "segunda", "tercera"}
	for i, w := range want {
		if results[i].Output != w {
			t.Fatalf("result %d = %q, want %q", i, results[i].Output, w)
		}
	}
}

// One failure and one panic never kill siblings; both are declared.
func TestFailureAndPanicIsolated(t *testing.T) {
	jobs := []Job{
		{Title: "bien", Run: func(ctx context.Context) (string, error) { return "salió", nil }},
		{Title: "mal", Run: func(ctx context.Context) (string, error) { return "", errors.New("boom") }},
		{Title: "panic", Run: func(ctx context.Context) (string, error) { panic("kaboom") }},
		{Title: "bien2", Run: func(ctx context.Context) (string, error) { return "también salió", nil }},
	}
	results := Run(context.Background(), jobs, Options{Workers: 4})
	s := Summarize(results)
	if s.OK != 2 || s.Failed != 2 {
		t.Fatalf("stats: %+v", s)
	}
	rendered := Render("Prueba", results)
	for _, want := range []string{"salió", "también salió", "boom", "kaboom", "2 bien, 2 con fallo"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("render missing %q:\n%s", want, rendered)
		}
	}
}

// Per-job timeout fires through ctx and is reported, not hidden.
func TestTimeoutDeclared(t *testing.T) {
	jobs := []Job{sleepJob("eterna", 5*time.Second, "nunca")}
	results := Run(context.Background(), jobs, Options{Workers: 1, Timeout: 60 * time.Millisecond})
	if results[0].OK() {
		t.Fatal("job past timeout reported OK")
	}
}

// Jobs beyond MaxJobs are refused out loud, never silently dropped.
func TestMaxJobsRefusedOutLoud(t *testing.T) {
	jobs := make([]Job, 5)
	for i := range jobs {
		jobs[i] = sleepJob("x", time.Millisecond, "ok")
	}
	results := Run(context.Background(), jobs, Options{Workers: 5, MaxJobs: 3})
	if len(results) != 5 {
		t.Fatalf("want 5 results, got %d", len(results))
	}
	if results[3].OK() || results[4].OK() {
		t.Fatal("jobs beyond cap ran anyway")
	}
	if !strings.Contains(results[3].Err.Error(), "tope") {
		t.Fatalf("refusal not explained: %v", results[3].Err)
	}
}

func TestSplitTasks(t *testing.T) {
	got := SplitTasks("1. calcula 2+2; convierte 5 kg a libras\n- dime la fecha\n\n• resume esto")
	want := []string{"calcula 2+2", "convierte 5 kg a libras", "dime la fecha", "resume esto"}
	if len(got) != len(want) {
		t.Fatalf("got %q want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q want %q", got, want)
		}
	}
	if got := SplitTasks("  ; \n "); len(got) != 0 {
		t.Fatalf("empty list split into %q", got)
	}
}

func TestQuorum(t *testing.T) {
	results := []Result{
		{Output: "42"},
		{Output: " 42 "},
		{Output: "41"},
		{Err: errors.New("falló")},
	}
	winner, votes, voters := Quorum(results)
	if winner != "42" || votes != 2 || voters != 3 {
		t.Fatalf("quorum = %q %d/%d", winner, votes, voters)
	}
	winner, votes, voters = Quorum(nil)
	if winner != "" || votes != 0 || voters != 0 {
		t.Fatalf("empty quorum invented agreement: %q %d/%d", winner, votes, voters)
	}
}

func TestRolesRotateWithHints(t *testing.T) {
	if len(Roles) != 6 {
		t.Fatalf("want Lucas's 6 roles, got %d", len(Roles))
	}
	for _, r := range Roles {
		if RoleHint(r) == "" {
			t.Fatalf("role %s has no hint", r)
		}
	}
}

// A failed result with Err == nil (empty/evasive/no-model output)
// renders its concrete cause, never "<nil>".
func TestRenderNeverNilConcreteCause(t *testing.T) {
	results := []Result{
		{Index: 0, Title: "vacía", Output: "  ", Err: nil},
		{Index: 1, Title: "evasiva", Output: "Soy un subagente: no despliego otro enjambre adentro.", Err: nil},
		{Index: 2, Title: "sin modelo", Output: "Eso es una pregunta abierta y ahora mismo no tengo modelo configurado.", Err: nil},
		{Index: 3, Title: "plazo", Output: "", Err: context.DeadlineExceeded, Duration: 2 * time.Second},
		{Index: 4, Title: "error vacío", Output: "", Err: errors.New("<nil>")},
		{Index: 5, Title: "bien", Output: "cálculo local, sin modelo: 42", Err: nil},
	}
	wantCause := []string{"salida vacía", "salida evasiva", "sin modelo", "plazo agotado", "salida vacía", ""}
	for i, want := range wantCause {
		if got := results[i].FailureCause(); !strings.Contains(got, want) || (want == "" && got != "") {
			t.Fatalf("result %d cause = %q, want containing %q", i, got, want)
		}
	}
	if !results[5].OK() {
		t.Fatal("deterministic result mentioning 'sin modelo' in passing must stay OK")
	}
	rendered := Render("Prueba", results)
	if strings.Contains(rendered, "<nil>") {
		t.Fatalf("render leaked <nil>:\n%s", rendered)
	}
	for _, want := range []string{"salida vacía", "salida evasiva", "sin modelo", "plazo agotado", "Salida recibida:", "chase setup"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("render missing %q:\n%s", want, rendered)
		}
	}
}

// Sequential means declared order even when the first job is the
// slowest: job i+1 starts only after i finished (Workers:1 with
// racing goroutines would not guarantee this).
func TestSequentialDeclaredOrder(t *testing.T) {
	var done []int
	mk := func(i int, d time.Duration) Job {
		return Job{Title: fmt.Sprintf("paso %d", i), Run: func(ctx context.Context) (string, error) {
			if len(done) != i {
				return "", fmt.Errorf("paso %d arrancó con %d predecesores terminados", i, len(done))
			}
			time.Sleep(d)
			done = append(done, i)
			return fmt.Sprintf("hecho %d", i), nil
		}}
	}
	jobs := []Job{mk(0, 60*time.Millisecond), mk(1, time.Millisecond), mk(2, time.Millisecond)}
	results := Run(context.Background(), jobs, Options{Workers: 4, Sequential: true})
	for i, r := range results {
		if !r.OK() {
			t.Fatalf("result %d failed: %s", i, r.FailureCause())
		}
	}
	if len(done) != 3 || done[0] != 0 || done[1] != 1 || done[2] != 2 {
		t.Fatalf("execution order = %v, want [0 1 2]", done)
	}
	rendered := RenderOrdered("Prueba", results, true)
	if !strings.Contains(rendered, "en serie en el orden declarado") || strings.Contains(rendered, "trabajos en paralelo") {
		t.Fatalf("sequential render must not claim parallelism:\n%s", rendered)
	}
}

// A job that blows its plazo and returns ("", nil) is stamped
// with the deadline: cause is plazo, never empty-with-nil.
func TestDeadlineEmptyOutputCausePlazo(t *testing.T) {
	jobs := []Job{{Title: "eterna", Run: func(ctx context.Context) (string, error) {
		<-ctx.Done()
		return "", nil
	}}}
	results := Run(context.Background(), jobs, Options{Workers: 1, Timeout: 30 * time.Millisecond})
	if results[0].OK() || !strings.Contains(results[0].FailureCause(), "plazo agotado") {
		t.Fatalf("cause = %q err = %v", results[0].FailureCause(), results[0].Err)
	}
	if rendered := Render("Prueba", results); strings.Contains(rendered, "<nil>") {
		t.Fatalf("render leaked <nil>:\n%s", rendered)
	}
}

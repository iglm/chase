package agent

// Frente C: git local determinista con repo temporal real.
// Lectura por allowlist a 0 tokens, atadura de workspace,
// contrato de código plan primero sin ejecutar escritura (main
// intacta verificable por hash) y «no busques» desde memoria
// local o declaración honesta.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitLocalTestRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no instalado")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_CONFIG_NOSYSTEM=1", "HOME="+dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("symbolic-ref", "HEAD", "refs/heads/main")
	run("config", "user.email", "prueba@chase.local")
	run("config", "user.name", "Prueba Chase")
	run("config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(dir, "suma.go"),
		[]byte("package suma\n\nfunc Suma(a, b int) int { return a + b }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "suma.go")
	run("commit", "-q", "-m", "suma inicial")
	run("branch", "feature/existente")
	// Cambio sin commitear + archivo nuevo: el estado debe verlos.
	if err := os.WriteFile(filepath.Join(dir, "suma.go"),
		[]byte("package suma\n\nfunc Suma(a, b int) int { return a + b } // tocado\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nuevo.txt"), []byte("hola\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func gitLocalTestHash(t *testing.T, dir, ref string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", ref).Output()
	if err != nil {
		t.Fatalf("rev-parse %s: %v", ref, err)
	}
	return strings.TrimSpace(string(out))
}

func gitLocalTestAgent(t *testing.T) *Agent {
	t.Helper()
	a, err := New(t.TempDir(), filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	a.Client = nil // sin modelo: la lectura git igual funciona
	return a
}

func TestGitLocalEstadoLecturaReal(t *testing.T) {
	repo := gitLocalTestRepo(t)
	t.Setenv("CHASE_GIT_WORKSPACE", repo)
	t.Setenv("CHASE_REPO_ROOT", "")
	mainBefore := gitLocalTestHash(t, repo, "refs/heads/main")

	a := gitLocalTestAgent(t)
	rep, ok := a.gitLocalAnswer("¿cuál es el estado del repo? muéstrame git status, las ramas y el diff")
	if !ok || rep.Route != "git-local" || rep.Input+rep.Output != 0 {
		t.Fatalf("estado no tomó la ruta git-local a 0 tokens: ok=%v rep=%+v", ok, rep)
	}
	for _, want := range []string{"Rama actual: main", "feature/existente",
		"suma.go", "nuevo.txt", "suma inicial", "intacta"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("estado sin %q:\n%s", want, rep.Text)
		}
	}
	if after := gitLocalTestHash(t, repo, "refs/heads/main"); after != mainBefore {
		t.Fatalf("main se movió leyendo: %s -> %s", mainBefore, after)
	}
	if head := gitLocalTestHash(t, repo, "HEAD"); head != mainBefore {
		t.Fatalf("HEAD se movió leyendo: %s", head)
	}
}

func TestGitLocalContratoPlanPrimeroSinEscritura(t *testing.T) {
	repo := gitLocalTestRepo(t)
	t.Setenv("CHASE_GIT_WORKSPACE", repo)
	t.Setenv("CHASE_REPO_ROOT", "")
	mainBefore := gitLocalTestHash(t, repo, "refs/heads/main")

	a := gitLocalTestAgent(t)
	// Cableado completo: entra por Answer (tras integridad y
	// permisos, antes de web/enjambre) sin modelo configurado.
	rep, err := a.Answer("En el repo crea la rama fix/suma-segura, implementa la función SumaSegura con su prueba, corre go test, muéstrame el diff, no toques main y dame el plan primero", false)
	if err != nil || rep.Route != "git-local" || rep.Input+rep.Output != 0 {
		t.Fatalf("contrato no tomó git-local: err=%v rep=%+v", err, rep)
	}
	for _, want := range []string{"Plan primero", "fix/suma-segura", "SumaSegura",
		"go test", "diff", "aprobación", "crear la rama", "commitear",
		"no ejecuté ninguna escritura", "Estado real del repo"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("contrato sin %q:\n%s", want, rep.Text)
		}
	}
	// Nada se ejecutó: la rama no existe, main intacta, HEAD igual.
	if err := exec.Command("git", "-C", repo, "rev-parse", "--verify", "--quiet",
		"refs/heads/fix/suma-segura").Run(); err == nil {
		t.Fatal("la rama fix/suma-segura se creó sin aprobación")
	}
	if after := gitLocalTestHash(t, repo, "refs/heads/main"); after != mainBefore {
		t.Fatalf("main no quedó intacta: %s -> %s", mainBefore, after)
	}
	if _, err := os.Stat(filepath.Join(repo, "suma_segura.go")); !os.IsNotExist(err) {
		t.Fatal("se escribió código sin aprobación")
	}
}

func TestGitLocalAtaduraWorkspace(t *testing.T) {
	repo := gitLocalTestRepo(t)
	otro := gitLocalTestRepo(t)
	a := gitLocalTestAgent(t)

	// Con workspace dado, una ruta de fuera se rechaza sin leerla.
	t.Setenv("CHASE_GIT_WORKSPACE", repo)
	t.Setenv("CHASE_REPO_ROOT", "")
	rep, ok := a.gitLocalAnswer("estado del repo en " + otro)
	if !ok || !strings.Contains(rep.Text, "fuera del workspace dado") ||
		strings.Contains(rep.Text, "Estado real del repo") {
		t.Fatalf("ruta fuera del workspace no rechazada: ok=%v\n%s", ok, rep.Text)
	}

	// Sin workspace dado, una subcarpeta cuya raíz queda fuera de
	// la ruta dada tampoco se lee: se nombra la raíz real.
	t.Setenv("CHASE_GIT_WORKSPACE", "")
	rep, ok = a.gitLocalAnswer("estado del repo en " + filepath.Join(repo, "sub"))
	if !ok || !strings.Contains(rep.Text, "queda fuera del workspace dado") ||
		!strings.Contains(rep.Text, repo) {
		t.Fatalf("subcarpeta sin atadura no declarada: ok=%v\n%s", ok, rep.Text)
	}

	// La raíz dada en el mensaje sí se lee.
	rep, ok = a.gitLocalAnswer("estado del repo en " + repo)
	if !ok || !strings.Contains(rep.Text, "Estado real del repo") {
		t.Fatalf("raíz dada no leída: ok=%v\n%s", ok, rep.Text)
	}

	// Sin workspace dado, el cwd dentro del repo lee su raíz.
	old := gitLocalCwd
	gitLocalCwd = func() (string, error) { return filepath.Join(repo, "sub"), nil }
	defer func() { gitLocalCwd = old }()
	rep, ok = a.gitLocalAnswer("¿en qué rama estoy? estado del repo")
	if !ok || !strings.Contains(rep.Text, "Rama actual: main") ||
		!strings.Contains(rep.Text, "el directorio actual") {
		t.Fatalf("cwd en repo no leído: ok=%v\n%s", ok, rep.Text)
	}
}

func TestGitLocalAllowlistYSinRepo(t *testing.T) {
	repo := gitLocalTestRepo(t)
	for _, args := range [][]string{
		{"push"}, {"commit", "-m", "x"}, {"checkout", "-b", "fix/x"},
		{"branch", "-D", "main"}, {"branch", "fix/x"}, {"add", "."},
		{"-c", "core.pager=evil", "status"}, {"status", "--porcelain"},
		{"log", "--oneline", "-n", "5"}, {"diff"},
		{"rev-parse", "--verify", "--quiet", "refs/heads/main"},
		{"rev-parse", "--verify", "--quiet", "refs/heads/../main^{commit}"},
	} {
		if _, err := gitLocalRun(repo, args...); err == nil {
			t.Errorf("allowlist dejó pasar git %v", args)
		}
	}
	if out, err := gitLocalRun(repo, "status", "--porcelain=v1", "--branch"); err != nil ||
		!strings.Contains(out, "suma.go") {
		t.Fatalf("status de la allowlist falló: %v %q", err, out)
	}

	// Workspace dado que no es repo: declaración honesta, 0 tokens.
	t.Setenv("CHASE_GIT_WORKSPACE", t.TempDir())
	t.Setenv("CHASE_REPO_ROOT", "")
	a := gitLocalTestAgent(t)
	rep, ok := a.gitLocalAnswer("estado del repo")
	if !ok || rep.Route != "git-local" || !strings.Contains(rep.Text, "no es un repo git") ||
		!strings.Contains(rep.Text, "No te invento un estado") {
		t.Fatalf("sin repo no declaró honesto: ok=%v\n%s", ok, rep.Text)
	}

	// Escritura pedida de frente: nombrada, no ejecutada.
	t.Setenv("CHASE_GIT_WORKSPACE", repo)
	mainBefore := gitLocalTestHash(t, repo, "refs/heads/main")
	rep, ok = a.gitLocalAnswer("haz git commit de todo y git push")
	if !ok || !strings.Contains(rep.Text, "no la ejecuté") {
		t.Fatalf("escritura git no frenada: ok=%v\n%s", ok, rep.Text)
	}
	if after := gitLocalTestHash(t, repo, "refs/heads/main"); after != mainBefore {
		t.Fatal("main se movió con la escritura frenada")
	}
}

func TestGitLocalNoSecuestra(t *testing.T) {
	a := gitLocalTestAgent(t)
	for _, msg := range []string{
		"¿cómo podo las ramas del café en el lote?",
		"¿qué es git?",
		"¿qué es un commit?",
		"cuéntame de la rama de la finca",
	} {
		if rep, ok := a.gitLocalAnswer(msg); ok {
			t.Errorf("gitLocalAnswer secuestró %q: %s", msg, rep.Text)
		}
	}
}

func TestNoBusquesMemoriaLocal(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "MEMORY.md"),
		[]byte("Mi talla de camisa es M y la de botas es 41.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(dir, filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	a.Client = nil // sin modelo ni web: memoria local o declaración

	rep, err := a.Answer("no busques, respóndeme de memoria: ¿cuál es mi talla de camisa?", false)
	if err != nil || rep.Route != "memory" || rep.Input+rep.Output != 0 ||
		!strings.Contains(rep.Text, "Sin buscar en la web") ||
		!strings.Contains(rep.Text, "talla de camisa es M") ||
		!strings.Contains(rep.Text, "procedencia:") {
		t.Fatalf("con dato no respondió de memoria local: err=%v rep=%+v", err, rep)
	}

	rep, err = a.Answer("no busques: ¿cuál es el código del lote Zorzal Azul?", false)
	if err != nil || rep.Route != "memory" || rep.Input+rep.Output != 0 ||
		!strings.Contains(rep.Text, "no lo tengo en mi memoria local") ||
		!strings.Contains(rep.Text, "no te lo invento") {
		t.Fatalf("sin dato no declaró sin buscar: err=%v rep=%+v", err, rep)
	}
}

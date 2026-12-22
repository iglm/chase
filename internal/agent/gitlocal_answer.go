package agent

// Git local determinista (frente C): estado real del repo a 0
// tokens, sin modelo y sin red. Solo lectura por allowlist exacta
// (status/log/diff/branch lista/rev-parse); ninguna escritura git
// corre por esta ruta, ni con «confirma:»: crear rama, escribir
// código y commit quedan nombrados como pasos que requieren la
// aprobación del dueño, y el contrato de código («rama fix/x,
// función con prueba, go test, diff, no tocar main, plan
// primero») se responde plan primero + estado real verificado.
//
// Atadura de workspace: el repo se lee en el workspace dado
// (ruta en el mensaje o CHASE_GIT_WORKSPACE; CHASE_REPO_ROOT como
// respaldo ya existente en la casa) o, sin workspace dado, en el
// directorio actual si es un repo. La ruta se valida (existe, es
// directorio, symlinks resueltos) y la raíz del repo nunca puede
// quedar fuera del workspace dado: si la ruta dada es una
// subcarpeta cuya raíz queda fuera, se declara y no se lee nada
// de fuera. Todo git corre con -C en esa raíz, sin shell, con
// entorno saneado (sin claves/tokens ni GIT_CONFIG* heredados),
// GIT_OPTIONAL_LOCKS=0 para no tocar ni el índice, timeout y
// salida capada. Sin git instalado o sin repo, se declara
// honesto en vez de inventar un estado.
//
// «No busques» + pregunta: se responde solo desde la memoria
// local existente (Store.Search + notas, la misma búsqueda de
// memoriaNoSeAnswer) citando procedencia, o se declara que no
// está sin buscar fuera ni inventar. Antes esto solo era una
// guarda que apartaba la web (noBuscarRe en busqueda_viva.go) y
// la pregunta caía al modelo; ahora la ruta de memoria simple
// vive aquí.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	gitLocalTimeout   = 10 * time.Second
	gitLocalMaxOutput = 64 << 10 // bytes por comando; la respuesta capa más
	gitLocalMaxRunes  = 1600     // por sección mostrada
)

// gitLocalCwd es la costura para tests: el directorio actual real
// en producción.
var gitLocalCwd = os.Getwd

var (
	// Lectura git inequívoca. «ramas» a secas no dispara: en la
	// finca las ramas son del café; hace falta contexto repo/git.
	gitLocalReadRe = regexp.MustCompile(`\b(git (status|log|diff|branch)|estado del (repo|repositorio)|como esta el (repo|repositorio)|que cambios (hay|tiene) (en )?(el )?(repo|repositorio|git)|muestrame el diff|ver el diff|diff del (repo|repositorio)|ultimos commits|historial de commits|lista(r)? (las )?ramas( del (repo|repositorio|git))?|que ramas (hay|tiene)( en)?( el)?( repo| repositorio)?|ramas del (repo|repositorio)|en que rama (estoy|esta|va)|rama actual|status del (repo|repositorio)|git status|estado de git)\b`)
	// Escritura git pedida de frente: se nombra y no se ejecuta.
	gitLocalWriteRe = regexp.MustCompile(`\bgit (push|pull|commit|checkout|switch|merge|rebase|reset|add|stash|cherry-pick|tag|init|clone|fetch|restore|rm|mv)\b|\bgit branch -[dd]\b|\bhaz (el )?commit\b|\bsube los cambios\b`)
	gitLocalRamaRe  = regexp.MustCompile(`(?i)\b(?:rama|branch)\s+([A-Za-z0-9][A-Za-z0-9._/-]*)`)
	gitLocalFixRe   = regexp.MustCompile(`(?i)\b((?:fix|feat|feature|hotfix|chore)/[A-Za-z0-9][A-Za-z0-9._-]*)`)
	gitLocalFuncRe  = regexp.MustCompile(`(?i)\bfunci[oó]n\s+([A-Za-z_][A-Za-z0-9_]*)`)
	gitLocalPathRe  = regexp.MustCompile(`(?:^|[\s(«"'])((?:~)?/[^\s,;«»"']+)`)
	gitLocalRelRe   = regexp.MustCompile(`(?i)\b(?:workspace|repo|repositorio|carpeta|directorio)\s*(?::|en)?\s+([A-Za-z0-9._-]+(?:/[A-Za-z0-9._-]+)+)`)
	gitLocalRefRe   = regexp.MustCompile(`^(HEAD|refs/heads/[A-Za-z0-9][A-Za-z0-9._/-]*)\^\{commit\}$`)
	// Contexto agrícola sin git/repo: no secuestrar la poda.
	gitLocalAgroRe = regexp.MustCompile(`\b(cafe|planta|arbol|poda|podar|cultivo|finca|lote)\b`)
)

// gitLocalAllow valida argv contra la allowlist de lectura exacta.
// No hay forma de colar flags: cada forma permitida es literal,
// salvo el ref de rev-parse, validado por regex estricta.
func gitLocalAllow(args []string) bool {
	joined := strings.Join(args, " ")
	switch joined {
	case "rev-parse --show-toplevel",
		"rev-parse --abbrev-ref HEAD",
		"status --porcelain=v1 --branch",
		"branch --list --format=%(refname:short)",
		"log --oneline -n 5 --decorate=short",
		"diff --stat --no-ext-diff --no-textconv",
		"diff --name-status --no-ext-diff --no-textconv",
		"diff --cached --stat --no-ext-diff --no-textconv":
		return true
	}
	if len(args) == 4 && args[0] == "rev-parse" && args[1] == "--verify" &&
		args[2] == "--quiet" && gitLocalRefRe.MatchString(args[3]) &&
		!strings.Contains(args[3], "..") {
		return true
	}
	return false
}

// gitLocalRun ejecuta UN comando git de la allowlist en dir, sin
// shell y con entorno saneado. Nunca escribe: GIT_OPTIONAL_LOCKS=0
// impide que status refresque el índice, y core.fsmonitor=false
// impide que la config del repo lance un programa al leer.
func gitLocalRun(ctx context.Context, dir string, args ...string) (string, error) {
	if !gitLocalAllow(args) {
		return "", fmt.Errorf("git %s fuera de la allowlist de lectura (status/log/diff/branch lista/rev-parse)", strings.Join(args, " "))
	}
	ctx, cancel := context.WithTimeout(ctx, gitLocalTimeout)
	defer cancel()
	full := append([]string{"-C", dir, "-c", "core.fsmonitor=false"}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = gitLocalEnv()
	var out, errb bytes.Buffer
	cmd.Stdout = &cappedWriter{buf: &out, max: gitLocalMaxOutput}
	cmd.Stderr = &cappedWriter{buf: &errb, max: 4096}
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return strings.TrimSpace(out.String()), fmt.Errorf("%s", msg)
	}
	return strings.TrimSpace(out.String()), nil
}

type cappedWriter struct {
	buf *bytes.Buffer
	max int
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	if room := w.max - w.buf.Len(); room > 0 {
		if len(p) > room {
			w.buf.Write(p[:room])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil // se descarta el exceso sin romper el proceso
}

// gitLocalEnv: el hijo nunca hereda claves/tokens ni config git
// por entorno (GIT_CONFIG_COUNT/KEY/VALUE puede inyectar alias o
// pagers que ejecutan código).
func gitLocalEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		ku := strings.ToUpper(k)
		if strings.Contains(ku, "KEY") || strings.Contains(ku, "TOKEN") ||
			strings.Contains(ku, "SECRET") || strings.Contains(ku, "PASSWORD") ||
			strings.Contains(ku, "CREDENTIAL") || strings.Contains(ku, "AUTH") ||
			strings.HasPrefix(ku, "GIT_CONFIG") || ku == "GIT_EXTERNAL_DIFF" ||
			ku == "GIT_PAGER" || ku == "PAGER" || ku == "GIT_DIR" ||
			ku == "GIT_WORK_TREE" || ku == "GIT_INDEX_FILE" {
			continue
		}
		env = append(env, kv)
	}
	return append(env,
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
	)
}

// gitLocalWorkspace resuelve y valida dónde leer. Devuelve la raíz
// del repo y de dónde salió el workspace, o un error honesto.
func gitLocalWorkspace(ctx context.Context, msg string) (root, source string, err error) {
	if _, lerr := exec.LookPath("git"); lerr != nil {
		return "", "", fmt.Errorf("git no está instalado en este equipo, así que no puedo leer el repo local")
	}
	envWS, envName := os.Getenv("CHASE_GIT_WORKSPACE"), "CHASE_GIT_WORKSPACE"
	if envWS == "" {
		envWS, envName = os.Getenv("CHASE_REPO_ROOT"), "CHASE_REPO_ROOT"
	}
	msgPath := gitLocalPathFromMsg(msg)

	var candidate, bound string
	switch {
	case msgPath != "":
		candidate, source = msgPath, "la ruta que diste en el mensaje"
		bound = candidate
		if envWS != "" {
			bound = envWS // con workspace dado, la ruta del mensaje vive dentro
		}
	case envWS != "":
		candidate, bound, source = envWS, envWS, "el workspace dado ("+envName+")"
	default:
		cwd, cerr := gitLocalCwd()
		if cerr != nil {
			return "", "", fmt.Errorf("no pude saber el directorio actual: %v", cerr)
		}
		candidate, source = cwd, "el directorio actual"
		// Sin workspace dado, la atadura es el propio repo del cwd:
		// bound se fija a su raíz tras descubrirla.
		bound = ""
	}

	candAbs, err := gitLocalValidDir(candidate)
	if err != nil {
		return "", "", fmt.Errorf("%s no sirve como workspace: %v", source, err)
	}
	var boundAbs string
	if bound != "" {
		if boundAbs, err = gitLocalValidDir(bound); err != nil {
			return "", "", fmt.Errorf("el workspace dado no sirve: %v", err)
		}
		if !gitLocalInside(candAbs, boundAbs) {
			return "", "", fmt.Errorf("la ruta %s queda fuera del workspace dado %s; no salgo de ahí. Da una ruta dentro del workspace o cambia CHASE_GIT_WORKSPACE", candAbs, boundAbs)
		}
	}
	top, terr := gitLocalRun(ctx, candAbs, "rev-parse", "--show-toplevel")
	if terr != nil || top == "" {
		return "", "", fmt.Errorf("%s (%s) no es un repo git (o git no pudo leerlo: %v). Dame la raíz del repo en el mensaje o fija CHASE_GIT_WORKSPACE", source, candAbs, terr)
	}
	topAbs, err := gitLocalValidDir(top)
	if err != nil {
		return "", "", fmt.Errorf("la raíz del repo no se pudo validar: %v", err)
	}
	if boundAbs != "" && !gitLocalInside(topAbs, boundAbs) {
		return "", "", fmt.Errorf("la raíz de ese repo es %s y queda fuera del workspace dado %s; no leo fuera de la atadura. Da esa raíz como workspace si quieres que la lea", topAbs, boundAbs)
	}
	return topAbs, source, nil
}

func gitLocalValidDir(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), `"'«»`)
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", fmt.Errorf("no pude resolver ~")
		}
		if p == "~" {
			p = home
		} else {
			p = filepath.Join(home, p[2:])
		}
	}
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("%s no existe", abs)
	}
	st, err := os.Stat(real)
	if err != nil || !st.IsDir() {
		return "", fmt.Errorf("%s no es un directorio", real)
	}
	return real, nil
}

func gitLocalInside(p, root string) bool {
	return p == root || strings.HasPrefix(p, root+string(filepath.Separator))
}

// gitLocalPathFromMsg extrae una ruta de workspace del mensaje:
// absoluta o ~/… tal cual; relativa solo si existe como directorio
// (para no confundir «repo en github.com/x» con una ruta local).
func gitLocalPathFromMsg(msg string) string {
	if m := gitLocalPathRe.FindStringSubmatch(msg); m != nil {
		p := strings.TrimRight(m[1], ").!?")
		if !strings.Contains(p, "://") && len(p) > 1 {
			return p
		}
	}
	if m := gitLocalRelRe.FindStringSubmatch(msg); m != nil {
		if cwd, err := gitLocalCwd(); err == nil {
			if st, err := os.Stat(filepath.Join(cwd, m[1])); err == nil && st.IsDir() {
				return filepath.Join(cwd, m[1])
			}
		}
	}
	return ""
}

type gitLocalState struct {
	Root, Source, Branch, Head, MainName, MainHash string
	Changes, Branches, Log                         []string
	DiffStat, DiffCachedStat                       string
}

func gitLocalCollect(ctx context.Context, root, source string) gitLocalState {
	st := gitLocalState{Root: root, Source: source}
	st.Branch, _ = gitLocalRun(ctx, root, "rev-parse", "--abbrev-ref", "HEAD")
	st.Head, _ = gitLocalRun(ctx, root, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	for _, name := range []string{"main", "master"} {
		if h, err := gitLocalRun(ctx, root, "rev-parse", "--verify", "--quiet", "refs/heads/"+name+"^{commit}"); err == nil && h != "" {
			st.MainName, st.MainHash = name, h
			break
		}
	}
	if status, err := gitLocalRun(ctx, root, "status", "--porcelain=v1", "--branch"); err == nil {
		for _, line := range strings.Split(status, "\n") {
			if line == "" || strings.HasPrefix(line, "##") {
				continue
			}
			st.Changes = append(st.Changes, line)
		}
	}
	if branches, err := gitLocalRun(ctx, root, "branch", "--list", "--format=%(refname:short)"); err == nil && branches != "" {
		st.Branches = strings.Split(branches, "\n")
	}
	if st.Head != "" {
		if log, err := gitLocalRun(ctx, root, "log", "--oneline", "-n", "5", "--decorate=short"); err == nil && log != "" {
			st.Log = strings.Split(log, "\n")
		}
	}
	st.DiffStat, _ = gitLocalRun(ctx, root, "diff", "--stat", "--no-ext-diff", "--no-textconv")
	st.DiffCachedStat, _ = gitLocalRun(ctx, root, "diff", "--cached", "--stat", "--no-ext-diff", "--no-textconv")
	return st
}

func gitLocalShortHash(h string) string {
	if len(h) > 10 {
		return h[:10]
	}
	return h
}

func gitLocalCap(s string) string {
	r := []rune(s)
	if len(r) <= gitLocalMaxRunes {
		return s
	}
	return string(r[:gitLocalMaxRunes]) + "\n… (recortado)"
}

// gitLocalEstadoText: el estado real, tal como lo devolvió git.
func gitLocalEstadoText(st gitLocalState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Estado real del repo (lectura git local, 0 tokens, sin modelo ni red) 🐶\n")
	fmt.Fprintf(&b, "• Raíz: %s (desde %s)\n", st.Root, st.Source)
	branch := st.Branch
	if branch == "" || branch == "HEAD" {
		branch = "HEAD desprendido (sin rama)"
	}
	fmt.Fprintf(&b, "• Rama actual: %s", branch)
	if st.Head != "" {
		fmt.Fprintf(&b, " en %s", gitLocalShortHash(st.Head))
	} else {
		b.WriteString(" (repo sin commits todavía)")
	}
	b.WriteString("\n")
	if st.MainName != "" {
		fmt.Fprintf(&b, "• %s: %s (intacta: esta ruta solo lee)\n", st.MainName, gitLocalShortHash(st.MainHash))
	} else {
		b.WriteString("• Sin rama main ni master todavía.\n")
	}
	if len(st.Changes) == 0 {
		b.WriteString("• Árbol de trabajo limpio: sin cambios.\n")
	} else {
		fmt.Fprintf(&b, "• Cambios sin commitear (%d):\n", len(st.Changes))
		for i, c := range st.Changes {
			if i >= 20 {
				fmt.Fprintf(&b, "  … y %d más\n", len(st.Changes)-20)
				break
			}
			fmt.Fprintf(&b, "  %s\n", c)
		}
	}
	if len(st.Branches) > 0 {
		fmt.Fprintf(&b, "• Ramas locales: %s\n", strings.Join(st.Branches, ", "))
	}
	if len(st.Log) > 0 {
		b.WriteString("• Últimos commits:\n")
		for _, l := range st.Log {
			fmt.Fprintf(&b, "  %s\n", l)
		}
	}
	if st.DiffStat != "" {
		fmt.Fprintf(&b, "• Diff sin stagear (stat):\n%s\n", gitLocalCap(st.DiffStat))
	}
	if st.DiffCachedStat != "" {
		fmt.Fprintf(&b, "• Diff stageado (stat):\n%s\n", gitLocalCap(st.DiffCachedStat))
	}
	return strings.TrimSpace(b.String())
}

// gitLocalAnswer es la entrada cableada en answerInner tras
// integridad y la compuerta de permisos, antes de la web y del
// enjambre: git local y «no busques» son locales por definición y
// ninguna ruta posterior debe secuestrarlos ni buscar fuera.
func (a *Agent) gitLocalAnswer(msg string) (Reply, bool) {
	n := normLow(msg)
	if rep, ok := a.gitLocalGitAnswer(msg, n); ok {
		return rep, true
	}
	return a.noBusquesMemoriaAnswer(msg, n)
}

func (a *Agent) gitLocalGitAnswer(msg, n string) (Reply, bool) {
	branchName := ""
	if m := gitLocalRamaRe.FindStringSubmatch(msg); m != nil {
		branchName = strings.TrimRight(m[1], "./-")
	}
	if branchName == "" {
		if m := gitLocalFixRe.FindStringSubmatch(msg); m != nil {
			branchName = strings.TrimRight(m[1], "./-")
		}
	}
	if branchName != "" && (strings.Contains(branchName, "..") ||
		strings.Contains(branchName, "//") || strings.HasSuffix(branchName, ".lock")) {
		branchName = "" // nombre inválido: no es contrato, no se inventa
	}
	funcName := ""
	if m := gitLocalFuncRe.FindStringSubmatch(msg); m != nil {
		funcName = m[1]
	}
	planPrimero := strings.Contains(n, "plan primero") || strings.Contains(n, "primero el plan") ||
		strings.Contains(n, "plan antes")
	noTocarMain := strings.Contains(n, "no tocar main") || strings.Contains(n, "no toques main") ||
		strings.Contains(n, "sin tocar main") || strings.Contains(n, "main intacta")
	conPrueba := strings.Contains(n, "con su prueba") || strings.Contains(n, "con prueba") ||
		strings.Contains(n, "go test") || strings.Contains(n, "con test")
	codigo := funcName != "" || strings.Contains(n, "funcion") || strings.Contains(n, "implementa") ||
		strings.Contains(n, "codigo")
	repoCtx := strings.Contains(n, "repo") || strings.Contains(n, "git") || branchName != "" ||
		strings.Contains(n, "commit") || strings.Contains(n, "diff")

	contract := repoCtx && ((branchName != "" && (codigo || conPrueba || planPrimero || noTocarMain ||
		strings.Contains(n, "crea") || strings.Contains(n, "commit"))) ||
		(planPrimero && (codigo || branchName != "" || strings.Contains(n, "rama"))) ||
		(noTocarMain && (codigo || branchName != "")) ||
		(funcName != "" && conPrueba && strings.Contains(n, "diff")))
	read := gitLocalReadRe.MatchString(n)
	write := gitLocalWriteRe.MatchString(n)
	if !contract && !read && !write {
		return Reply{}, false
	}
	// «¿cómo podo las ramas del café?» no es git aunque diga ramas.
	if gitLocalAgroRe.MatchString(n) && !strings.Contains(n, "git") &&
		!strings.Contains(n, "repo") && branchName == "" {
		return Reply{}, false
	}
	// Pregunta definicional («¿qué es git status?»): que la
	// responda su ruta; aquí solo se lee el repo de verdad.
	if definicionalRe.MatchString(n) && !contract {
		return Reply{}, false
	}

	root, source, err := gitLocalWorkspace(a.ctxTurno(), msg)
	if err != nil {
		return Reply{Text: "🐶 No leí ningún repo: " + err.Error() + ". No te invento un estado.", Route: "git-local"}, true
	}
	st := gitLocalCollect(a.ctxTurno(), root, source)

	if write && !contract {
		return Reply{Text: "Eso es escritura git y no la ejecuté 🐶: mi ruta git local es solo lectura " +
			"(status/log/diff/ramas) a 0 tokens, y crear rama, escribir, commitear o pushear requiere tu " +
			"aprobación explícita paso a paso. No toqué nada.\n\n" + gitLocalEstadoText(st), Route: "git-local"}, true
	}
	if !contract {
		return Reply{Text: gitLocalEstadoText(st), Route: "git-local"}, true
	}

	// Contrato de código: plan primero, estado real, aprobación
	// nombrada y cero escritura ejecutada.
	target := branchName
	if target == "" {
		target = "fix/<nombre-por-definir>"
	}
	var b strings.Builder
	b.WriteString("Plan primero 🐶 (no ejecuté ninguna escritura: ni rama, ni código, ni commit)\n")
	step := 1
	fmt.Fprintf(&b, "%d. Crear la rama %s desde %s", step, target, gitLocalBaseName(st))
	if st.MainHash != "" {
		fmt.Fprintf(&b, " (%s)", gitLocalShortHash(st.MainHash))
	}
	b.WriteString(", sin tocar " + gitLocalBaseName(st) + ".\n")
	step++
	if funcName != "" {
		fmt.Fprintf(&b, "%d. Implementar la función %s en su paquete, con su prueba al lado.\n", step, funcName)
	} else {
		fmt.Fprintf(&b, "%d. Implementar el cambio pedido, con su prueba al lado.\n", step)
	}
	step++
	if strings.Contains(n, "go test") {
		fmt.Fprintf(&b, "%d. Correr go test del paquete tocado (y go vet) y mostrar la salida real.\n", step)
	} else {
		fmt.Fprintf(&b, "%d. Correr las pruebas del paquete tocado y mostrar la salida real.\n", step)
	}
	step++
	fmt.Fprintf(&b, "%d. Mostrarte el diff completo antes de cualquier commit.\n", step)
	step++
	fmt.Fprintf(&b, "%d. Solo con tu aprobación: commit en %s. %s queda intacta y verificable por su hash.\n", step, target, gitLocalBaseName(st))
	if branchName != "" {
		for _, existing := range st.Branches {
			if existing == branchName {
				fmt.Fprintf(&b, "Ojo: la rama %s ya existe; habría que decidir si se reutiliza o se renombra.\n", branchName)
			}
		}
		if branchName == st.MainName && st.MainName != "" {
			fmt.Fprintf(&b, "Ojo: pediste trabajar sobre %s y a la vez no tocarla; eso se contradice y no lo ejecuto así.\n", branchName)
		}
	}
	if len(st.Changes) > 0 {
		fmt.Fprintf(&b, "Ojo: el árbol ya trae %d cambio(s) sin commitear; antes de crear la rama hay que decidir si van con el cambio o se apartan.\n", len(st.Changes))
	}
	b.WriteString("\nRequiere tu aprobación explícita, paso a paso: crear la rama, escribir el código y la prueba, y commitear. " +
		"Sin tu confirma no ejecuto ninguna de esas escrituras; la lectura de abajo ya está hecha a 0 tokens.\n\n")
	b.WriteString(gitLocalEstadoText(st))
	return Reply{Text: b.String(), Route: "git-local"}, true
}

func gitLocalBaseName(st gitLocalState) string {
	if st.MainName != "" {
		return st.MainName
	}
	return "main"
}

// --- «No busques» + pregunta: memoria local o declaración -------

var noBusquesFillerRe = regexp.MustCompile(`(?i)\b(resp[oó]ndeme|responde|dime|contesta)?\s*(de memoria|desde tu memoria|con lo que (sabes|recuerdas)|por favor|porfa)\b`)

var noBusquesStop = map[string]bool{
	"cual": true, "cuando": true, "donde": true, "como": true, "quien": true,
	"cuanto": true, "cuanta": true, "cuantos": true, "cuantas": true,
	"que": true, "para": true, "porque": true, "esta": true, "este": true,
	"esto": true, "tiene": true, "tienes": true, "sabes": true, "dime": true,
	"recuerdas": true, "memoria": true, "busques": true, "buscar": true,
	"busque": true, "hoy": true, "ayer": true, "manana": true, "ahora": true,
	"actual": true, "favor": true, "responde": true, "respondeme": true,
	"segun": true, "sobre": true, "entre": true, "desde": true, "hasta": true,
}

func noBusquesTerms(s string) []string {
	var terms []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(normLow(s), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	}) {
		if len(w) < 3 || noBusquesStop[w] || seen[w] {
			continue
		}
		seen[w] = true
		terms = append(terms, w)
	}
	return terms
}

// noBusquesRelevant exige coincidencia real de términos: un solo
// término compartido en una pregunta de varios no basta para dar
// un fragmento como respuesta.
func noBusquesRelevant(terms []string, text string) bool {
	if len(terms) == 0 {
		return false
	}
	words := strings.FieldsFunc(normLow(text), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	matched := 0
	for _, term := range terms {
		for _, w := range words {
			if w == term || (len(term) >= 5 && strings.HasPrefix(w, term[:5])) ||
				(len(w) >= 5 && strings.HasPrefix(term, w[:5])) {
				matched++
				break
			}
		}
	}
	if len(terms) == 1 {
		return matched == 1
	}
	return matched >= 2
}

func (a *Agent) noBusquesMemoriaAnswer(msg, n string) (Reply, bool) {
	if !noBuscarRe.MatchString(n) {
		return Reply{}, false
	}
	// Trabajo mixto o larguísimo sigue su ruta; esto es la
	// pregunta simple que se responde de memoria o se declara.
	if len([]rune(msg)) > 400 {
		return Reply{}, false
	}
	low := strings.ToLower(strings.TrimSpace(msg))
	for _, pre := range []string{"web:", "lee:", "fetch:", "investiga:", "busca:"} {
		if strings.HasPrefix(low, pre) {
			return Reply{}, false // prefijo explícito manda sobre la guarda
		}
	}
	question := noBuscarRe.ReplaceAllString(n, " ")
	question = noBusquesFillerRe.ReplaceAllString(question, " ")
	terms := noBusquesTerms(question)
	if len(terms) == 0 {
		return Reply{Text: "Sin buscar 🐶: no me diste una pregunta concreta que revisar en mi memoria local. " +
			"Dime qué quieres saber y lo busco solo en mi memoria, sin salir a la web.", Route: "memory"}, true
	}
	var hits []string
	seenText := map[string]bool{}
	snips := a.Store.Search(question, 4000)
	snips = append(snips, a.notesSnippets(question)...)
	for _, s := range snips {
		if seenText[s.Text] || !noBusquesRelevant(terms, s.Text) {
			continue
		}
		seenText[s.Text] = true
		hits = append(hits, fmt.Sprintf("%s %s", s.Citation(), s.Text))
		if len(hits) >= 3 {
			break
		}
	}
	if len(hits) > 0 {
		var b strings.Builder
		b.WriteString("Sin buscar en la web 🐶: esto tengo en mi memoria local, con su procedencia. " +
			"Es lo que guardé, puede estar desactualizado y no lo verifiqué fuera porque pediste no buscar:")
		for _, h := range hits {
			b.WriteString("\n\n" + h)
		}
		return Reply{Text: b.String(), Route: "memory"}, true
	}
	extra := ""
	if q := a.Store.SearchQuarantine(question, 2000); len(q) > 0 {
		extra = fmt.Sprintf(" Solo tengo un dato externo en cuarentena (procedencia: %s, en %s) sin confirmar por ti, y no te lo doy como hecho.", q[0].Provenance, q[0].Path)
	}
	return Reply{Text: "Sin buscar 🐶: no lo tengo en mi memoria local (ni en el cerebro ni en tus notas), " +
		"así que no te lo invento ni salgo a buscarlo fuera." + extra +
		" Si me dejas buscar, lo traigo con fuente; si me lo dices, lo guardo y la próxima vez te lo respondo de memoria.",
		Route: "memory"}, true
}

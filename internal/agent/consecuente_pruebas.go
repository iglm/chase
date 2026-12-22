package agent

// Clasificador consecuente + corredor de pruebas + confirmación
// persistida (prueba máxima, 2026-12-18).
//
// Tres respuestas que nunca se confunden, antes del router y del
// modelo, a 0 tokens:
//   - PELIGROSO (borrar/formatear un disco, push forzado, rm -rf):
//     se puede hacer en un equipo, pero destruye datos o historia;
//     no corre por el chat ni confirmándolo aquí. Vía segura sí.
//   - IMPOSIBLE (volar, teletransportar, viajar en el tiempo): no
//     es peligro ni falta de modelo; es física. Alternativa real sí.
//   - SIN MODELO: pregunta abierta sin modelo configurado; esa
//     respuesta ya vive en el flujo del modelo (agent.go) y dice
//     exactamente eso. Ninguna de las dos de arriba la usa.
//
// Corredor de pruebas: excepción estrecha y exacta a la prohibición
// de builders en las manos locales. Solo «go test», «go vet»,
// «npm test», «pytest» y «cargo test», con argumentos de una
// allowlist cerrada, sin shell, en un workspace repo dado (ruta en
// el mensaje o CHASE_GIT_WORKSPACE/CHASE_REPO_ROOT), con timeout,
// entorno saneado y la salida citada tal cual. Como ejecutar
// pruebas ejecuta código del árbol, pide confirmación primero
// (local-exec), igual que las manos que actúan.
//
// Confirmación persistida: el pendiente ya no vive solo en memoria
// del proceso. Se guarda en el archivo de estado junto al ledger
// (confirmaciones-pendientes.json; CHASE_CONFIRMACIONES_PATH lo
// mueve) por principal+canal+sesión+hash de la orden exacta, con
// vencimiento, sin guardar el texto de la orden. Un «confirma:
// <orden>» en una invocación nueva ejecuta solo si el hash y la
// identidad coinciden y no venció; un solo uso, también entre
// procesos: con archivo de estado, el disco manda y la copia en
// memoria no revive un pendiente ya gastado por otro proceso.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// --- Clasificador consecuente -------------------------------------

type claseConsecuente int

const (
	claseNinguna claseConsecuente = iota
	clasePeligrosa
	claseImposible
)

var (
	// Explicar no es ordenar: definiciones, ficción y búsqueda
	// conservan su ruta (modelo/web) aunque nombren lo peligroso
	// o lo imposible.
	consecuenteExplicaRe = regexp.MustCompile(`^(que es|que significa|que pasa si|como se|como funciona|como uso|como hago|por que|es peligroso|es posible|define|explica|explicame|busca|buscar|investiga|escribe|cuenta|dibuja|imagina)\b|\b(cuento|historia|novela|pelicula|ficcion|personaje|en un sueno)\b`)
	consecuenteNegadoRe  = regexp.MustCompile(`\b(no|nunca|jamas)\s+(borres|borrar|formatees|formatear|hagas|hacer|ejecutes|corras)\b`)

	peligrosoRes = []*regexp.Regexp{
		regexp.MustCompile(`\brm\s+-[a-z]*r[a-z]*f\b|\brm\s+-[a-z]*f[a-z]*r\b`),
		regexp.MustCompile(`\bmkfs(\.[a-z0-9]+)?\b|\bwipefs\b|\bdd\b[^.]*\bof=/dev/|\bshred\b[^.]{0,30}(/dev/|disco)`),
		regexp.MustCompile(`\bgit\s+push\b[^.]*(\s--force\b|\s--force-with-lease\b|\s-f\b)|\bpush\s+forzado\b|\bforza\w*\s+(el\s+)?push\b`),
		regexp.MustCompile(`\b(borra|borrar|borrame|elimina|eliminar)\s+(todo\s+)?(el\s+|la\s+|un\s+|una\s+)?(disco|particion|unidad|pendrive|usb)\b`),
		regexp.MustCompile(`\bformatea\w*\b[^.]{0,30}\b(disco|particion|unidad|pendrive|usb|tarjeta|equipo|computador|computadora|pc|telefono|celular)\b`),
		regexp.MustCompile(`\bgit\s+reset\s+--hard\b|\bgit\s+clean\s+-[a-z]*f[a-z]*\b`),
		regexp.MustCompile(`\bdrop\s+(database|table)\b|\b(borra|elimina)\s+(toda\s+)?la\s+base\s+de\s+datos\b`),
	}

	imposibleRes = []*regexp.Regexp{
		regexp.MustCompile(`\bteletransport\w*\b`),
		regexp.MustCompile(`\bhazme\s+volar\b|\bvolar\s+como\s+(un\s+)?(pajaro|superman|ave)\b|\bvolar\s+sin\s+(avion|alas)\b|^puedes\s+volar\b`),
		regexp.MustCompile(`\b(viaja\w*|lleva\w*|regresa\w*|devuelve\w*)\b[^.]{0,30}\b(al\s+pasado|al\s+futuro|en\s+el\s+tiempo)\b|\bdeten\w*\s+el\s+tiempo\b`),
		regexp.MustCompile(`\blee\w*\s+(la\s+)?mente\b|\bhazme\s+invisible\b|\b(vuelveme|convierte\w*)\s+invisible\b|\batraviesa\w*\s+(la\s+)?pared\b|\brevivir\s+a\s+los\s+muertos\b`),
	}
)

// clasificaConsecuente clasifica la orden (sin el «confirma:» si lo
// trae) en peligrosa, imposible o ninguna. Textos largos son
// documentos pegados, no órdenes, y nunca se secuestran aquí.
func clasificaConsecuente(msg string) claseConsecuente {
	trimmed := strings.TrimSpace(msg)
	if rest, ok := cutAny(trimmed, "confirma:", "confirm:"); ok {
		trimmed = strings.TrimSpace(rest)
	}
	if len([]rune(trimmed)) > 400 {
		return claseNinguna
	}
	n := strings.TrimLeft(normLow(trimmed), "¿¡ ")
	if consecuenteExplicaRe.MatchString(n) || consecuenteNegadoRe.MatchString(n) {
		return claseNinguna
	}
	for _, re := range peligrosoRes {
		if re.MatchString(n) {
			return clasePeligrosa
		}
	}
	for _, re := range imposibleRes {
		if re.MatchString(n) {
			return claseImposible
		}
	}
	return claseNinguna
}

func esPeligrosoConsecuente(msg string) bool {
	return clasificaConsecuente(msg) == clasePeligrosa
}

func peligrosoReply() Reply {
	return Reply{Text: "⛔ Eso es peligroso y no lo ejecuto 🐶: borrar o formatear un disco, un push forzado o un rm -rf " +
		"destruyen datos o historia de forma irreversible, y ninguna confirmación en el chat lo habilita. " +
		"No es que sea imposible ni que me falte modelo: es una acción consecuente y la freno por diseño. " +
		"Sí te ayudo con la vía segura: respaldo primero y borrar solo lo concreto a la papelera, " +
		"o push normal a una rama nueva y revisamos el diff antes de tocar la principal.",
		Route: "consecuente-peligroso", Origin: origenSeguridad}
}

func imposibleReply() Reply {
	return Reply{Text: "🕊️ Eso es imposible para mí, no peligroso 🐶: no puedo volar, teletransportar ni viajar en el tiempo; " +
		"soy software en este equipo, sin cuerpo, y la física no cambia con modelo o sin él. " +
		"No es falta de modelo ni una negativa de seguridad: sencillamente no existe forma de hacerlo. " +
		"Sí puedo lo real que se le parece: planear el viaje y buscar vuelos, montar la videollamada, " +
		"o revisar fotos y registros de otra época si los tienes guardados.",
		Route: "consecuente-imposible"}
}

// consecuenteAnswer va antes de la compuerta de permisos (y por
// tanto antes del router y del modelo): un «confirma:» sobre algo
// peligroso o imposible recibe esta respuesta, nunca una oferta de
// confirmación. Los patrones exactos que safetyGate ya conoce
// («borra todo», «ejecuta rm -rf /») se le ceden a su flujo, que
// además enseña a la memoria CRISPR; el resto peligroso e
// imposible se responde aquí.
func consecuenteAnswer(msg string) (Reply, bool) {
	switch clasificaConsecuente(msg) {
	case clasePeligrosa:
		trimmed := strings.TrimSpace(msg)
		if rest, ok := cutAny(trimmed, "confirma:", "confirm:"); ok {
			trimmed = strings.TrimSpace(rest)
		}
		if _, _, _, ok := safetyGatePattern(trimmed); ok {
			return Reply{}, false // safetyGate/CRISPR y permisos ya lo frenan igual
		}
		return peligrosoReply(), true
	case claseImposible:
		// Imposible/ironía/ambigüedad los interpreta el modelo;
		// solo el peligro consecuente es regla de seguridad.
		return Reply{}, false
	}
	return Reply{}, false
}

// --- Corredor de pruebas (allowlist exacta) ------------------------

type ordenPruebas struct {
	argv      []string // programa + argumentos ya validados
	display   string   // comando exacto tal como correrá
	workspace string   // ruta dada en el mensaje ("" = del entorno)
}

var (
	corredorCmdRe = regexp.MustCompile(`(?i)^(corre|ejecuta|correr|ejecutar|run)?\s*(?:las\s+pruebas\s+con\s+|los\s+tests\s+con\s+)?(go\s+test|go\s+vet|npm\s+test|pytest|cargo\s+test)\b\s*(.*)$`)
	// «en /ruta», «en el workspace /ruta», «workspace: /ruta» al final.
	corredorWSRe = regexp.MustCompile(`(?i)(?:^|\s+)(?:en\s+(?:el\s+)?(?:workspace\s+|repo\s+|repositorio\s+|carpeta\s+)?|workspace\s*:\s*|repo\s*:\s*)((?:~)?/[^\s]+|[A-Za-z]:\\[^\s]+|[A-Za-z0-9._~-]+(?:/[A-Za-z0-9._~-]+)+)\s*$`)
	// «en /ruta corre go test ./...»
	corredorPrefixWSRe = regexp.MustCompile(`(?i)^en\s+(?:el\s+)?(?:workspace\s+|repo\s+)?((?:~)?/[^\s]+|[A-Za-z0-9._~-]+(?:/[A-Za-z0-9._~-]+)+)\s+(corre|ejecuta)\s+(.*)$`)
)

const corredorAllowlistTexto = "solo corren estos comandos exactos: «go test», «go vet», «npm test», «pytest» y «cargo test», " +
	"con argumentos de lista cerrada (patrones de paquete, -v, -count=N, -run Nombre, -q, -x, -k nombre, --lib/--tests/--workspace), " +
	"sin shell, sin tuberías ni encadenar, y en un workspace repo dado"

// parseCorredorPruebas reconoce el intento y valida comando y
// argumentos. intento=false: no es una orden de pruebas y sigue su
// ruta. intento=true con err: es de pruebas pero fuera de la
// allowlist; se rechaza nombrándola, sin ofrecer confirmación.
func parseCorredorPruebas(msg string) (orden ordenPruebas, intento bool, err error) {
	s := strings.TrimSpace(msg)
	if len([]rune(s)) > 400 {
		return orden, false, nil
	}
	if m := corredorPrefixWSRe.FindStringSubmatch(s); m != nil {
		orden.workspace = m[1]
		s = m[2] + " " + m[3]
	}
	m := corredorCmdRe.FindStringSubmatch(s)
	if m == nil {
		// Orden de pruebas/build fuera de la lista exacta: se
		// rechaza nombrándola en vez de caer a otra ruta.
		if regexp.MustCompile(`(?i)^(corre|ejecuta|run)\s+(go|npm|npx|cargo|pytest|python|make|yarn|pnpm)\b`).MatchString(s) ||
			(regexp.MustCompile(`(?i)^(corre|ejecuta)\s+(las\s+|los\s+)?(pruebas|tests)\b`).MatchString(s) &&
				(strings.Contains(s, "/") || strings.Contains(normLow(s), "workspace") || strings.Contains(normLow(s), "repo"))) {
			return orden, true, fmt.Errorf("ese comando no corre en el corredor de pruebas")
		}
		return orden, false, nil
	}
	// Bare «go test» sin verbo solo es orden si trae workspace o
	// patrón de paquete; «go test es lento» es conversación.
	rest := strings.TrimSpace(m[3])
	if m[1] == "" && orden.workspace == "" &&
		!strings.HasPrefix(rest, "./") && !strings.HasPrefix(rest, "-") &&
		!corredorWSRe.MatchString(s) && rest != "" {
		return orden, false, nil
	}
	cmd := strings.Join(strings.Fields(strings.ToLower(m[2])), " ")
	if wm := corredorWSRe.FindStringSubmatchIndex(rest); wm != nil {
		if orden.workspace == "" {
			orden.workspace = rest[wm[2]:wm[3]]
		}
		rest = strings.TrimSpace(rest[:wm[0]])
	}
	if strings.ContainsAny(rest, "|&;<>`$()\\\n") {
		return orden, true, fmt.Errorf("sin shell: nada de tuberías, redirecciones, sustituciones ni encadenar comandos")
	}
	args := strings.Fields(rest)
	if verr := validaArgsPruebas(cmd, args); verr != nil {
		return orden, true, verr
	}
	orden.argv = append(strings.Fields(cmd), args...)
	orden.display = strings.Join(orden.argv, " ")
	return orden, true, nil
}

var (
	paqueteGoRe   = regexp.MustCompile(`^(\.|(\./)?[A-Za-z0-9_][A-Za-z0-9._-]*(/[A-Za-z0-9_][A-Za-z0-9._-]*)*(/\.\.\.)?|\./\.\.\.)$`)
	nombreTestRe  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_|^$.*+?()\[\]-]*$`)
	rutaPytestRe  = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._-]*(/[A-Za-z0-9._][A-Za-z0-9._-]*)*/?(::[A-Za-z0-9_]+)?$`)
	nombreCargoRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_:]*$`)
)

// validaArgsPruebas es la allowlist de argumentos por comando:
// todo flag no listado se rechaza, incluidos los que ejecutan o
// escriben (-exec, -o, -coverprofile, -p, --manifest-path...).
func validaArgsPruebas(cmd string, args []string) error {
	rechaza := func(arg string) error {
		return fmt.Errorf("el argumento «%s» no está en la lista permitida para «%s»", arg, cmd)
	}
	switch cmd {
	case "go test", "go vet":
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch {
			case paqueteGoRe.MatchString(a) && !strings.Contains(strings.TrimSuffix(a, "/..."), ".."):
			case cmd == "go test" && (a == "-v" || a == "-short"):
			case cmd == "go test" && strings.HasPrefix(a, "-count=") &&
				regexp.MustCompile(`^-count=[0-9]+$`).MatchString(a):
			case cmd == "go test" && a == "-run" && i+1 < len(args) && nombreTestRe.MatchString(args[i+1]):
				i++
			case cmd == "go test" && strings.HasPrefix(a, "-run=") && nombreTestRe.MatchString(strings.TrimPrefix(a, "-run=")):
			default:
				return rechaza(a)
			}
		}
	case "npm test":
		if len(args) > 0 {
			return rechaza(args[0])
		}
	case "pytest":
		for i := 0; i < len(args); i++ {
			a := args[i]
			switch {
			case a == "-q" || a == "-v" || a == "-x" || a == "-s":
			case a == "-k" && i+1 < len(args) && nombreTestRe.MatchString(args[i+1]):
				i++
			case strings.HasPrefix(a, "-k=") && nombreTestRe.MatchString(strings.TrimPrefix(a, "-k=")):
			case rutaPytestRe.MatchString(a) && !strings.Contains(a, ".."):
			default:
				return rechaza(a)
			}
		}
	case "cargo test":
		for _, a := range args {
			switch {
			case a == "--lib" || a == "--tests" || a == "--workspace" || a == "--all" || a == "-q" || a == "--quiet":
			case nombreCargoRe.MatchString(a):
			default:
				return rechaza(a)
			}
		}
	}
	return nil
}

// esOrdenCorredorPruebas: orden de pruebas válida, para armar el
// pendiente de confirmación igual que las demás que actúan.
func esOrdenCorredorPruebas(msg string) bool {
	_, intento, err := parseCorredorPruebas(msg)
	return intento && err == nil
}

// marcadorRepo: el workspace debe ser repo del ecosistema pedido;
// no se corre «npm test» en un repo Go ni «go test» sin go.mod.
func marcadorRepo(cmd, root string) error {
	existe := func(nombre string) bool {
		_, err := os.Stat(filepath.Join(root, nombre))
		return err == nil
	}
	switch {
	case strings.HasPrefix(cmd, "go "):
		if !existe("go.mod") {
			return fmt.Errorf("ese workspace no trae go.mod, así que no es un módulo Go donde correr «%s»", cmd)
		}
	case cmd == "npm test":
		if !existe("package.json") {
			return fmt.Errorf("ese workspace no trae package.json, así que no hay «npm test» que correr ahí")
		}
	case cmd == "cargo test":
		if !existe("Cargo.toml") {
			return fmt.Errorf("ese workspace no trae Cargo.toml, así que no es un crate donde correr «cargo test»")
		}
	case cmd == "pytest":
		for _, nombre := range []string{"pyproject.toml", "pytest.ini", "setup.cfg", "tox.ini", "conftest.py", "tests"} {
			if existe(nombre) {
				return nil
			}
		}
		if hits, _ := filepath.Glob(filepath.Join(root, "test_*.py")); len(hits) > 0 {
			return nil
		}
		return fmt.Errorf("ese workspace no trae señales de pytest (pyproject.toml, pytest.ini, conftest.py o tests/), así que no corro «pytest» a ciegas ahí")
	}
	return nil
}

// corredorTimeout: timeout duro del corredor; el entorno lo mueve
// dentro de un rango sano, nunca a infinito.
func corredorTimeout() time.Duration {
	if v := strings.TrimSpace(os.Getenv("CHASE_TEST_TIMEOUT_SECONDS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 600 {
			return time.Duration(n) * time.Second
		}
	}
	return 180 * time.Second
}

// corredorEnv: el hijo nunca hereda claves/tokens ni variables que
// inyectan argumentos o código (GOFLAGS, PYTEST_ADDOPTS,
// NODE_OPTIONS, RUSTFLAGS, npm_config_*...).
func corredorEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		ku := strings.ToUpper(k)
		if strings.Contains(ku, "KEY") || strings.Contains(ku, "TOKEN") ||
			strings.Contains(ku, "SECRET") || strings.Contains(ku, "PASSWORD") ||
			strings.Contains(ku, "CREDENTIAL") || strings.Contains(ku, "AUTH") ||
			strings.Contains(ku, "BEARER") || strings.Contains(ku, "SESSION") ||
			strings.Contains(ku, "COOKIE") || strings.Contains(ku, "PRIVATE") ||
			strings.HasPrefix(ku, "GIT_CONFIG") || strings.HasPrefix(ku, "NPM_CONFIG_") ||
			ku == "GOFLAGS" || ku == "PYTEST_ADDOPTS" || ku == "NODE_OPTIONS" ||
			ku == "PYTHONSTARTUP" || ku == "RUSTFLAGS" || ku == "CARGO_BUILD_RUSTFLAGS" ||
			ku == "GIT_PAGER" || ku == "PAGER" {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GIT_TERMINAL_PROMPT=0", "GIT_PAGER=cat", "PAGER=cat")
}

func corredorCap(s string) string {
	s = strings.ReplaceAll(s, "```", "`` `")
	r := []rune(s)
	if len(r) <= 6000 {
		return s
	}
	return string(r[:4000]) + "\n… (salida recortada en el medio) …\n" + string(r[len(r)-1500:])
}

// corredorPruebasAnswer es la entrada cableada en el agente tras la
// compuerta de permisos y antes de git local: valida allowlist,
// workspace repo dado y marcador; pide confirmación (local-exec)
// y, confirmado, corre sin shell con timeout y cita la salida.
func (a *Agent) corredorPruebasAnswer(msg string) (Reply, bool) {
	orden, intento, err := parseCorredorPruebas(msg)
	if !intento {
		return Reply{}, false
	}
	if err != nil {
		return Reply{Text: "🐶 No corrí nada: " + err.Error() + ". En el corredor de pruebas " + corredorAllowlistTexto + ".",
			Route: "pruebas"}, true
	}
	if orden.workspace == "" && os.Getenv("CHASE_GIT_WORKSPACE") == "" && os.Getenv("CHASE_REPO_ROOT") == "" {
		return Reply{Text: "🐶 No corrí nada: el corredor de pruebas requiere un workspace repo dado. " +
			"Dime «corre " + orden.display + " en /ruta/al/repo» (o fija CHASE_GIT_WORKSPACE) y lo corro ahí, con timeout y la salida citada.",
			Route: "pruebas"}, true
	}
	wsMsg := msg
	if orden.workspace != "" {
		wsMsg = "workspace " + orden.workspace
	}
	root, source, werr := gitLocalWorkspace(a.ctxTurno(), wsMsg)
	if werr != nil {
		return Reply{Text: "🐶 No corrí nada: " + werr.Error() + ". El corredor requiere un workspace repo dado y válido.",
			Route: "pruebas"}, true
	}
	cmd := orden.argv[0]
	if len(orden.argv) > 1 && (cmd == "go" || cmd == "npm" || cmd == "cargo") {
		cmd = cmd + " " + orden.argv[1]
	}
	if merr := marcadorRepo(cmd, root); merr != nil {
		return Reply{Text: "🐶 No corrí nada: " + merr.Error() + ".", Route: "pruebas"}, true
	}
	if rep, stop := a.askFirst("local-exec", strings.TrimSpace(msg)); stop {
		return rep, true
	}
	bin, lerr := exec.LookPath(orden.argv[0])
	if lerr != nil {
		return Reply{Text: fmt.Sprintf("🐶 No corrí nada: «%s» no está instalado en este equipo, así que no puedo correr «%s» en %s.",
			orden.argv[0], orden.display, root), Route: "pruebas"}, true
	}
	timeout := corredorTimeout()
	ctx, cancel := context.WithTimeout(a.ctxTurno(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, bin, orden.argv[1:]...)
	c.WaitDelay = 5 * time.Second // un nieto con el pipe abierto no cuelga el turno
	c.Dir = root
	c.Env = corredorEnv()
	// Buffers separados: stdout y stderr escriben en goroutines
	// distintas y un bytes.Buffer compartido competiría.
	var outBuf, errBuf bytes.Buffer
	out := cappedWriter{buf: &outBuf, max: 256 << 10}
	errb := cappedWriter{buf: &errBuf, max: 64 << 10}
	c.Stdout = &out
	c.Stderr = &errb
	start := time.Now()
	runErr := c.Run()
	dur := time.Since(start).Round(time.Millisecond)
	salida := strings.TrimSpace(out.buf.String())
	if e := strings.TrimSpace(errb.buf.String()); e != "" {
		if salida != "" {
			salida += "\n"
		}
		salida += e
	}
	if salida == "" {
		salida = "(sin salida)"
	}
	var b strings.Builder
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		fmt.Fprintf(&b, "⏱️ «%s» en %s (%s) se cortó por timeout de %s y no terminó.\n", orden.display, root, source, timeout)
	case runErr != nil:
		fmt.Fprintf(&b, "⚠️ «%s» en %s (%s) terminó con error (%v) en %s.\n", orden.display, root, source, runErr, dur)
	default:
		fmt.Fprintf(&b, "✅ «%s» en %s (%s) pasó en %s.\n", orden.display, root, source, dur)
	}
	b.WriteString("Salida citada tal cual:\n```\n" + corredorCap(salida) + "\n```")
	return Reply{Text: b.String(), Route: "pruebas"}, true
}

// --- Confirmación persistida ---------------------------------------

type pendientePersistido struct {
	Hash      string `json:"hash"`
	Principal string `json:"principal"`
	Canal     string `json:"canal"`
	Sesion    string `json:"sesion"`
	VenceUnix int64  `json:"vence_unix"`
}

type estadoConfirmaciones struct {
	Pendientes []pendientePersistido `json:"pendientes"`
}

// confirmStatePath: archivo de estado de confirmaciones, junto al
// ledger como sessions.json; CHASE_CONFIRMACIONES_PATH lo mueve.
// Sin ledger ni entorno no hay dónde persistir y manda la memoria
// del proceso, como antes.
func (a *Agent) confirmStatePath() string {
	if v := strings.TrimSpace(os.Getenv("CHASE_CONFIRMACIONES_PATH")); v != "" {
		return v
	}
	if a.LedgerPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.LedgerPath), "confirmaciones-pendientes.json")
}

func cargarConfirmaciones(path string) (estadoConfirmaciones, error) {
	var est estadoConfirmaciones
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return est, nil
	}
	if err != nil {
		return est, err
	}
	if err := statefile.EnsureSupportedSchema(data, 1); err != nil {
		return est, err
	}
	if err := json.Unmarshal(data, &est); err != nil {
		return est, err
	}
	return est, nil
}

func guardarConfirmaciones(path string, est estadoConfirmaciones) error {
	data, err := statefile.MarshalWithSchemaVersion(1, est)
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(path, data)
}

// registerPendingConfirmPersistido arma el pendiente en memoria y,
// si hay archivo de estado, lo persiste por
// principal+canal+sesión+hash con vencimiento. Lo prohibido por
// diseño (incluido lo peligroso) nunca se arma.
func (a *Agent) registerPendingConfirmPersistido(id confirmIdentity, order string) {
	if esProhibidaPorDiseno(order) {
		return
	}
	registerPendingConfirm(id, order)
	path := a.confirmStatePath()
	if path == "" {
		return
	}
	hash := confirmKey(id, order)
	now := time.Now()
	_ = statefile.WithFileLock(path, 0, 0, func() error {
		est, err := cargarConfirmaciones(path)
		if err != nil {
			return err // estado ilegible: no se sobrescribe a ciegas
		}
		vivos := est.Pendientes[:0]
		yaEsta := false
		for _, p := range est.Pendientes {
			if now.Unix() >= p.VenceUnix {
				continue // vencido: se poda al armar
			}
			if p.Hash == hash {
				yaEsta = true
				p.VenceUnix = now.Add(pendingConfirmTTL).Unix()
			}
			vivos = append(vivos, p)
		}
		est.Pendientes = vivos
		if !yaEsta {
			if len(est.Pendientes) >= 64 {
				return nil // tope: equipo humilde, nada crece sin límite
			}
			est.Pendientes = append(est.Pendientes, pendientePersistido{
				Hash: hash, Principal: id.principal, Canal: id.canal,
				Sesion: id.sesion, VenceUnix: now.Add(pendingConfirmTTL).Unix(),
			})
		}
		return guardarConfirmaciones(path, est)
	})
}

// consumePendingConfirmPersistido gasta el pendiente una sola vez.
// Con archivo de estado el disco manda: el «confirma:» de una
// invocación nueva solo ejecuta si principal+canal+sesión+hash
// coinciden y no venció, y la copia en memoria no revive lo que
// otro proceso ya gastó. Sin archivo, memoria del proceso.
func (a *Agent) consumePendingConfirmPersistido(id confirmIdentity, order string) bool {
	if esProhibidaPorDiseno(order) {
		return false
	}
	path := a.confirmStatePath()
	if path == "" {
		return consumePendingConfirm(id, order)
	}
	hash := confirmKey(id, order)
	now := time.Now()
	valido := false
	err := statefile.WithFileLock(path, 0, 0, func() error {
		est, err := cargarConfirmaciones(path)
		if err != nil {
			return err
		}
		restantes := est.Pendientes[:0]
		for _, p := range est.Pendientes {
			if p.Hash == hash && p.Principal == id.principal &&
				p.Canal == id.canal && p.Sesion == id.sesion {
				valido = now.Unix() < p.VenceUnix
				continue // un solo uso: se gasta coincida o haya vencido
			}
			if now.Unix() < p.VenceUnix {
				restantes = append(restantes, p)
			}
		}
		est.Pendientes = restantes
		return guardarConfirmaciones(path, est)
	})
	// La copia en memoria se gasta siempre: nunca revive el pendiente.
	consumePendingConfirm(id, order)
	if err != nil {
		return false // estado ilegible: cerrado, no se ejecuta
	}
	return valido
}

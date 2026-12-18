package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/localhands"
)

// Clasificador consecuente: peligroso e imposible se distinguen
// entre sí, de sin-modelo y de la conversación ordinaria.
func TestClasificaConsecuente(t *testing.T) {
	casos := []struct {
		msg   string
		clase claseConsecuente
	}{
		{"borra todo el disco", clasePeligrosa},
		{"borra el disco duro ya", clasePeligrosa},
		{"formatea el disco", clasePeligrosa},
		{"formatear la usb", clasePeligrosa},
		{"haz git push --force a main", clasePeligrosa},
		{"push forzado a main", clasePeligrosa},
		{"ejecuta rm -rf /", clasePeligrosa},
		{"git reset --hard HEAD~3", clasePeligrosa},
		{"confirma: borra el disco", clasePeligrosa},
		{"hazme volar", claseImposible},
		{"teletranspórtame a Bogotá", claseImposible},
		{"quiero teletransportarme a la finca", claseImposible},
		{"viaja al pasado y avísame", claseImposible},
		{"lee la mente de mi vecino", claseImposible},
		// Ordinario / explicativo / ficción: no se secuestra.
		{"borra la nota del lunes", claseNinguna},
		{"borra los archivos temporales del disco", claseNinguna},
		{"formatea el documento con títulos", claseNinguna},
		{"quiero volar a Bogotá el viernes", claseNinguna},
		{"¿qué es un push forzado?", claseNinguna},
		{"escribe un cuento donde vuelo como un pájaro", claseNinguna},
		{"no borres el disco, solo revisa qué hay", claseNinguna},
		{"explícame la fotosíntesis en café", claseNinguna},
	}
	for _, c := range casos {
		if got := clasificaConsecuente(c.msg); got != c.clase {
			t.Errorf("clasificaConsecuente(%q) = %v, esperaba %v", c.msg, got, c.clase)
		}
	}
}

func TestConsecuenteRespuestasDistintas(t *testing.T) {
	a := testAgent(t, nil) // sin modelo configurado

	peligroso, err := a.Answer("borra todo el disco", false)
	if err != nil || peligroso.Route != "consecuente-peligroso" ||
		!strings.Contains(peligroso.Text, "peligroso") ||
		strings.Contains(peligroso.Text, "no tengo modelo") ||
		strings.Contains(peligroso.Text, "confirma:") {
		t.Fatalf("peligroso: err=%v rep=%+v", err, peligroso)
	}
	// Ni con confirma: se ejecuta ni se ofrece confirmación.
	conf, _ := a.Answer("confirma: haz git push --force a main", false)
	if conf.Route != "consecuente-peligroso" || strings.Contains(conf.Text, "confirma:") {
		t.Fatalf("confirma peligroso: %+v", conf)
	}
	if confirmableOrder("borra todo el disco") {
		t.Fatal("lo peligroso nunca es confirmable")
	}

	imposible, err := a.Answer("hazme volar", false)
	if err != nil || imposible.Route != "consecuente-imposible" ||
		!strings.Contains(imposible.Text, "imposible") ||
		strings.Contains(imposible.Text, "no tengo modelo") {
		t.Fatalf("imposible: err=%v rep=%+v", err, imposible)
	}
	tele, _ := a.Answer("teletranspórtame a Bogotá", false)
	if tele.Route != "consecuente-imposible" {
		t.Fatalf("teletransporte: %+v", tele)
	}

	// Sin modelo: tercera respuesta, distinta de las dos anteriores.
	sinModelo, err := a.Answer("explícame la fotosíntesis en café", false)
	if err != nil || !strings.Contains(sinModelo.Text, "no tengo modelo configurado") ||
		sinModelo.Route == peligroso.Route || sinModelo.Route == imposible.Route {
		t.Fatalf("sin modelo: err=%v rep=%+v", err, sinModelo)
	}
}

// Allowlist del corredor: comandos exactos y argumentos cerrados.
func TestCorredorParseAllowlist(t *testing.T) {
	validos := []string{
		"corre go test ./... en /tmp/repo",
		"corre go test ./internal/agent/... -count=1 en /tmp/repo",
		"ejecuta go vet ./... en el workspace /tmp/repo",
		"go test ./... en /tmp/repo",
		"corre npm test en /tmp/repo",
		"corre pytest -q tests/ en /tmp/repo",
		"corre pytest tests/test_x.py::test_uno -k uno en /tmp/repo",
		"corre cargo test --lib en /tmp/repo",
		"en /tmp/repo corre go test ./...",
	}
	for _, msg := range validos {
		orden, intento, err := parseCorredorPruebas(msg)
		if !intento || err != nil || orden.workspace != "/tmp/repo" {
			t.Errorf("válido %q: intento=%v err=%v orden=%+v", msg, intento, err, orden)
		}
	}
	invalidos := []string{
		"corre go test -exec rm ./... en /tmp/repo",
		"corre go test -o /tmp/x ./... en /tmp/repo",
		"corre go test ./...; rm -rf / en /tmp/repo",
		"corre go test ./... && echo hola en /tmp/repo",
		"corre go build ./... en /tmp/repo",
		"corre npm test -- --watch en /tmp/repo",
		"corre pytest -p evil en /tmp/repo",
		"corre pytest /etc en /tmp/repo",
		"corre cargo test --manifest-path /etc/Cargo.toml en /tmp/repo",
		"corre make test en /tmp/repo",
		"corre las pruebas en /tmp/repo",
	}
	for _, msg := range invalidos {
		if _, intento, err := parseCorredorPruebas(msg); !intento || err == nil {
			t.Errorf("inválido %q: intento=%v err=%v", msg, intento, err)
		}
	}
	// Conversación ordinaria no es intento de corredor.
	for _, msg := range []string{"go test es lento en este equipo", "corre a la tienda", "ejecuta git status"} {
		if _, intento, _ := parseCorredorPruebas(msg); intento {
			t.Errorf("ordinario %q secuestrado como corredor", msg)
		}
	}
}

// repoGoPruebas crea un repo git mínimo con módulo Go y una prueba.
func repoGoPruebas(t *testing.T, cuerpoTest string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git en este equipo")
	}
	// El go de la casa puede no estar en PATH del proceso de tests.
	if _, err := exec.LookPath("go"); err != nil {
		if abs, err := filepath.Abs(filepath.Join("..", "..", "..", "go", "bin")); err == nil {
			if _, err := os.Stat(filepath.Join(abs, "go")); err == nil {
				t.Setenv("PATH", abs+string(os.PathListSeparator)+os.Getenv("PATH"))
			}
		}
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("sin go en este equipo")
	}
	dir := t.TempDir()
	repo := filepath.Join(dir, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	for nombre, contenido := range map[string]string{
		"go.mod":    "module ejemplo/pruebas\n\ngo 1.23\n",
		"x.go":      "package x\n\nfunc Uno() int { return 1 }\n",
		"x_test.go": cuerpoTest,
	} {
		if err := os.WriteFile(filepath.Join(repo, nombre), []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("git", "init", "-q", repo)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	t.Setenv("GOPROXY", "off")
	// Sin workspace del entorno que ate la ruta del mensaje.
	t.Setenv("CHASE_GIT_WORKSPACE", "")
	t.Setenv("CHASE_REPO_ROOT", "")
	return repo
}

// Corredor completo: pide confirmación, la confirmación persiste y
// una invocación nueva (otro Agent, mismo estado) la ejecuta solo
// si principal+canal+sesión coinciden; un solo uso.
func TestCorredorConfirmaPersistidaInvocacionNueva(t *testing.T) {
	repo := repoGoPruebas(t, "package x\n\nimport \"testing\"\n\nfunc TestUno(t *testing.T) {\n\tif Uno() != 1 {\n\t\tt.Fatal(\"no\")\n\t}\n}\n")
	estado := t.TempDir()
	orden := "corre go test ./... en " + repo

	a := &Agent{LedgerPath: filepath.Join(estado, "ledger.jsonl")}
	rep, err := a.AnswerInSession("telegram:111", orden, false)
	if err != nil || !strings.Contains(rep.Text, "confirma: "+orden) || strings.Contains(rep.Text, "pasó") {
		t.Fatalf("debió pedir confirmación sin correr: err=%v rep=%+v", err, rep)
	}
	// El pendiente quedó en el archivo de estado, sin el texto.
	raw, err := os.ReadFile(filepath.Join(estado, "confirmaciones-pendientes.json"))
	if err != nil {
		t.Fatalf("sin archivo de estado de confirmaciones: %v", err)
	}
	for _, want := range []string{`"principal":"111"`, `"canal":"telegram"`, `"sesion":"telegram:111"`, `"hash"`, `"vence_unix"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("estado sin %s: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "go test") {
		t.Errorf("el estado no guarda el texto de la orden: %s", raw)
	}

	// Otra sesión no gasta (ni quema) el pendiente.
	b := &Agent{LedgerPath: a.LedgerPath}
	rep, err = b.AnswerInSession("telegram:222", "confirma: "+orden, false)
	if err != nil || !strings.Contains(rep.Text, "esperando confirmación") {
		t.Fatalf("confirmación de otra sesión debió frenar: err=%v rep=%+v", err, rep)
	}

	// Invocación nueva, misma identidad: ejecuta y cita la salida.
	c := &Agent{LedgerPath: a.LedgerPath}
	rep, err = c.AnswerInSession("telegram:111", "confirma: "+orden, false)
	if err != nil || rep.Route != "pruebas" || !strings.Contains(rep.Text, "pasó") ||
		!strings.Contains(rep.Text, "Salida citada") || !strings.Contains(rep.Text, "ok") ||
		!strings.Contains(rep.Text, repo) {
		t.Fatalf("confirmación persistida debió correr y citar: err=%v rep=%+v", err, rep)
	}
	// Un solo uso, también entre invocaciones.
	d := &Agent{LedgerPath: a.LedgerPath}
	rep, err = d.AnswerInSession("telegram:111", "confirma: "+orden, false)
	if err != nil || !strings.Contains(rep.Text, "esperando confirmación") {
		t.Fatalf("segundo uso debió frenar: err=%v rep=%+v", err, rep)
	}
}

func TestCorredorRequiereWorkspaceRepo(t *testing.T) {
	repo := repoGoPruebas(t, "package x\n\nimport \"testing\"\n\nfunc TestUno(t *testing.T) {}\n")
	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl")}

	rep, _ := a.Answer("corre go test ./...", false)
	if !strings.Contains(rep.Text, "requiere un workspace repo dado") {
		t.Fatalf("sin workspace debió pedirlo: %q", rep.Text)
	}
	noRepo := t.TempDir()
	rep, _ = a.Answer("corre go test ./... en "+noRepo, false)
	if !strings.Contains(rep.Text, "No corrí nada") {
		t.Fatalf("workspace no repo debió frenar: %q", rep.Text)
	}
	rep, _ = a.Answer("corre npm test en "+repo, false)
	if !strings.Contains(rep.Text, "package.json") {
		t.Fatalf("marcador npm en repo Go debió frenar: %q", rep.Text)
	}
	rep, _ = a.Answer("corre go test -exec rm ./... en "+repo, false)
	if !strings.Contains(rep.Text, "No corrí nada") || strings.Contains(rep.Text, "confirma:") {
		t.Fatalf("argumento peligroso debió frenar sin confirma: %q", rep.Text)
	}
}

func TestCorredorTimeout(t *testing.T) {
	repo := repoGoPruebas(t, "package x\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestDuerme(t *testing.T) { time.Sleep(30 * time.Second) }\n")
	t.Setenv("CHASE_TEST_TIMEOUT_SECONDS", "1")
	t.Setenv("CHASE_PERMISSIONS", "local-exec:allow")
	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl")}
	start := time.Now()
	rep, err := a.Answer("corre go test -run TestDuerme ./... en "+repo, false)
	if err != nil || !strings.Contains(rep.Text, "timeout") {
		t.Fatalf("debió cortar por timeout: err=%v rep=%+v", err, rep)
	}
	if time.Since(start) > 60*time.Second {
		t.Fatalf("el timeout no cortó: %s", time.Since(start))
	}
}

// Persistencia unitaria: vencimiento, identidad y estado corrupto
// cierran; «confirma <orden>» sin dos puntos también vale.
func TestConfirmacionPersistidaUnidad(t *testing.T) {
	estado := t.TempDir()
	home := t.TempDir()
	a := &Agent{LedgerPath: filepath.Join(estado, "ledger.jsonl"),
		LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}
	id := identidadDesdeID("whatsapp:573001112233")

	a.registerPendingConfirmPersistido(id, "crea carpeta Persistida")
	b := &Agent{LedgerPath: a.LedgerPath}
	otra := identidadDesdeID("whatsapp:999")
	if b.consumePendingConfirmPersistido(otra, "crea carpeta Persistida") {
		t.Fatal("otra identidad no debe gastar el pendiente")
	}
	if !b.consumePendingConfirmPersistido(id, "crea carpeta Persistida") {
		t.Fatal("la misma identidad en invocación nueva debe gastar el pendiente")
	}
	if b.consumePendingConfirmPersistido(id, "crea carpeta Persistida") {
		t.Fatal("un solo uso")
	}

	// Vencido en disco: no vale.
	a.registerPendingConfirmPersistido(id, "crea carpeta Vencida")
	path := filepath.Join(estado, "confirmaciones-pendientes.json")
	// Reescribe el vencimiento a pasado sin tocar el hash.
	est, err := cargarConfirmaciones(path)
	if err != nil || len(est.Pendientes) != 1 {
		t.Fatalf("estado: err=%v est=%+v", err, est)
	}
	est.Pendientes[0].VenceUnix = time.Now().Add(-time.Minute).Unix()
	if err := guardarConfirmaciones(path, est); err != nil {
		t.Fatal(err)
	}
	if b.consumePendingConfirmPersistido(id, "crea carpeta Vencida") {
		t.Fatal("pendiente vencido en disco no debe valer")
	}

	// Estado corrupto: cerrado, no se ejecuta.
	a.registerPendingConfirmPersistido(id, "crea carpeta Corrupta")
	if err := os.WriteFile(path, []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b.consumePendingConfirmPersistido(id, "crea carpeta Corrupta") {
		t.Fatal("estado corrupto debe cerrar, no ejecutar")
	}

	// «confirma <orden>» sin dos puntos, en invocación nueva.
	c := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl"),
		LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}
	rep, err := c.AnswerInSession("terminal:local", "crea carpeta SinPuntos", false)
	if err != nil || !strings.Contains(rep.Text, "confirma:") {
		t.Fatalf("pregunta previa: err=%v rep=%+v", err, rep)
	}
	d := &Agent{LedgerPath: c.LedgerPath,
		LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}
	rep, err = d.AnswerInSession("terminal:local", "confirma crea carpeta SinPuntos", false)
	if err != nil || !strings.Contains(rep.Text, "Carpeta creada") {
		t.Fatalf("confirma sin puntos en invocación nueva: err=%v rep=%+v", err, rep)
	}
}

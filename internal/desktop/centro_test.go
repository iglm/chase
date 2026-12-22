package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/budget"
)

// centroServer monta un cerebro real con notas, datos, un binario,
// una habilidad y archivos de credencial que jamás deben salir.
func centroServer(t *testing.T) *Server {
	t.Helper()
	cerebro := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(cerebro, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("cafe/broca.md", "# Manejo de broca\n\nLa broca del café se maneja con repase y cosecha oportuna en el lote.\n")
	write("datos.csv", "lote,plantas\nA,1250\n")
	write("foto.png", "\x89PNG binario")
	write(".env", "CLAVE=secreto-que-no-sale\n")
	write("api-secret.txt", "token secreto que no sale\n")
	write("skills/cafe/SKILL.md", "---\nname: cafe\ntrigger: broca, cosecha\ndescription: Manejo del café\n---\nCuerpo de la habilidad.\n")
	t.Setenv("CHASE_MISSION_QUEUE", filepath.Join(t.TempDir(), "cola-misiones.json"))
	a, err := agent.New(cerebro, filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Ledger.Record(budget.Entry{Model: "modelo-demo", Input: 100, Output: 50,
		Route: "cheap", Source: budget.SourceProvider}); err != nil {
		t.Fatal(err)
	}
	if err := a.Ledger.Record(budget.Entry{Kind: budget.KindTurn, Route: "deterministic"}); err != nil {
		t.Fatal(err)
	}
	return New(a)
}

func postJSON(t *testing.T, s *Server, path, body string, token bool) (int, string) {
	t.Helper()
	rec := callToken(t, s, "POST", path, body, token)
	return rec.Code, rec.Body.String()
}

func callToken(t *testing.T, s *Server, method, path, body string, token bool) *httptest.ResponseRecorder {
	t.Helper()
	req := testReq(method, path, strings.NewReader(body))
	if token {
		req.Header.Set("X-Chase-Token", s.Token)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestCentroHerramientasYProbar(t *testing.T) {
	s := centroServer(t)
	if rec := get(t, s, "/api/herramientas", false); rec.Code != http.StatusForbidden {
		t.Fatalf("sin token: %d", rec.Code)
	}
	rec := get(t, s, "/api/herramientas?q=calculadora&limit=5", true)
	var j struct {
		Herramientas []herramientaInfo `json:"herramientas"`
		Nombradas    int               `json:"nombradas"`
		Habilidades  []habilidadInfo   `json:"habilidades"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &j) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if j.Nombradas <= 0 || len(j.Herramientas) == 0 || j.Herramientas[0].Name != "calculadora" {
		t.Fatalf("registro inesperado: %+v", j)
	}
	rec = get(t, s, "/api/herramientas?q=cafe", true)
	if !strings.Contains(rec.Body.String(), `"name":"cafe"`) {
		t.Fatalf("habilidad del cerebro ausente: %s", rec.Body.String())
	}
	code, body := postJSON(t, s, "/api/herramientas/probar", `{"ejemplo":"cuánto es 14 * 180000"}`, true)
	if code != 200 || !strings.Contains(body, `"ok":true`) || !strings.Contains(body, "2") {
		t.Fatalf("probar ejemplo real: %d %s", code, body)
	}
	code, body = postJSON(t, s, "/api/herramientas/probar", `{"ejemplo":"cuéntame un cuento largo"}`, true)
	if code != 200 || !strings.Contains(body, `"ok":false`) {
		t.Fatalf("ejemplo sin herramienta debe decirlo: %d %s", code, body)
	}
	if code, _ := postJSON(t, s, "/api/herramientas/probar", `{"ejemplo":""}`, true); code != 400 {
		t.Fatalf("ejemplo vacío: %d", code)
	}
}

func TestCentroPresupuestoReal(t *testing.T) {
	s := centroServer(t)
	rec := get(t, s, "/api/presupuesto?dias=7", true)
	body := rec.Body.String()
	for _, want := range []string{`"tokens_hoy":150`, `"hoy_turnos_cero":1`,
		`"model":"modelo-demo"`, `"reporte"`, `"limites"`, `"estado"`} {
		if rec.Code != 200 || !strings.Contains(body, want) {
			t.Fatalf("presupuesto sin %q: %d %s", want, rec.Code, body)
		}
	}
	if rec := get(t, s, "/api/presupuesto?dias=99", true); rec.Code != 400 {
		t.Fatalf("dias inválido: %d", rec.Code)
	}
	if rec := get(t, s, "/api/presupuesto", false); rec.Code != http.StatusForbidden {
		t.Fatalf("sin token: %d", rec.Code)
	}
}

func TestCentroMemoriaCitadaSinSecretos(t *testing.T) {
	s := centroServer(t)
	rec := get(t, s, "/api/memoria?q=broca+cafe", true)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "broca") ||
		!strings.Contains(body, "procedencia") || !strings.Contains(body, `"parrafos"`) {
		t.Fatalf("memoria: %d %s", rec.Code, body)
	}
	for _, bad := range []string{"secreto-que-no-sale", "token secreto que no sale"} {
		if strings.Contains(body, bad) {
			t.Fatalf("la memoria filtró %q", bad)
		}
	}
	rec = get(t, s, "/api/memoria", true)
	if !strings.Contains(rec.Body.String(), `"recientes"`) {
		t.Fatalf("estado de memoria sin recientes: %s", rec.Body.String())
	}
}

func TestCentroArchivosConfinados(t *testing.T) {
	s := centroServer(t)
	rec := get(t, s, "/api/archivos", true)
	body := rec.Body.String()
	for _, want := range []string{"cafe/broca.md", "datos.csv", "foto.png", `"por_extension"`} {
		if rec.Code != 200 || !strings.Contains(body, want) {
			t.Fatalf("archivos sin %q: %d %s", want, rec.Code, body)
		}
	}
	for _, bad := range []string{".env", "api-secret", "secreto-que-no-sale"} {
		if strings.Contains(body, bad) {
			t.Fatalf("archivos lista credenciales: %q en %s", bad, body)
		}
	}
	rec = get(t, s, "/api/archivos/leer?path=datos.csv", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "1250") {
		t.Fatalf("leer csv: %d %s", rec.Code, rec.Body.String())
	}
	for _, p := range []string{"../fuera.txt", ".env", "api-secret.txt", "foto.png"} {
		if rec := get(t, s, "/api/archivos/leer?path="+p, true); rec.Code == 200 {
			t.Fatalf("lectura prohibida permitida: %s", p)
		}
	}
	rec = get(t, s, "/api/archivos/descargar?path=datos.csv", true)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "datos.csv") {
		t.Fatalf("descargar: %d %v", rec.Code, rec.Header())
	}
	if rec := get(t, s, "/api/archivos/descargar?path=.env", true); rec.Code == 200 {
		t.Fatal("descarga de .env permitida")
	}
}

func TestCentroFilitaCompleta(t *testing.T) {
	s := centroServer(t)
	code, body := postJSON(t, s, "/api/filita/agregar", `{"title":"Revisar el lote de café","size":"M"}`, true)
	if code != 200 || !strings.Contains(body, "M-001") {
		t.Fatalf("agregar: %d %s", code, body)
	}
	if code, _ := postJSON(t, s, "/api/filita/agregar", `{"title":"","size":"X"}`, true); code != 400 {
		t.Fatalf("agregar inválido: %d", code)
	}
	rec := get(t, s, "/api/filita", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pendiente":1`) ||
		!strings.Contains(rec.Body.String(), `"siguiente"`) ||
		!strings.Contains(rec.Body.String(), `"plan"`) {
		t.Fatalf("filita: %d %s", rec.Code, rec.Body.String())
	}
	// Completar sin evidencia y bloquear sin motivo: la cola rechaza.
	if code, _ := postJSON(t, s, "/api/filita/estado", `{"id":"M-001","state":"completada"}`, true); code != 400 {
		t.Fatalf("completar sin evidencia (y salto inválido): %d", code)
	}
	for _, step := range []string{
		`{"id":"M-001","state":"en_progreso"}`,
		`{"id":"M-001","state":"pausada"}`,
		`{"id":"M-001","state":"en_progreso"}`,
		`{"id":"M-001","state":"completada","evidence":"informe lote verificado"}`,
	} {
		if code, body := postJSON(t, s, "/api/filita/estado", step, true); code != 200 {
			t.Fatalf("paso %s: %d %s", step, code, body)
		}
	}
	rec = get(t, s, "/api/status", true)
	if !strings.Contains(rec.Body.String(), `"filita_pendientes":0`) ||
		!strings.Contains(rec.Body.String(), `"tools_named"`) ||
		!strings.Contains(rec.Body.String(), `"updated_at"`) {
		t.Fatalf("status vivo sin centro: %s", rec.Body.String())
	}
}

func TestCentroSesionesDuplicarLimpiar(t *testing.T) {
	s := centroServer(t)
	s.sessions().Ensure(MainChatID, "Chat principal", "principal")
	s.sessions().Record(MainChatID, "hola broca", "respuesta broca", "memory")
	code, body := postJSON(t, s, "/api/chats/duplicar", `{"id":"`+MainChatID+`"}`, true)
	var dup chatInfo
	if code != 200 || json.Unmarshal([]byte(body), &dup) != nil ||
		!strings.HasPrefix(dup.ID, parallelPrefix) || len(dup.Turns) != 1 ||
		!strings.Contains(dup.Title, "Copia de") {
		t.Fatalf("duplicar: %d %s", code, body)
	}
	if code, _ := postJSON(t, s, "/api/chats/duplicar", `{"id":"whatsapp:+570000000000"}`, true); code != 400 {
		t.Fatalf("duplicar canal: %d", code)
	}
	code, body = postJSON(t, s, "/api/chats/limpiar", `{"id":"`+dup.ID+`"}`, true)
	if code != 200 || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("limpiar: %d %s", code, body)
	}
	if sess := s.sessions().Get(dup.ID); sess == nil || len(sess.Turns) != 0 {
		t.Fatalf("chat limpio debe existir vacío: %+v", sess)
	}
	if code, _ := postJSON(t, s, "/api/chats/limpiar", `{"id":"telegram:1"}`, true); code != 400 {
		t.Fatalf("limpiar canal: %d", code)
	}
}

func TestCentroMetodosYToken(t *testing.T) {
	s := centroServer(t)
	for _, path := range []string{"/api/herramientas", "/api/presupuesto", "/api/memoria",
		"/api/archivos", "/api/filita"} {
		if rec := get(t, s, path, false); rec.Code != http.StatusForbidden {
			t.Fatalf("%s sin token: %d", path, rec.Code)
		}
		if code, _ := postJSON(t, s, path, `{}`, true); code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s: %d, quiero 405", path, code)
		}
	}
	for _, path := range []string{"/api/filita/agregar", "/api/filita/estado",
		"/api/herramientas/probar", "/api/chats/duplicar", "/api/chats/limpiar"} {
		if rec := get(t, s, path, true); rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("GET %s: %d, quiero 405", path, rec.Code)
		}
	}
}

// La página cablea cada sección a su endpoint real y trae tema
// sistema/contraste/movimiento, atajos y accesibilidad de pestañas.
func TestCentroInterfazCableada(t *testing.T) {
	s := centroServer(t)
	rec := get(t, s, "/?token="+s.Token, false)
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	for _, want := range []string{
		`id="viewCentro"`, `role="tablist"`, `id="tab-filita"`, `id="tab-presupuesto"`,
		`id="menuCentro"`, `id="menuMemoria"`, `id="tab-herramientas"`,
		`id="tab-archivos"`, `id="tab-presupuesto"`, `id="tab-memoria"`,
		"/api/filita", "/api/filita/agregar", "/api/filita/estado",
		"/api/herramientas", "/api/herramientas/probar", "/api/presupuesto",
		"/api/memoria", "/api/archivos", "/api/archivos/leer", "/api/archivos/descargar",
		"/api/chats/duplicar", "/api/chats/limpiar",
		`id="selModeloFuerte"`, `id="btnCambiarModeloFuerte"`, `id="btnRecargarModelos"`,
		`id="setSistema"`, `id="setContraste"`, `id="setMovimiento"`,
		"prefers-color-scheme", "body.contrast", "body.reduce-motion",
		"Alt+F", "Alt+H", "Alt+M", "Alt+A", "Alt+U",
		"ArrowRight", "aria-selected", `id="anuncios"`, "visibilitychange",
		`id="inspActualizaciones"`, `id="presDias7"`, "exportarChat",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("desktop sin %q", want)
		}
	}
	// Poda 2026-12-22: sin botones de cabecera por sección ni
	// Estado engañoso; el Centro se abre desde el menú único.
	for _, banned := range []string{`id="btnTools"`, `id="btnStatus"`,
		`id="btnFilita"`, `id="inspFilitaBtn"`} {
		if strings.Contains(body, banned) {
			t.Fatalf("botón sin cablear a endpoint real: %s", banned)
		}
	}
}

// Estado vivo bajo concurrencia: status/filita/archivos a la vez
// (la prueba corre con -race en la verificación de la misión).
func TestCentroConcurrente(t *testing.T) {
	s := centroServer(t)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for _, path := range []string{"/api/status", "/api/filita", "/api/archivos",
				"/api/memoria?q=broca", "/api/presupuesto?dias=7", "/api/herramientas?q=cafe"} {
				if rec := get(t, s, path, true); rec.Code != 200 {
					t.Errorf("%s: %d", path, rec.Code)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestCentroCrearArchivoYNotaMemoria(t *testing.T) {
	s := centroServer(t)
	code, body := postJSON(t, s, "/api/archivos/crear",
		`{"path":"notas/idea.md","content":"# Idea\n\nSembrar plátano.\n"}`, true)
	if code != 200 || !strings.Contains(body, "notas/idea.md") {
		t.Fatalf("crear archivo: %d %s", code, body)
	}
	// Nunca sobrescribe, nunca escapa, nunca credenciales.
	for _, bad := range []string{
		`{"path":"notas/idea.md","content":"otro"}`,
		`{"path":"../fuera.md","content":"x"}`,
		`{"path":".env","content":"x"}`,
		`{"path":"foto2.png","content":"x"}`,
	} {
		if code, _ := postJSON(t, s, "/api/archivos/crear", bad, true); code == 200 {
			t.Fatalf("crear prohibido permitido: %s", bad)
		}
	}
	code, body = postJSON(t, s, "/api/memoria/nota",
		`{"title":"Riego del lote","content":"El riego del lote norte va los martes."}`, true)
	if code != 200 || !strings.Contains(body, "notas-desktop/") {
		t.Fatalf("nota memoria: %d %s", code, body)
	}
	rec := get(t, s, "/api/memoria?q=riego+lote+norte", true)
	if !strings.Contains(rec.Body.String(), "martes") {
		t.Fatalf("la nota nueva debe aparecer en memoria: %s", rec.Body.String())
	}
	rec = get(t, s, "/api/herramientas/habilidad?name=cafe", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Cuerpo de la habilidad") {
		t.Fatalf("ver habilidad: %d %s", rec.Code, rec.Body.String())
	}
	if rec := get(t, s, "/api/herramientas/habilidad?name=no-existe", true); rec.Code != 404 {
		t.Fatalf("habilidad inexistente: %d", rec.Code)
	}
}

func TestCentroRenombrarPrincipalYMetodosModelo(t *testing.T) {
	s := centroServer(t)
	s.sessions().Ensure(MainChatID, "Chat principal", "principal")
	code, _ := postJSON(t, s, "/api/chats/rename",
		`{"id":"`+MainChatID+`","title":"Mi chat de trabajo"}`, true)
	if code != 200 || s.sessions().Get(MainChatID).Title != "Mi chat de trabajo" {
		t.Fatalf("renombrar principal: %d", code)
	}
	for _, path := range []string{"/api/modelo/proveedor", "/api/modelo/modelo", "/api/modelo/probar"} {
		if rec := get(t, s, path, true); rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("GET %s: %d, quiero 405", path, rec.Code)
		}
	}
	if code, _ := postJSON(t, s, "/api/modelo", `{}`, true); code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/modelo: %d, quiero 405", code)
	}
	if code, _ := postJSON(t, s, "/api/status", `{}`, true); code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/status: %d, quiero 405", code)
	}
}

// Regresión (verificación desktop): un enlace de directorio dentro
// del cerebro no abre lectura/descarga/notas ni escritura fuera;
// notas con nombre de credencial u ocultas ni se listan; descargar
// un texto con secreto se bloquea igual que leerlo.
func TestCentroConfinamientoReal(t *testing.T) {
	s := centroServer(t)
	cerebro := s.Agent.Cerebro
	write := func(rel, content string) {
		if err := os.WriteFile(filepath.Join(cerebro, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("mis-secretos.md", "# Claves\n\ncontenido-secreto-nota\n")
	write(".oculta.md", "# Oculta\n\ncontenido-oculto\n")
	write("config.json", `{"api_key":"sk-1234567890abcdef1234567890"}`)
	fuera := t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "fuera.txt"), []byte("FUERA\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Join(cerebro, "enlace")); err != nil {
		t.Skipf("sin symlinks: %v", err)
	}
	for _, p := range []string{
		"/api/archivos/leer?path=enlace/fuera.txt",
		"/api/archivos/descargar?path=enlace/fuera.txt",
		"/api/notes/read?path=enlace/fuera.txt",
		"/api/notes/read?path=mis-secretos.md",
		"/api/notes/read?path=.oculta.md",
		"/api/archivos/leer?path=.oculta.md",
		"/api/archivos/descargar?path=config.json",
	} {
		if rec := get(t, s, p, true); rec.Code == 200 {
			t.Fatalf("%s sirvió lo prohibido: %s", p, rec.Body.String())
		}
	}
	rec := get(t, s, "/api/notes", true)
	for _, bad := range []string{"mis-secretos", ".oculta"} {
		if strings.Contains(rec.Body.String(), bad) {
			t.Fatalf("/api/notes lista %q", bad)
		}
	}
	if code, _ := postJSON(t, s, "/api/archivos/crear",
		`{"path":"enlace/nuevo.md","content":"fuera"}`, true); code == 200 {
		t.Fatal("crear a través de symlink permitido")
	}
	if _, err := os.Stat(filepath.Join(fuera, "nuevo.md")); err == nil {
		t.Fatal("se escribió fuera del cerebro")
	}
	// Limpiar/renombrar un paralelo inexistente: 404, sin fantasma.
	if code, _ := postJSON(t, s, "/api/chats/limpiar", `{"id":"desktop:chat:fantasma"}`, true); code != 404 {
		t.Fatalf("limpiar inexistente: %d", code)
	}
	if code, _ := postJSON(t, s, "/api/chats/rename", `{"id":"desktop:chat:fantasma","title":"X"}`, true); code != 404 {
		t.Fatalf("renombrar inexistente: %d", code)
	}
	if s.sessions().Get("desktop:chat:fantasma") != nil {
		t.Fatal("chat fantasma creado")
	}
	// esc() escapa comillas: un enlace markdown no inyecta onclick.
	rec = get(t, s, "/?token="+s.Token, false)
	if !strings.Contains(rec.Body.String(), "&quot;") {
		t.Fatal("esc sin escape de comillas")
	}
}

// Cambiar el modelo mientras el inspector sondea status/modelo no
// corre en carrera (correr con -race; envfile a un temporal).
func TestCentroModeloConcurrenteConStatus(t *testing.T) {
	t.Setenv("CHASE_ENV_FILE", filepath.Join(t.TempDir(), "chase.env"))
	s := centroServer(t)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 60; i++ {
			postJSON(t, s, "/api/modelo/modelo", `{"id":"modelo-x"}`, true)
		}
	}()
	for i := 0; i < 60; i++ {
		if rec := get(t, s, "/api/status", true); rec.Code != 200 {
			t.Fatalf("status: %d", rec.Code)
		}
		if rec := get(t, s, "/api/modelo", true); rec.Code != 200 {
			t.Fatalf("modelo: %d", rec.Code)
		}
	}
	wg.Wait()
}

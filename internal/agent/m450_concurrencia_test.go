package agent

// M-450 carril A: concurrencia P0/P1. Pruebas de (1) clon por
// misión en RunDue, (2) execParalelo con herramientasEscritura
// como única fuente y barreras por segmentos, (3) techo global
// de la filita con huérfanos incluidos y cota dura 32 en
// CHASE_FILITA_PARALLEL.

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

// --- 2) execParalelo: segmentos y barreras ---------------------------

func TestM450SegmentosUsanMapaOficial16(t *testing.T) {
	if len(herramientasEscritura) != 16 {
		t.Fatalf("herramientasEscritura tiene %d, se esperaban las 16 oficiales", len(herramientasEscritura))
	}
	// Cada escritura oficial, entre dos lecturas, queda sola en su
	// segmento; las lecturas consecutivas comparten segmento.
	for nombre := range herramientasEscritura {
		tools := []toolCall{
			{Tool: "calcular"}, {Tool: "buscar_memoria"},
			{Tool: nombre},
			{Tool: "calcular"}, {Tool: "buscar_notas"}, {Tool: "estado_chase"},
		}
		segs := segmentosParalelo(tools, false)
		if len(segs) != 3 || segs[0].escritura || len(segs[0].indices) != 2 ||
			!segs[1].escritura || len(segs[1].indices) != 1 || segs[1].indices[0] != 2 ||
			segs[2].escritura || len(segs[2].indices) != 3 {
			t.Fatalf("%s: segmentos mal partidos: %+v", nombre, segs)
		}
	}
	// Las 5 que la lista vieja de execParalelo dejaba en paralelo.
	for _, nombre := range []string{"anotar_nota", "olvidar_chase", "delegar_encargo", "comandante_chase", "enjambre_chase"} {
		if !herramientasEscritura[nombre] {
			t.Fatalf("%s debe ser escritura en el mapa oficial", nombre)
		}
	}
	// Anidado: todo en serie, un segmento por herramienta, en orden.
	segs := segmentosParalelo([]toolCall{{Tool: "calcular"}, {Tool: "calcular"}, {Tool: "anotar_nota"}}, true)
	if len(segs) != 3 {
		t.Fatalf("anidado debió partir en 3 segmentos: %+v", segs)
	}
	for i, seg := range segs {
		if !seg.escritura || len(seg.indices) != 1 || seg.indices[0] != i {
			t.Fatalf("anidado segmento %d mal: %+v", i, seg)
		}
	}
	// Herramienta declarada con la clave «herramienta» también clasifica.
	segs = segmentosParalelo([]toolCall{{Herramienta: "calcular"}, {Herramienta: "anotar_nota"}}, false)
	if len(segs) != 2 || !segs[1].escritura {
		t.Fatalf("clave herramienta no clasificada: %+v", segs)
	}
}

// Orden real con barrera: lectura, escritura, lectura. La primera
// lectura NO ve la nota que la escritura crea después; la segunda
// sí. Antes las escrituras corrían primero y ambas la veían.
func TestM450ParaleloEscrituraEnSuPosicion(t *testing.T) {
	a := testAgent(t, nil)
	a.LedgerPath = filepath.Join(t.TempDir(), "ledger.jsonl")
	marca := "marca-m450-barrera-xyz"
	out, clase := a.execTool(toolCall{Tool: "paralelo", Herramientas: []toolCall{
		{Tool: "buscar_notas", Args: map[string]any{"consulta": marca}},
		{Tool: "anotar_nota", Args: map[string]any{"consulta": "anota " + marca + " en el cuaderno"}},
		{Tool: "buscar_notas", Args: map[string]any{"consulta": marca}},
	}})
	if clase != "" {
		t.Fatalf("clase inesperada %q out=%q", clase, out)
	}
	lineas := strings.Split(strings.TrimSpace(out), "\n")
	if len(lineas) != 3 {
		t.Fatalf("se esperaban 3 resultados en orden declarado: %q", out)
	}
	if !strings.HasPrefix(lineas[0], "[buscar_notas]") || strings.Contains(lineas[0], marca) && !strings.Contains(lineas[0], "NOT_FOUND") {
		t.Fatalf("la lectura previa a la escritura vio la nota futura: %q", lineas[0])
	}
	if !strings.HasPrefix(lineas[1], "[anotar_nota]") {
		t.Fatalf("segundo resultado no es la escritura: %q", lineas[1])
	}
	if !strings.HasPrefix(lineas[2], "[buscar_notas]") || !strings.Contains(lineas[2], marca) {
		t.Fatalf("la lectura posterior no vio la nota escrita: %q", lineas[2])
	}
}

// Concurrencia real por segmento con ejecutor inyectado: las
// lecturas de una racha se solapan, la escritura corre sola (nadie
// más en curso) y ninguna lectura del segmento siguiente arranca
// antes de que la escritura termine.
func TestM450ParaleloSegmentosConcurrenciaYBarrera(t *testing.T) {
	a := testAgent(t, nil)
	var mu sync.Mutex
	enCurso := 0
	maxLecturas := 0
	escrituraSola := true
	orden := []string{}
	exec := func(ag *Agent, sub toolCall) (string, string) {
		mu.Lock()
		enCurso++
		if herramientasEscritura[sub.Tool] {
			if enCurso != 1 {
				escrituraSola = false
			}
		} else if enCurso > maxLecturas {
			maxLecturas = enCurso
		}
		orden = append(orden, "ini:"+sub.Args["consulta"].(string))
		mu.Unlock()
		time.Sleep(60 * time.Millisecond)
		mu.Lock()
		orden = append(orden, "fin:"+sub.Args["consulta"].(string))
		enCurso--
		mu.Unlock()
		return "ok:" + sub.Args["consulta"].(string), ""
	}
	mk := func(tool, id string) toolCall {
		return toolCall{Tool: tool, Args: map[string]any{"consulta": id}}
	}
	out, clase := a.execParaleloCon(toolCall{Tool: "paralelo", Herramientas: []toolCall{
		mk("calcular", "l1"), mk("buscar_memoria", "l2"), mk("buscar_notas", "l3"),
		mk("anotar_nota", "w1"),
		mk("calcular", "l4"), mk("buscar_memoria", "l5"),
		mk("crear_excel", "w2"),
		mk("calcular", "l6"),
	}}, modoBuild, true, exec)
	if clase != "" {
		t.Fatalf("clase %q out=%q", clase, out)
	}
	// Resultados en orden declarado aunque las lecturas se solapen.
	pos := -1
	for _, id := range []string{"l1", "l2", "l3", "w1", "l4", "l5", "w2", "l6"} {
		i := strings.Index(out[pos+1:], "ok:"+id)
		if i < 0 {
			t.Fatalf("resultado %s fuera de orden o ausente: %q", id, out)
		}
		pos += 1 + i
	}
	mu.Lock()
	defer mu.Unlock()
	if maxLecturas < 2 {
		t.Fatalf("las lecturas consecutivas no corrieron en paralelo (max=%d) orden=%v", maxLecturas, orden)
	}
	if !escrituraSola {
		t.Fatalf("una escritura corrió acompañada: %v", orden)
	}
	idx := func(s string) int {
		for i, v := range orden {
			if v == s {
				return i
			}
		}
		return -1
	}
	// Barreras: w1 tras fin de l1..l3 y antes de ini l4/l5; igual w2.
	for _, l := range []string{"l1", "l2", "l3"} {
		if idx("fin:"+l) > idx("ini:w1") {
			t.Fatalf("escritura w1 arrancó antes de que terminara %s: %v", l, orden)
		}
	}
	if idx("fin:w1") > idx("ini:l4") || idx("fin:w1") > idx("ini:l5") ||
		idx("fin:l4") > idx("ini:w2") || idx("fin:l5") > idx("ini:w2") ||
		idx("fin:w2") > idx("ini:l6") {
		t.Fatalf("barrera de segmento rota: %v", orden)
	}
}

// --- 3) Filita: techo global y cota dura -----------------------------

func TestM450FilitaParallelCotaDuraYTechoGlobal(t *testing.T) {
	casos := []struct {
		env            string
		porChat, globa int
	}{
		{"", 8, 16},  // defecto: 8 por chat, techo global 16
		{"1", 1, 16}, // bajar por chat no baja el techo del defecto
		{"3", 3, 16},
		{"8", 8, 16},
		{"16", 16, 32}, // subir por chat sube el global en proporción
		{"32", 32, 32},
		{"100", 32, 32}, // cota dura 32 en la variable
		{"99999", 32, 32},
		{"0", 8, 16}, // inválidos caen al defecto
		{"-5", 8, 16},
		{"basura", 8, 16},
	}
	for _, c := range casos {
		t.Setenv("CHASE_FILITA_PARALLEL", c.env)
		if got := filitaParallel(); got != c.porChat {
			t.Errorf("env=%q por chat=%d, esperado %d", c.env, got, c.porChat)
		}
		if got := filitaGlobalParallel(); got != c.globa {
			t.Errorf("env=%q global=%d, esperado %d", c.env, got, c.globa)
		}
	}
}

func filitaBloqueada(t *testing.T, started chan string, release <-chan struct{}) (*Filita, *filitaSink) {
	t.Helper()
	sink := newFilitaSink()
	// Sink con más cupo: las pruebas globales entregan >64 avisos.
	sink.ch = make(chan Reply, 512)
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, "", sink.deliver)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- msg
		if release != nil {
			<-release
		}
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}
	return f, sink
}

func esperarArranques(t *testing.T, started chan string, n int) []string {
	t.Helper()
	var got []string
	deadline := time.After(5 * time.Second)
	for len(got) < n {
		select {
		case m := <-started:
			got = append(got, m)
		case <-deadline:
			t.Fatalf("solo arrancaron %d de %d: %v", len(got), n, got)
		}
	}
	return got
}

// Techo global defecto 16 entre chats: 3 chats × 8 = 24 pedidos,
// arrancan 16 y 8 quedan en filita; al liberar, todos terminan.
func TestM450FilitaTechoGlobal16EntreChats(t *testing.T) {
	t.Setenv("CHASE_FILITA_PARALLEL", "")
	started := make(chan string, 64)
	release := make(chan struct{})
	f, _ := filitaBloqueada(t, started, release)
	for c := 0; c < 3; c++ {
		chat := fmt.Sprintf("chat-%d", c)
		for i := 0; i < 8; i++ {
			f.Submit(chat, chat, fmt.Sprintf("misión bloqueada %s número %d de revisión larga", chat, i), false)
		}
	}
	esperarArranques(t, started, 16)
	select {
	case m := <-started:
		t.Fatalf("arrancó una misión 17 sobre el techo global: %q", m)
	case <-time.After(300 * time.Millisecond):
	}
	if got := f.Pending("chat-2"); got != 8 {
		t.Fatalf("chat-2 debió quedar con 8 en filita, tiene %d", got)
	}
	close(release)
	for c := 0; c < 3; c++ {
		if !f.WaitIdle(fmt.Sprintf("chat-%d", c), 5*time.Second) {
			t.Fatalf("chat-%d no drenó: %s", c, f.Status(fmt.Sprintf("chat-%d", c)))
		}
	}
	// Las 8 encoladas también arrancaron al liberarse cupos.
	esperarArranques(t, started, 8)
}

// Al liberarse un cupo global arranca el trabajo encolado de OTRO
// chat (antes finishJob solo miraba el chat que terminó y la
// filita ajena quedaba esperando un envío nuevo de ese chat).
func TestM450FilitaCupoGlobalArrancaOtroChat(t *testing.T) {
	t.Setenv("CHASE_FILITA_PARALLEL", "")
	started := make(chan string, 64)
	releases := map[string]chan struct{}{}
	sink := newFilitaSink()
	sink.ch = make(chan Reply, 512)
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, "", sink.deliver)
	f.runText = func(_ context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- msg
		<-releases[msg]
		return Reply{Text: "hecho: " + msg, Route: "test"}, nil
	}
	// Canales creados antes de enviar: runText lee el mapa desde
	// las goroutines de la filita y escribirlo al enviar sería
	// carrera de la propia prueba.
	for c := 0; c < 2; c++ {
		for i := 0; i < 8; i++ {
			releases[fmt.Sprintf("misión que ocupa cupo lleno-%d número %d", c, i)] = make(chan struct{})
		}
	}
	releases["misión del tercer chat que espera cupo global"] = make(chan struct{})
	submit := func(chat, msg string) {
		f.Submit(chat, chat, msg, false)
	}
	for c := 0; c < 2; c++ {
		chat := fmt.Sprintf("lleno-%d", c)
		for i := 0; i < 8; i++ {
			submit(chat, fmt.Sprintf("misión que ocupa cupo %s número %d", chat, i))
		}
	}
	esperarArranques(t, started, 16)
	submit("esperando", "misión del tercer chat que espera cupo global")
	if got := f.Pending("esperando"); got != 1 {
		t.Fatalf("tercer chat debió encolar por techo global, pendientes=%d", got)
	}
	// Se libera UNA misión de otro chat: la del tercero arranca.
	close(releases["misión que ocupa cupo lleno-0 número 0"])
	got := esperarArranques(t, started, 1)
	if !strings.Contains(got[0], "tercer chat") {
		t.Fatalf("arrancó otra cosa al liberarse el cupo global: %q", got[0])
	}
	for _, ch := range releases {
		select {
		case <-ch:
		default:
			close(ch)
		}
	}
	for _, chat := range []string{"lleno-0", "lleno-1", "esperando"} {
		if !f.WaitIdle(chat, 5*time.Second) {
			t.Fatalf("%s no drenó: %s", chat, f.Status(chat))
		}
	}
}

// Huérfanos incluidos en el techo: 16 misiones que vencen su
// plazo e ignoran la cancelación siguen ocupando el techo global
// entero; un pedido nuevo de un chat libre se encola, no arranca,
// hasta que las huérfanas salen de verdad.
func TestM450FilitaHuerfanosCuentanEnTechoGlobal(t *testing.T) {
	t.Setenv("CHASE_FILITA_PARALLEL", "")
	t.Setenv("CHASE_FILITA_TIMEOUT_SECONDS", "1")
	started := make(chan string, 64)
	release := make(chan struct{})
	sink := newFilitaSink()
	sink.ch = make(chan Reply, 512)
	f := NewFilita(&Agent{Cerebro: t.TempDir()}, "", sink.deliver)
	f.runText = func(ctx context.Context, a *Agent, session, msg string, strong bool) (Reply, error) {
		started <- msg
		if strings.Contains(msg, "nueva") {
			return Reply{Text: "hecho: " + msg, Route: "test"}, nil
		}
		<-ctx.Done() // vence el plazo…
		<-release    // …e ignora la cancelación: huérfana
		return Reply{Text: "tardío descartado", Route: "test"}, nil
	}
	for c := 0; c < 2; c++ {
		chat := fmt.Sprintf("huerfano-%d", c)
		for i := 0; i < 8; i++ {
			f.Submit(chat, chat, fmt.Sprintf("misión que vencerá %s número %d", chat, i), false)
		}
	}
	esperarArranques(t, started, 16)
	deadline := time.Now().Add(5 * time.Second)
	for f.Huerfanos() != 16 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if f.Huerfanos() != 16 {
		t.Fatalf("huérfanas contadas=%d, esperadas 16", f.Huerfanos())
	}
	f.Submit("libre", "libre", "misión nueva de un chat libre", false)
	if got := f.Pending("libre"); got != 1 {
		t.Fatalf("con 16 huérfanas el pedido nuevo debió encolarse, pendientes=%d", got)
	}
	select {
	case m := <-started:
		t.Fatalf("arrancó sobre el techo contando huérfanas: %q", m)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if !f.WaitIdle("libre", 5*time.Second) {
		t.Fatalf("al salir las huérfanas la encolada no drenó: %s", f.Status("libre"))
	}
	got := esperarArranques(t, started, 1)
	if !strings.Contains(got[0], "nueva") {
		t.Fatalf("arrancó otra cosa tras salir las huérfanas: %q", got[0])
	}
}

// --- 1) RunDue: clon por trabajo -------------------------------------

// Un trabajo programado y una misión de chat simultánea (que ya
// corría en su clon, como el texto) no comparten estado de turno:
// con -race, si RunDue corriera sobre el base (como antes) su
// escritura de turnCtx/currentSession chocaría con la copia del
// clon del chat y con su propio turno.
func TestM450RunDueClonPorTrabajo(t *testing.T) {
	t.Setenv("CHASE_UPDATE_CHECK", "off")
	var hits atomic.Int32
	a := agenteConModeloFalso(t, &hits)
	dir := t.TempDir()
	a.LedgerPath = filepath.Join(dir, "ledger.jsonl")
	a.Schedule = &schedule.Store{Path: filepath.Join(dir, "schedule.json"),
		LogPath: filepath.Join(dir, "schedule.log"), Loc: time.UTC}
	now := time.Now()
	if _, err := a.Schedule.Add("cada 1h", schedule.ActionMessage,
		"explícame la fotosíntesis en detalle", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var out []string
	var rep Reply
	wg.Add(2)
	go func() {
		defer wg.Done()
		out = a.RunDue(context.Background(), now)
	}()
	go func() {
		defer wg.Done()
		rep, _ = a.CloneForParallelChat().AnswerContext(context.Background(), "explícame la fotosíntesis en detalle", false)
	}()
	wg.Wait()
	if len(out) != 1 || !strings.Contains(out[0], "respuesta del modelo falso") {
		t.Fatalf("RunDue no entregó su trabajo: %v", out)
	}
	if !strings.Contains(rep.Text, "respuesta del modelo falso") {
		t.Fatalf("turno simultáneo sin respuesta: %+v", rep)
	}
	if a.turnDepth != 0 || a.turnCtx != nil || a.currentSession != nil {
		t.Fatalf("estado de turno del base quedó cruzado: depth=%d ctx=%v sess=%v",
			a.turnDepth, a.turnCtx, a.currentSession)
	}
}

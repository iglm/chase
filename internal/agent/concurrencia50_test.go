package agent

// Frente P2 (2026-12-17): 50 usuarios concurrentes de verdad —
// goroutines con barrera de salida, sesiones distintas por canal,
// confirmaciones armadas/consumidas en paralelo. Marcador buscado:
// 50/50 confirman solo lo suyo, 0 cruces (orden ajena, otro canal,
// otro principal, otra sesión), 0 reservas duplicadas/compartidas,
// 0 pérdida (sesiones, filita e inbox completos). Sin red ni modelo:
// la orden confirmable es «crea carpeta X» (manos locales, pregunta
// primero) sobre un home temporal.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/inbox"
	"github.com/iglm/chase/internal/localhands"
	"github.com/iglm/chase/internal/session"
)

const concurrenciaN = 50

func agenteConcurrencia(t *testing.T, home string) *Agent {
	t.Helper()
	t.Setenv("CHASE_PERMISSIONS", "")
	t.Setenv("CHASE_LOCAL_HANDS", "")
	dir := t.TempDir()
	return &Agent{
		Cerebro:    dir,
		LocalHands: &localhands.Hands{Roots: []string{home}, Home: home},
		Sessions:   session.New(filepath.Join(dir, "sessions.json")),
		Ledger:     budget.NewLedger(filepath.Join(dir, "ledger.jsonl")),
		LedgerPath: filepath.Join(dir, "ledger.jsonl"),
		Limits:     budget.Limits{MaxPerDay: 100_000_000},
	}
}

func sesionConcurrencia(i int) string {
	canales := []string{"telegram", "whatsapp", "api", "desktop"}
	canal := canales[i%len(canales)]
	if canal == "desktop" {
		return fmt.Sprintf("desktop:chat%02d", i)
	}
	return fmt.Sprintf("%s:usuario%02d", canal, i)
}

// faseConcurrente suelta las 50 goroutines a la vez y recoge el
// error de cada usuario por índice (nunca se mezclan resultados).
func faseConcurrente(t *testing.T, fn func(i int) error) {
	t.Helper()
	errs := make([]error, concurrenciaN)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < concurrenciaN; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = fn(i)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("usuario %02d (%s): %v", i, sesionConcurrencia(i), err)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
}

func TestConcurrencia50ConfirmacionesSinCruceNiPerdida(t *testing.T) {
	home := t.TempDir()
	base := agenteConcurrencia(t, home)
	carpeta := func(i int) string { return fmt.Sprintf("Carpeta%02d", i) }
	orden := func(i int) string { return "crea carpeta " + carpeta(i) }
	turno := func(i int, msg string) (Reply, error) {
		// Ruta real de desktop/API: un clon por petición concurrente.
		return base.CloneForParallelChat().AnswerInSession(sesionConcurrencia(i), msg, false)
	}

	// Fase A: los 50 piden a la vez; cada uno arma SOLO su pendiente
	// y nada se ejecuta todavía.
	faseConcurrente(t, func(i int) error {
		rep, err := turno(i, orden(i))
		if err != nil {
			return err
		}
		if !strings.Contains(rep.Text, "confirma: "+orden(i)) {
			return fmt.Errorf("no preguntó por lo suyo: %q", rep.Text)
		}
		if _, err := os.Stat(filepath.Join(home, carpeta(i))); !os.IsNotExist(err) {
			return fmt.Errorf("se ejecutó sin confirmar")
		}
		return nil
	})

	// Fase B: cruce en caliente. Cada uno intenta confirmar la orden
	// del vecino desde su sesión: debe frenar y NO quemar el
	// pendiente ajeno (la fase C lo prueba ejecutando).
	faseConcurrente(t, func(i int) error {
		vecino := (i + 1) % concurrenciaN
		rep, err := turno(i, "confirma: "+orden(vecino))
		if err != nil {
			return err
		}
		if !strings.Contains(rep.Text, "esperando confirmación") {
			return fmt.Errorf("confirmó la orden ajena %q: %q", orden(vecino), rep.Text)
		}
		return nil
	})

	// Identidad completa: mismo principal por otro canal, otro
	// principal por el mismo canal y otra sesión del mismo
	// principal+canal tampoco consumen el pendiente.
	for i := 0; i < concurrenciaN; i++ {
		id := identidadDesdeID(sesionConcurrencia(i))
		variantes := []confirmIdentity{
			{principal: id.principal, canal: "otrocanal", sesion: "otrocanal:" + id.principal},
			{principal: id.principal + "x", canal: id.canal, sesion: id.canal + ":" + id.principal + "x"},
			{principal: id.principal, canal: id.canal, sesion: id.sesion + "-otra"},
		}
		for _, v := range variantes {
			if consumePendingConfirm(v, orden(i)) {
				t.Fatalf("usuario %02d: identidad %+v consumió un pendiente ajeno", i, v)
			}
		}
	}

	// Fase C: los 50 confirman lo suyo a la vez; 50/50 ejecutan.
	faseConcurrente(t, func(i int) error {
		rep, err := turno(i, "confirma: "+orden(i))
		if err != nil {
			return err
		}
		if strings.Contains(rep.Text, "Presupuesto de reserva agotado") {
			return fmt.Errorf("reserva duplicada/colisionada frenó el turno: %q", rep.Text)
		}
		if !strings.Contains(rep.Text, "Carpeta creada") || !strings.Contains(rep.Text, carpeta(i)) {
			return fmt.Errorf("no ejecutó lo suyo: %q", rep.Text)
		}
		if st, err := os.Stat(filepath.Join(home, carpeta(i))); err != nil || !st.IsDir() {
			return fmt.Errorf("carpeta propia no existe: %v", err)
		}
		return nil
	})

	// Fase D: repetir el «confirma:» no re-ejecuta (un solo uso).
	faseConcurrente(t, func(i int) error {
		rep, err := turno(i, "confirma: "+orden(i))
		if err != nil {
			return err
		}
		if !strings.Contains(rep.Text, "esperando confirmación") {
			return fmt.Errorf("segundo uso no frenó: %q", rep.Text)
		}
		return nil
	})

	// Sin pérdida ni mezcla de hilos: 50 sesiones, cada una con sus
	// turnos y solo su carpeta.
	if got := len(base.Sessions.List()); got != concurrenciaN {
		t.Fatalf("sesiones vivas=%d, quiero %d (pérdida por poda o mezcla)", got, concurrenciaN)
	}
	for i := 0; i < concurrenciaN; i++ {
		sess := base.Sessions.Get(sesionConcurrencia(i))
		if sess == nil {
			t.Fatalf("usuario %02d: sesión perdida", i)
		}
		hilo := sess.Describe()
		if !strings.Contains(hilo, "Carpeta creada") || !strings.Contains(hilo, carpeta(i)) {
			t.Errorf("usuario %02d: su hilo no trae su carpeta creada:\n%s", i, hilo)
		}
		// La orden ajena sí aparece en su hilo porque él mismo la
		// tecleó en la fase B; lo prohibido es que aparezca creada.
		if vecino := carpeta((i + 1) % concurrenciaN); strings.Contains(hilo, "Carpeta creada:") &&
			strings.Contains(hilo, filepath.Join(home, vecino)) {
			t.Errorf("usuario %02d: su hilo trae creada la carpeta ajena %s:\n%s", i, vecino, hilo)
		}
		if len(sess.Turns) != 4 {
			t.Errorf("usuario %02d: turnos en hilo=%d, quiero 4 (pérdida)", i, len(sess.Turns))
		}
	}

	// Sin reservas duplicadas ni compartidas: un solo ledger de
	// reserva para todos los clones, 200 turnos liquidados
	// (4 fases × 50), nada quedado reservado.
	if base.reserva == nil {
		t.Fatal("la reserva quedó por clon (base sin ledger compartido): 50 presupuestos, no uno")
	}
	spent, reserved, _ := base.reserva.Snapshot()
	if spent.Calls != 4*concurrenciaN || reserved.Calls != 0 || reserved.Tokens != 0 {
		t.Fatalf("reserva: gastado=%+v reservado=%+v, quiero %d llamadas y 0 reservado",
			spent, reserved, 4*concurrenciaN)
	}
}

func TestConcurrencia50FilitaSinCruceNiPerdida(t *testing.T) {
	home := t.TempDir()
	base := agenteConcurrencia(t, home)

	var mu sync.Mutex
	entregas := map[string][]Reply{}
	f := NewFilita(base, filepath.Join(t.TempDir(), "filita.json"), func(chat string, rep Reply) {
		mu.Lock()
		entregas[chat] = append(entregas[chat], rep)
		mu.Unlock()
	})

	faseConcurrente(t, func(i int) error {
		chat := fmt.Sprintf("telegram:filita%02d", i)
		orden := fmt.Sprintf("crea carpeta Filita%02d", i)
		f.Submit(chat, chat, orden, false)
		if !f.WaitIdle(chat, 30*time.Second) {
			return fmt.Errorf("filita no drenó al armar: %s", f.Status(chat))
		}
		f.Submit(chat, chat, "confirma: "+orden, false)
		if !f.WaitIdle(chat, 30*time.Second) {
			return fmt.Errorf("filita no drenó al confirmar: %s", f.Status(chat))
		}
		if st, err := os.Stat(filepath.Join(home, fmt.Sprintf("Filita%02d", i))); err != nil || !st.IsDir() {
			return fmt.Errorf("carpeta de filita no existe: %v", err)
		}
		return nil
	})

	mu.Lock()
	defer mu.Unlock()
	if len(entregas) != concurrenciaN {
		t.Fatalf("chats con entrega=%d, quiero %d", len(entregas), concurrenciaN)
	}
	for i := 0; i < concurrenciaN; i++ {
		chat := fmt.Sprintf("telegram:filita%02d", i)
		propia := fmt.Sprintf("Filita%02d", i)
		ajena := fmt.Sprintf("Filita%02d", (i+1)%concurrenciaN)
		creada := false
		for _, rep := range entregas[chat] {
			if strings.Contains(rep.Text, ajena) {
				t.Errorf("chat %s recibió texto ajeno %s: %q", chat, ajena, rep.Text)
			}
			if strings.Contains(rep.Text, "Carpeta creada") && strings.Contains(rep.Text, propia) {
				creada = true
			}
		}
		if !creada {
			t.Errorf("chat %s nunca recibió su confirmación ejecutada: %+v", chat, entregas[chat])
		}
	}
}

func TestConcurrencia50InboxSinDuplicadosNiPerdida(t *testing.T) {
	store, err := inbox.Open(t.TempDir(), inbox.Options{})
	if err != nil {
		t.Fatal(err)
	}
	// 50 mensajes únicos, cada uno re-entregado a la vez por el
	// canal (mismo canal+id externo): 50 creados, 50 deduplicados.
	creados := make([]int, concurrenciaN)
	faseConcurrente(t, func(i int) error {
		chat := fmt.Sprintf("telegram:inbox%02d", i)
		for intento := 0; intento < 2; intento++ {
			_, created, err := store.Enqueue("telegram", fmt.Sprintf("ext-%02d", i), chat,
				fmt.Sprintf("mensaje %02d", i))
			if err != nil {
				return err
			}
			if created {
				creados[i]++
			}
		}
		return nil
	})
	for i, n := range creados {
		if n != 1 {
			t.Fatalf("mensaje %02d creado %d veces, quiero 1", i, n)
		}
	}
	// Reclamar y completar los 50 en paralelo: cada chat el suyo,
	// ninguno dos veces, ninguno perdido.
	reclamados := make([]string, concurrenciaN)
	faseConcurrente(t, func(i int) error {
		msg, ok, err := store.ClaimNext(fmt.Sprintf("telegram:inbox%02d", i))
		if err != nil || !ok {
			return fmt.Errorf("claim: ok=%v err=%v", ok, err)
		}
		reclamados[i] = msg.ID
		return store.Complete(msg.ID)
	})
	vistos := map[string]int{}
	for _, id := range reclamados {
		vistos[id]++
	}
	if len(vistos) != concurrenciaN {
		t.Fatalf("reclamados únicos=%d, quiero %d", len(vistos), concurrenciaN)
	}
	st, err := store.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if st.Done != concurrenciaN || st.Pending != 0 || st.Processing != 0 {
		t.Fatalf("inbox final=%+v, quiero %d done y nada pendiente", st, concurrenciaN)
	}
}

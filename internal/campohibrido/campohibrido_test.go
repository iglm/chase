package campohibrido

import (
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/offlinesync"
)

func TestDecidirLocalPrimero(t *testing.T) {
	casos := []struct {
		s    Senales
		want Ruta
	}{
		{Senales{Determinista: true}, RutaDeterminista},
		{Senales{EnLinea: true, NubeOK: true, ModeloLocal: true}, RutaNube},
		{Senales{ModeloLocal: true}, RutaLocal},
		{Senales{EnLinea: true, ModeloLocal: true}, RutaLocal}, // nube caída
		{Senales{}, RutaCampo},
	}
	for _, c := range casos {
		if got := Decidir(c.s); got != c.want {
			t.Fatalf("%+v: %s != %s", c.s, got, c.want)
		}
	}
}

func TestConsumoAtomicoUnSoloUso(t *testing.T) {
	q, err := OpenQueue(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req, err := q.Crear("sms", "+573001112233", "hola", "sms de prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.Consumir(req.ID, "sms", "+573001112233", "hola"); err == nil {
		t.Fatal("consumir sin aprobar debe fallar")
	}
	if _, err := q.Aprobar(req.ID, "dueno"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Consumir(req.ID, "sms", "+573001112233", "otro texto"); err == nil {
		t.Fatal("digest distinto debe rechazar replay")
	}
	var wg sync.WaitGroup
	ganadores := make(chan bool, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := q.Consumir(req.ID, "sms", "+573001112233", "hola")
			ganadores <- err == nil
		}()
	}
	wg.Wait()
	close(ganadores)
	n := 0
	for g := range ganadores {
		if g {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("ganadores=%d, want 1", n)
	}
}

func TestNotificacionNuncaApruebaSolaYPruneSeguro(t *testing.T) {
	avisos := 0
	chain := ChainApprover{NotificacionApprover{Avisar: func(ApprovalRequest) { avisos++ }}}
	if chain.Decidir(ApprovalRequest{ID: "x"}) || avisos != 1 {
		t.Fatal("la notificación avisa pero nunca aprueba sola")
	}
	q, _ := OpenQueue(t.TempDir())
	req, _ := q.Crear("llamada", "+573001112233", "", "")
	if borradas, err := q.Prune(0); err != nil || borradas != 0 {
		t.Fatalf("prune no toca pendientes: %d %v", borradas, err)
	}
	_, _ = q.Rechazar(req.ID, "dueno")
	q.Now = func() time.Time { return time.Now().Add(48 * time.Hour) }
	if borradas, err := q.Prune(24 * time.Hour); err != nil || borradas != 1 {
		t.Fatalf("prune terminal vieja: %d %v", borradas, err)
	}
}

func TestNotaGPSYSyncAlReconectar(t *testing.T) {
	store, err := offlinesync.Open(t.TempDir(), offlinesync.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, creada, err := EncolarNota(store, "roya en lote 3"); err != nil || !creada {
		t.Fatalf("nota: %v %v", creada, err)
	}
	if _, creada, _ := EncolarNota(store, "roya en lote 3"); creada {
		t.Fatal("misma nota no duplica")
	}
	if _, _, err := EncolarGPS(store, 4.5, -75.7); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	if _, hizo, _ := SincronizarAlReconectar(store, dest, func() bool { return false }); hizo {
		t.Fatal("sin señal no sincroniza")
	}
	rep, hizo, err := SincronizarAlReconectar(store, dest, func() bool { return true })
	if err != nil || !hizo || rep.Sent != 2 {
		t.Fatalf("sync: %+v %v %v", rep, hizo, err)
	}
	rep2, _, _ := SincronizarAlReconectar(store, dest, func() bool { return true })
	if rep2.Sent != 0 {
		t.Fatalf("re-sync no duplica: %+v", rep2)
	}
}

func TestLocalorchTolerante(t *testing.T) {
	ll, ok := ParsearLlamada("claro, uso esto:\n```json\n{\"tool\":\"suma\",\"args\":{\"a\":2,\"b\":\"3\"}}\n```")
	if !ok || ll.Herramienta != "suma" || ll.Args["a"] != "2" || ll.Args["b"] != "3" {
		t.Fatalf("parser tolerante: %+v %v", ll, ok)
	}
	if _, ok := ParsearLlamada("sin llamada aquí"); ok {
		t.Fatal("texto libre no es llamada")
	}
	orden := OrdenRouter([]string{"proveedor-a", "local", "proveedor-b"})
	if orden[0] != "local" || orden[1] != "proveedor-a" || orden[2] != "proveedor-b" {
		t.Fatal("orden router genérico local→catálogo vivo")
	}
}

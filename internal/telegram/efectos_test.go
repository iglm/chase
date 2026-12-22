package telegram

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// Servidor falso que cuenta sendMessage y corta la conexión sin
// responder (el mensaje pudo salir): el trozo queda en
// cuarentena y ni el reintento ni el replay lo reenvían.
func TestDeliverChunkAmbiguoNoSeReintenta(t *testing.T) {
	var recibidos atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recibidos.Add(1)
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("sin hijacker")
			return
		}
		conn, _, err := hj.Hijack()
		if err == nil {
			_ = conn.Close() // corte sin respuesta: desenlace incierto
		}
	}))
	defer srv.Close()

	ef, err := efectos.Open(filepath.Join(t.TempDir(), "efectos"), efectos.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{
		cfg:     Config{Token: "x", APIBase: srv.URL, HTTP: &http.Client{Timeout: 5 * time.Second}},
		efectos: ef,
	}
	b.log = log.New(io.Discard, "", 0)
	if b.deliverChunkID(123, "hola", "turno-1\x000") {
		t.Fatal("un envío ambiguo no puede declararse entregado")
	}
	if n := recibidos.Load(); n != 1 {
		t.Fatalf("sendMessage recibidos=%d, quiero 1 (sin reintento ciego)", n)
	}
	// Replay tras reinicio con el mismo trozo: sigue sin reenviar.
	if b.deliverChunkID(123, "hola", "turno-1\x000") {
		t.Fatal("el replay no debe reenviar un trozo en cuarentena")
	}
	if n := recibidos.Load(); n != 1 {
		t.Fatalf("tras replay recibidos=%d, quiero 1", n)
	}
	cuarentena, err := ef.Cuarentena()
	if err != nil || len(cuarentena) != 1 {
		t.Fatalf("cuarentena=%v err=%v", cuarentena, err)
	}
}

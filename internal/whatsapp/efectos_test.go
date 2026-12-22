package whatsapp

import (
	"errors"
	"io"
	"log"
	"path/filepath"
	"testing"

	"github.com/iglm/chase/internal/efectos"
)

type senderAmbiguo struct{ envios int }

func (s *senderAmbiguo) Send(_, _ string) error {
	s.envios++
	return errors.New("timeout del transporte")
}

// Un envío ambiguo queda en cuarentena con evidencia y el error
// que sube es de cuarentena: nadie reenvía la respuesta a ciegas.
func TestSendReplyAmbiguoCuarentena(t *testing.T) {
	ef, err := efectos.Open(filepath.Join(t.TempDir(), "efectos"), efectos.Options{})
	if err != nil {
		t.Fatal(err)
	}
	sender := &senderAmbiguo{}
	ch := &Channel{Sender: sender, efectos: ef, log: log.New(io.Discard, "", 0)}
	err = ch.sendReply("+573001234567", "hola")
	if !errors.Is(err, efectos.ErrCuarentena) {
		t.Fatalf("quiero ErrCuarentena: %v", err)
	}
	if sender.envios != 1 {
		t.Fatalf("envíos=%d, quiero 1", sender.envios)
	}
	cuarentena, err := ef.Cuarentena()
	if err != nil || len(cuarentena) != 1 {
		t.Fatalf("cuarentena=%v err=%v", cuarentena, err)
	}
}

package termuxapi

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/iglm/chase/internal/efectos"
)

// runnerSMS cuenta envíos reales; el primero «sale» pero el
// subproceso reporta timeout, y la sonda (sms-lista sent) lo ve.
type runnerSMS struct {
	envios  int
	enviado bool
}

func (r *runnerSMS) Ejecutar(_ context.Context, binario string, _ []string) ([]byte, error) {
	switch binario {
	case "termux-sms-send":
		r.envios++
		r.enviado = true
		return nil, errors.New("timeout del subproceso")
	case "termux-sms-list":
		if r.enviado {
			return []byte(`[{"number":"+573001234567","body":"hola"}]`), nil
		}
		return []byte(`[]`), nil
	}
	return []byte(`{}`), nil
}

// SMS con timeout tras enviar: la sonda confirma y el reintento
// con la misma aprobación no manda un segundo SMS.
func TestSMSConWALNoDuplicaTrasTimeout(t *testing.T) {
	t.Setenv("CHASE_TERMUX_AUDITORIA", filepath.Join(t.TempDir(), "auditoria.ndjson"))
	ef, err := efectos.Open(filepath.Join(t.TempDir(), "efectos"), efectos.Options{})
	if err != nil {
		t.Fatal(err)
	}
	r := &runnerSMS{}
	c := Cliente{Runner: r, Efectos: ef}
	ctx := context.Background()
	if _, err := c.EjecutarConfirmadoConID(ctx, true, "aprobacion-abc", "sms-enviar", "-n", "+573001234567", "hola"); err != nil {
		t.Fatalf("la sonda debió confirmar el SMS: %v", err)
	}
	if _, err := c.EjecutarConfirmadoConID(ctx, true, "aprobacion-abc", "sms-enviar", "-n", "+573001234567", "hola"); err != nil {
		t.Fatalf("reintento con la misma aprobación: %v", err)
	}
	if r.envios != 1 {
		t.Fatalf("envíos=%d, quiero 1", r.envios)
	}
	e, ok, err := ef.Get("aprobacion-abc")
	if err != nil || !ok || e.Estado != efectos.Confirmed {
		t.Fatalf("asiento: %+v ok=%v %v", e, ok, err)
	}
}

package termuxapi

import (
	"context"
	"strings"
	"testing"
)

type runnerFalso struct {
	ultimoBinario string
	ultimosArgs   []string
	salida        string
}

func (r *runnerFalso) Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error) {
	r.ultimoBinario, r.ultimosArgs = binario, args
	return []byte(r.salida), nil
}

func TestAllowlistYParseo(t *testing.T) {
	rf := &runnerFalso{salida: `{"latitude":4.4,"longitude":-75.9,"altitude":1500,"accuracy":5,"provider":"gps"}`}
	c := Cliente{Runner: rf}
	u, err := c.Ubicacion(context.Background())
	if err != nil || u.Latitud != 4.4 || u.Longitud != -75.9 {
		t.Fatalf("ubicación %+v err=%v", u, err)
	}
	if rf.ultimoBinario != "termux-location" {
		t.Fatalf("binario ejecutado: %s", rf.ultimoBinario)
	}
	// Fuera de allowlist: no se ejecuta.
	if _, err := c.Ejecutar(context.Background(), "termux-sms-send"); err == nil {
		t.Fatal("comando no declarado debe rechazarse")
	}
	if _, err := c.Ejecutar(context.Background(), "rm"); err == nil {
		t.Fatal("rm no está en la allowlist")
	}
	// Argumentos no declarados / inyección.
	if _, err := c.Ejecutar(context.Background(), "ubicacion", "-p", "gps; rm -rf /"); err == nil {
		t.Fatal("proveedor con inyección debe rechazarse")
	}
	if _, err := c.Ejecutar(context.Background(), "bateria", "--extra"); err == nil {
		t.Fatal("batería no admite argumentos")
	}
	if err := c.Notificar(context.Background(), "Lluvia", "12 mm en el lote"); err != nil {
		t.Fatal(err)
	}
	rf.salida = `{"percentage":82,"status":"DISCHARGING","health":"GOOD","plugged":"UNPLUGGED","temperature":28.5}`
	b, err := c.Bateria(context.Background())
	if err != nil || b.Porcentaje != 82 {
		t.Fatalf("batería %+v err=%v", b, err)
	}
	if d := Declarados(); len(d) != 7 || !strings.Contains(strings.Join(d, ","), "ubicacion") {
		t.Fatalf("declarados: %v", d)
	}
}

package termuxapi

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogoCompletoYFrenos(t *testing.T) {
	for _, n := range []string{"foto", "grabar-audio", "ubicacion", "sensor-leer",
		"notificacion", "sms-lista", "sms-enviar", "llamada", "contactos",
		"portapapeles", "portapapeles-escribir", "hablar", "linterna",
		"bateria", "wifi", "wifi-escaneo", "trabajo-programado",
		"despertar", "huella", "volumen", "brillo", "toast"} {
		if _, ok := Info(n); !ok {
			t.Fatalf("falta %s en el catálogo", n)
		}
	}
	if c, _ := Info("sms-enviar"); !c.Freno || c.Permiso != "SMS" {
		t.Fatalf("sms-enviar debe llevar freno y permiso: %+v", c)
	}
	if c, _ := Info("llamada"); !c.Freno {
		t.Fatal("llamada debe llevar freno")
	}
	if c, _ := Info("foto"); !c.PrimerPlano || c.Permiso != "Cámara" {
		t.Fatalf("foto primer plano + permiso: %+v", c)
	}
	if len(Permisos()) < 5 {
		t.Fatalf("permisos declarados: %v", Permisos())
	}
}

func TestValidadoresCerrados(t *testing.T) {
	rf := &runnerFalso{salida: "{}"}
	c := Cliente{Runner: rf}
	malos := []struct {
		nombre string
		args   []string
	}{
		{"foto", []string{"-c", "0", "/tmp/../etc/x.jpg"}},
		{"foto", []string{"relativa.jpg"}},
		{"sms-enviar", []string{"-n", "abc", "hola"}},
		{"llamada", []string{"300; rm"}},
		{"linterna", []string{"quizas"}},
		{"brillo", []string{"999"}},
		{"descarga", []string{"-u", "http://ejemplo.com/x"}},
		{"trabajo-programado", []string{"--script", "/data/x.sh", "--period-ms", "1000"}},
		{"sensor-leer", []string{"-s", "luz;rm", "-n", "1"}},
		{"wifi-activar", []string{"si"}},
	}
	for _, m := range malos {
		if _, err := c.Ejecutar(context.Background(), m.nombre, m.args...); err == nil {
			t.Fatalf("%s %v debió rechazarse", m.nombre, m.args)
		}
	}
	// Freno: sin confirmación del dueño no sale, aunque sea válido.
	if _, err := c.Ejecutar(context.Background(), "sms-enviar", "-n", "+573104739889", "lote 3; listo"); err == nil {
		t.Fatal("sms sin confirmación debió rechazarse por el freno")
	}
	// SMS con punto y coma legítimo sí pasa confirmado (sin shell).
	t.Setenv("CHASE_TERMUX_AUDITORIA", t.TempDir()+"/auditoria.ndjson")
	if _, err := c.EjecutarConfirmado(context.Background(), true, "sms-enviar", "-n", "+573104739889", "lote 3; listo"); err != nil {
		t.Fatalf("sms legítimo rechazado: %v", err)
	}
	if rf.ultimoBinario != "termux-sms-send" {
		t.Fatalf("binario: %s", rf.ultimoBinario)
	}
}

func TestDegradadoHonestoYColaOffline(t *testing.T) {
	if EnTermux() {
		t.Skip("en Termux real la degradación es otra")
	}
	d := Degradado("foto")
	if !strings.Contains(d, "Termux") || !strings.Contains(d, "F-Droid") {
		t.Fatalf("degradado sin guía: %s", d)
	}
	dir := t.TempDir()
	ruta := filepath.Join(dir, "foto-1.jpg")
	if err := os.WriteFile(ruta, []byte("jpeg-falso"), 0o600); err != nil {
		t.Fatal(err)
	}
	e1, creado, err := EncolarOffline(dir, ruta)
	if err != nil || !creado || e1.Hash == "" {
		t.Fatalf("encolar: %+v creado=%v err=%v", e1, creado, err)
	}
	_, creado2, err := EncolarOffline(dir, ruta)
	if err != nil || creado2 {
		t.Fatalf("re-encolar no debe duplicar: creado=%v err=%v", creado2, err)
	}
	n, err := PendientesOffline(dir)
	if err != nil || n != 1 {
		t.Fatalf("pendientes=%d err=%v", n, err)
	}
}

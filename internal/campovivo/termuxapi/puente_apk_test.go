package termuxapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPuenteAPKEjecutaYExigeToken(t *testing.T) {
	var visto puentePeticion
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Chase-Bridge-Token") != "token-sesion" {
			http.Error(w, "sin token", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/estado":
			_ = json.NewEncoder(w).Encode(EstadoPuente{
				TermuxInstalado: true, TermuxAPIInstalado: true, PermisoRunCommand: true})
		case "/ejecutar":
			_ = json.NewDecoder(r.Body).Decode(&visto)
			_ = json.NewEncoder(w).Encode(puenteRespuesta{Stdout: `{"percentage":87}`})
		}
	}))
	defer srv.Close()
	t.Setenv("CHASE_ANDROID_APK", "1")
	t.Setenv("CHASE_TERMUX_BRIDGE_URL", srv.URL)
	t.Setenv("CHASE_TERMUX_BRIDGE_TOKEN", "token-sesion")
	puenteCacheOK = false

	if !EnAPK() || !Disponible() || Via() != "apk-puente" {
		t.Fatalf("vía APK no detectada: apk=%v disponible=%v via=%q", EnAPK(), Disponible(), Via())
	}
	if !PuenteListo(context.Background()) {
		t.Fatal("puente debería reportarse listo")
	}
	c := ClienteReal()
	b, err := c.Bateria(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if b.Porcentaje != 87 || visto.Binario != "termux-battery-status" {
		t.Fatalf("batería=%+v petición=%+v", b, visto)
	}
	// Sin token el puente rechaza: nunca ejecuta a ciegas.
	t.Setenv("CHASE_TERMUX_BRIDGE_TOKEN", "malo")
	if _, err := c.Ejecutar(context.Background(), "bateria"); err == nil ||
		!strings.Contains(err.Error(), "ilegible") && !strings.Contains(err.Error(), "401") {
		// El servidor de prueba devuelve texto plano 401: debe ser error, no salida.
		if err == nil {
			t.Fatal("sin token válido no debe ejecutar")
		}
	}
}

func TestSinPuenteDegradaHonesto(t *testing.T) {
	t.Setenv("CHASE_ANDROID_APK", "1")
	t.Setenv("CHASE_TERMUX_BRIDGE_URL", "")
	if Disponible() && !EnTermux() {
		t.Fatal("sin puente ni Termux no hay vía")
	}
	if d := Degradado("bateria"); !strings.Contains(d, "allow-external-apps") {
		t.Fatalf("degradado APK debe dar la guía del puente: %q", d)
	}
}

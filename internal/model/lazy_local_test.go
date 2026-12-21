package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// Motor perezoso 0.38: EnsureLocal corre antes de construir la
// cadena de intentos y puede publicar el endpoint del motor
// recién arrancado; sin llamada al modelo, no corre.
func TestEnsureLocalAntesDeIntentos(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok local"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	defer srv.Close()
	c := &Client{Provider: "llamacpp", BaseURL: "http://127.0.0.1:9/v1", Cheap: "local"}
	var ensured atomic.Int32
	c.EnsureLocal = func() {
		ensured.Add(1)
		c.SetBaseURL(srv.URL)
		c.AddOfflineFallback(srv.URL, "reserva")
		c.AddOfflineFallback(srv.URL, "reserva") // una sola vez
	}
	if ensured.Load() != 0 {
		t.Fatal("EnsureLocal corrió sin llamada al modelo")
	}
	ans, _, _, err := c.Ask("hola", false, 10)
	if err != nil || ans != "ok local" {
		t.Fatalf("ans=%q err=%v", ans, err)
	}
	if ensured.Load() != 1 || hits.Load() != 1 {
		t.Fatalf("ensured=%d hits=%d", ensured.Load(), hits.Load())
	}
	reservas := 0
	for _, f := range c.Fallbacks {
		if f.Offline {
			reservas++
		}
	}
	if reservas != 1 {
		t.Fatalf("reserva offline duplicada: %d", reservas)
	}
	if !c.Available() || len(c.ChainNames()) == 0 {
		t.Fatal("cliente no disponible tras publicar el motor")
	}
}

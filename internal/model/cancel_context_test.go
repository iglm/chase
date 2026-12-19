package model

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Auditoría de goroutines 2026-12-19: al vencer el plazo, la
// petición HTTP al modelo se cancela de verdad (el servidor ve el
// cierre), no queda goroutine ni socket huérfanos, y el proveedor
// no queda penalizado en el circuit breaker por la cancelación.
func TestAskMessagesContextCancelaSocket(t *testing.T) {
	cancelled := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body) // el proveedor real lee la petición
		select {
		case <-r.Context().Done():
			cancelled <- struct{}{}
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.CloseClientConnections()
	defer srv.Close()
	c := &Client{Provider: "custom", BaseURL: srv.URL, Cheap: "modelo-x"}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, _, err := c.AskMessagesContext(ctx, "sistema", "hola", false, 50)
	if err == nil {
		t.Fatal("debió vencer el plazo")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("la cancelación tardó %s", time.Since(start))
	}
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("el servidor nunca vio el cierre de la conexión")
	}
	for _, ep := range c.attempts(false) {
		if c.breakerOpen(ep) {
			t.Fatal("la cancelación del dueño no debe penalizar al proveedor")
		}
	}
}

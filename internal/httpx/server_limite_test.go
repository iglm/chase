package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// El semáforo responde 503 al saturar en vez de acumular
// goroutines esperando, y libera el cupo al terminar.
func TestLimitConcurrency503AlSaturar(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	h := LimitConcurrency(1, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
	}))
	done := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		done <- rec.Code
	}()
	<-started
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("saturado = %d, esperado 503", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("503 sin Retry-After")
	}
	close(release)
	if code := <-done; code != http.StatusOK {
		t.Fatalf("primera petición = %d", code)
	}
}

func TestServerTimeouts(t *testing.T) {
	srv := Server("127.0.0.1:0", http.NotFoundHandler(), 4)
	if srv.ReadHeaderTimeout != 5*time.Second || srv.IdleTimeout != 120*time.Second || srv.MaxHeaderBytes == 0 {
		t.Fatalf("timeouts = %+v", srv)
	}
}

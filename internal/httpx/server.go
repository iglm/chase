package httpx

// Servidores HTTP residentes acotados (fortalecimiento goroutines
// P1, 2026-12-21): todo servidor de Chase lleva timeouts de
// cabecera/idle y un semáforo de concurrencia con backpressure
// declarado (503 + Retry-After) en vez de acumular goroutines sin
// cota detrás de un cliente lento o una avalancha. El semáforo se
// adquiere ANTES de ejecutar el handler y nunca bloquea: bloquear
// solo movería la cola adentro del proceso.

import (
	"net/http"
	"time"
)

// LimitConcurrency envuelve h con un tope de peticiones en vuelo.
// n<=0 deja el handler intacto. Al saturar responde 503 con
// Retry-After: el cliente reintenta, Chase no acumula trabajo.
func LimitConcurrency(n int, h http.Handler) http.Handler {
	if n <= 0 || h == nil {
		return h
	}
	sem := make(chan struct{}, n)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			h.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "Chase está atendiendo el máximo de peticiones; reintenta en un momento", http.StatusServiceUnavailable)
		}
	})
}

// Server construye un http.Server con los timeouts seguros por
// defecto para un residente: cabecera acotada (slow-loris), idle
// acotado (sockets muertos no se acumulan) y cabeceras con tamaño
// máximo. Read/WriteTimeout quedan en cero a propósito: las
// respuestas del modelo y los streams legítimos pueden tardar
// minutos y un WriteTimeout los cortaría a mitad; quien sirve
// solo peticiones cortas (webhook, bridge) los fija encima.
func Server(addr string, h http.Handler, maxConcurrent int) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           LimitConcurrency(maxConcurrent, h),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

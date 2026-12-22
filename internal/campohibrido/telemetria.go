package campohibrido

// Telemetría costo/latencia sin bloquear: canal con búfer, si
// está lleno se descarta la muestra antes que frenar el turno.
// Resumen usage con filtros session/provider.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Muestra struct {
	TS       int64  `json:"ts"`
	Session  string `json:"session,omitempty"`
	Provider string `json:"provider,omitempty"`
	Ruta     string `json:"ruta"`
	Tokens   int    `json:"tokens"`
	Latencia int64  `json:"latencia_ms"`
}

type Telemetria struct {
	ch   chan Muestra
	ruta string
	// Cierre limpio (P1): antes la goroutine escritora vivía
	// para siempre sin forma de pararla ni de vaciar el búfer.
	mu     sync.Mutex
	closed bool
	done   chan struct{}
}

func NuevaTelemetria(dir string) *Telemetria {
	t := &Telemetria{ch: make(chan Muestra, 128), ruta: filepath.Join(dir, "telemetria.ndjson"), done: make(chan struct{})}
	go func() {
		defer close(t.done)
		_ = os.MkdirAll(dir, 0o700)
		for m := range t.ch {
			raw, _ := json.Marshal(m)
			if f, err := os.OpenFile(t.ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
				_, _ = f.Write(append(raw, '\n'))
				_ = f.Close()
			}
		}
	}()
	return t
}

// Registrar nunca bloquea: búfer lleno = muestra descartada.
// Tras Close también descarta (nunca panic por canal cerrado:
// el mutex serializa Registrar contra Close).
func (t *Telemetria) Registrar(m Muestra) {
	if m.TS == 0 {
		m.TS = time.Now().Unix()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	select {
	case t.ch <- m:
	default:
	}
}

// Close vacía el búfer, para la goroutine escritora y espera a
// que termine. Idempotente y seguro en concurrencia.
func (t *Telemetria) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if !t.closed {
		t.closed = true
		close(t.ch)
	}
	t.mu.Unlock()
	<-t.done
}

// ResumenUsage lee la telemetría y resume con filtros opcionales.
func ResumenUsage(dir, session, provider string) (string, error) {
	f, err := os.Open(filepath.Join(dir, "telemetria.ndjson"))
	if err != nil {
		if os.IsNotExist(err) {
			return "Usage: sin muestras todavía 🐶.", nil
		}
		return "", err
	}
	defer f.Close()
	n, tokens := 0, 0
	var latTotal int64
	rutas := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var m Muestra
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		if session != "" && m.Session != session {
			continue
		}
		if provider != "" && !strings.EqualFold(m.Provider, provider) {
			continue
		}
		n++
		tokens += m.Tokens
		latTotal += m.Latencia
		rutas[m.Ruta]++
	}
	media := int64(0)
	if n > 0 {
		media = latTotal / int64(n)
	}
	return fmt.Sprintf("Usage 🐶: %d turno(s), %d tokens, latencia media %d ms, rutas %v (filtros session=%q provider=%q)",
		n, tokens, media, rutas, session, provider), nil
}

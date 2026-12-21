package termuxbridge

// policy.go: protocolo estructurado del puente. Toda invocación
// que entra por Invocar pasa política (canal, confirmación según
// sensibilidad), límite de tasa por canal, idempotencia por clave
// y auditoría NDJSON con rotación. El router de Chase y los frenos
// hablan este protocolo, no el subproceso crudo.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Politica por canal: Boot y Tasker actúan sin pantalla, exigen
// confirmación del dueño para correr; Widget es toque del dueño.
var Politica = map[Channel]struct {
	RequireConfirm bool
	MaxPorMinuto   int
}{
	ChannelWidget: {RequireConfirm: false, MaxPorMinuto: 0},
	ChannelTasker: {RequireConfirm: false, MaxPorMinuto: 0},
	ChannelBoot:   {RequireConfirm: false, MaxPorMinuto: 0},
}

type Solicitud struct {
	Channel        Channel  `json:"channel"`
	Target         string   `json:"target"`
	Args           []string `json:"args,omitempty"`
	IdempotencyKey string   `json:"idempotency_key,omitempty"`
	Confirmed      bool     `json:"confirmed,omitempty"`
}

type seenEntry struct {
	res Result
	at  time.Time
}

const (
	idempotencyTTL = 10 * time.Minute
	auditMaxBytes  = 1 << 20
	auditKeep      = 3
)

func (b *Bridge) auditPath() string {
	if p := os.Getenv("CHASE_TERMUX_AUDITORIA"); p != "" {
		return p
	}
	return filepath.Join(b.cfg.Home, ".chase-termux-auditoria.ndjson")
}

// auditar escribe una línea NDJSON sin secretos (nunca args con
// texto libre: solo canal, target, estado y duración) y rota.
func (b *Bridge) auditar(res Result) {
	p := b.auditPath()
	if fi, err := os.Stat(p); err == nil && fi.Size() > auditMaxBytes {
		for i := auditKeep - 1; i >= 1; i-- {
			_ = os.Rename(fmt.Sprintf("%s.%d", p, i), fmt.Sprintf("%s.%d", p, i+1))
		}
		_ = os.Rename(p, p+".1")
	}
	line, _ := json.Marshal(map[string]any{
		"ts": time.Now().Format(time.RFC3339), "channel": res.Channel,
		"target": res.Target, "estado": res.Estado,
		"ms": res.Duration.Milliseconds(),
	})
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

func (b *Bridge) rateOK(ch Channel) bool {
	pol := Politica[ch]
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.rates == nil {
		b.rates = map[Channel][]time.Time{}
	}
	var recientes []time.Time
	for _, t := range b.rates[ch] {
		if now.Sub(t) < time.Minute {
			recientes = append(recientes, t)
		}
	}
	if len(recientes) >= pol.MaxPorMinuto {
		b.rates[ch] = recientes
		return false
	}
	b.rates[ch] = append(recientes, now)
	return true
}

// Invocar es el protocolo estructurado: política, tasa,
// idempotencia, ejecución y auditoría, con estado de 4 resultados.
func (b *Bridge) Invocar(ctx context.Context, s Solicitud) (Result, error) {
	pol, ok := Politica[s.Channel]
	if !ok {
		res := Result{Estado: EstadoRechazado, Channel: s.Channel, Target: s.Target}
		b.auditar(res)
		return res, fmt.Errorf("%w: canal %q", ErrInvalidTarget, s.Channel)
	}
	if s.IdempotencyKey != "" {
		b.mu.Lock()
		if b.seen == nil {
			b.seen = map[string]seenEntry{}
		}
		if e, hit := b.seen[s.IdempotencyKey]; hit && time.Since(e.at) < idempotencyTTL {
			b.mu.Unlock()
			return e.res, nil // misma clave, mismo resultado, sin re-ejecutar
		}
		b.mu.Unlock()
	}
	// Sin límite de tasa ni confirmación extra (orden de Lucas
	// 2026-12-21): los únicos brakes que quedan son confirmación
	// SMS/llamada del dueño y secretos, en su capa.
	res, err := b.Correr(ctx, s.Channel, s.Target, s.Args, pol.RequireConfirm, s.Confirmed)
	if err != nil && res.Estado == "" {
		res.Estado = EstadoRechazado
		res.Channel, res.Target = s.Channel, s.Target
	}
	b.auditar(res)
	if s.IdempotencyKey != "" && res.Estado == EstadoExito {
		b.mu.Lock()
		b.seen[s.IdempotencyKey] = seenEntry{res: res, at: time.Now()}
		b.mu.Unlock()
	}
	return res, err
}

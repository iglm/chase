// Package registro da registro estructurado sobre log/slog (capacidad 119):
// niveles estilo Python logging, formato JSON o texto, redacción de claves
// sensibles y rotación de archivo por tamaño. Solo biblioteca estándar.
package registro

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
)

// Niveles equivalentes a logging de Python.
const (
	Debug   = slog.LevelDebug // 10
	Info    = slog.LevelInfo  // 20
	Warning = slog.LevelWarn  // 30
	Error   = slog.LevelError // 40
)

// ParseLevel acepta nombres de Python/slog: DEBUG, INFO, WARNING/WARN,
// ERROR, CRITICAL.
func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBUG":
		return slog.LevelDebug, nil
	case "INFO":
		return slog.LevelInfo, nil
	case "WARNING", "WARN":
		return slog.LevelWarn, nil
	case "ERROR":
		return slog.LevelError, nil
	case "CRITICAL", "FATAL":
		return slog.LevelError + 4, nil
	}
	return 0, fmt.Errorf("nivel desconocido %q", s)
}

// Config configura el logger.
type Config struct {
	Level     slog.Level
	JSON      bool // true: JSON; false: texto clave=valor
	Writer    io.Writer
	AddSource bool
	// RedactKeys: claves cuyo valor se sustituye por "***" (sin distinción
	// de mayúsculas). Si es nil se usa el conjunto por defecto.
	RedactKeys []string
}

var defaultRedact = []string{"password", "passwd", "token", "secret", "api_key", "apikey", "authorization", "clave"}

// New crea un *slog.Logger con redacción aplicada.
func New(cfg Config) *slog.Logger {
	w := cfg.Writer
	if w == nil {
		w = os.Stderr
	}
	opts := &slog.HandlerOptions{Level: cfg.Level, AddSource: cfg.AddSource}
	var h slog.Handler
	if cfg.JSON {
		h = slog.NewJSONHandler(w, opts)
	} else {
		h = slog.NewTextHandler(w, opts)
	}
	keys := cfg.RedactKeys
	if keys == nil {
		keys = defaultRedact
	}
	set := map[string]bool{}
	for _, k := range keys {
		set[strings.ToLower(k)] = true
	}
	return slog.New(&redactHandler{next: h, keys: set})
}

type redactHandler struct {
	next  slog.Handler
	keys  map[string]bool
	attrs []slog.Attr
	group string
}

func (h *redactHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *redactHandler) Handle(ctx context.Context, r slog.Record) error {
	nr := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	for _, a := range h.attrs {
		nr.AddAttrs(h.redact(a))
	}
	r.Attrs(func(a slog.Attr) bool {
		nr.AddAttrs(h.redact(a))
		return true
	})
	return h.next.Handle(ctx, nr)
}

func (h *redactHandler) redact(a slog.Attr) slog.Attr {
	if h.keys[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "***")
	}
	if a.Value.Kind() == slog.KindGroup {
		group := a.Value.Group()
		out := make([]slog.Attr, len(group))
		for i, g := range group {
			out[i] = h.redact(g)
		}
		return slog.Group(a.Key, attrsToAny(out)...)
	}
	return a
}

func attrsToAny(attrs []slog.Attr) []any {
	out := make([]any, len(attrs))
	for i, a := range attrs {
		out[i] = a
	}
	return out
}

func (h *redactHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	redacted := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		redacted[i] = h.redact(a)
	}
	return &redactHandler{next: h.next, keys: h.keys, attrs: append(append([]slog.Attr{}, h.attrs...), redacted...), group: h.group}
}

func (h *redactHandler) WithGroup(name string) slog.Handler {
	return &redactHandler{next: h.next.WithGroup(name), keys: h.keys, attrs: h.attrs, group: name}
}

// RotatingWriter escribe a un archivo y rota por tamaño conservando
// respaldos .1, .2, ... como RotatingFileHandler de Python.
type RotatingWriter struct {
	Path     string
	MaxBytes int64
	Backups  int
	mu       sync.Mutex
	file     *os.File
	written  int64
}

// Open abre (o crea) el archivo en modo append.
func (w *RotatingWriter) Open() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.openLocked()
}

func (w *RotatingWriter) openLocked() error {
	f, err := os.OpenFile(w.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err == nil {
		w.written = st.Size()
	}
	w.file = f
	return nil
}

func (w *RotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		if err := w.openLocked(); err != nil {
			return 0, err
		}
	}
	if w.MaxBytes > 0 && w.written+int64(len(p)) > w.MaxBytes && w.written > 0 {
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.written += int64(n)
	return n, err
}

func (w *RotatingWriter) rotateLocked() error {
	if err := w.file.Close(); err != nil {
		return err
	}
	for i := w.Backups; i >= 1; i-- {
		src := fmt.Sprintf("%s.%d", w.Path, i-1)
		if i == 1 {
			src = w.Path
		}
		dst := fmt.Sprintf("%s.%d", w.Path, i)
		_ = os.Remove(dst)
		_ = os.Rename(src, dst)
	}
	if w.Backups == 0 {
		_ = os.Remove(w.Path)
	}
	w.written = 0
	return w.openLocked()
}

// Close cierra el archivo.
func (w *RotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

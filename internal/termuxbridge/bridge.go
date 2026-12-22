// Package termuxbridge conecta Chase con los complementos de
// Termux que no son Termux:API: Widget, Tasker y Boot.
//
// Contraste con la instalación real (documentación oficial de
// termux-widget y termux-tasker, revisada 2026-12-21): NO existen
// binarios «termux-widget-run» ni «termux-tasker-emit». El mecanismo
// real es por archivos: Widget descubre scriptlets en ~/.shortcuts
// (primer plano) y ~/.shortcuts/tasks (fondo); Tasker ejecuta
// scripts de ~/.termux/tasker; Boot ejecuta ~/.termux/boot al
// encender. Por eso este puente instala, lista y corre esos
// scriptlets directamente (subproceso declarado, sin shell), y
// emitir un evento hacia Tasker solo ocurre si el dueño configuró
// un envoltorio propio (CHASE_TASKER_EMIT); sin él se declara la
// ausencia, nunca se inventa un binario.
package termuxbridge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/procgroup"
)

var (
	ErrAddonMissing  = errors.New("complemento de termux no disponible")
	ErrInvalidTarget = errors.New("objetivo o argumento no permitido")
	ErrTimeout       = errors.New("tiempo de espera agotado en termux")
	ErrConfirm       = errors.New("confirmacion humana requerida")
)

type Channel string

const (
	ChannelWidget Channel = "widget" // ~/.shortcuts
	ChannelTasker Channel = "tasker" // ~/.termux/tasker
	ChannelBoot   Channel = "boot"   // ~/.termux/boot
)

var validID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type Runner interface {
	LookPath(string) (string, error)
	CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error)
}

type execRunner struct{ max int }

func (r execRunner) LookPath(f string) (string, error) { return exec.LookPath(f) }
func (r execRunner) CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	procgroup.Configurar(cmd)
	var buf bytes.Buffer
	lw := &limited{buf: &buf, max: r.max}
	cmd.Stdout, cmd.Stderr = lw, lw
	err := cmd.Run()
	return buf.Bytes(), err
}

type limited struct {
	buf *bytes.Buffer
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	if l.max <= 0 || l.buf.Len() >= l.max {
		return len(p), nil
	}
	if rem := l.max - l.buf.Len(); len(p) > rem {
		p = p[:rem]
	}
	return l.buf.Write(p)
}

type Config struct {
	Home      string // $HOME de Termux; vacío = os.UserHomeDir
	TaskerBin string // envoltorio del dueño para emitir a Tasker; vacío = no declarado
	Timeout   time.Duration
	MaxOutput int
	Runner    Runner
	// Efectos es el WAL durable (Frente B): una Invocar con
	// IdempotencyKey estable pasa por ahí y un timeout no se
	// re-ejecuta a ciegas tras reinicio. Sin store, la
	// idempotencia en memoria de 10 min sigue como antes.
	Efectos *efectos.Store
}

type Bridge struct {
	cfg   Config
	locks map[Channel]*sync.Mutex // concurrencia por canal, no global
	mu    sync.Mutex
	seen  map[string]seenEntry
	rates map[Channel][]time.Time
}

func (b *Bridge) lockFor(ch Channel) *sync.Mutex {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.locks == nil {
		b.locks = map[Channel]*sync.Mutex{}
	}
	if b.locks[ch] == nil {
		b.locks[ch] = &sync.Mutex{}
	}
	return b.locks[ch]
}

func New(cfg Config) *Bridge {
	if cfg.Home == "" {
		cfg.Home, _ = os.UserHomeDir()
	}
	if cfg.TaskerBin == "" {
		cfg.TaskerBin = os.Getenv("CHASE_TASKER_EMIT")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.Timeout > 60*time.Second {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.MaxOutput <= 0 {
		cfg.MaxOutput = 64 * 1024
	}
	if cfg.Runner == nil {
		cfg.Runner = execRunner{max: cfg.MaxOutput}
	}
	return &Bridge{cfg: cfg}
}

// Dir es la carpeta real que cada complemento descubre.
func (b *Bridge) Dir(ch Channel) (string, error) {
	switch ch {
	case ChannelWidget:
		return filepath.Join(b.cfg.Home, ".shortcuts"), nil
	case ChannelTasker:
		return filepath.Join(b.cfg.Home, ".termux", "tasker"), nil
	case ChannelBoot:
		return filepath.Join(b.cfg.Home, ".termux", "boot"), nil
	}
	return "", fmt.Errorf("%w: canal %q", ErrInvalidTarget, ch)
}

func (b *Bridge) ruta(ch Channel, target string) (string, error) {
	if !validID.MatchString(target) || strings.Contains(target, "..") {
		return "", fmt.Errorf("%w: %q", ErrInvalidTarget, target)
	}
	dir, err := b.Dir(ch)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, target)
	if filepath.Dir(p) != dir {
		return "", fmt.Errorf("%w: fuera de %s", ErrInvalidTarget, dir)
	}
	return p, nil
}

// Instalar deja un scriptlet donde el complemento lo descubre,
// atómico y 0700. El contenido lo aporta el llamador (Chase genera
// los suyos); se rechaza si trae secretos evidentes.
func (b *Bridge) Instalar(ch Channel, target, contenido string) (string, error) {
	p, err := b.ruta(ch, target)
	if err != nil {
		return "", err
	}
	if len(contenido) == 0 || len(contenido) > 64*1024 || strings.ContainsRune(contenido, 0) {
		return "", fmt.Errorf("%w: contenido", ErrInvalidTarget)
	}
	for _, marca := range []string{"api_key=", "API_KEY=", "Bearer ", "ghp_", "sk-"} {
		if strings.Contains(contenido, marca) {
			return "", fmt.Errorf("%w: el scriptlet trae un secreto; las claves viven en chase.env", ErrInvalidTarget)
		}
	}
	if !strings.HasPrefix(contenido, "#!") {
		contenido = "#!/data/data/com.termux/files/usr/bin/bash\n" + contenido
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte(contenido), 0o700); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, p); err != nil {
		return "", err
	}
	return p, nil
}

// Listar enumera scriptlets instalados por canal.
func (b *Bridge) Listar(ch Channel) ([]string, error) {
	dir, err := b.Dir(ch)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.Type().IsRegular() && validID.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// Estado: máquina de 4 resultados, siempre uno de estos.
const (
	EstadoExito     = "exito"
	EstadoFallo     = "fallo"
	EstadoTimeout   = "timeout"
	EstadoRechazado = "rechazado"
)

type Result struct {
	Estado    string
	Channel   Channel
	Target    string
	Output    string
	Truncated bool
	Duration  time.Duration
}

// Correr ejecuta un scriptlet instalado, serializado, con timeout
// y salida acotada. Acciones sensibles exigen confirmación previa
// del dueño (RequireConfirm), nunca automática.
func (b *Bridge) Correr(ctx context.Context, ch Channel, target string, args []string, requireConfirm, confirmed bool) (Result, error) {
	if requireConfirm && !confirmed {
		return Result{}, fmt.Errorf("%w para %s/%s", ErrConfirm, ch, target)
	}
	for _, a := range args {
		if a == "" || len(a) > 512 || strings.ContainsAny(a, "\x00\r\n") {
			return Result{}, fmt.Errorf("%w: argumento", ErrInvalidTarget)
		}
	}
	p, err := b.ruta(ch, target)
	if err != nil {
		return Result{}, err
	}
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return Result{}, fmt.Errorf("%w: scriptlet %s no instalado en %s", ErrAddonMissing, target, filepath.Dir(p))
	}
	lk := b.lockFor(ch)
	lk.Lock()
	defer lk.Unlock()
	callCtx, cancel := context.WithTimeout(ctx, b.cfg.Timeout)
	defer cancel()
	start := time.Now()
	raw, runErr := b.cfg.Runner.CombinedOutput(callCtx, p, args...)
	res := Result{Estado: EstadoExito, Channel: ch, Target: target, Output: strings.TrimSpace(string(raw)),
		Truncated: len(raw) >= b.cfg.MaxOutput, Duration: time.Since(start)}
	if runErr != nil {
		if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			res.Estado = EstadoTimeout
			return res, fmt.Errorf("%w tras %s", ErrTimeout, res.Duration.Round(time.Millisecond))
		}
		res.Estado = EstadoFallo
		return res, fmt.Errorf("fallo %s/%s: %w", ch, target, runErr)
	}
	return res, nil
}

// EmitirTasker dispara un evento hacia Tasker solo mediante el
// envoltorio que el dueño configuró; sin él, ausencia declarada.
func (b *Bridge) EmitirTasker(ctx context.Context, evento string, args []string, confirmed bool) (Result, error) {
	if !confirmed {
		return Result{}, fmt.Errorf("%w para emitir a Tasker", ErrConfirm)
	}
	if !validID.MatchString(evento) {
		return Result{}, fmt.Errorf("%w: evento %q", ErrInvalidTarget, evento)
	}
	if b.cfg.TaskerBin == "" {
		return Result{}, fmt.Errorf("%w: sin envoltorio CHASE_TASKER_EMIT; Tasker dispara a Chase por ~/.termux/tasker, al revés lo configuras tú", ErrAddonMissing)
	}
	exe, err := b.cfg.Runner.LookPath(b.cfg.TaskerBin)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %s", ErrAddonMissing, b.cfg.TaskerBin)
	}
	lk := b.lockFor(ChannelTasker)
	lk.Lock()
	defer lk.Unlock()
	callCtx, cancel := context.WithTimeout(ctx, b.cfg.Timeout)
	defer cancel()
	start := time.Now()
	raw, runErr := b.cfg.Runner.CombinedOutput(callCtx, exe, append([]string{evento}, args...)...)
	res := Result{Estado: EstadoExito, Channel: ChannelTasker, Target: evento, Output: strings.TrimSpace(string(raw)),
		Truncated: len(raw) >= b.cfg.MaxOutput, Duration: time.Since(start)}
	if runErr != nil {
		if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			return res, ErrTimeout
		}
		return res, runErr
	}
	return res, nil
}

// Complementos detecta qué addons hay en el teléfono por sus
// carpetas/binarios conocidos, sin fingir: Float, X11, services,
// backup y sshd se declaran por presencia, no se ejecutan aquí.
func Complementos(home string) map[string]bool {
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	existe := func(p string) bool { _, err := os.Stat(p); return err == nil }
	enPath := func(n string) bool { _, err := exec.LookPath(n); return err == nil }
	return map[string]bool{
		"widget":   existe(filepath.Join(home, ".shortcuts")),
		"tasker":   existe(filepath.Join(home, ".termux", "tasker")),
		"boot":     existe(filepath.Join(home, ".termux", "boot")),
		"float":    enPath("termux-float"),
		"x11":      enPath("termux-x11"),
		"services": enPath("sv") && existe(filepath.Join(home, "..", "usr", "var", "service")),
		"backup":   enPath("termux-backup"),
		"sshd":     enPath("sshd"),
		"api":      enPath("termux-battery-status"),
	}
}

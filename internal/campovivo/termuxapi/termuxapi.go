// Package termuxapi declara Termux:API como subproceso con allowlist:
// solo comandos conocidos, argumentos validados, sin shell. El Runner es
// inyectable para probar sin teléfono; el Runner real usa exec.Command
// con el binario exacto de la allowlist y timeout.
package termuxapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/procgroup"
)

// Comando declarado: binario Termux:API y qué argumentos admite.
type Comando struct {
	Binario     string
	Descripcion string
	// Permiso Android que la persona concede uno a uno en
	// Ajustes > Apps > Termux:API > Permisos ("" = ninguno).
	Permiso string
	// Freno: acción hacia terceros o irreversible en el acto
	// (SMS, llamada). La capa de palabras ordinarias exige
	// confirmación explícita antes de ejecutar.
	Freno bool
	// PrimerPlano: Android exige Termux visible (cámara, micro).
	PrimerPlano bool
	// ValidarArgs revisa los argumentos dados; nil = no admite ninguno.
	ValidarArgs func(args []string) error
}

func sinArgs(args []string) error {
	if len(args) > 0 {
		return errors.New("termuxapi: este comando no admite argumentos")
	}
	return nil
}

var textoSeguro = regexp.MustCompile(`^[^\x00-\x1f]{1,500}$`)

// Allowlist es el conjunto cerrado de comandos declarados. Todo lo que no
// esté aquí no se ejecuta, aunque el binario exista en el teléfono.
var Allowlist = map[string]Comando{
	"ubicacion": {Binario: "termux-location", Descripcion: "GPS del teléfono", Permiso: "Ubicación", ValidarArgs: func(args []string) error {
		// -p provider, -r request: solo valores conocidos
		for i := 0; i < len(args); i += 2 {
			if i+1 >= len(args) {
				return errors.New("termuxapi: argumento sin valor")
			}
			switch args[i] {
			case "-p":
				if args[i+1] != "gps" && args[i+1] != "network" && args[i+1] != "passive" {
					return fmt.Errorf("termuxapi: proveedor %q no declarado", args[i+1])
				}
			case "-r":
				if args[i+1] != "once" && args[i+1] != "last" && args[i+1] != "updates" {
					return fmt.Errorf("termuxapi: request %q no declarado", args[i+1])
				}
			default:
				return fmt.Errorf("termuxapi: opción %q no declarada", args[i])
			}
		}
		return nil
	}},
	"bateria": {Binario: "termux-battery-status", Descripcion: "estado de batería", ValidarArgs: sinArgs},
	"wifi":    {Binario: "termux-wifi-connectioninfo", Descripcion: "wifi actual", Permiso: "Ubicación (Android la exige para leer el SSID)", ValidarArgs: sinArgs},
	"notificacion": {Binario: "termux-notification", Descripcion: "notificación local", Permiso: "Notificaciones", ValidarArgs: func(args []string) error {
		for i := 0; i < len(args); i += 2 {
			if i+1 >= len(args) {
				return errors.New("termuxapi: argumento sin valor")
			}
			if args[i] != "--title" && args[i] != "--content" {
				return fmt.Errorf("termuxapi: opción %q no declarada", args[i])
			}
			if !textoSeguro.MatchString(args[i+1]) {
				return errors.New("termuxapi: texto de notificación inválido")
			}
		}
		return nil
	}},
	"vibrar": {Binario: "termux-vibrate", Descripcion: "vibrar (ms dados)", ValidarArgs: func(args []string) error {
		if len(args) == 0 {
			return nil
		}
		if len(args) == 2 && args[0] == "-d" {
			var ms int
			if _, err := fmt.Sscanf(args[1], "%d", &ms); err != nil || ms < 1 || ms > 5000 {
				return errors.New("termuxapi: duración 1..5000 ms")
			}
			return nil
		}
		return errors.New("termuxapi: solo -d <ms>")
	}},
	"portapapeles": {Binario: "termux-clipboard-get", Descripcion: "leer portapapeles", ValidarArgs: sinArgs},
	"sensores": {Binario: "termux-sensor", Descripcion: "listar sensores", ValidarArgs: func(args []string) error {
		if len(args) == 1 && args[0] == "-l" {
			return nil
		}
		return errors.New("termuxapi: solo -l (listar); lectura continua no declarada")
	}},
}

// Runner ejecuta un binario con argumentos y devuelve stdout.
type Runner interface {
	Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error)
}

// RunnerExec es el runner real: exec sin shell, con timeout del contexto.
type RunnerExec struct{}

func (RunnerExec) Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error) {
	// El binario viene de la allowlist, nunca de texto libre del usuario.
	// Salida acotada: un comando colgado o verborrágico no satura RAM.
	cmd := exec.CommandContext(ctx, binario, args...)
	procgroup.Configurar(cmd)
	var buf bytes.Buffer
	lw := &limitedWriter{buf: &buf, max: MaxSalida}
	cmd.Stdout = lw
	err := cmd.Run()
	return buf.Bytes(), err
}

const MaxSalida = 256 * 1024

type limitedWriter struct {
	buf *bytes.Buffer
	max int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.buf.Len() >= l.max {
		return len(p), nil
	}
	if rem := l.max - l.buf.Len(); len(p) > rem {
		p = p[:rem]
	}
	return l.buf.Write(p)
}

type Cliente struct {
	Runner  Runner
	Timeout time.Duration
	// Efectos es el WAL durable de efectos externos (Frente B):
	// SMS, llamada, NFC y USB pasan por ahí antes de despachar.
	// ClienteReal lo abre perezoso en el directorio por defecto;
	// un Cliente de pruebas sin Efectos ni holder corre directo
	// (declarado: sin WAL no hay protección contra duplicado).
	Efectos *efectos.Store
	holder  *efectosHolder
}

// efectosHolder abre el WAL una sola vez, al primer uso, para
// que construir el cliente de producción no toque disco.
type efectosHolder struct {
	once  sync.Once
	dir   string
	store *efectos.Store
	err   error
}

func (h *efectosHolder) abrir() (*efectos.Store, error) {
	h.once.Do(func() { h.store, h.err = efectos.Open(h.dir, efectos.Options{}) })
	return h.store, h.err
}

// storeEfectos devuelve el WAL del cliente, si tiene uno.
func (c Cliente) storeEfectos() (*efectos.Store, error) {
	if c.Efectos != nil {
		return c.Efectos, nil
	}
	if c.holder != nil {
		return c.holder.abrir()
	}
	if dir := os.Getenv("CHASE_EFECTOS_DIR"); dir != "" {
		return efectos.Open(dir, efectos.Options{})
	}
	return nil, nil
}

// Ejecutar valida contra la allowlist y corre el subproceso declarado.
func (c Cliente) Ejecutar(ctx context.Context, nombre string, args ...string) ([]byte, error) {
	cmd, ok := Allowlist[nombre]
	if !ok {
		return nil, fmt.Errorf("termuxapi: comando %q no está en la allowlist declarada", nombre)
	}
	if cmd.ValidarArgs != nil {
		if err := cmd.ValidarArgs(args); err != nil {
			return nil, err
		}
	}
	// Defensa extra: ningún argumento con metacaracteres de shell (no hay
	// shell, pero un argumento así delata un intento de inyección).
	for _, a := range args {
		if strings.ContainsAny(a, ";|&$`><\n") && !comandosDeTexto[nombre] {
			return nil, fmt.Errorf("termuxapi: argumento %q rechazado", a)
		}
	}
	if c.Runner == nil {
		return nil, errors.New("termuxapi: sin runner declarado")
	}
	if cmd.Freno {
		return nil, fmt.Errorf("termuxapi: %q lleva freno; exige confirmación del dueño (EjecutarConfirmado)", nombre)
	}
	return c.ejecutar(ctx, cmd, args)
}

// colaTermux serializa subprocesos: cámara/micrófono/intents no
// admiten avalancha; un permiso negado cuelga a uno, no a todos.
var colaTermux sync.Mutex

func (c Cliente) ejecutar(ctx context.Context, cmd Comando, args []string) ([]byte, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	colaTermux.Lock()
	defer colaTermux.Unlock()
	out, err := c.Runner.Ejecutar(ctx, cmd.Binario, args)
	if len(out) > MaxSalida {
		out = out[:MaxSalida]
	}
	return out, err
}

// ---------- Parseo de salidas conocidas ----------

type Ubicacion struct {
	Latitud   float64 `json:"latitude"`
	Longitud  float64 `json:"longitude"`
	Altitud   float64 `json:"altitude"`
	Precision float64 `json:"accuracy"`
	Proveedor string  `json:"provider"`
}

func (c Cliente) Ubicacion(ctx context.Context) (Ubicacion, error) {
	b, err := c.Ejecutar(ctx, "ubicacion", "-p", "gps", "-r", "once")
	if err != nil {
		return Ubicacion{}, err
	}
	var u Ubicacion
	if err := json.Unmarshal(b, &u); err != nil {
		return Ubicacion{}, fmt.Errorf("termuxapi: salida de ubicación no es JSON esperado: %w", err)
	}
	if u.Latitud < -90 || u.Latitud > 90 || u.Longitud < -180 || u.Longitud > 180 {
		return Ubicacion{}, errors.New("termuxapi: coordenadas fuera de rango, salida sospechosa")
	}
	return u, nil
}

type Bateria struct {
	Porcentaje  int     `json:"percentage"`
	Estado      string  `json:"status"`
	Salud       string  `json:"health"`
	Enchufada   string  `json:"plugged"`
	Temperatura float64 `json:"temperature"`
}

func (c Cliente) Bateria(ctx context.Context) (Bateria, error) {
	b, err := c.Ejecutar(ctx, "bateria")
	if err != nil {
		return Bateria{}, err
	}
	var bat Bateria
	if err := json.Unmarshal(b, &bat); err != nil {
		return Bateria{}, err
	}
	if bat.Porcentaje < 0 || bat.Porcentaje > 100 {
		return Bateria{}, errors.New("termuxapi: porcentaje de batería fuera de [0,100]")
	}
	return bat, nil
}

func (c Cliente) Notificar(ctx context.Context, titulo, contenido string) error {
	_, err := c.Ejecutar(ctx, "notificacion", "--title", titulo, "--content", contenido)
	return err
}

// Declarados lista los nombres de la allowlist (para mostrar al dueño).
func Declarados() []string {
	out := make([]string, 0, len(Allowlist))
	for k := range Allowlist {
		out = append(out, k)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

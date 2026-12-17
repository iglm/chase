package nucleo

// D11/D55 streaming SSE token a token + medición primer texto;
// D83 modo ligero + medición; D96 accesibilidad; D97 llavero SO (interfaz).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// --- D11/D55 ---
// GeneradorTokens: el agente real lo implementa; aquí va el núcleo SSE.
// Debe respetar ctx (botón Detener) y llamar emitir por token/fragmento.
type GeneradorTokens func(ctx context.Context, emitir func(string) error) error

type EventoSSE struct {
	Tipo  string `json:"tipo"` // token | fin | error
	Texto string `json:"texto,omitempty"`
	// PrimerTextoMS: ms hasta el primer token (solo en fin). D55: meta <2000.
	PrimerTextoMS int64 `json:"primer_texto_ms,omitempty"`
	TotalMS       int64 `json:"total_ms,omitempty"`
	Tokens        int   `json:"tokens,omitempty"`
}

// HandlerChatSSE escribe cada token al instante (Flush), no al final.
func HandlerChatSSE(gen GeneradorTokens) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming no soportado", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no")
		inicio := time.Now()
		var primerTexto time.Duration
		tokens := 0
		emitir := func(t string) error {
			if tokens == 0 {
				primerTexto = time.Since(inicio)
			}
			tokens++
			raw, _ := json.Marshal(EventoSSE{Tipo: "token", Texto: t})
			if _, err := fmt.Fprintf(w, "data: %s\n\n", raw); err != nil {
				return err
			}
			fl.Flush()
			return nil
		}
		err := gen(r.Context(), emitir)
		fin := EventoSSE{Tipo: "fin", PrimerTextoMS: primerTexto.Milliseconds(),
			TotalMS: time.Since(inicio).Milliseconds(), Tokens: tokens}
		if err != nil {
			fin.Tipo = "error"
			fin.Texto = err.Error()
		}
		raw, _ := json.Marshal(fin)
		fmt.Fprintf(w, "data: %s\n\n", raw)
		fl.Flush()
	}
}

// CumplePrimerTexto: veredicto honesto de la meta D55 (<2 s).
func CumplePrimerTexto(e EventoSSE) bool {
	return e.Tokens > 0 && e.PrimerTextoMS < 2000
}

// --- D83: modo ligero + medición arranque/memoria ---
type Modo struct {
	Nombre          string `json:"nombre"` // ligero | normal
	MaxContextoTok  int    `json:"max_contexto_tokens"`
	Concurrencia    int    `json:"concurrencia"`
	Animaciones     bool   `json:"animaciones"`
	Miniaturas      bool   `json:"miniaturas"`
	PrecargaModelos bool   `json:"precarga_modelos"`
}

// ElegirModo: equipo de 4 GB o menos => ligero explícito, no a escondidas.
func ElegirModo(ramGB float64, forzado string) Modo {
	if forzado == "ligero" || (forzado == "" && ramGB > 0 && ramGB <= 4) {
		return Modo{"ligero", 8000, 1, false, false, false}
	}
	return Modo{"normal", 64000, 4, true, true, true}
}

type Medicion struct {
	ArranqueMS   int64   `json:"arranque_ms"`
	HeapMB       float64 `json:"heap_mb"`
	SysMB        float64 `json:"sys_mb"`
	Goroutines   int     `json:"goroutines"`
	Modo         string  `json:"modo"`
	PresupuestoMB float64 `json:"presupuesto_mb"`
	Dentro       bool    `json:"dentro_de_presupuesto"`
}

// Medir toma una foto real de runtime; arranque lo mide el llamador desde
// el inicio del proceso (no se finge). Presupuesto ligero: 256 MB heap.
func Medir(inicioProceso time.Time, modo Modo) Medicion {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	pres := 1024.0
	if modo.Nombre == "ligero" {
		pres = 256
	}
	heap := float64(ms.HeapAlloc) / (1024 * 1024)
	return Medicion{
		ArranqueMS: time.Since(inicioProceso).Milliseconds(),
		HeapMB: heap, SysMB: float64(ms.Sys) / (1024 * 1024),
		Goroutines: runtime.NumGoroutine(), Modo: modo.Nombre,
		PresupuestoMB: pres, Dentro: heap <= pres,
	}
}

// --- D96: accesibilidad (reduced-motion, letra grande) ---
type PreferenciasA11y struct {
	ReducirMovimiento bool    `json:"reducir_movimiento"` // respeta SO o elección
	EscalaLetra       float64 `json:"escala_letra"`       // 1.0 normal, 1.25/1.5 grande
	ContrasteAlto     bool    `json:"contraste_alto"`
}

func (p PreferenciasA11y) Validar() error {
	if p.EscalaLetra < 1.0 || p.EscalaLetra > 2.0 {
		return errors.New("escala de letra fuera de 1.0–2.0")
	}
	return nil
}

// CSS genera las reglas que la UI aplica (espejo en web/nucleo.css).
func (p PreferenciasA11y) CSS() string {
	var b strings.Builder
	fmt.Fprintf(&b, ":root{font-size:%.0f%%}\n", p.EscalaLetra*100)
	if p.ReducirMovimiento {
		b.WriteString("@media (prefers-reduced-motion: reduce){*,*::before,*::after{animation:none!important;transition:none!important;scroll-behavior:auto!important}}\n")
		b.WriteString("html.reducir-movimiento *,html.reducir-movimiento *::before,html.reducir-movimiento *::after{animation:none!important;transition:none!important;scroll-behavior:auto!important}\n")
	}
	if p.ContrasteAlto {
		b.WriteString(":root{--texto:#000;--fondo:#fff;--enlace:#0033cc}\n")
	}
	b.WriteString(":focus-visible{outline:3px solid currentColor;outline-offset:2px}\n")
	return b.String()
}

// ContrasteWCAG ratio entre dos colores #RRGGBB; AA texto normal >= 4.5.
func ContrasteWCAG(hexA, hexB string) (float64, error) {
	la, err := luminancia(hexA)
	if err != nil {
		return 0, err
	}
	lb, err := luminancia(hexB)
	if err != nil {
		return 0, err
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05), nil
}
func luminancia(h string) (float64, error) {
	h = strings.TrimPrefix(h, "#")
	if len(h) != 6 {
		return 0, errors.New("color no es #RRGGBB")
	}
	var rgb [3]float64
	for i := 0; i < 3; i++ {
		var v int
		if _, err := fmt.Sscanf(h[i*2:i*2+2], "%02x", &v); err != nil {
			return 0, err
		}
		c := float64(v) / 255
		if c <= 0.03928 {
			rgb[i] = c / 12.92
		} else {
			rgb[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2], nil
}

// --- D97: llavero del SO, interfaz por plataforma, sin claves reales ---
// La implementación real llama al llavero del SO; aquí solo el contrato,
// el descriptor de plataforma y un almacén de memoria para pruebas
// (declarado no persistente, jamás para claves reales).
type Llavero interface {
	Guardar(servicio, cuenta, secreto string) error
	Leer(servicio, cuenta string) (string, error)
	Borrar(servicio, cuenta string) error
	Descripcion() string
}

type DescriptorLlavero struct {
	Plataforma string // linux | darwin | windows
	Backend    string // Secret Service | Keychain | Credential Manager
	Comando    []string // plantilla; el secreto va por stdin, nunca en argv
}

// DescriptorPara devuelve cómo se conectaría cada SO sin ejecutarlo.
func DescriptorPara(goos string) (DescriptorLlavero, error) {
	switch goos {
	case "linux":
		return DescriptorLlavero{"linux", "Secret Service (libsecret)",
			[]string{"secret-tool", "store", "--label=Chase", "servicio", "{servicio}", "cuenta", "{cuenta}"}}, nil
	case "darwin":
		return DescriptorLlavero{"darwin", "Keychain",
			[]string{"security", "add-generic-password", "-s", "{servicio}", "-a", "{cuenta}", "-w"}}, nil
	case "windows":
		return DescriptorLlavero{"windows", "Credential Manager",
			[]string{"cmdkey", "/generic:{servicio}", "/user:{cuenta}"}}, nil
	}
	return DescriptorLlavero{}, errors.New("plataforma sin llavero definido: " + goos)
}

// LlaveroMemoria solo para pruebas; no persiste y no es un llavero real.
type LlaveroMemoria struct{ datos map[string]string }

func NuevoLlaveroMemoria() *LlaveroMemoria { return &LlaveroMemoria{map[string]string{}} }
func (l *LlaveroMemoria) Guardar(s, c, secreto string) error {
	if s == "" || c == "" || secreto == "" {
		return errors.New("servicio, cuenta y secreto obligatorios")
	}
	l.datos[s+"\x00"+c] = secreto
	return nil
}
func (l *LlaveroMemoria) Leer(s, c string) (string, error) {
	v, ok := l.datos[s+"\x00"+c]
	if !ok {
		return "", errors.New("no está en el llavero")
	}
	return v, nil
}
func (l *LlaveroMemoria) Borrar(s, c string) error {
	delete(l.datos, s+"\x00"+c)
	return nil
}
func (l *LlaveroMemoria) Descripcion() string {
	return "memoria (solo pruebas, no persiste, no usar con claves reales)"
}

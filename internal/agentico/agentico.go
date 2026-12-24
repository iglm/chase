// Package agentico es la capa agéntica en Go para modelos SIN
// capacidades agénticas (Lucas, 2026-12-23, M-386): un modelo
// local pequeño o una API sin tool-calling no necesita saber
// invocar herramientas, porque aquí el modelo solo propone
// texto y Chase ejecuta con seguridad. El planificador es
// determinista (acepta un plan JSON cerrado o líneas
// «HERRAMIENTA nombre {json}» y rechaza todo lo demás), cada
// herramienta vive en una lista blanca con su nivel de riesgo,
// lo consecuente exige aprobación expresa, los pasos
// independientes corren en goroutines acotadas con cancelación
// por contexto y plazos por paso, los scripts Go o de shell
// solo corren autorizados y dentro de una carpeta de alcance
// sin metacaracteres de shell, y al final hay verificación
// posterior con reintento acotado solo para pasos reintentables.
// Nada de esto depende de que el modelo sea «agéntico»: la
// agencia la pone Go, el modelo pone palabras.
package agentico

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/seguridad"
)

// Paso es una unidad del plan propuesto por el modelo.
type Paso struct {
	ID          string         `json:"id"`
	Herramienta string         `json:"herramienta"`
	Args        map[string]any `json:"args,omitempty"`
	DependeDe   []string       `json:"depende_de,omitempty"`
}

// Plan es la propuesta ya parseada y validada en forma.
type Plan struct {
	Objetivo string `json:"objetivo,omitempty"`
	Pasos    []Paso `json:"pasos"`
}

// Herramienta es una capacidad ejecutable por Go. Consecuente
// exige aprobación; Reintentable permite reintento acotado
// (lecturas e idempotentes, nunca escrituras a ciegas).
type Herramienta struct {
	Nombre       string
	Consecuente  bool
	Reintentable bool
	Ejecutar     func(ctx context.Context, args map[string]any) (string, error)
}

// Registro es la lista blanca cerrada de herramientas.
type Registro struct {
	mu sync.RWMutex
	m  map[string]Herramienta
}

func NuevoRegistro(hs ...Herramienta) *Registro {
	r := &Registro{m: map[string]Herramienta{}}
	for _, h := range hs {
		r.Registrar(h)
	}
	return r
}

func (r *Registro) Registrar(h Herramienta) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[h.Nombre] = h
}

func (r *Registro) Buscar(nombre string) (Herramienta, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.m[nombre]
	return h, ok
}

// Nombres devuelve la lista blanca ordenada, para mostrarla.
func (r *Registro) Nombres() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.m))
	for n := range r.m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Limites acota la ejecución: pasos, paralelismo, plazo total,
// plazo por paso, reintentos y tamaño de salida por paso.
type Limites struct {
	MaxPasos      int
	MaxParalelo   int
	PlazoTotal    time.Duration
	PlazoPaso     time.Duration
	MaxReintentos int
	MaxSalida     int
}

// LimitesPorDefecto son cotas seguras para un equipo modesto.
func LimitesPorDefecto() Limites {
	return Limites{MaxPasos: 12, MaxParalelo: 4, PlazoTotal: 2 * time.Minute,
		PlazoPaso: 30 * time.Second, MaxReintentos: 2, MaxSalida: 8000}
}

func (l Limites) normalizar() Limites {
	d := LimitesPorDefecto()
	if l.MaxPasos <= 0 {
		l.MaxPasos = d.MaxPasos
	}
	if l.MaxParalelo <= 0 {
		l.MaxParalelo = d.MaxParalelo
	}
	if l.PlazoTotal <= 0 {
		l.PlazoTotal = d.PlazoTotal
	}
	if l.PlazoPaso <= 0 {
		l.PlazoPaso = d.PlazoPaso
	}
	if l.MaxReintentos < 0 {
		l.MaxReintentos = 0
	}
	if l.MaxSalida <= 0 {
		l.MaxSalida = d.MaxSalida
	}
	return l
}

// ResultadoPaso es la evidencia de un paso ejecutado o frenado.
type ResultadoPaso struct {
	ID          string `json:"id"`
	Herramienta string `json:"herramienta"`
	OK          bool   `json:"ok"`
	Salida      string `json:"salida,omitempty"`
	Error       string `json:"error,omitempty"`
	Intentos    int    `json:"intentos"`
}

// Resultado es el informe completo de la ejecución.
type Resultado struct {
	Objetivo     string          `json:"objetivo,omitempty"`
	Pasos        []ResultadoPaso `json:"pasos"`
	Verificado   bool            `json:"verificado"`
	Verificacion string          `json:"verificacion"`
}

// ParsePropuesta convierte el texto que propuso el modelo en un
// plan cerrado. Acepta JSON {"objetivo":...,"pasos":[...]} o
// líneas «HERRAMIENTA nombre {json}». Cualquier otra cosa se
// rechaza: el texto libre del modelo nunca se ejecuta.
func ParsePropuesta(texto string) (Plan, error) {
	s := strings.TrimSpace(texto)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") {
		var p Plan
		if err := json.Unmarshal([]byte(s), &p); err != nil {
			return Plan{}, fmt.Errorf("la propuesta del modelo no es un plan JSON válido y no se ejecuta nada: %w", err)
		}
		if len(p.Pasos) == 0 {
			// Forma corta de un solo paso: {"herramienta":...,"args":...}
			var paso Paso
			if err := json.Unmarshal([]byte(s), &paso); err == nil && paso.Herramienta != "" {
				p.Pasos = []Paso{paso}
			}
		}
		return validarForma(p)
	}
	var p Plan
	for _, linea := range strings.Split(s, "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}
		if !strings.HasPrefix(strings.ToUpper(linea), "HERRAMIENTA ") {
			return Plan{}, fmt.Errorf("línea de propuesta no reconocida y no se ejecuta nada: %q (se espera JSON de plan o líneas «HERRAMIENTA nombre {json}»)", linea)
		}
		resto := strings.TrimSpace(linea[len("HERRAMIENTA "):])
		nombre, argsTxt, _ := strings.Cut(resto, " ")
		paso := Paso{Herramienta: strings.TrimSpace(nombre)}
		if strings.TrimSpace(argsTxt) != "" {
			if err := json.Unmarshal([]byte(strings.TrimSpace(argsTxt)), &paso.Args); err != nil {
				return Plan{}, fmt.Errorf("argumentos ilegibles para %s y no se ejecuta nada: %w", paso.Herramienta, err)
			}
		}
		p.Pasos = append(p.Pasos, paso)
	}
	return validarForma(p)
}

func validarForma(p Plan) (Plan, error) {
	if len(p.Pasos) == 0 {
		return Plan{}, fmt.Errorf("la propuesta no trae pasos ejecutables; el modelo solo propuso texto y Chase no inventa acciones")
	}
	ids := map[string]bool{}
	for i := range p.Pasos {
		if p.Pasos[i].ID == "" {
			p.Pasos[i].ID = fmt.Sprintf("paso-%d", i+1)
		}
		if ids[p.Pasos[i].ID] {
			return Plan{}, fmt.Errorf("id de paso repetido %q en la propuesta; no se ejecuta nada", p.Pasos[i].ID)
		}
		ids[p.Pasos[i].ID] = true
		if strings.TrimSpace(p.Pasos[i].Herramienta) == "" {
			return Plan{}, fmt.Errorf("el paso %s no nombra herramienta; no se ejecuta nada", p.Pasos[i].ID)
		}
	}
	for _, paso := range p.Pasos {
		for _, dep := range paso.DependeDe {
			if !ids[dep] {
				return Plan{}, fmt.Errorf("el paso %s depende de %q, que no existe en el plan; no se ejecuta nada", paso.ID, dep)
			}
			if dep == paso.ID {
				return Plan{}, fmt.Errorf("el paso %s depende de sí mismo; no se ejecuta nada", paso.ID)
			}
		}
	}
	return p, nil
}

// Aprobador decide si un paso consecuente puede correr. Sin
// aprobador, lo consecuente se frena: fail-closed siempre.
type Aprobador func(paso Paso) bool

// Verificador revisa la evidencia posterior; devuelve si el
// objetivo quedó cumplido y el motivo en español.
type Verificador func(res Resultado) (bool, string)

// Ejecutar corre el plan con goroutines acotadas por niveles de
// dependencia, cancelación por contexto, aprobación para lo
// consecuente, reintento acotado solo en pasos reintentables y
// verificación posterior. Un paso frenado o fallido frena a sus
// dependientes con el motivo declarado, nunca en silencio.
func Ejecutar(ctx context.Context, plan Plan, reg *Registro, aprobar Aprobador, lim Limites, verificar Verificador) Resultado {
	lim = lim.normalizar()
	res := Resultado{Objetivo: plan.Objetivo}
	if len(plan.Pasos) > lim.MaxPasos {
		res.Verificacion = fmt.Sprintf("plan rechazado antes de ejecutar: trae %d pasos y el límite es %d; el modelo debe proponer un plan más corto", len(plan.Pasos), lim.MaxPasos)
		return res
	}
	for _, paso := range plan.Pasos {
		if _, ok := reg.Buscar(paso.Herramienta); !ok {
			res.Verificacion = fmt.Sprintf("plan rechazado antes de ejecutar: la herramienta %q no está en la lista blanca cerrada (%s); el modelo propone, pero solo corre lo autorizado", paso.Herramienta, strings.Join(reg.Nombres(), ", "))
			return res
		}
	}
	ctx, cancel := context.WithTimeout(ctx, lim.PlazoTotal)
	defer cancel()

	hechos := map[string]ResultadoPaso{}
	pendientes := append([]Paso(nil), plan.Pasos...)
	for len(pendientes) > 0 {
		var nivel, resto []Paso
		for _, paso := range pendientes {
			listo := true
			for _, dep := range paso.DependeDe {
				if _, ok := hechos[dep]; !ok {
					listo = false
					break
				}
			}
			if listo {
				nivel = append(nivel, paso)
			} else {
				resto = append(resto, paso)
			}
		}
		if len(nivel) == 0 {
			for _, paso := range resto {
				hechos[paso.ID] = ResultadoPaso{ID: paso.ID, Herramienta: paso.Herramienta,
					Error: "no se ejecutó porque sus dependencias forman un ciclo o nunca quedaron listas"}
			}
			break
		}
		// Nivel en paralelo con semáforo: goroutines acotadas,
		// cancelación compartida y pánico aislado por paso.
		salidas := make([]ResultadoPaso, len(nivel))
		sem := make(chan struct{}, lim.MaxParalelo)
		var wg sync.WaitGroup
		for i, paso := range nivel {
			wg.Add(1)
			go func(i int, paso Paso) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					salidas[i] = ResultadoPaso{ID: paso.ID, Herramienta: paso.Herramienta,
						Error: "cancelado antes de empezar porque el plazo total venció o el dueño canceló"}
					return
				}
				salidas[i] = ejecutarPaso(ctx, paso, hechos, reg, aprobar, lim)
			}(i, paso)
		}
		wg.Wait()
		for _, s := range salidas {
			hechos[s.ID] = s
		}
		pendientes = resto
	}
	for _, paso := range plan.Pasos {
		res.Pasos = append(res.Pasos, hechos[paso.ID])
	}
	if verificar != nil {
		res.Verificado, res.Verificacion = verificar(res)
	} else {
		res.Verificado, res.Verificacion = VerificacionBasica(res)
	}
	return res
}

func ejecutarPaso(ctx context.Context, paso Paso, hechos map[string]ResultadoPaso, reg *Registro, aprobar Aprobador, lim Limites) (out ResultadoPaso) {
	out = ResultadoPaso{ID: paso.ID, Herramienta: paso.Herramienta}
	for _, dep := range paso.DependeDe {
		if d, ok := hechos[dep]; ok && !d.OK {
			out.Error = fmt.Sprintf("no se ejecutó porque su dependencia %s no quedó bien (%s)", dep, d.Error)
			return out
		}
	}
	h, _ := reg.Buscar(paso.Herramienta)
	if h.Consecuente && (aprobar == nil || !aprobar(paso)) {
		out.Error = "frenado por seguridad: es un paso consecuente y no trae aprobación expresa del dueño; el modelo lo propuso, pero Chase no lo ejecuta sin tu sí"
		return out
	}
	intentos := 1
	if h.Reintentable {
		intentos += lim.MaxReintentos
	}
	var ultimo error
	for intento := 1; intento <= intentos; intento++ {
		out.Intentos = intento
		salida, err := func() (salida string, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("la herramienta se cayó y fue aislada sin tumbar a las demás: %v", r)
				}
			}()
			pctx, cancel := context.WithTimeout(ctx, lim.PlazoPaso)
			defer cancel()
			return h.Ejecutar(pctx, paso.Args)
		}()
		if err == nil {
			out.OK = true
			out.Salida = recortar(salida, lim.MaxSalida)
			out.Error = ""
			return out
		}
		ultimo = err
		if ctx.Err() != nil {
			break
		}
	}
	out.Error = ultimo.Error()
	return out
}

// VerificacionBasica es la verificación posterior por defecto:
// todos los pasos bien o el motivo exacto del que frenó.
func VerificacionBasica(res Resultado) (bool, string) {
	if len(res.Pasos) == 0 {
		return false, "no se ejecutó ningún paso; no hay evidencia que verificar"
	}
	for _, p := range res.Pasos {
		if !p.OK {
			return false, fmt.Sprintf("verificación posterior: el paso %s (%s) no quedó bien: %s", p.ID, p.Herramienta, p.Error)
		}
	}
	return true, fmt.Sprintf("verificación posterior: los %d pasos quedaron bien y su evidencia va en el informe", len(res.Pasos))
}

func recortar(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…[salida recortada por límite declarado]"
}

// TextoResultado rinde el informe en español completo.
func TextoResultado(res Resultado) string {
	var b strings.Builder
	if res.Objetivo != "" {
		fmt.Fprintf(&b, "Objetivo propuesto por el modelo: %s\n", res.Objetivo)
	}
	b.WriteString("Chase ejecutó en Go, con lista blanca y límites, lo que el modelo solo propuso en texto:\n")
	for _, p := range res.Pasos {
		if p.OK {
			fmt.Fprintf(&b, "• %s (%s, %d intento(s)): bien. Evidencia: %s\n", p.ID, p.Herramienta, p.Intentos, strings.TrimSpace(p.Salida))
		} else {
			fmt.Fprintf(&b, "• %s (%s, %d intento(s)): no quedó bien. Motivo: %s\n", p.ID, p.Herramienta, p.Intentos, p.Error)
		}
	}
	b.WriteString(res.Verificacion + ".")
	return b.String()
}

// ---- Scripts autorizados en alcance ----

// Script es un programa Go o un comando de shell que el dueño
// autorizó expresamente, confinado a una carpeta de alcance.
type Script struct {
	Tipo       string // "go" | "shell"
	Codigo     string // código Go completo (tipo go)
	Comando    string // comando sin metacaracteres (tipo shell)
	AlcanceDir string // carpeta autorizada; todo corre dentro
	Aprobado   bool   // aprobación expresa del dueño
}

// comandosShellPermitidos es la lista blanca de shell: lectura
// y conteo dentro del alcance, jamás shell libre.
var comandosShellPermitidos = map[string]bool{
	"echo": true, "ls": true, "cat": true, "wc": true,
	"date": true, "pwd": true, "head": true, "tail": true,
}

// EjecutarScript corre el script solo si viene aprobado, dentro
// del alcance, con plazo y salida acotada. Shell nunca pasa por
// «sh -c»: se ejecuta el binario directo con argumentos
// validados y sin metacaracteres, y ninguna ruta puede salir
// del alcance. Go se compila y corre con «go run» en una
// subcarpeta del alcance con entorno mínimo.
func EjecutarScript(ctx context.Context, s Script, lim Limites) (string, error) {
	lim = lim.normalizar()
	if !s.Aprobado {
		return "", fmt.Errorf("script frenado: correr código exige aprobación expresa del dueño para esta pieza; el modelo lo puede proponer, pero no autorizarlo")
	}
	alcance, err := filepath.Abs(s.AlcanceDir)
	if err != nil || s.AlcanceDir == "" {
		return "", fmt.Errorf("script frenado: falta la carpeta de alcance autorizada")
	}
	if st, err := os.Stat(alcance); err != nil || !st.IsDir() {
		return "", fmt.Errorf("script frenado: la carpeta de alcance %s no existe o no es carpeta", alcance)
	}
	ctx, cancel := context.WithTimeout(ctx, lim.PlazoPaso)
	defer cancel()
	switch s.Tipo {
	case "shell":
		return ejecutarShell(ctx, s.Comando, alcance, lim)
	case "go":
		return ejecutarGo(ctx, s.Codigo, alcance, lim)
	default:
		return "", fmt.Errorf("tipo de script no soportado %q: solo «go» o «shell» de lista blanca", s.Tipo)
	}
}

// limitedBuffer acota la salida de un subproceso DURANTE la
// ejecución (A4 de la auditoría Gemini 2026-12-23): antes se leía
// todo con cmd.Output() y se recortaba después, así que un script
// que imprimiera cientos de megabytes tumbaba el proceso por RAM
// antes de vencer el plazo. Aquí el exceso se descarta al vuelo
// (se declara el recorte) y la memoria queda acotada por el límite.
type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func nuevoLimitedBuffer(maxSalida int) *limitedBuffer {
	limit := maxSalida * 4 // runas UTF-8 de hasta 4 bytes
	if maxSalida > 1<<18 || limit <= 0 {
		limit = 1 << 20 // techo duro de 1 MiB por flujo
	}
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	rem := b.limit - b.buf.Len()
	if rem <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		_, _ = b.buf.Write(p[:rem])
		b.truncated = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

func (b *limitedBuffer) String() string {
	if b.truncated {
		return b.buf.String() + "…[salida recortada por límite declarado]"
	}
	return b.buf.String()
}

func ejecutarShell(ctx context.Context, comando, alcance string, lim Limites) (string, error) {
	if strings.ContainsAny(comando, ";|&><$`\\\n") || strings.Contains(comando, "$(") {
		return "", fmt.Errorf("comando frenado: trae metacaracteres de shell y aquí nunca corre shell libre; un solo comando de la lista blanca por vez")
	}
	campos := strings.Fields(comando)
	if len(campos) == 0 {
		return "", fmt.Errorf("comando vacío; no hay nada que ejecutar")
	}
	if !comandosShellPermitidos[campos[0]] {
		return "", fmt.Errorf("comando %q fuera de la lista blanca de shell (%s); lo demás se hace con herramientas de Chase o un script Go aprobado", campos[0], "cat, date, echo, head, ls, pwd, tail, wc")
	}
	for _, arg := range campos[1:] {
		if strings.HasPrefix(arg, "-") {
			// C5 (auditoría Gemini 2026-12-23): una bandera con ruta
			// embebida (--files0-from=/ruta/externa) no se salta la
			// validación: solo pasan banderas simples sin «=», sin
			// «/» y sin «..», y «-» a secas (stdin) queda frenado.
			if arg == "-" || strings.Contains(arg, "=") || strings.Contains(arg, "/") || strings.Contains(arg, "..") {
				return "", fmt.Errorf("bandera %q con ruta o valor compuesto no permitida en shell de lista blanca; nombra la ruta como argumento separado dentro del alcance", arg)
			}
			continue
		}
		// Toda ruta nombrada debe quedar dentro del alcance,
		// resolviendo enlaces simbólicos (C5): un enlace dentro de
		// la carpeta autorizada que apunte fuera no abre la puerta.
		ruta := arg
		if !filepath.IsAbs(ruta) {
			ruta = filepath.Join(alcance, ruta)
		}
		if !seguridad.RutaEnAlcance(ruta, []string{alcance}) {
			return "", fmt.Errorf("ruta %q fuera de la carpeta de alcance autorizada; el script no sale de su corral", arg)
		}
	}
	cmd := exec.CommandContext(ctx, campos[0], campos[1:]...)
	cmd.Dir = alcance
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + alcance}
	out := nuevoLimitedBuffer(lim.MaxSalida)
	errBuf := nuevoLimitedBuffer(lim.MaxSalida)
	cmd.Stdout = out
	cmd.Stderr = errBuf
	if err := cmd.Run(); err != nil {
		if detalle := strings.TrimSpace(errBuf.String()); detalle != "" {
			return "", fmt.Errorf("el comando autorizado falló: %w: %s", err, recortar(detalle, 2000))
		}
		return "", fmt.Errorf("el comando autorizado falló: %w", err)
	}
	return recortar(out.String(), lim.MaxSalida), nil
}

func ejecutarGo(ctx context.Context, codigo, alcance string, lim Limites) (string, error) {
	if !strings.Contains(codigo, "package main") {
		return "", fmt.Errorf("el script Go debe ser un programa completo con «package main»; fragmentos sueltos no se ejecutan")
	}
	dir, err := os.MkdirTemp(alcance, ".script-go-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(codigo), 0o600); err != nil {
		return "", err
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		return "", fmt.Errorf("no hay compilador Go en este equipo para correr el script aprobado; las herramientas internas de Chase siguen disponibles")
	}
	cmd := exec.CommandContext(ctx, goBin, "run", "main.go")
	cmd.Dir = dir
	// GOTOOLCHAIN=local (B1, M-398): el script aprobado nunca
	// dispara la descarga de otra versión de Go por la red; usa
	// el compilador del equipo o falla declarado. La salida ya
	// va acotada durante la ejecución (limitedBuffer, M-393).
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + alcance,
		"GOCACHE=" + filepath.Join(dir, ".gocache"), "GOFLAGS=-mod=mod", "GOPROXY=off",
		"GOTOOLCHAIN=local", "GOWORK=off", "GOENV=off"}
	out := nuevoLimitedBuffer(lim.MaxSalida)
	errBuf := nuevoLimitedBuffer(lim.MaxSalida)
	cmd.Stdout = out
	cmd.Stderr = errBuf
	if err := cmd.Run(); err != nil {
		if detalle := strings.TrimSpace(errBuf.String()); detalle != "" {
			return "", fmt.Errorf("el script Go aprobado falló: %s", recortar(detalle, 2000))
		}
		return "", fmt.Errorf("el script Go aprobado falló: %w", err)
	}
	return recortar(out.String(), lim.MaxSalida), nil
}

// Descripcion explica la capa en español para chat y doctor.
func Descripcion() string {
	return "Capa agéntica de Chase para modelos sin tool-calling: el modelo, sea local de Hugging Face u Ollama o una API sin herramientas nativas, solo propone texto; Chase parsea esa propuesta con un planificador determinista que solo acepta planes cerrados, valida cada paso contra su lista blanca de herramientas, frena lo consecuente hasta tu aprobación expresa, corre los pasos independientes en goroutines acotadas con cancelación y plazos, permite scripts Go o comandos de shell de lista blanca solo autorizados y dentro de una carpeta de alcance, reintenta con tope solo lo reintentable y verifica la evidencia al final antes de declarar el objetivo cumplido. Así un modelo pelado, sin capacidades agénticas, igual trabaja como agente porque la agencia la pone Go y no el modelo."
}

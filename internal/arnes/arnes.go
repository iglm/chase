// Package arnes cosecha Harness² (google-research/harness2, Apache-2.0)
// en Go nativo sin Python: recursión de tarea Propose–Probe–Compose sobre
// ocho componentes editables, y recursión de arnés que persiste lecciones
// con evidencia para guiar ciclos futuros.
//
// Gobierno de la casa, sin excepción: el ciclo produce un candidato en
// cuarentena, nunca activo. Componer no activa; activar exige la compuerta
// de regresión y la palabra humana del registro gobernado
// (internal/autonomia/automejora). Los guardarraíles, scripts y plugins
// jamás se componen solos: quedan pendientes de aprobación humana.
// Ninguna lección entra sin evidencia, y ningún secreto viaja a la
// lección ni al candidato. Solo biblioteca estándar.
package arnes

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/automejora"
	gobernada "github.com/iglm/chase/internal/autonomia/automejora"
)

// Componente es uno de los ocho componentes editables del arnés.
type Componente string

const (
	PromptSistema    Componente = "prompt-sistema"
	Guardarrailes    Componente = "guardarrailes"
	Memoria          Componente = "memoria"
	GuiaHerramientas Componente = "guia-herramientas"
	Subagentes       Componente = "subagentes"
	Skills           Componente = "skills"
	Scripts          Componente = "scripts"
	Plugins          Componente = "plugins"
)

// Componentes en orden canónico.
var Componentes = []Componente{PromptSistema, Guardarrailes, Memoria,
	GuiaHerramientas, Subagentes, Skills, Scripts, Plugins}

func (c Componente) Valido() bool {
	for _, x := range Componentes {
		if x == c {
			return true
		}
	}
	return false
}

// RequiereHumano: componentes que el ciclo nunca compone solo.
func (c Componente) RequiereHumano() bool {
	return c == Guardarrailes || c == Scripts || c == Plugins
}

// Arnes es una foto inmutable de los ocho componentes.
type Arnes struct {
	Contenido map[Componente]string
}

func NuevoArnes(contenido map[Componente]string) Arnes {
	m := make(map[Componente]string, len(Componentes))
	for _, c := range Componentes {
		m[c] = contenido[c]
	}
	return Arnes{Contenido: m}
}

func (a Arnes) Clonar() Arnes { return NuevoArnes(a.Contenido) }

// Hash identifica la foto completa, componente a componente en orden.
func (a Arnes) Hash() string {
	h := sha256.New()
	for _, c := range Componentes {
		fmt.Fprintf(h, "%s\x00%s\x00", c, a.Contenido[c])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Texto serializa el arnés para depositarlo como candidato legible.
func (a Arnes) Texto() string {
	var b strings.Builder
	for _, c := range Componentes {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", c, strings.TrimSpace(a.Contenido[c]))
	}
	return b.String()
}

// Alcance de una edición: invariante (vale para toda tarea) o de dominio.
type Alcance string

const (
	Invariante Alcance = "invariante"
	Dominio    Alcance = "dominio"
)

// Edicion propone reemplazar el contenido de un componente.
type Edicion struct {
	Componente Componente
	Despues    string
	Razon      string
	Alcance    Alcance
}

// Propuesta agrupa ediciones de un editor (modelo o reglas).
type Propuesta struct {
	ID        string
	Ediciones []Edicion
}

// Resultado es la evidencia de ejecutar un arnés en una sonda.
// Sin verdad de terreno: el contraste candidato contra base decide.
type Resultado struct {
	Puntaje   float64 // mayor es mejor, escala del ejecutor
	Errores   []string
	Criticos  []string // errores que vetan componer
	Evidencia []string // referencias verificables (hashes, rutas, conteos)
	Tokens    int
}

// Ejecutor corre un arnés en la sonda del anfitrión. Lo inyecta Chase;
// este paquete nunca ejecuta scripts ni plugins por su cuenta.
type Ejecutor func(ctx context.Context, a Arnes) (Resultado, error)

// Proponente propone ediciones viendo el arnés y las lecciones previas.
type Proponente func(ctx context.Context, a Arnes, lecciones []Leccion) ([]Propuesta, error)

// Contraste es la comparación conductual candidato contra base.
type Contraste struct {
	PropuestaID   string
	Componente    Componente
	Delta         float64
	ErroresNuevos []string
	Evidencia     []string
}

// Leccion persistente: solo con evidencia, encadenada por hash.
type Leccion struct {
	Texto      string     `json:"texto"`
	Componente Componente `json:"componente"`
	Delta      float64    `json:"delta"`
	Evidencia  []string   `json:"evidencia"`
	Creada     time.Time  `json:"creada"`
	PreviaHash string     `json:"previa_hash"`
	Hash       string     `json:"hash"`
}

func (l Leccion) calcularHash() string {
	h := sha256.Sum256([]byte(strings.Join([]string{
		l.Texto, string(l.Componente), fmt.Sprintf("%.6f", l.Delta),
		strings.Join(l.Evidencia, ","), l.PreviaHash,
		l.Creada.UTC().Format(time.RFC3339Nano)}, "\x00")))
	return hex.EncodeToString(h[:])
}

// Composicion es el resultado de un ciclo: candidato en cuarentena,
// nunca activo, con lo adoptado, lo rechazado y lo pendiente humano.
type Composicion struct {
	Candidato        Arnes
	BaseHash         string
	Adoptadas        []Edicion
	Rechazadas       []string // motivos, uno por edición no adoptada
	PendientesHumano []Edicion
	Contrastes       []Contraste
	Lecciones        []Leccion
	Pasos            int
}

var ErrSinEvidencia = errors.New("arnes: lección sin evidencia no se persiste")

// Opciones del ciclo. Los cero son seguros: umbral positivo, k=1.
type Opciones struct {
	K           int     // presupuesto de recursión de tarea
	Paralelo    bool    // true explora ancho; false refina hondo
	UmbralDelta float64 // mejora mínima para adoptar
	MaxParalelo int     // sondas simultáneas acotadas
	Ahora       func() time.Time
}

func (o Opciones) normalizar() Opciones {
	if o.K <= 0 {
		o.K = 1
	}
	if o.UmbralDelta <= 0 {
		o.UmbralDelta = 0.01
	}
	if o.MaxParalelo <= 0 || o.MaxParalelo > 8 {
		o.MaxParalelo = 4
	}
	if o.Ahora == nil {
		o.Ahora = time.Now
	}
	return o
}

// Ciclo ejecuta Propose–Probe–Compose. En paralelo sonda todas las
// propuestas del paso contra la misma base y compone desde la evidencia
// compartida; en secuencial acarrea el arnés compuesto y la evidencia
// acumulada paso a paso. En ningún modo activa el candidato.
func Ciclo(ctx context.Context, base Arnes, proponente Proponente,
	ejecutor Ejecutor, previas []Leccion, op Opciones) (Composicion, error) {
	if proponente == nil || ejecutor == nil {
		return Composicion{}, errors.New("arnes: proponente y ejecutor son obligatorios")
	}
	op = op.normalizar()
	comp := Composicion{Candidato: base.Clonar(), BaseHash: base.Hash()}
	lecciones := append([]Leccion(nil), previas...)

	for paso := 0; paso < op.K; paso++ {
		propuestas, err := proponente(ctx, comp.Candidato, lecciones)
		if err != nil {
			return comp, fmt.Errorf("arnes: proponer paso %d: %w", paso+1, err)
		}
		if len(propuestas) == 0 {
			break
		}
		comp.Pasos++
		baseRes, err := ejecutor(ctx, comp.Candidato)
		if err != nil {
			return comp, fmt.Errorf("arnes: sonda base paso %d: %w", paso+1, err)
		}
		// Aplanar ediciones: cada una se sonda sola contra la base del
		// paso, para que el contraste atribuya el efecto a su edición.
		type trabajo struct {
			prop string
			ed   Edicion
		}
		var trabajos []trabajo
		for _, p := range propuestas {
			for _, ed := range p.Ediciones {
				trabajos = append(trabajos, trabajo{p.ID, ed})
			}
		}
		resultados := make([]Resultado, len(trabajos))
		errores := make([]error, len(trabajos))
		sondar := func(i int) {
			cand := comp.Candidato.Clonar()
			cand.Contenido[trabajos[i].ed.Componente] = trabajos[i].ed.Despues
			resultados[i], errores[i] = ejecutor(ctx, cand)
		}
		if op.Paralelo {
			sem := make(chan struct{}, op.MaxParalelo)
			var wg sync.WaitGroup
			for i := range trabajos {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					select {
					case sem <- struct{}{}:
						defer func() { <-sem }()
					case <-ctx.Done():
						errores[i] = ctx.Err()
						return
					}
					sondar(i)
				}(i)
			}
			wg.Wait()
		} else {
			for i := range trabajos {
				if err := ctx.Err(); err != nil {
					return comp, err
				}
				sondar(i)
			}
		}
		// Componer en orden determinista, no en orden de llegada.
		for i, t := range trabajos {
			ed := t.ed
			switch {
			case !ed.Componente.Valido():
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s: componente desconocido %q", t.prop, ed.Componente))
				continue
			case ed.Componente.RequiereHumano():
				comp.PendientesHumano = append(comp.PendientesHumano, ed)
				continue
			case automejora.Forbidden(ed.Despues) || automejora.Forbidden(ed.Razon):
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s/%s: edición prohibida por freno de la casa", t.prop, ed.Componente))
				continue
			case errores[i] != nil:
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s/%s: sonda falló: %v", t.prop, ed.Componente, errores[i]))
				continue
			}
			res := resultados[i]
			nuevos := erroresNuevos(baseRes.Errores, res.Errores)
			delta := res.Puntaje - baseRes.Puntaje
			comp.Contrastes = append(comp.Contrastes, Contraste{
				PropuestaID: t.prop, Componente: ed.Componente, Delta: delta,
				ErroresNuevos: nuevos, Evidencia: res.Evidencia})
			switch {
			case len(res.Criticos) > 0:
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s/%s: errores críticos en sonda %v", t.prop, ed.Componente, res.Criticos))
			case len(nuevos) > 0:
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s/%s: errores nuevos %v", t.prop, ed.Componente, nuevos))
			case delta < op.UmbralDelta:
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s/%s: delta %.3f bajo umbral %.3f", t.prop, ed.Componente, delta, op.UmbralDelta))
			case len(res.Evidencia) == 0:
				comp.Rechazadas = append(comp.Rechazadas,
					fmt.Sprintf("%s/%s: mejora sin evidencia no se compone", t.prop, ed.Componente))
			default:
				comp.Candidato.Contenido[ed.Componente] = ed.Despues
				comp.Adoptadas = append(comp.Adoptadas, ed)
				lec := Leccion{
					Texto: automejora.Redact(fmt.Sprintf(
						"En %s, «%s» mejoró la sonda en %.3f (%s).",
						ed.Componente, ed.Razon, delta, ed.Alcance)),
					Componente: ed.Componente, Delta: delta,
					Evidencia: append([]string(nil), res.Evidencia...),
					Creada:    op.Ahora()}
				if n := len(lecciones); n > 0 {
					lec.PreviaHash = lecciones[n-1].Hash
				}
				lec.Hash = lec.calcularHash()
				lecciones = append(lecciones, lec)
				comp.Lecciones = append(comp.Lecciones, lec)
			}
		}
		if !op.Paralelo {
			// Secuencial: el siguiente paso propone sobre lo compuesto.
			continue
		}
	}
	return comp, nil
}

func erroresNuevos(base, cand []string) []string {
	enBase := map[string]bool{}
	for _, e := range base {
		enBase[e] = true
	}
	var nuevos []string
	for _, e := range cand {
		if !enBase[e] {
			nuevos = append(nuevos, e)
		}
	}
	sort.Strings(nuevos)
	return nuevos
}

// DepositarEnCuarentena deja el candidato en el registro gobernado:
// nace en cuarentena y solo la compuerta más la palabra humana lo activan.
func (c Composicion) DepositarEnCuarentena(reg *gobernada.Registro,
	skillID, origen string) (*gobernada.Version, error) {
	if len(c.Adoptadas) == 0 {
		return nil, errors.New("arnes: sin ediciones adoptadas no hay candidato que depositar")
	}
	caps := []string{}
	for _, ed := range c.Adoptadas {
		caps = append(caps, "arnes:"+string(ed.Componente))
	}
	return reg.Proponer(skillID, c.Candidato.Texto(), caps, origen)
}

// --- Recursión de arnés: lecciones persistentes con evidencia ---

// AlmacenLecciones es un NDJSON append-only 0600 con cadena de hash.
type AlmacenLecciones struct {
	Ruta string
	mu   sync.Mutex
}

func (a *AlmacenLecciones) Cargar() ([]Leccion, error) {
	f, err := os.Open(a.Ruta)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Leccion
	previa := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		linea := strings.TrimSpace(sc.Text())
		if linea == "" {
			continue
		}
		var l Leccion
		if err := json.Unmarshal([]byte(linea), &l); err != nil {
			return nil, fmt.Errorf("arnes: lección corrupta: %w", err)
		}
		if l.PreviaHash != previa || l.calcularHash() != l.Hash {
			return nil, errors.New("arnes: cadena de hash de lecciones rota")
		}
		if len(l.Evidencia) == 0 {
			return nil, ErrSinEvidencia
		}
		previa = l.Hash
		out = append(out, l)
	}
	return out, sc.Err()
}

// Agregar persiste lecciones nuevas re-encadenando sobre la última en
// disco. Sin evidencia no entra; secretos redactados antes de escribir.
func (a *AlmacenLecciones) Agregar(nuevas []Leccion) ([]Leccion, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	existentes, err := a.Cargar()
	if err != nil {
		return nil, err
	}
	previa := ""
	if n := len(existentes); n > 0 {
		previa = existentes[n-1].Hash
	}
	var guardadas []Leccion
	for _, l := range nuevas {
		if len(l.Evidencia) == 0 {
			return guardadas, ErrSinEvidencia
		}
		l.Texto = automejora.Redact(l.Texto)
		l.PreviaHash = previa
		if l.Creada.IsZero() {
			l.Creada = time.Now()
		}
		l.Hash = l.calcularHash()
		previa = l.Hash
		guardadas = append(guardadas, l)
	}
	if len(guardadas) == 0 {
		return guardadas, nil
	}
	if err := os.MkdirAll(filepath.Dir(a.Ruta), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(a.Ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, l := range guardadas {
		if err := enc.Encode(l); err != nil {
			return nil, err
		}
	}
	return guardadas, f.Sync()
}

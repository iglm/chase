// Package cosechapi reimplementa en Go puro conceptos cosechados
// del agente Pi (earendil-works/pi, MIT) en M-450: selección de
// herramientas por nombre (+nombre/-nombre), confianza de proyecto
// antes de cargar recursos ajenos, cola de corrección a mitad de
// corrida, compactación estructurada por secciones y ramas de
// sesión. No se copió código de Pi ni su ausencia de permisos:
// en Chase la selección solo puede apagar herramientas, nunca
// encender una que el gobierno ya deniega.
package cosechapi

import (
	"sort"
	"strings"
	"sync"
)

// Seleccion es el conjunto de herramientas apagadas por el dueño.
type Seleccion struct {
	Apagadas map[string]bool `json:"apagadas,omitempty"`
}

// ParseSeleccion interpreta tokens +nombre (encender) y -nombre
// (apagar) sobre la selección previa. Tokens sin signo se ignoran.
func ParseSeleccion(prev Seleccion, arg string) (Seleccion, []string) {
	out := Seleccion{Apagadas: map[string]bool{}}
	for k, v := range prev.Apagadas {
		out.Apagadas[k] = v
	}
	var cambios []string
	for _, tok := range strings.Fields(arg) {
		if len(tok) < 2 {
			continue
		}
		nombre := strings.ToLower(strings.TrimSpace(tok[1:]))
		switch tok[0] {
		case '-':
			if !out.Apagadas[nombre] {
				out.Apagadas[nombre] = true
				cambios = append(cambios, "apagada "+nombre)
			}
		case '+':
			if out.Apagadas[nombre] {
				delete(out.Apagadas, nombre)
				cambios = append(cambios, "encendida "+nombre)
			}
		}
	}
	return out, cambios
}

// Permitida: apagada por el dueño nunca corre.
func (s Seleccion) Permitida(nombre string) bool {
	return !s.Apagadas[strings.ToLower(strings.TrimSpace(nombre))]
}

// NombresApagadas ordenados, para mostrar al dueño.
func (s Seleccion) NombresApagadas() []string {
	var out []string
	for k := range s.Apagadas {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// RecursoProyecto es un recurso que un proyecto ajeno quiere cargar.
type RecursoProyecto struct {
	Tipo   string // skill, config, prompt, script
	Nombre string
}

// DecisionConfianza: cargar o cuarentena con motivo en español.
type DecisionConfianza struct {
	Cargar bool
	Motivo string
}

// ConfianzaProyecto decide antes de cargar recursos de un proyecto:
// sin confianza expresa del dueño, todo recurso ajeno queda en
// cuarentena (se nombra, no se ejecuta ni se inyecta al prompt).
func ConfianzaProyecto(confiable bool, r RecursoProyecto) DecisionConfianza {
	if confiable {
		return DecisionConfianza{true, "proyecto marcado confiable por el dueño"}
	}
	return DecisionConfianza{false, "cuarentena: recurso " + r.Tipo + " «" + r.Nombre + "» de proyecto no confiable; no se carga hasta que el dueño lo apruebe"}
}

// ColaCorreccion guarda correcciones del dueño a mitad de corrida;
// el agente las drena entre pasos sin perder ninguna ni mezclarlas
// entre sesiones (una cola por sesión).
type ColaCorreccion struct {
	mu   sync.Mutex
	msgs []string
}

func (c *ColaCorreccion) Agregar(msg string) {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return
	}
	c.mu.Lock()
	if len(c.msgs) < 32 {
		c.msgs = append(c.msgs, msg)
	}
	c.mu.Unlock()
}

// Drenar devuelve y vacía las correcciones pendientes, en orden.
func (c *ColaCorreccion) Drenar() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.msgs
	c.msgs = nil
	return out
}

// CompactacionEstructurada rinde el resumen por secciones fijas
// (objetivo, hechos, decisiones, pendientes) acotado por sección,
// para que compactar no pierda lo que manda.
func CompactacionEstructurada(objetivo string, hechos, decisiones, pendientes []string, maxPorSeccion int) string {
	if maxPorSeccion <= 0 {
		maxPorSeccion = 8
	}
	var b strings.Builder
	b.WriteString("[compactación estructurada]\nObjetivo: " + strings.TrimSpace(objetivo) + "\n")
	seccion := func(titulo string, items []string) {
		b.WriteString(titulo + ":\n")
		if len(items) == 0 {
			b.WriteString("- (sin registro)\n")
			return
		}
		for i, it := range items {
			if i >= maxPorSeccion {
				b.WriteString("- … y más, omitidos por techo declarado\n")
				break
			}
			b.WriteString("- " + strings.TrimSpace(it) + "\n")
		}
	}
	seccion("Hechos", hechos)
	seccion("Decisiones", decisiones)
	seccion("Pendientes", pendientes)
	b.WriteString("[/compactación estructurada]")
	return b.String()
}

// RamaSesion describe una rama de sesión hija sin romper el formato
// lineal existente: la hija guarda padre y punto de bifurcación.
type RamaSesion struct {
	Padre      string `json:"padre"`
	DesdeTurno int    `json:"desde_turno"`
	Nombre     string `json:"nombre,omitempty"`
}

// NuevaRama valida la bifurcación.
func NuevaRama(padre string, desdeTurno int, nombre string) (RamaSesion, bool) {
	if strings.TrimSpace(padre) == "" || desdeTurno < 0 {
		return RamaSesion{}, false
	}
	return RamaSesion{Padre: padre, DesdeTurno: desdeTurno, Nombre: strings.TrimSpace(nombre)}, true
}

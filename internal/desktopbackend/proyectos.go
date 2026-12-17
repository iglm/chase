package desktopbackend

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Proyecto es una carpeta con contexto propio (D22): instrucciones,
// presupuesto, permisos y ámbito de memoria separados de otros proyectos.
type Proyecto struct {
	Nombre        string   `json:"nombre"`
	Carpeta       string   `json:"carpeta"`
	Instrucciones string   `json:"instrucciones"`
	Presupuesto   float64  `json:"presupuesto"` // tope declarado, 0 = sin tope
	Permisos      []string `json:"permisos"`
}

// Declaracion es lo que el chat muestra siempre: en qué proyecto está (D22).
func (p Proyecto) Declaracion() string {
	return fmt.Sprintf("Proyecto: %s (%s)", p.Nombre, p.Carpeta)
}

// ClaveMemoria namespacea una clave de memoria por proyecto: dos proyectos
// con datos del mismo lote nunca comparten clave (aislamiento D22).
func (p Proyecto) ClaveMemoria(clave string) string {
	return p.Nombre + "\x00" + clave
}

// Proyectos registra proyectos y resuelve el contexto de una ruta por el
// prefijo de carpeta más largo.
type Proyectos struct {
	mu        sync.Mutex
	porNombre map[string]Proyecto
}

func NuevosProyectos() *Proyectos { return &Proyectos{porNombre: map[string]Proyecto{}} }

func (ps *Proyectos) Registrar(p Proyecto) {
	p.Carpeta = filepath.Clean(p.Carpeta)
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.porNombre[p.Nombre] = p
}

// ContextoPara devuelve el proyecto dueño de una ruta (archivo o carpeta).
func (ps *Proyectos) ContextoPara(ruta string) (Proyecto, bool) {
	ruta = filepath.Clean(ruta)
	ps.mu.Lock()
	defer ps.mu.Unlock()
	var mejor Proyecto
	encontrado := false
	for _, p := range ps.porNombre {
		if ruta == p.Carpeta || strings.HasPrefix(ruta, p.Carpeta+string(filepath.Separator)) {
			if !encontrado || len(p.Carpeta) > len(mejor.Carpeta) {
				mejor, encontrado = p, true
			}
		}
	}
	return mejor, encontrado
}

// Permitido comprueba un permiso dentro del proyecto (no global).
func (ps *Proyectos) Permitido(nombreProyecto, permiso string) bool {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	p, ok := ps.porNombre[nombreProyecto]
	if !ok {
		return false
	}
	for _, x := range p.Permisos {
		if x == permiso {
			return true
		}
	}
	return false
}

// Lista devuelve los proyectos ordenados por nombre.
func (ps *Proyectos) Lista() []Proyecto {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	out := make([]Proyecto, 0, len(ps.porNombre))
	for _, p := range ps.porNombre {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out
}

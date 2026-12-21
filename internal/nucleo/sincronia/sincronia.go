// Package sincronia: sincronización offline-first con vectores de
// versión. Capturar sin señal y sincronizar sin duplicar: cada réplica
// lleva su reloj vectorial; la fusión es conmutativa e idempotente, y los
// conflictos concurrentes se declaran (nunca se pisan en silencio).
package sincronia

import (
	"sort"
	"sync"
)

// Vector de versión: nodo -> contador.
type Vector map[string]uint64

func (v Vector) Clonar() Vector {
	out := Vector{}
	for k, n := range v {
		out[k] = n
	}
	return out
}

// Relacion entre vectores.
type Relacion int

const (
	Iguales Relacion = iota
	Antes            // a ocurrió antes que b
	Despues
	Concurrentes
)

// Comparar dos vectores de versión.
func Comparar(a, b Vector) Relacion {
	menor, mayor := false, false
	claves := map[string]bool{}
	for k := range a {
		claves[k] = true
	}
	for k := range b {
		claves[k] = true
	}
	for k := range claves {
		if a[k] < b[k] {
			menor = true
		}
		if a[k] > b[k] {
			mayor = true
		}
	}
	switch {
	case menor && mayor:
		return Concurrentes
	case menor:
		return Antes
	case mayor:
		return Despues
	default:
		return Iguales
	}
}

// Fusionar vectores (máximo por nodo).
func Fusionar(a, b Vector) Vector {
	out := a.Clonar()
	for k, n := range b {
		if n > out[k] {
			out[k] = n
		}
	}
	return out
}

// Entrada sincronizable (LWW solo dentro de causalidad; concurrente =
// conflicto declarado con ambas versiones conservadas).
type Entrada struct {
	Clave   string
	Valor   string
	Borrada bool
	Vector  Vector
	Nodo    string // último escritor
}

// Replica es el estado de un nodo (teléfono, servidor, PC).
type Replica struct {
	mu       sync.Mutex
	Nodo     string
	reloj    Vector
	entradas map[string]Entrada
	// Conflictos concurrentes pendientes de decisión humana/árbitro.
	Conflictos map[string][]Entrada
}

func NuevaReplica(nodo string) *Replica {
	return &Replica{Nodo: nodo, reloj: Vector{}, entradas: map[string]Entrada{},
		Conflictos: map[string][]Entrada{}}
}

// Poner escribe localmente (offline ok) avanzando el reloj propio.
func (r *Replica) Poner(clave, valor string) Entrada {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reloj[r.Nodo]++
	e := Entrada{Clave: clave, Valor: valor, Vector: r.reloj.Clonar(), Nodo: r.Nodo}
	r.entradas[clave] = e
	return e
}

// Borrar marca tumba (tombstone) para que el borrado sincronice.
func (r *Replica) Borrar(clave string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reloj[r.Nodo]++
	r.entradas[clave] = Entrada{Clave: clave, Borrada: true, Vector: r.reloj.Clonar(), Nodo: r.Nodo}
}

// Obtener valor vigente local.
func (r *Replica) Obtener(clave string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entradas[clave]
	if !ok || e.Borrada {
		return "", false
	}
	return e.Valor, true
}

// Exportar todas las entradas (para enviar al sincronizar).
func (r *Replica) Exportar() []Entrada {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entrada, 0, len(r.entradas))
	for _, e := range r.entradas {
		e.Vector = e.Vector.Clonar()
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Clave < out[j].Clave })
	return out
}

// Importar fusiona entradas remotas. Idempotente: reimportar lo mismo no
// duplica ni cambia nada. Devuelve claves en conflicto concurrente.
func (r *Replica) Importar(remotas []Entrada) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var conflictos []string
	for _, rem := range remotas {
		r.reloj = Fusionar(r.reloj, rem.Vector)
		local, existe := r.entradas[rem.Clave]
		if !existe {
			r.entradas[rem.Clave] = rem
			continue
		}
		switch Comparar(local.Vector, rem.Vector) {
		case Antes:
			r.entradas[rem.Clave] = rem
			delete(r.Conflictos, rem.Clave)
		case Iguales, Despues:
			// ya lo tenemos o es más nuevo: nada (idempotente)
		case Concurrentes:
			if local.Valor == rem.Valor && local.Borrada == rem.Borrada {
				// mismo contenido concurrente: fusionar vectores, sin conflicto
				local.Vector = Fusionar(local.Vector, rem.Vector)
				r.entradas[rem.Clave] = local
			} else {
				r.Conflictos[rem.Clave] = []Entrada{local, rem}
				conflictos = append(conflictos, rem.Clave)
			}
		}
	}
	sort.Strings(conflictos)
	return conflictos
}

// ResolverConflicto: decisión explícita; la ganadora avanza el reloj para
// dominar causalmente a ambas.
func (r *Replica) ResolverConflicto(clave, valor string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reloj[r.Nodo]++
	r.entradas[clave] = Entrada{Clave: clave, Valor: valor, Vector: r.reloj.Clonar(), Nodo: r.Nodo}
	delete(r.Conflictos, clave)
}

// Sincronizar dos réplicas en ambos sentidos; devuelve conflictos totales.
func Sincronizar(a, b *Replica) []string {
	ca := a.Importar(b.Exportar())
	cb := b.Importar(a.Exportar())
	vistos := map[string]bool{}
	var out []string
	for _, c := range append(ca, cb...) {
		if !vistos[c] {
			vistos[c] = true
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

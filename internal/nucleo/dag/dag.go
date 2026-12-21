// Package dag: planificación DAG verificable y reversible. Cada paso
// declara dependencias, evidencia de cierre y cómo revertirse; el ejecutor
// corre en orden topológico, verifica evidencia y, si un paso falla,
// revierte los completados en orden inverso. Ciclos = error al construir.
package dag

import (
	"errors"
	"fmt"
	"sort"
)

// Paso de un plan.
type Paso struct {
	ID          string
	Descripcion string
	DependeDe   []string
	// Ejecutar hace el trabajo y devuelve la evidencia (hash, ruta, conteo).
	Ejecutar func() (evidencia string, err error)
	// Verificar comprueba la evidencia; nil = basta evidencia no vacía.
	Verificar func(evidencia string) bool
	// Revertir deshace el paso; nil = irreversible declarado.
	Revertir func() error
}

// Plan validado.
type Plan struct {
	pasos map[string]Paso
	orden []string
}

// NuevoPlan valida IDs únicos, dependencias existentes y aciclicidad.
func NuevoPlan(pasos []Paso) (*Plan, error) {
	p := &Plan{pasos: map[string]Paso{}}
	for _, paso := range pasos {
		if paso.ID == "" || paso.Ejecutar == nil {
			return nil, errors.New("dag: paso sin id o sin Ejecutar")
		}
		if _, dup := p.pasos[paso.ID]; dup {
			return nil, fmt.Errorf("dag: id duplicado %s", paso.ID)
		}
		p.pasos[paso.ID] = paso
	}
	for _, paso := range pasos {
		for _, dep := range paso.DependeDe {
			if _, ok := p.pasos[dep]; !ok {
				return nil, fmt.Errorf("dag: %s depende de %s inexistente", paso.ID, dep)
			}
		}
	}
	// Kahn determinista
	grado := map[string]int{}
	hijos := map[string][]string{}
	for id, paso := range p.pasos {
		grado[id] = len(paso.DependeDe)
		for _, dep := range paso.DependeDe {
			hijos[dep] = append(hijos[dep], id)
		}
	}
	var listos []string
	for id, g := range grado {
		if g == 0 {
			listos = append(listos, id)
		}
	}
	for len(listos) > 0 {
		sort.Strings(listos)
		id := listos[0]
		listos = listos[1:]
		p.orden = append(p.orden, id)
		for _, h := range hijos[id] {
			grado[h]--
			if grado[h] == 0 {
				listos = append(listos, h)
			}
		}
	}
	if len(p.orden) != len(p.pasos) {
		return nil, errors.New("dag: ciclo detectado")
	}
	return p, nil
}

// Orden topológico.
func (p *Plan) Orden() []string { return append([]string(nil), p.orden...) }

// Resultado de ejecutar.
type Resultado struct {
	Evidencias    map[string]string
	Completados   []string
	Revertidos    []string
	Irreversibles []string
	FalloEn       string
}

// Ejecutar corre el plan; ante fallo o evidencia inválida revierte en
// orden inverso lo completado (los irreversibles se declaran, no se ocultan).
func (p *Plan) Ejecutar() (Resultado, error) {
	r := Resultado{Evidencias: map[string]string{}}
	for _, id := range p.orden {
		paso := p.pasos[id]
		ev, err := paso.Ejecutar()
		if err == nil {
			valida := ev != ""
			if paso.Verificar != nil {
				valida = paso.Verificar(ev)
			}
			if !valida {
				err = fmt.Errorf("evidencia inválida: %q", ev)
			}
		}
		if err != nil {
			r.FalloEn = id
			for i := len(r.Completados) - 1; i >= 0; i-- {
				cid := r.Completados[i]
				if rev := p.pasos[cid].Revertir; rev != nil {
					if rerr := rev(); rerr == nil {
						r.Revertidos = append(r.Revertidos, cid)
					} else {
						r.Irreversibles = append(r.Irreversibles, cid)
					}
				} else {
					r.Irreversibles = append(r.Irreversibles, cid)
				}
			}
			return r, fmt.Errorf("dag: paso %s falló: %w", id, err)
		}
		r.Evidencias[id] = ev
		r.Completados = append(r.Completados, id)
	}
	return r, nil
}

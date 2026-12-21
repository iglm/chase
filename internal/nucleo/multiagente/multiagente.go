// Package multiagente: roles aislados + árbitro. Productor, revisor y
// verificador separados: quien produce no se aprueba a sí mismo, el
// revisor no verifica su propia revisión y el árbitro solo cierra con
// revisión y verificación independientes en verde.
package multiagente

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Rol de un agente en una pieza.
type Rol string

const (
	Productor   Rol = "productor"
	Revisor     Rol = "revisor"
	Verificador Rol = "verificador"
	Arbitro     Rol = "arbitro"
)

// Dictamen de un rol sobre una pieza.
type Dictamen struct {
	Agente    string
	Rol       Rol
	Pasa      bool
	Evidencia string
	Cuando    time.Time
}

// Pieza en producción con sus dictámenes.
type Pieza struct {
	ID         string
	Titulo     string
	Productor  string
	Dictamenes []Dictamen
	Cerrada    bool
	Veredicto  string
}

// Mesa coordina piezas y hace cumplir la separación de roles.
type Mesa struct {
	mu     sync.Mutex
	piezas map[string]*Pieza
	Reloj  func() time.Time
}

func NuevaMesa() *Mesa { return &Mesa{piezas: map[string]*Pieza{}, Reloj: time.Now} }

// Asignar crea una pieza con su productor.
func (m *Mesa) Asignar(id, titulo, productor string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, existe := m.piezas[id]; existe {
		return errors.New("multiagente: pieza ya existe")
	}
	m.piezas[id] = &Pieza{ID: id, Titulo: titulo, Productor: productor}
	return nil
}

// Dictaminar registra revisión o verificación. Reglas duras:
//   - el productor no revisa ni verifica su pieza;
//   - quien revisó no verifica (y viceversa) la misma pieza;
//   - todo dictamen exige evidencia.
func (m *Mesa) Dictaminar(piezaID, agente string, rol Rol, pasa bool, evidencia string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.piezas[piezaID]
	if !ok {
		return errors.New("multiagente: pieza inexistente")
	}
	if p.Cerrada {
		return errors.New("multiagente: pieza cerrada")
	}
	if rol != Revisor && rol != Verificador {
		return fmt.Errorf("multiagente: rol %s no dictamina", rol)
	}
	if agente == p.Productor {
		return errors.New("multiagente: quien produce no se aprueba")
	}
	if evidencia == "" {
		return errors.New("multiagente: dictamen sin evidencia")
	}
	for _, d := range p.Dictamenes {
		if d.Agente == agente && d.Rol != rol {
			return errors.New("multiagente: mismo agente no revisa y verifica")
		}
	}
	p.Dictamenes = append(p.Dictamenes, Dictamen{Agente: agente, Rol: rol,
		Pasa: pasa, Evidencia: evidencia, Cuando: m.Reloj()})
	return nil
}

// Arbitrar cierra la pieza: exige al menos una revisión y una
// verificación independientes, ambas en verde y sin dictámenes en rojo
// sin resolver (el último de cada rol manda). El árbitro no puede ser
// productor, revisor ni verificador de la pieza.
func (m *Mesa) Arbitrar(piezaID, arbitro string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.piezas[piezaID]
	if !ok {
		return "", errors.New("multiagente: pieza inexistente")
	}
	if arbitro == p.Productor {
		return "", errors.New("multiagente: el productor no arbitra su pieza")
	}
	ultimo := map[Rol]Dictamen{}
	for _, d := range p.Dictamenes {
		if d.Agente == arbitro {
			return "", errors.New("multiagente: quien dictaminó no arbitra")
		}
		ultimo[d.Rol] = d
	}
	rev, hayRev := ultimo[Revisor]
	ver, hayVer := ultimo[Verificador]
	if !hayRev || !hayVer {
		return "", errors.New("multiagente: falta revisión o verificación independiente")
	}
	if !rev.Pasa || !ver.Pasa {
		p.Veredicto = fmt.Sprintf("NO PASA (revisión %v, verificación %v)", rev.Pasa, ver.Pasa)
		return p.Veredicto, nil
	}
	p.Cerrada = true
	p.Veredicto = fmt.Sprintf("PASA (productor %s, revisor %s, verificador %s, árbitro %s)",
		p.Productor, rev.Agente, ver.Agente, arbitro)
	return p.Veredicto, nil
}

// Estado devuelve copia de una pieza.
func (m *Mesa) Estado(piezaID string) (Pieza, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.piezas[piezaID]
	if !ok {
		return Pieza{}, false
	}
	cp := *p
	cp.Dictamenes = append([]Dictamen(nil), p.Dictamenes...)
	return cp, true
}

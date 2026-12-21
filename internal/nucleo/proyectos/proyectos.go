// Package proyectos: gestión de proyectos y compromisos de largo plazo.
// Frentes con bloqueos y cierres con evidencia; un compromiso no se cierra
// sin evidencia y lo vencido se lista para avisar.
package proyectos

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// Estado de un compromiso.
type Estado string

const (
	Pendiente Estado = "pendiente"
	EnCurso   Estado = "en_curso"
	Bloqueado Estado = "bloqueado"
	Cerrado   Estado = "cerrado"
)

// Compromiso dentro de un proyecto.
type Compromiso struct {
	ID        string
	Proyecto  string
	Titulo    string
	Dueno     string
	Estado    Estado
	Bloqueo   string // motivo si Bloqueado
	VenceEn   time.Time
	Evidencia string // obligatoria para cerrar
	CreadoEn  time.Time
	CerradoEn time.Time
}

// Gestor concurrente.
type Gestor struct {
	mu          sync.Mutex
	compromisos map[string]*Compromiso
	seq         int
	Reloj       func() time.Time
}

func Nuevo() *Gestor {
	return &Gestor{compromisos: map[string]*Compromiso{}, Reloj: time.Now}
}

// Crear un compromiso.
func (g *Gestor) Crear(proyecto, titulo, dueno string, vence time.Time) Compromiso {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.seq++
	c := &Compromiso{ID: proyecto + "-" + itoa(g.seq), Proyecto: proyecto,
		Titulo: titulo, Dueno: dueno, Estado: Pendiente, VenceEn: vence,
		CreadoEn: g.Reloj()}
	g.compromisos[c.ID] = c
	return *c
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func (g *Gestor) obtener(id string) (*Compromiso, error) {
	c, ok := g.compromisos[id]
	if !ok {
		return nil, errors.New("proyectos: compromiso inexistente " + id)
	}
	if c.Estado == Cerrado {
		return nil, errors.New("proyectos: compromiso ya cerrado " + id)
	}
	return c, nil
}

// Iniciar / Bloquear / Desbloquear.
func (g *Gestor) Iniciar(id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	c, err := g.obtener(id)
	if err != nil {
		return err
	}
	c.Estado, c.Bloqueo = EnCurso, ""
	return nil
}
func (g *Gestor) Bloquear(id, motivo string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	c, err := g.obtener(id)
	if err != nil {
		return err
	}
	if motivo == "" {
		return errors.New("proyectos: bloqueo sin motivo declarado")
	}
	c.Estado, c.Bloqueo = Bloqueado, motivo
	return nil
}

// Cerrar exige evidencia nombrada (hash, ruta, conteo verificado).
func (g *Gestor) Cerrar(id, evidencia string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	c, err := g.obtener(id)
	if err != nil {
		return err
	}
	if evidencia == "" {
		return errors.New("proyectos: cierre sin evidencia no vale")
	}
	c.Estado, c.Evidencia, c.CerradoEn = Cerrado, evidencia, g.Reloj()
	return nil
}

// Tablero resume un proyecto: conteos por estado y bloqueos.
type Tablero struct {
	Proyecto   string
	PorEstado  map[Estado]int
	Bloqueados []Compromiso
	Vencidos   []Compromiso
}

func (g *Gestor) Tablero(proyecto string) Tablero {
	g.mu.Lock()
	defer g.mu.Unlock()
	t := Tablero{Proyecto: proyecto, PorEstado: map[Estado]int{}}
	ahora := g.Reloj()
	for _, c := range g.compromisos {
		if c.Proyecto != proyecto {
			continue
		}
		t.PorEstado[c.Estado]++
		if c.Estado == Bloqueado {
			t.Bloqueados = append(t.Bloqueados, *c)
		}
		if c.Estado != Cerrado && !c.VenceEn.IsZero() && ahora.After(c.VenceEn) {
			t.Vencidos = append(t.Vencidos, *c)
		}
	}
	sort.Slice(t.Vencidos, func(i, j int) bool { return t.Vencidos[i].VenceEn.Before(t.Vencidos[j].VenceEn) })
	return t
}

// VencidosDe lista compromisos vencidos de un dueño en todos los proyectos.
func (g *Gestor) VencidosDe(dueno string) []Compromiso {
	g.mu.Lock()
	defer g.mu.Unlock()
	ahora := g.Reloj()
	var out []Compromiso
	for _, c := range g.compromisos {
		if c.Dueno == dueno && c.Estado != Cerrado && !c.VenceEn.IsZero() && ahora.After(c.VenceEn) {
			out = append(out, *c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].VenceEn.Before(out[j].VenceEn) })
	return out
}

// Package memoria: memoria semántica con procedencia y vigencia.
// Cada hecho sabe quién lo dijo, cuándo, de dónde salió, hasta cuándo vale
// y qué hecho anterior reemplaza. Lo vencido/reemplazado no se borra:
// se marca, para poder auditar. Aislada por usuario.
package memoria

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Hecho es una unidad de memoria con procedencia.
type Hecho struct {
	ID             string
	Usuario        string
	Clave          string // tema, p.ej. "decision:precio-curso"
	Valor          string
	Procedencia    string // quién/dónde: "Lucas en chat", "correo clínica", "visita finca"
	CreadoEn       time.Time
	VigenteHasta   time.Time // cero = sin vencimiento
	ReemplazaA     string    // ID del hecho anterior, si lo supersede
	ReemplazadoPor string
	Confianza      float64 // 0..1
}

// Vigente dice si vale en t y no fue reemplazado.
func (h Hecho) Vigente(t time.Time) bool {
	if h.ReemplazadoPor != "" {
		return false
	}
	return h.VigenteHasta.IsZero() || t.Before(h.VigenteHasta)
}

// Memoria concurrente, aislada por usuario.
type Memoria struct {
	mu     sync.RWMutex
	hechos map[string]*Hecho // id -> hecho
	seq    int
	Reloj  func() time.Time
}

func Nueva() *Memoria { return &Memoria{hechos: map[string]*Hecho{}, Reloj: time.Now} }

// Recordar guarda un hecho; si ya hay uno vigente con la misma
// usuario+clave, lo marca reemplazado (cadena auditable).
func (m *Memoria) Recordar(h Hecho) (Hecho, error) {
	if h.Usuario == "" || h.Clave == "" || h.Valor == "" || h.Procedencia == "" {
		return Hecho{}, errors.New("memoria: hecho sin usuario/clave/valor/procedencia")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	h.ID = fmt.Sprintf("h%d", m.seq)
	if h.CreadoEn.IsZero() {
		h.CreadoEn = m.Reloj()
	}
	if h.Confianza == 0 {
		h.Confianza = 1
	}
	for _, viejo := range m.hechos {
		if viejo.Usuario == h.Usuario && viejo.Clave == h.Clave && viejo.ReemplazadoPor == "" {
			viejo.ReemplazadoPor = h.ID
			h.ReemplazaA = viejo.ID
		}
	}
	cp := h
	m.hechos[h.ID] = &cp
	return cp, nil
}

// Vigente devuelve el hecho vigente de usuario+clave, si existe.
func (m *Memoria) Vigente(usuario, clave string) (Hecho, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ahora := m.Reloj()
	for _, h := range m.hechos {
		if h.Usuario == usuario && h.Clave == clave && h.Vigente(ahora) {
			return *h, true
		}
	}
	return Hecho{}, false
}

// Buscar por palabras en clave/valor, solo vigentes del usuario,
// ordenado por confianza y recencia.
func (m *Memoria) Buscar(usuario, consulta string) []Hecho {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ahora := m.Reloj()
	terminos := strings.Fields(strings.ToLower(consulta))
	var out []Hecho
	for _, h := range m.hechos {
		if h.Usuario != usuario || !h.Vigente(ahora) {
			continue
		}
		texto := strings.ToLower(h.Clave + " " + h.Valor)
		ok := true
		for _, t := range terminos {
			if !strings.Contains(texto, t) {
				ok = false
			}
		}
		if ok {
			out = append(out, *h)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Confianza != out[j].Confianza {
			return out[i].Confianza > out[j].Confianza
		}
		return out[i].CreadoEn.After(out[j].CreadoEn)
	})
	return out
}

// Historial devuelve la cadena completa de una clave (auditoría),
// incluidos vencidos y reemplazados, del más viejo al más nuevo.
func (m *Memoria) Historial(usuario, clave string) []Hecho {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Hecho
	for _, h := range m.hechos {
		if h.Usuario == usuario && h.Clave == clave {
			out = append(out, *h)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreadoEn.Before(out[j].CreadoEn) })
	return out
}

// Vencidos lista hechos cuyo plazo pasó sin reemplazo (para avisar).
func (m *Memoria) Vencidos(usuario string) []Hecho {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ahora := m.Reloj()
	var out []Hecho
	for _, h := range m.hechos {
		if h.Usuario == usuario && h.ReemplazadoPor == "" &&
			!h.VigenteHasta.IsZero() && !ahora.Before(h.VigenteHasta) {
			out = append(out, *h)
		}
	}
	return out
}

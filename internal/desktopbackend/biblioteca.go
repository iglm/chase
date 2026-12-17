package desktopbackend

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"sync"
)

// Pieza de la biblioteca personal (D27).
type Pieza struct {
	ID             string   `json:"id"`
	Titulo         string   `json:"titulo"`
	Tipo           string   `json:"tipo"` // libro, documento, audio, imagen, dataset
	Colecciones    []string `json:"colecciones"`
	Etiquetas      []string `json:"etiquetas"`
	Favorita       bool     `json:"favorita"`
	EstadoRevision string   `json:"estado_revision"` // pendiente, en-revision, revisada
}

// Biblioteca ordenable con colecciones, etiquetas y favoritos (D27),
// persistida en un JSON local.
type Biblioteca struct {
	mu     sync.Mutex
	piezas map[string]Pieza
	ruta   string
}

func NuevaBiblioteca(ruta string) (*Biblioteca, error) {
	b := &Biblioteca{piezas: map[string]Pieza{}, ruta: ruta}
	if ruta != "" {
		if datos, err := os.ReadFile(ruta); err == nil {
			var lista []Pieza
			if err := json.Unmarshal(datos, &lista); err != nil {
				return nil, err
			}
			for _, p := range lista {
				b.piezas[p.ID] = p
			}
		}
	}
	return b, nil
}

func (b *Biblioteca) persistir() error {
	if b.ruta == "" {
		return nil
	}
	datos, err := json.MarshalIndent(b.todas(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(b.ruta, datos, 0o644)
}

func (b *Biblioteca) todas() []Pieza {
	out := make([]Pieza, 0, len(b.piezas))
	for _, p := range b.piezas {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Titulo < out[j].Titulo })
	return out
}

// Agregar inserta o reemplaza una pieza y persiste.
func (b *Biblioteca) Agregar(p Pieza) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if p.EstadoRevision == "" {
		p.EstadoRevision = "pendiente"
	}
	b.piezas[p.ID] = p
	return b.persistir()
}

// Etiquetar añade una etiqueta sin duplicar.
func (b *Biblioteca) Etiquetar(id, etiqueta string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	p, ok := b.piezas[id]
	if !ok {
		return os.ErrNotExist
	}
	for _, e := range p.Etiquetas {
		if e == etiqueta {
			return nil
		}
	}
	p.Etiquetas = append(p.Etiquetas, etiqueta)
	b.piezas[id] = p
	return b.persistir()
}

// MarcarFavorita alterna el favorito.
func (b *Biblioteca) MarcarFavorita(id string, fav bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	p, ok := b.piezas[id]
	if !ok {
		return os.ErrNotExist
	}
	p.Favorita = fav
	b.piezas[id] = p
	return b.persistir()
}

// PorEtiqueta recupera piezas por etiqueta (dos clics, D27).
func (b *Biblioteca) PorEtiqueta(etiqueta string) []Pieza {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Pieza
	for _, p := range b.todas() {
		for _, e := range p.Etiquetas {
			if strings.EqualFold(e, etiqueta) {
				out = append(out, p)
			}
		}
	}
	return out
}

// PorColeccion lista una colección; Favoritas lista los favoritos.
func (b *Biblioteca) PorColeccion(nombre string) []Pieza {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Pieza
	for _, p := range b.todas() {
		for _, c := range p.Colecciones {
			if strings.EqualFold(c, nombre) {
				out = append(out, p)
			}
		}
	}
	return out
}

func (b *Biblioteca) Favoritas() []Pieza {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Pieza
	for _, p := range b.todas() {
		if p.Favorita {
			out = append(out, p)
		}
	}
	return out
}

// Buscar por texto en título o etiquetas.
func (b *Biblioteca) Buscar(q string) []Pieza {
	b.mu.Lock()
	defer b.mu.Unlock()
	q = strings.ToLower(q)
	var out []Pieza
	for _, p := range b.todas() {
		if strings.Contains(strings.ToLower(p.Titulo), q) {
			out = append(out, p)
			continue
		}
		for _, e := range p.Etiquetas {
			if strings.Contains(strings.ToLower(e), q) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

package desktopbackend

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// VersionDoc es una versión guardada de un documento (D24): contenido,
// autor, hora y nota. Restaurar crea una versión nueva; ninguna se pierde.
type VersionDoc struct {
	Numero    int       `json:"numero"`
	Contenido string    `json:"contenido"`
	Autor     string    `json:"autor"`
	Hora      time.Time `json:"hora"`
	Nota      string    `json:"nota,omitempty"`
}

// Documentos guarda documentos versionados en memoria (el coordinador lo
// respalda a disco/repo; el núcleo garantiza el comportamiento D14+D24).
type Documentos struct {
	mu   sync.Mutex
	docs map[string][]VersionDoc
	// Ahora es inyectable para pruebas.
	Ahora func() time.Time
}

func NuevoDocumentos() *Documentos {
	return &Documentos{docs: map[string][]VersionDoc{}, Ahora: time.Now}
}

// Guardar añade una versión nueva de la nota/documento y la devuelve (D14:
// endpoint guardar; D24: la anterior queda en el historial).
func (d *Documentos) Guardar(id, contenido, autor, nota string) VersionDoc {
	d.mu.Lock()
	defer d.mu.Unlock()
	v := VersionDoc{Numero: len(d.docs[id]) + 1, Contenido: contenido, Autor: autor, Hora: d.Ahora(), Nota: nota}
	d.docs[id] = append(d.docs[id], v)
	return v
}

// Actual devuelve la última versión.
func (d *Documentos) Actual(id string) (VersionDoc, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	vs := d.docs[id]
	if len(vs) == 0 {
		return VersionDoc{}, false
	}
	return vs[len(vs)-1], true
}

// Historial devuelve todas las versiones en orden (D24).
func (d *Documentos) Historial(id string) []VersionDoc {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]VersionDoc(nil), d.docs[id]...)
}

// DiffEntre devuelve el diff legible entre dos versiones (D24).
func (d *Documentos) DiffEntre(id string, desde, hasta int) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	vs := d.docs[id]
	if desde < 1 || hasta < 1 || desde > len(vs) || hasta > len(vs) {
		return "", fmt.Errorf("versión fuera de rango: %d..%d de %d", desde, hasta, len(vs))
	}
	return DiffLegible(DiffLineas(vs[desde-1].Contenido, vs[hasta-1].Contenido)), nil
}

// Restaurar vuelve a una versión anterior creando una nueva al final, sin
// perder las intermedias (prueba D24: tres ediciones y volver a la primera).
func (d *Documentos) Restaurar(id string, numero int, autor string) (VersionDoc, error) {
	d.mu.Lock()
	vs := d.docs[id]
	if numero < 1 || numero > len(vs) {
		d.mu.Unlock()
		return VersionDoc{}, errors.New("versión inexistente")
	}
	contenido := vs[numero-1].Contenido
	d.mu.Unlock()
	return d.Guardar(id, contenido, autor, fmt.Sprintf("restaurada de v%d", numero)), nil
}

// Propuesta es un cambio propuesto sobre la versión actual, como hunks
// aceptables por partes (D14). No toca el documento hasta Aceptar.
type Propuesta struct {
	ID         string `json:"id"`
	BaseNumero int    `json:"base_numero"`
	Hunks      []Hunk `json:"hunks"`
	diff       []LineaDiff
}

// Proponer calcula el diff entre la versión actual y el texto propuesto.
func (d *Documentos) Proponer(id, propuesto string) (Propuesta, error) {
	actual, ok := d.Actual(id)
	if !ok {
		return Propuesta{}, errors.New("documento inexistente")
	}
	diff := DiffLineas(actual.Contenido, propuesto)
	return Propuesta{ID: id, BaseNumero: actual.Numero, Hunks: Hunks(diff), diff: diff}, nil
}

// Aceptar guarda como versión nueva el resultado de aceptar solo los hunks
// indicados. Si la base cambió desde la propuesta, se rechaza para no pisar
// ediciones manuales posteriores.
func (d *Documentos) Aceptar(p Propuesta, aceptados []int, autor string) (VersionDoc, error) {
	actual, ok := d.Actual(p.ID)
	if !ok || actual.Numero != p.BaseNumero {
		return VersionDoc{}, errors.New("la base cambió desde la propuesta; reproponer")
	}
	sel := map[int]bool{}
	for _, i := range aceptados {
		sel[i] = true
	}
	return d.Guardar(p.ID, AplicarSeleccion(p.diff, sel), autor, "propuesta aceptada por partes"), nil
}

// IDs lista los documentos conocidos.
func (d *Documentos) IDs() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	ids := make([]string, 0, len(d.docs))
	for id := range d.docs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

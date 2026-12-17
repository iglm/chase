package desktopbackend

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Recuerdo visible y editable (D41): origen, fecha, confianza y ámbito.
type Recuerdo struct {
	ID        string    `json:"id"`
	Texto     string    `json:"texto"`
	Origen    string    `json:"origen"` // quién o qué lo creó
	Fecha     time.Time `json:"fecha"`
	Confianza float64   `json:"confianza"`
	Ambito    string    `json:"ambito"` // proyecto/perfil/global
	Fijado    bool      `json:"fijado"`
	Pausado   bool      `json:"pausado"`
}

// VersionRecuerdo es una entrada del historial (D48).
type VersionRecuerdo struct {
	Numero int       `json:"numero"`
	Texto  string    `json:"texto"`
	Autor  string    `json:"autor"`
	Hora   time.Time `json:"hora"`
	Accion string    `json:"accion"` // crear, corregir, restaurar, olvidar
}

// Derivado es un resumen/índice/rutina que contiene un valor derivado de un
// recuerdo; al corregir u olvidar se actualiza (propagación D47).
type Derivado struct {
	ID        string `json:"id"`
	Tipo      string `json:"tipo"` // resumen, indice, rutina
	Contenido string `json:"contenido"`
}

// Constancia registra cada propagación (D47: dejando constancia).
type Constancia struct {
	Hora       time.Time `json:"hora"`
	RecuerdoID string    `json:"recuerdo_id"`
	Accion     string    `json:"accion"`
	Derivados  []string  `json:"derivados_actualizados"`
}

// Memoria es el núcleo D41+D47+D48. Borrar deja tumba: el recuerdo no
// resucita aunque se intente recrear con el mismo ID (prueba D41).
type Memoria struct {
	mu          sync.Mutex
	recuerdos   map[string]*Recuerdo
	historial   map[string][]VersionRecuerdo
	tumbas      map[string]bool
	derivados   map[string]*Derivado
	constancias []Constancia
	Ahora       func() time.Time
}

func NuevaMemoria() *Memoria {
	return &Memoria{
		recuerdos: map[string]*Recuerdo{}, historial: map[string][]VersionRecuerdo{},
		tumbas: map[string]bool{}, derivados: map[string]*Derivado{}, Ahora: time.Now,
	}
}

func (m *Memoria) registrar(id, texto, autor, accion string) {
	m.historial[id] = append(m.historial[id], VersionRecuerdo{
		Numero: len(m.historial[id]) + 1, Texto: texto, Autor: autor, Hora: m.Ahora(), Accion: accion,
	})
}

// Crear añade un recuerdo; si el ID fue borrado (tumba), se rechaza.
func (m *Memoria) Crear(r Recuerdo) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tumbas[r.ID] {
		return fmt.Errorf("recuerdo %s fue olvidado; no resucita", r.ID)
	}
	if _, existe := m.recuerdos[r.ID]; existe {
		return fmt.Errorf("recuerdo %s ya existe; corregir en vez de crear", r.ID)
	}
	if r.Fecha.IsZero() {
		r.Fecha = m.Ahora()
	}
	copia := r
	m.recuerdos[r.ID] = &copia
	m.registrar(r.ID, r.Texto, r.Origen, "crear")
	return nil
}

// Obtener devuelve el recuerdo vigente.
func (m *Memoria) Obtener(id string) (Recuerdo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recuerdos[id]
	if !ok {
		return Recuerdo{}, false
	}
	return *r, true
}

// Activos lista recuerdos no pausados (los que se usan en respuestas),
// fijados primero.
func (m *Memoria) Activos(ambito string) []Recuerdo {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Recuerdo
	for _, r := range m.recuerdos {
		if r.Pausado {
			continue
		}
		if ambito != "" && r.Ambito != ambito && r.Ambito != "global" {
			continue
		}
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Fijado != out[j].Fijado {
			return out[i].Fijado
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Fijar / Pausar desde el panel (D41).
func (m *Memoria) Fijar(id string, fijado bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recuerdos[id]
	if !ok {
		return errors.New("recuerdo inexistente")
	}
	r.Fijado = fijado
	return nil
}

func (m *Memoria) Pausar(id string, pausado bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recuerdos[id]
	if !ok {
		return errors.New("recuerdo inexistente")
	}
	r.Pausado = pausado
	return nil
}

// RegistrarDerivado anota un resumen/índice/rutina que usa valores.
func (m *Memoria) RegistrarDerivado(d Derivado) {
	m.mu.Lock()
	defer m.mu.Unlock()
	copia := d
	m.derivados[d.ID] = &copia
}

// propagar reemplaza viejo por nuevo (o lo retira si nuevo=="") en todos los
// derivados y devuelve los actualizados. Debe llamarse con mu tomado.
func (m *Memoria) propagar(viejo, nuevo string) []string {
	if viejo == "" || viejo == nuevo {
		return nil
	}
	var tocados []string
	for _, d := range m.derivados {
		if strings.Contains(d.Contenido, viejo) {
			d.Contenido = strings.ReplaceAll(d.Contenido, viejo, nuevo)
			tocados = append(tocados, d.ID)
		}
	}
	sort.Strings(tocados)
	return tocados
}

// Corregir cambia el texto y propaga el valor nuevo a resúmenes, índices y
// rutinas, dejando constancia (D41+D47).
func (m *Memoria) Corregir(id, nuevoTexto, autor string) (Constancia, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recuerdos[id]
	if !ok {
		return Constancia{}, errors.New("recuerdo inexistente")
	}
	viejo := r.Texto
	r.Texto = nuevoTexto
	m.registrar(id, nuevoTexto, autor, "corregir")
	c := Constancia{Hora: m.Ahora(), RecuerdoID: id, Accion: "corregir", Derivados: m.propagar(viejo, nuevoTexto)}
	m.constancias = append(m.constancias, c)
	return c, nil
}

// Olvidar borra el recuerdo, retira su valor de los derivados, deja tumba y
// constancia (D41+D47). El historial conserva la acción, no el texto.
func (m *Memoria) Olvidar(id, autor string) (Constancia, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recuerdos[id]
	if !ok {
		return Constancia{}, errors.New("recuerdo inexistente")
	}
	tocados := m.propagar(r.Texto, "[olvidado]")
	delete(m.recuerdos, id)
	m.tumbas[id] = true
	m.registrar(id, "", autor, "olvidar")
	c := Constancia{Hora: m.Ahora(), RecuerdoID: id, Accion: "olvidar", Derivados: tocados}
	m.constancias = append(m.constancias, c)
	return c, nil
}

// Historial devuelve las versiones de un recuerdo (D48).
func (m *Memoria) Historial(id string) []VersionRecuerdo {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]VersionRecuerdo(nil), m.historial[id]...)
}

// DiffHistorial compara dos versiones del recuerdo (D48).
func (m *Memoria) DiffHistorial(id string, desde, hasta int) (string, error) {
	h := m.Historial(id)
	if desde < 1 || hasta < 1 || desde > len(h) || hasta > len(h) {
		return "", fmt.Errorf("versión fuera de rango: %d..%d de %d", desde, hasta, len(h))
	}
	return DiffLegible(DiffLineas(h[desde-1].Texto, h[hasta-1].Texto)), nil
}

// RestaurarMemoria vuelve a una versión exacta del historial y propaga (D48).
func (m *Memoria) RestaurarMemoria(id string, numero int, autor string) error {
	h := m.Historial(id)
	if numero < 1 || numero > len(h) {
		return errors.New("versión inexistente")
	}
	if h[numero-1].Accion == "olvidar" {
		return errors.New("no se restaura un olvido")
	}
	m.mu.Lock()
	r, ok := m.recuerdos[id]
	if !ok {
		m.mu.Unlock()
		return errors.New("recuerdo inexistente o olvidado")
	}
	viejo := r.Texto
	r.Texto = h[numero-1].Texto
	m.registrar(id, r.Texto, autor, "restaurar")
	c := Constancia{Hora: m.Ahora(), RecuerdoID: id, Accion: "restaurar", Derivados: m.propagar(viejo, r.Texto)}
	m.constancias = append(m.constancias, c)
	m.mu.Unlock()
	return nil
}

// BuscarValor halla dónde sigue apareciendo un valor (recuerdos + derivados);
// tras corregir/olvidar, el valor viejo no debe hallarse (prueba D47).
func (m *Memoria) BuscarValor(valor string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var donde []string
	for id, r := range m.recuerdos {
		if strings.Contains(r.Texto, valor) {
			donde = append(donde, "recuerdo:"+id)
		}
	}
	for id, d := range m.derivados {
		if strings.Contains(d.Contenido, valor) {
			donde = append(donde, "derivado:"+id)
		}
	}
	sort.Strings(donde)
	return donde
}

// Constancias devuelve el registro de propagaciones.
func (m *Memoria) Constancias() []Constancia {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Constancia(nil), m.constancias...)
}

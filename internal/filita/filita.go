package filita

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Estado string

const (
	Pendiente  Estado = "pendiente"
	Corriendo  Estado = "corriendo"
	Completada Estado = "completada"
	Fallida    Estado = "fallida"
	Cancelada  Estado = "cancelada"
)

// Mision es una unidad encolada. Tarea y Contenido viajan con la
// misión para que el ejecutor de Drenar sea genérico: quien drena
// puede estar resolviendo la misión de otro chat y jamás debe
// aplicarle los bytes de su propio documento. Contenido se libera
// al llegar a estado final; la idempotencia queda en el ID (hash).
type Mision struct {
	ID, Nombre        string
	Tarea             string
	Contenido         []byte
	Estado            Estado
	Intentos          int
	Motivo, Resultado string
	Creada            time.Time
}

// maxMisiones acota la memoria de idempotencia: al superarlo se
// podan las misiones finales más viejas (nunca una pendiente o en
// curso). Reenviar algo ya podado reprocesa; esa ventana es el
// límite declarado, no un olvido silencioso sin tope.
const maxMisiones = 256

type Cola struct {
	mu     sync.Mutex
	drenMu sync.Mutex // un solo Drenar a la vez; el segundo espera y ve el estado final
	orden  []string
	porID  map[string]*Mision
	Plazo  time.Duration
}

func Nueva() *Cola { return &Cola{porID: map[string]*Mision{}, Plazo: 10 * time.Minute} }

// IDDe es el hash de idempotencia: tarea y contenido separados por
// un byte nulo para que «ab»+«c» no choque con «a»+«bc».
func IDDe(tarea string, contenido []byte) string {
	h := sha256.New()
	h.Write([]byte(tarea))
	h.Write([]byte{0})
	h.Write(contenido)
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// Encolar es idempotente: mismo hash devuelve la misión existente, incluso fallida.
// El puntero devuelto es la misión viva; para leer su estado con
// concurrencia úsese Buscar, que devuelve una copia.
func (c *Cola) Encolar(nombre, tarea string, contenido []byte) (*Mision, bool) {
	id := IDDe(tarea, contenido)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.porID == nil {
		c.porID = map[string]*Mision{}
	}
	if m, ok := c.porID[id]; ok {
		return m, false
	}
	c.podarLocked()
	m := &Mision{
		ID:        id,
		Nombre:    nombre,
		Tarea:     tarea,
		Contenido: append([]byte(nil), contenido...),
		Estado:    Pendiente,
		Creada:    time.Now(),
	}
	c.porID[id] = m
	c.orden = append(c.orden, id)
	return m, true
}

// podarLocked retira misiones finales viejas hasta caber en el tope.
func (c *Cola) podarLocked() {
	for len(c.porID) >= maxMisiones {
		podada := false
		for i, id := range c.orden {
			m := c.porID[id]
			if m == nil || m.Estado == Completada || m.Estado == Fallida || m.Estado == Cancelada {
				delete(c.porID, id)
				c.orden = append(c.orden[:i], c.orden[i+1:]...)
				podada = true
				break
			}
		}
		if !podada {
			return // todo pendiente/en curso: no se pierde trabajo por podar
		}
	}
}

// Buscar devuelve una copia de la misión (sin Contenido) para leer
// estado/resultado sin carrera con el worker que drena.
func (c *Cola) Buscar(id string) (Mision, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, ok := c.porID[id]
	if !ok {
		return Mision{}, false
	}
	copia := *m
	copia.Contenido = nil
	return copia, true
}

type Ejecutor func(m *Mision) (string, error)
type ErrorPermanente struct{ Msg string }

func (e ErrorPermanente) Error() string { return e.Msg }

// Drenar siempre termina en estado final cada misión pendiente
// (incluidas las encoladas mientras drena): permanente muere al
// primer intento, transitorio máximo 3, mismo error repetido se
// corta en el segundo, un pánico del ejecutor cierra como fallida
// y un resultado vacío nunca cuenta como completada — sin texto no
// hay «ya lo leí». Drenares concurrentes se serializan: el segundo
// espera y al entrar ya ve los estados finales, no reprocesa.
// El ejecutor no debe llamar Drenar sobre la misma cola.
func (c *Cola) Drenar(ej Ejecutor) {
	if ej == nil {
		ej = func(m *Mision) (string, error) {
			return "", ErrorPermanente{Msg: "sin ejecutor para esta misión"}
		}
	}
	c.drenMu.Lock()
	defer c.drenMu.Unlock()
	for {
		m := c.siguientePendiente()
		if m == nil {
			return
		}
		c.correr(m, ej)
	}
}

func (c *Cola) siguientePendiente() *Mision {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range c.orden {
		if m := c.porID[id]; m != nil && m.Estado == Pendiente {
			m.Estado = Corriendo
			return m
		}
	}
	return nil
}

func (c *Cola) correr(m *Mision, ej Ejecutor) {
	cerrar := func(estado Estado, resultado, motivo string) {
		c.mu.Lock()
		m.Estado = estado
		m.Resultado = resultado
		m.Motivo = motivo
		m.Contenido = nil // estado final: los bytes ya no hacen falta
		c.mu.Unlock()
	}
	var ultimo string
	for {
		c.mu.Lock()
		if m.Intentos >= 3 {
			c.mu.Unlock()
			cerrar(Fallida, "", "se agotaron los intentos sin resultado")
			return
		}
		m.Intentos++
		c.mu.Unlock()

		res, err := ejecutarSeguro(ej, m)
		switch {
		case err == nil && strings.TrimSpace(res) != "":
			cerrar(Completada, res, "")
			return
		case err == nil:
			cerrar(Fallida, "", "terminó sin texto; no lo doy por leído")
			return
		}
		if _, ok := err.(ErrorPermanente); ok {
			cerrar(Fallida, "", err.Error())
			return
		}
		if err.Error() == ultimo {
			cerrar(Fallida, "", "se repitió igual; no lo sigo intentando: "+err.Error())
			return
		}
		ultimo = err.Error()
		c.mu.Lock()
		intentos := m.Intentos
		c.mu.Unlock()
		if intentos >= 3 {
			cerrar(Fallida, "", fmt.Sprintf("falló tras 3 intentos: %v", err))
			return
		}
	}
}

func ejecutarSeguro(ej Ejecutor, m *Mision) (res string, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = "", ErrorPermanente{Msg: fmt.Sprintf("fallo interno al procesarlo: %v", r)}
		}
	}()
	return ej(m)
}

func (c *Cola) Resumen() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var p, ok, f int
	for _, m := range c.porID {
		switch m.Estado {
		case Pendiente, Corriendo:
			p++
		case Completada:
			ok++
		case Fallida, Cancelada:
			f++
		}
	}
	return fmt.Sprintf("pendientes %d, listas %d, fallidas %d", p, ok, f)
}

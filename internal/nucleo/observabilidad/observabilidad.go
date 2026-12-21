// Package observabilidad: trazas, replay y explicación. Ver qué leyó,
// llamó, supuso y costó el agente, y poder reproducir la corrida desde
// el registro de eventos (replay determinista de decisiones, no del mundo).
package observabilidad

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Tipo de evento.
type Tipo string

const (
	Lectura   Tipo = "lectura"  // qué leyó (fuente, fragmento)
	Llamada   Tipo = "llamada"  // herramienta/modelo llamado
	Supuesto  Tipo = "supuesto" // qué supuso y por qué
	Decision  Tipo = "decision"
	Costo     Tipo = "costo" // tokens/dinero/tiempo
	ErrorTipo Tipo = "error"
)

// Evento de una corrida.
type Evento struct {
	Seq      int
	Cuando   time.Time
	Corrida  string
	Tipo     Tipo
	Detalle  string
	Datos    map[string]string
	Tokens   int
	CostoUSD float64
}

// Trazador concurrente.
type Trazador struct {
	mu      sync.Mutex
	eventos []Evento
	Reloj   func() time.Time
}

func Nuevo() *Trazador { return &Trazador{Reloj: time.Now} }

// Registrar un evento.
func (t *Trazador) Registrar(corrida string, tipo Tipo, detalle string, datos map[string]string) Evento {
	t.mu.Lock()
	defer t.mu.Unlock()
	e := Evento{Seq: len(t.eventos) + 1, Cuando: t.Reloj(), Corrida: corrida,
		Tipo: tipo, Detalle: detalle, Datos: datos}
	t.eventos = append(t.eventos, e)
	return e
}

// RegistrarCosto anota tokens y costo de una llamada.
func (t *Trazador) RegistrarCosto(corrida, detalle string, tokens int, usd float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.eventos = append(t.eventos, Evento{Seq: len(t.eventos) + 1, Cuando: t.Reloj(),
		Corrida: corrida, Tipo: Costo, Detalle: detalle, Tokens: tokens, CostoUSD: usd})
}

// Eventos de una corrida en orden.
func (t *Trazador) Eventos(corrida string) []Evento {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []Evento
	for _, e := range t.eventos {
		if e.Corrida == corrida {
			out = append(out, e)
		}
	}
	return out
}

// Resumen de una corrida: conteos por tipo, tokens y costo total.
type Resumen struct {
	Corrida  string
	PorTipo  map[Tipo]int
	Tokens   int
	CostoUSD float64
	Duracion time.Duration
}

func (t *Trazador) Resumen(corrida string) Resumen {
	evs := t.Eventos(corrida)
	r := Resumen{Corrida: corrida, PorTipo: map[Tipo]int{}}
	for _, e := range evs {
		r.PorTipo[e.Tipo]++
		r.Tokens += e.Tokens
		r.CostoUSD += e.CostoUSD
	}
	if len(evs) > 1 {
		r.Duracion = evs[len(evs)-1].Cuando.Sub(evs[0].Cuando)
	}
	return r
}

// Explicar produce la explicación legible de una corrida: qué leyó, qué
// llamó, qué supuso, qué decidió y cuánto costó.
func (t *Trazador) Explicar(corrida string) string {
	evs := t.Eventos(corrida)
	var b strings.Builder
	fmt.Fprintf(&b, "Corrida %s (%d eventos)\n", corrida, len(evs))
	for _, e := range evs {
		fmt.Fprintf(&b, "%d. [%s] %s", e.Seq, e.Tipo, e.Detalle)
		if len(e.Datos) > 0 {
			claves := make([]string, 0, len(e.Datos))
			for k := range e.Datos {
				claves = append(claves, k)
			}
			sort.Strings(claves)
			partes := make([]string, 0, len(claves))
			for _, k := range claves {
				partes = append(partes, k+"="+e.Datos[k])
			}
			fmt.Fprintf(&b, " (%s)", strings.Join(partes, ", "))
		}
		if e.Tipo == Costo {
			fmt.Fprintf(&b, " [%d tokens, US$%.4f]", e.Tokens, e.CostoUSD)
		}
		b.WriteString("\n")
	}
	r := t.Resumen(corrida)
	fmt.Fprintf(&b, "Total: %d tokens, US$%.4f\n", r.Tokens, r.CostoUSD)
	return b.String()
}

// Exportar/Importar JSON para replay en otro proceso/momento.
func (t *Trazador) Exportar(corrida string) ([]byte, error) {
	return json.Marshal(t.Eventos(corrida))
}

// Replay recorre eventos exportados aplicando un manejador por evento en
// orden; sirve para reproducir decisiones y detectar divergencias.
func Replay(datos []byte, manejar func(Evento) error) error {
	var evs []Evento
	if err := json.Unmarshal(datos, &evs); err != nil {
		return err
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].Seq < evs[j].Seq })
	for _, e := range evs {
		if err := manejar(e); err != nil {
			return fmt.Errorf("replay seq %d: %w", e.Seq, err)
		}
	}
	return nil
}

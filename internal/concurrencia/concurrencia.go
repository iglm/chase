// Package concurrencia reúne las cuatro piezas que Chase hoy
// reinventa a mano en cada sitio (semáforo + WaitGroup +
// resultados indexados en agentico, aprendizaje, arnes,
// probar_modelos, daily, fastfind...) en primitivas puras de Go
// (solo biblioteca estándar, sin dependencias nuevas), con las
// reglas de la casa ya incorporadas:
//
// Origen y crédito: prototipo de la auditoría de goroutines
// M-450 carril D (2026-12-24,
// ~/workspace/m450-pi-auditoria/prototipo-goroutines/concurrencia,
// informe CARRIL-D-GOROUTINES.md), adoptado en el carril B de la
// misma misión con autorización de Lucas. La adopción endurece
// tres bordes que el prototipo dejaba implícitos: un contexto
// nil se trata como context.Background() en vez de tumbar el
// proceso, el plazo por elemento de Lote también acota cada
// escritura-barrera (antes corría sin vigilancia) y
// CancelarAlPrimerError detiene el lote completo, no solo el
// segmento de lecturas en curso. Este paquete por sí solo no
// migra ningún llamador existente: cada sitio adopta la
// primitiva cuando se toca, como recomienda el informe.
//
//   - Pool fijo de trabajadores: nunca una goroutine por elemento
//     esperando en un semáforo (la lección que web.FetchMany ya
//     aprendió y probar_modelos/headlines aún no).
//   - Cancelación real por context en cada espera: adquirir cupo,
//     despachar y ejecutar escuchan ctx.Done().
//   - Pánico aislado por trabajo: un trabajo que se cae no tumba
//     el proceso ni a sus hermanos.
//   - Orden de salida = orden de entrada, siempre.
//   - Huérfanos contados: un trabajo que ignora su plazo cierra
//     declarado, pero su goroutine queda contada hasta que sale
//     de verdad (la regla que filita y swarm ya aplican a mano).
package concurrencia

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Resultado es la salida de un elemento: valor o error, nunca ambos
// a medias. Indice conserva el orden declarado.
type Resultado[T any] struct {
	Indice int
	Valor  T
	Err    error
}

// Opciones acota un Map. Cero = valores seguros por defecto.
type Opciones struct {
	// Trabajadores: goroutines vivas a la vez. Defecto 4, techo 32
	// (el mismo techo de máquina que swarm ya usa).
	Trabajadores int
	// PlazoPorElemento: plazo individual por elemento, derivado
	// del ctx padre. Cero = sin plazo individual.
	PlazoPorElemento time.Duration
	// CancelarAlPrimerError: el primer error cancela el ctx de los
	// hermanos (estilo errgroup). Apagado = se recogen todos los
	// resultados y errores, como hacen swarm y daily.
	CancelarAlPrimerError bool
}

// contextoSeguro trata un nil como Background: la casa pasa ctx
// de turno que a veces nace nil fuera de turno (ctxTurno ya lo
// resuelve, pero la primitiva no debe tumbar el proceso si un
// llamador nuevo se despista).
func contextoSeguro(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func (o Opciones) normalizar(n int) Opciones {
	if o.Trabajadores <= 0 {
		o.Trabajadores = 4
	}
	if o.Trabajadores > 32 {
		o.Trabajadores = 32
	}
	if o.Trabajadores > n && n > 0 {
		o.Trabajadores = n
	}
	return o
}

// huerfanos cuenta goroutines que ya cerraron declarado (plazo o
// cancelación) pero aún no salieron. Es el contador global que hoy
// solo filita lleva (filitaMaxHuerfanos); aquí cualquier Map con
// plazo alimenta el mismo contador observable.
var huerfanos atomic.Int64

// Huerfanos reporta cuántas goroutines declaradas cerradas siguen
// vivas. Para /doctor y para frenar trabajo nuevo si crece.
func Huerfanos() int64 { return huerfanos.Load() }

// Map ejecuta fn sobre cada elemento con pool fijo acotado y
// devuelve un Resultado por elemento, en orden de entrada.
//
// Con PlazoPorElemento > 0 cada elemento corre en su goroutine
// vigilada: si vence el plazo, Map cierra ese elemento declarado
// con context.DeadlineExceeded y sigue; la goroutine tardía queda
// contada en Huerfanos hasta que sale y su resultado se descarta.
// Sin plazo por elemento, fn corre en el trabajador y debe honrar
// ctx (toda llamada de red/proceso de Chase ya lo hace).
func Map[E, T any](ctx context.Context, elementos []E, op Opciones,
	fn func(ctx context.Context, e E) (T, error)) []Resultado[T] {

	ctx = contextoSeguro(ctx)
	n := len(elementos)
	out := make([]Resultado[T], n)
	for i := range out {
		out[i].Indice = i
	}
	if n == 0 {
		return out
	}
	op = op.normalizar(n)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var primerError atomic.Bool
	fallar := func(i int, err error) {
		out[i].Err = err
		if op.CancelarAlPrimerError && primerError.CompareAndSwap(false, true) {
			cancel()
		}
	}

	ejecutar := func(i int) {
		if err := ctx.Err(); err != nil {
			fallar(i, err)
			return
		}
		if op.PlazoPorElemento <= 0 {
			valor, err := llamarSeguro(ctx, elementos[i], fn)
			if err != nil {
				fallar(i, err)
				return
			}
			out[i].Valor = valor
			return
		}
		ectx, ecancel := context.WithTimeout(ctx, op.PlazoPorElemento)
		defer ecancel()
		type salida struct {
			valor T
			err   error
		}
		// Canal con cupo 1: el tardío nunca se bloquea al entregar
		// un resultado que ya nadie lee (regla swarm/filita).
		ch := make(chan salida, 1)
		var salio atomic.Bool
		go func() {
			defer salio.Store(true)
			valor, err := llamarSeguro(ectx, elementos[i], fn)
			ch <- salida{valor, err}
		}()
		select {
		case s := <-ch:
			if s.err != nil {
				fallar(i, s.err)
				return
			}
			out[i].Valor = s.valor
		case <-ectx.Done():
			fallar(i, ectx.Err())
			if !salio.Load() {
				huerfanos.Add(1)
				go func() {
					<-ch // espera la salida real, descarta el tardío
					huerfanos.Add(-1)
				}()
			}
		}
	}

	// Despacho: el productor también escucha la cancelación; los
	// elementos no despachados quedan declarados, no colgados.
	trabajos := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < op.Trabajadores; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range trabajos {
				ejecutar(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		select {
		case trabajos <- i:
		case <-ctx.Done():
			for ; i < n; i++ {
				out[i].Err = ctx.Err()
			}
			close(trabajos)
			wg.Wait()
			return out
		}
	}
	close(trabajos)
	wg.Wait()
	return out
}

// llamarSeguro aísla el pánico de un trabajo como error clasificado.
func llamarSeguro[E, T any](ctx context.Context, e E,
	fn func(ctx context.Context, e E) (T, error)) (valor T, err error) {
	defer func() {
		if r := recover(); r != nil {
			var cero T
			valor, err = cero, fmt.Errorf("el trabajo se cayó y fue aislado: %v", r)
		}
	}()
	return fn(ctx, e)
}

// --- Lote con barreras: el arreglo de execParalelo -----------------
//
// Hoy execParalelo (internal/agent/toolloop.go) ejecuta TODAS las
// escrituras primero en serie y después las lecturas en paralelo:
// una lectura declarada antes de una escritura termina corriendo
// después de ella, y su lista local de escrituras (8 nombres) no
// coincide con herramientasEscritura (13 nombres), así que
// anotar_nota/olvidar_chase/delegar_encargo/comandante_chase/
// enjambre_chase corren hoy como "lecturas" en clones paralelos.
//
// Lote corrige ambas cosas con una sola fuente de verdad (el
// predicado esEscritura que el llamador pasa, idealmente el mapa
// herramientasEscritura) y semántica de barrera por segmentos:
// lecturas consecutivas corren en paralelo; cada escritura es una
// barrera que corre sola, en su posición declarada. El orden
// observable es exactamente el orden declarado.

// Lote ejecuta elementos respetando barreras de escritura. Un
// esEscritura nil clasifica todo como lectura (equivale a Map).
// Con CancelarAlPrimerError, el primer error de cualquier
// segmento o barrera declara el resto del lote como cancelado
// sin ejecutarlo; sin esa opción se recogen todos los errores.
// PlazoPorElemento también acota cada escritura: la barrera
// corre sola, pero vigilada igual que una lectura, con su
// huérfano contado si ignora el plazo.
func Lote[E, T any](ctx context.Context, elementos []E, op Opciones,
	esEscritura func(E) bool,
	fn func(ctx context.Context, e E) (T, error)) []Resultado[T] {

	ctx = contextoSeguro(ctx)
	if esEscritura == nil {
		esEscritura = func(E) bool { return false }
	}
	out := make([]Resultado[T], len(elementos))
	for i := range out {
		out[i].Indice = i
	}
	detener := func(desde int) []Resultado[T] {
		for ; desde < len(elementos); desde++ {
			out[desde].Err = context.Canceled
		}
		return out
	}
	i := 0
	for i < len(elementos) {
		if err := ctx.Err(); err != nil {
			for ; i < len(elementos); i++ {
				out[i].Err = err
			}
			return out
		}
		if esEscritura(elementos[i]) {
			// Barrera de un solo elemento vía Map: mismo plazo
			// por elemento, mismo aislamiento de pánico y misma
			// cancelación que el segmento de lecturas.
			r := Map(ctx, elementos[i:i+1], op, fn)[0]
			out[i].Valor, out[i].Err = r.Valor, r.Err
			i++
			if op.CancelarAlPrimerError && r.Err != nil {
				return detener(i)
			}
			continue
		}
		// Segmento de lecturas consecutivas: en paralelo acotado.
		j := i
		for j < len(elementos) && !esEscritura(elementos[j]) {
			j++
		}
		segmento := Map(ctx, elementos[i:j], op, fn)
		fallo := false
		for k, r := range segmento {
			out[i+k].Valor, out[i+k].Err = r.Valor, r.Err
			if r.Err != nil {
				fallo = true
			}
		}
		i = j
		if op.CancelarAlPrimerError && fallo {
			return detener(i)
		}
	}
	return out
}

// --- Cupo global: el techo que a la filita le falta ----------------
//
// La filita acota 8 subagentes POR CHAT y 200 en cola por chat,
// pero el número de chats no tiene techo: 100 chats = 800 misiones
// vivas contra el mismo modelo/RAM. Cupo es el semáforo global que
// se adquiere antes de arrancar y se suelta al salir de verdad;
// esperar cupo escucha la cancelación (nunca goroutines esperando
// sin plazo) y el rechazo se declara, no se traga.

type Cupo struct {
	sem chan struct{}
}

// NuevoCupo crea un cupo global de n ejecuciones simultáneas.
func NuevoCupo(n int) *Cupo {
	if n <= 0 {
		n = 16
	}
	if n > 256 {
		n = 256
	}
	return &Cupo{sem: make(chan struct{}, n)}
}

// Adquirir espera un puesto o la cancelación. Devuelve la función
// de liberación (idempotente) o el error del contexto. Un
// contexto ya vencido no adquiere aunque haya puesto libre: el
// llamador cancelado no debe arrancar trabajo nuevo.
func (c *Cupo) Adquirir(ctx context.Context) (liberar func(), err error) {
	if c == nil || c.sem == nil {
		return nil, fmt.Errorf("cupo sin inicializar: usa NuevoCupo")
	}
	ctx = contextoSeguro(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case c.sem <- struct{}{}:
		var una sync.Once
		return func() { una.Do(func() { <-c.sem }) }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// EnUso reporta puestos ocupados ahora (observabilidad /doctor).
func (c *Cupo) EnUso() int {
	if c == nil {
		return 0
	}
	return len(c.sem)
}

// --- Vuelo único: anti-estampida de caché y descargas --------------
//
// Hoy Brief/FetchHeadlines (daily), el catálogo de modelos y la
// descarga HF en segundo plano no deduplican: N chats pidiendo lo
// mismo a la vez = N llamadas de red idénticas. VueloUnico hace
// que la primera llamada ejecute y las demás esperen el mismo
// resultado; si el contexto de un esperante vence, ese esperante
// se va sin tumbar el vuelo de los demás.

type vuelo[T any] struct {
	listo chan struct{}
	valor T
	err   error
}

type VueloUnico[T any] struct {
	mu     sync.Mutex
	vuelos map[string]*vuelo[T]
}

// Hacer ejecuta fn una sola vez por clave entre llamadas
// concurrentes. La clave se libera al terminar: la siguiente
// llamada vuelve a ejecutar (esto deduplica en vuelo, no cachea).
// El vuelo corre con el contexto del líder: cancelar al líder
// cancela el vuelo compartido y los esperantes reciben ese
// error; para descargas largas conviene que el líder sea una
// goroutine de fondo con contexto propio y cancelación
// explícita, no un turno (nota del prototipo M-450 carril D).
func (v *VueloUnico[T]) Hacer(ctx context.Context, clave string,
	fn func(ctx context.Context) (T, error)) (T, error) {

	ctx = contextoSeguro(ctx)
	v.mu.Lock()
	if v.vuelos == nil {
		v.vuelos = map[string]*vuelo[T]{}
	}
	if enCurso, ok := v.vuelos[clave]; ok {
		v.mu.Unlock()
		select {
		case <-enCurso.listo:
			return enCurso.valor, enCurso.err
		case <-ctx.Done():
			var cero T
			return cero, ctx.Err()
		}
	}
	enCurso := &vuelo[T]{listo: make(chan struct{})}
	v.vuelos[clave] = enCurso
	v.mu.Unlock()

	// El líder corre con su ctx; un pánico suyo no deja esperantes
	// colgados para siempre.
	func() {
		defer func() {
			if r := recover(); r != nil {
				enCurso.err = fmt.Errorf("el trabajo se cayó y fue aislado: %v", r)
			}
		}()
		enCurso.valor, enCurso.err = fn(ctx)
	}()

	v.mu.Lock()
	delete(v.vuelos, clave)
	v.mu.Unlock()
	close(enCurso.listo)
	return enCurso.valor, enCurso.err
}

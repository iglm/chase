package agent

// Caché de evidencia de búsqueda (pieza aislada, SIN conectar aún
// al flujo vivo: busqueda_viva/evidence_loop siguen como están
// hasta que Lucas apruebe el cableado). Propósito: no repetir
// búsquedas idénticas, no martillar un proveedor caído y no
// servir evidencia vencida como si fuera actual.
//
// Reglas de la casa que esta pieza garantiza por construcción:
//   - TTL por clase: precios corto, TRM diario (vence a la
//     medianoche de America/Bogota, no 24 h después de guardada),
//     catálogo medio, general intermedio.
//   - Caché negativa por hash: la consulta cruda nunca se guarda,
//     solo su SHA-256 normalizado; un fallo conocido no se
//     reintenta antes de su vencimiento.
//   - Fallos clasificados: transitorio / permanente / ambiguo /
//     inseguro. Solo el transitorio reintenta, con backoff
//     1 s / 4 s / 15 s, y alimenta el circuit breaker por
//     proveedor. Lo inseguro nunca reintenta ni se sirve.
//   - «No sé» cuesta 0 tokens: RespuestaNoSeBusqueda nace con
//     Input=Output=0 y AuditarTokensNoSe caza cualquier «no sé»
//     que haya quemado modelo.
//
// API mínima para el futuro cableado:
//
//	c := NuevaBusquedaCache(OpcionesBusquedaCache{})
//	if ev, ok := c.Obtener(consulta, EvidenciaPrecio); ok { … }
//	if fallo, ok := c.ObtenerNegativa(consulta, EvidenciaPrecio); ok { … }
//	if ok, _ := c.Permitir(proveedor); !ok { … circuito abierto … }
//	res, prov, err := buscador.Search(ctx, consulta)
//	if err != nil || len(res) == 0 {
//		fallo := c.RegistrarFallo(consulta, EvidenciaPrecio, prov, err, intento)
//		… esperar fallo.Backoff si fallo.Reintentable …
//	}
//	c.Guardar(consulta, EvidenciaPrecio, prov, res)

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/web"
)

// ClaseEvidencia decide el TTL de una evidencia guardada.
type ClaseEvidencia string

const (
	EvidenciaPrecio   ClaseEvidencia = "precio"   // TTL corto
	EvidenciaTRM      ClaseEvidencia = "trm"      // diario: vence a medianoche Bogotá
	EvidenciaCatalogo ClaseEvidencia = "catalogo" // TTL medio
	EvidenciaGeneral  ClaseEvidencia = "general"  // TTL intermedio
)

// TTL de evidencia positiva. La TRM no tiene duración fija: vence
// a la siguiente medianoche America/Bogota (ver expiraEn).
const (
	TTLPrecioBusqueda   = 5 * time.Minute
	TTLCatalogoBusqueda = 6 * time.Hour
	TTLGeneralBusqueda  = time.Hour
)

// TTL de la caché negativa según la clase de fallo. El transitorio
// no usa constante: su negativa dura el backoff que le toca, para
// que la propia caché imponga la espera entre reintentos.
const (
	TTLNegativaAmbiguo    = 2 * time.Minute
	TTLNegativaPermanente = 30 * time.Minute
	TTLNegativaInseguro   = 30 * time.Minute
	// Transitorio sin reintentos restantes: pausa corta para no
	// entrar en bucle inmediato contra un proveedor caído.
	ttlNegativaTransitorioAgotado = time.Minute
)

// ClaseFallo clasifica por qué una búsqueda no trajo evidencia.
type ClaseFallo string

const (
	FalloTransitorio ClaseFallo = "transitorio" // red, timeout, 429, 5xx: reintenta con backoff
	FalloPermanente  ClaseFallo = "permanente"  // 400/401/404, apagado, clave inválida: no reintenta
	FalloAmbiguo     ClaseFallo = "ambiguo"     // sin resultados, 403/muro, respuesta rara: no prueba ausencia
	FalloInseguro    ClaseFallo = "inseguro"    // SSRF, IP privada, certificado: nunca reintenta ni se sirve
)

// MaxReintentosBusqueda es cuántas veces se reintenta un fallo
// transitorio (esperas de 1 s, 4 s y 15 s antes de cada reintento).
const MaxReintentosBusqueda = 3

// BackoffBusqueda devuelve la espera antes del reintento n
// (1-based): 1 s, 4 s, 15 s; más allá se queda en 15 s como techo,
// aunque Reintentable ya no autoriza reintentar.
func BackoffBusqueda(reintento int) time.Duration {
	switch {
	case reintento <= 0:
		return 0
	case reintento == 1:
		return time.Second
	case reintento == 2:
		return 4 * time.Second
	default:
		return 15 * time.Second
	}
}

// EvidenciaBusqueda es un resultado de búsqueda guardado, con su
// procedencia y su vencimiento declarados: quien la sirva puede
// decir de cuándo es en vez de presentarla como recién buscada.
type EvidenciaBusqueda struct {
	Clase      ClaseEvidencia
	Proveedor  string
	Resultados []web.Result // copia: mutarla no toca la caché
	ObtenidaEn time.Time
	ExpiraEn   time.Time
	DesdeCache bool // true cuando sale de Obtener, no de Guardar
}

// FalloBusqueda es un fallo clasificado y (si se registró) guardado
// en la caché negativa. No lleva el error crudo ni la consulta:
// solo el hash, la clase y un código corto, para no filtrar texto
// del proveedor ni del usuario a registros o respuestas.
type FalloBusqueda struct {
	Hash           string
	ClaseEvidencia ClaseEvidencia
	Clase          ClaseFallo
	Codigo         string // p. ej. "http-503", "timeout", "sin-resultados"
	Proveedor      string
	Reintentable   bool
	Backoff        time.Duration // espera sugerida antes de reintentar (0 si no reintenta)
	RegistradoEn   time.Time
	ReintentarEn   time.Time // vencimiento de la negativa; antes de esto no se rebusca
	DesdeCache     bool
}

// EstadoCircuito es el estado del circuit breaker de un proveedor.
type EstadoCircuito string

const (
	CircuitoCerrado     EstadoCircuito = "cerrado"     // flujo normal
	CircuitoAbierto     EstadoCircuito = "abierto"     // en enfriamiento: no se llama al proveedor
	CircuitoSemiabierto EstadoCircuito = "semiabierto" // enfriamiento cumplido: una sonda a la vez
)

// EstadisticasBusquedaCache son conteos de auditoría. No estima
// tokens ahorrados: eso no se sabe y no se inventa.
type EstadisticasBusquedaCache struct {
	Aciertos          int // evidencia positiva servida desde caché
	Ausencias         int // Obtener sin evidencia vigente
	NegativasServidas int // fallos servidos desde la caché negativa
	Guardadas         int
	FallosRegistrados int
	AperturasCircuito int
	RechazosCircuito  int // Permitir denegado por circuito abierto/sonda ocupada
	Entradas          int // entradas vivas (positivas + negativas) al momento de leer
}

// OpcionesBusquedaCache ajusta la caché; el cero es válido y usa
// los valores por defecto documentados en cada campo.
type OpcionesBusquedaCache struct {
	MaxEntradas    int              // tope de entradas vivas (defecto 512); al llenarse sale la más vieja
	UmbralCircuito int              // fallos transitorios seguidos que abren el circuito (defecto 3)
	Enfriamiento   time.Duration    // cuánto dura abierto el circuito (defecto 60 s)
	SondaTTL       time.Duration    // cuánto vale el reclamo de la sonda semiabierta (defecto 30 s)
	Ahora          func() time.Time // reloj inyectable para pruebas (defecto time.Now)
	Zona           *time.Location   // zona del vencimiento TRM (defecto America/Bogota)
}

type entradaPositiva struct {
	evidencia EvidenciaBusqueda
}

type entradaNegativa struct {
	fallo FalloBusqueda
}

type circuitoProveedor struct {
	fallosSeguidos int
	abiertoHasta   time.Time
	sondaHasta     time.Time // reclamo de sonda vigente hasta esta hora
}

// BusquedaCache es segura para uso concurrente.
type BusquedaCache struct {
	mu        sync.Mutex
	positivas map[string]*entradaPositiva
	negativas map[string]*entradaNegativa
	circuitos map[string]*circuitoProveedor
	stats     EstadisticasBusquedaCache

	maxEntradas    int
	umbralCircuito int
	enfriamiento   time.Duration
	sondaTTL       time.Duration
	ahora          func() time.Time
	zona           *time.Location
}

// NuevaBusquedaCache crea la caché con los defectos documentados.
func NuevaBusquedaCache(op OpcionesBusquedaCache) *BusquedaCache {
	c := &BusquedaCache{
		positivas:      make(map[string]*entradaPositiva),
		negativas:      make(map[string]*entradaNegativa),
		circuitos:      make(map[string]*circuitoProveedor),
		maxEntradas:    op.MaxEntradas,
		umbralCircuito: op.UmbralCircuito,
		enfriamiento:   op.Enfriamiento,
		sondaTTL:       op.SondaTTL,
		ahora:          op.Ahora,
		zona:           op.Zona,
	}
	if c.maxEntradas <= 0 {
		c.maxEntradas = 512
	}
	if c.umbralCircuito <= 0 {
		c.umbralCircuito = 3
	}
	if c.enfriamiento <= 0 {
		c.enfriamiento = 60 * time.Second
	}
	if c.sondaTTL <= 0 {
		c.sondaTTL = 30 * time.Second
	}
	if c.ahora == nil {
		c.ahora = time.Now
	}
	if c.zona == nil {
		if loc, err := time.LoadLocation("America/Bogota"); err == nil {
			c.zona = loc
		} else {
			c.zona = time.FixedZone("America/Bogota", -5*60*60)
		}
	}
	return c
}

// HashConsultaBusqueda es la clave de ambas cachés: SHA-256 de la
// clase + consulta normalizada (minúsculas, espacios colapsados).
// La consulta cruda no se almacena en ninguna parte de la caché.
func HashConsultaBusqueda(consulta string, clase ClaseEvidencia) string {
	norm := strings.Join(strings.Fields(strings.ToLower(consulta)), " ")
	suma := sha256.Sum256([]byte(string(claseValida(clase)) + "\x00" + norm))
	return hex.EncodeToString(suma[:])
}

func claseValida(clase ClaseEvidencia) ClaseEvidencia {
	switch clase {
	case EvidenciaPrecio, EvidenciaTRM, EvidenciaCatalogo:
		return clase
	default:
		return EvidenciaGeneral
	}
}

// expiraEn calcula el vencimiento de una evidencia obtenida en
// ahora. La TRM vence a la siguiente medianoche de la zona: una
// TRM guardada a las 23:30 no puede servirse como «de hoy» a las
// 00:30 del día siguiente.
func (c *BusquedaCache) expiraEn(clase ClaseEvidencia, ahora time.Time) time.Time {
	switch claseValida(clase) {
	case EvidenciaPrecio:
		return ahora.Add(TTLPrecioBusqueda)
	case EvidenciaCatalogo:
		return ahora.Add(TTLCatalogoBusqueda)
	case EvidenciaTRM:
		local := ahora.In(c.zona)
		medianoche := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, c.zona)
		return medianoche
	default:
		return ahora.Add(TTLGeneralBusqueda)
	}
}

// Guardar guarda evidencia positiva y limpia cualquier negativa de
// la misma consulta. Sin resultados no guarda nada (eso es un
// fallo ambiguo: va por RegistrarFallo) y devuelve ok=false.
// Guardar también cuenta como éxito del proveedor: cierra su
// circuito y reinicia su racha de fallos.
func (c *BusquedaCache) Guardar(consulta string, clase ClaseEvidencia, proveedor string, resultados []web.Result) (EvidenciaBusqueda, bool) {
	if strings.TrimSpace(consulta) == "" || len(resultados) == 0 {
		return EvidenciaBusqueda{}, false
	}
	clase = claseValida(clase)
	ahora := c.ahora()
	ev := EvidenciaBusqueda{
		Clase:      clase,
		Proveedor:  strings.TrimSpace(proveedor),
		Resultados: append([]web.Result(nil), resultados...),
		ObtenidaEn: ahora,
		ExpiraEn:   c.expiraEn(clase, ahora),
	}
	clave := HashConsultaBusqueda(consulta, clase)

	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.negativas, clave)
	if _, existe := c.positivas[clave]; !existe {
		c.hacerEspacio(ahora)
	}
	guardada := ev
	guardada.Resultados = append([]web.Result(nil), ev.Resultados...)
	c.positivas[clave] = &entradaPositiva{evidencia: guardada}
	c.registrarExitoProveedor(proveedor)
	c.stats.Guardadas++
	return ev, true
}

// Obtener devuelve la evidencia vigente de la consulta, si la hay.
// Una entrada vencida se borra y cuenta como ausencia: nunca se
// sirve evidencia vencida como actual.
func (c *BusquedaCache) Obtener(consulta string, clase ClaseEvidencia) (EvidenciaBusqueda, bool) {
	clave := HashConsultaBusqueda(consulta, clase)
	ahora := c.ahora()

	c.mu.Lock()
	defer c.mu.Unlock()
	entrada, ok := c.positivas[clave]
	if !ok || !ahora.Before(entrada.evidencia.ExpiraEn) {
		if ok {
			delete(c.positivas, clave)
		}
		c.stats.Ausencias++
		return EvidenciaBusqueda{}, false
	}
	ev := entrada.evidencia
	ev.Resultados = append([]web.Result(nil), entrada.evidencia.Resultados...)
	ev.DesdeCache = true
	c.stats.Aciertos++
	return ev, true
}

// ObtenerNegativa devuelve el fallo vigente de la consulta, si lo
// hay: mientras viva, no se vuelve a buscar lo mismo.
func (c *BusquedaCache) ObtenerNegativa(consulta string, clase ClaseEvidencia) (FalloBusqueda, bool) {
	clave := HashConsultaBusqueda(consulta, clase)
	ahora := c.ahora()

	c.mu.Lock()
	defer c.mu.Unlock()
	entrada, ok := c.negativas[clave]
	if !ok || !ahora.Before(entrada.fallo.ReintentarEn) {
		if ok {
			delete(c.negativas, clave)
		}
		return FalloBusqueda{}, false
	}
	fallo := entrada.fallo
	fallo.DesdeCache = true
	c.stats.NegativasServidas++
	return fallo, true
}

// RegistrarFallo clasifica el fallo, lo guarda en la caché
// negativa por hash, borra cualquier evidencia positiva de la
// consulta (una revalidación fallida no deja evidencia vieja
// servible) y actualiza el circuit breaker del proveedor.
//
// intento es cuántos intentos fallidos van con este (1-based) y
// solo importa para el transitorio: fija el backoff 1/4/15 y si
// aún quedan reintentos. Un err nil significa «sin resultados» y
// se clasifica ambiguo: no encontrar no prueba que no exista.
func (c *BusquedaCache) RegistrarFallo(consulta string, clase ClaseEvidencia, proveedor string, err error, intento int) FalloBusqueda {
	clase = claseValida(clase)
	ahora := c.ahora()
	claseFallo, codigo := clasificarFallo(err)
	if intento < 1 {
		intento = 1
	}

	fallo := FalloBusqueda{
		Hash:           HashConsultaBusqueda(consulta, clase),
		ClaseEvidencia: clase,
		Clase:          claseFallo,
		Codigo:         codigo,
		Proveedor:      strings.TrimSpace(proveedor),
		RegistradoEn:   ahora,
	}
	switch claseFallo {
	case FalloTransitorio:
		if intento <= MaxReintentosBusqueda {
			fallo.Reintentable = true
			fallo.Backoff = BackoffBusqueda(intento)
			fallo.ReintentarEn = ahora.Add(fallo.Backoff)
		} else {
			fallo.ReintentarEn = ahora.Add(ttlNegativaTransitorioAgotado)
		}
	case FalloPermanente:
		fallo.ReintentarEn = ahora.Add(TTLNegativaPermanente)
	case FalloInseguro:
		fallo.ReintentarEn = ahora.Add(TTLNegativaInseguro)
	default: // ambiguo
		fallo.ReintentarEn = ahora.Add(TTLNegativaAmbiguo)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.positivas, fallo.Hash)
	if _, existe := c.negativas[fallo.Hash]; !existe {
		c.hacerEspacio(ahora)
	}
	// El circuito manda sobre el backoff: si se abre, no se
	// reintenta antes de que cumpla el enfriamiento.
	if abiertoHasta, abierto := c.registrarFalloProveedor(proveedor, claseFallo, ahora); abierto && abiertoHasta.After(fallo.ReintentarEn) {
		fallo.ReintentarEn = abiertoHasta
	}
	guardado := fallo
	c.negativas[fallo.Hash] = &entradaNegativa{fallo: guardado}
	c.stats.FallosRegistrados++
	return fallo
}

// Permitir pregunta al circuit breaker si se puede llamar al
// proveedor. Cerrado: sí. Abierto en enfriamiento: no. Cumplido
// el enfriamiento pasa a semiabierto y solo una sonda a la vez
// recibe el sí; quien lo reciba debe cerrar el ciclo con Guardar,
// RegistrarExito o RegistrarFallo (si no, el reclamo de la sonda
// vence solo tras SondaTTL y otro puede sondear).
func (c *BusquedaCache) Permitir(proveedor string) (bool, EstadoCircuito) {
	ahora := c.ahora()

	c.mu.Lock()
	defer c.mu.Unlock()
	circuito := c.circuitos[claveProveedor(proveedor)]
	if circuito == nil || circuito.abiertoHasta.IsZero() {
		return true, CircuitoCerrado
	}
	if ahora.Before(circuito.abiertoHasta) {
		c.stats.RechazosCircuito++
		return false, CircuitoAbierto
	}
	if ahora.Before(circuito.sondaHasta) {
		c.stats.RechazosCircuito++
		return false, CircuitoSemiabierto
	}
	circuito.sondaHasta = ahora.Add(c.sondaTTL)
	return true, CircuitoSemiabierto
}

// RegistrarExito cierra el circuito del proveedor y reinicia su
// racha de fallos. Guardar ya lo hace; esto es para éxitos que no
// pasan por la caché (p. ej. una sonda sin resultados guardables).
func (c *BusquedaCache) RegistrarExito(proveedor string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.registrarExitoProveedor(proveedor)
}

// Invalidar borra la evidencia positiva y la negativa de una
// consulta (p. ej. el usuario pide buscar de nuevo explícitamente).
func (c *BusquedaCache) Invalidar(consulta string, clase ClaseEvidencia) {
	clave := HashConsultaBusqueda(consulta, clase)
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.positivas, clave)
	delete(c.negativas, clave)
}

// Estadisticas devuelve una foto de los conteos de auditoría.
// Vaciar suelta la evidencia cacheada (hibernación idle 0.38);
// los circuitos de proveedor se conservan: son estado de
// protección, no caché derivada.
func (c *BusquedaCache) Vaciar() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.positivas) + len(c.negativas)
	c.positivas = make(map[string]*entradaPositiva)
	c.negativas = make(map[string]*entradaNegativa)
	return n
}

func (c *BusquedaCache) Estadisticas() EstadisticasBusquedaCache {
	c.mu.Lock()
	defer c.mu.Unlock()
	stats := c.stats
	stats.Entradas = len(c.positivas) + len(c.negativas)
	return stats
}

func claveProveedor(proveedor string) string {
	clave := strings.ToLower(strings.TrimSpace(proveedor))
	if clave == "" {
		return "buscador"
	}
	return clave
}

// registrarExitoProveedor exige c.mu tomado.
func (c *BusquedaCache) registrarExitoProveedor(proveedor string) {
	if circuito := c.circuitos[claveProveedor(proveedor)]; circuito != nil {
		circuito.fallosSeguidos = 0
		circuito.abiertoHasta = time.Time{}
		circuito.sondaHasta = time.Time{}
	}
}

// registrarFalloProveedor exige c.mu tomado. Solo el transitorio
// suma a la racha que abre el circuito; cualquier otro fallo
// prueba que el proveedor respondió (o que el problema es de
// configuración/seguridad, no de disponibilidad) y reinicia la
// racha y libera la sonda. Devuelve el fin del enfriamiento si el
// circuito quedó abierto.
func (c *BusquedaCache) registrarFalloProveedor(proveedor string, clase ClaseFallo, ahora time.Time) (time.Time, bool) {
	clave := claveProveedor(proveedor)
	circuito := c.circuitos[clave]
	if circuito == nil {
		circuito = &circuitoProveedor{}
		c.circuitos[clave] = circuito
	}
	circuito.sondaHasta = time.Time{}
	if clase != FalloTransitorio {
		circuito.fallosSeguidos = 0
		circuito.abiertoHasta = time.Time{}
		return time.Time{}, false
	}
	circuito.fallosSeguidos++
	if circuito.fallosSeguidos >= c.umbralCircuito {
		if ahora.After(circuito.abiertoHasta) {
			c.stats.AperturasCircuito++
		}
		circuito.abiertoHasta = ahora.Add(c.enfriamiento)
		return circuito.abiertoHasta, true
	}
	if ahora.Before(circuito.abiertoHasta) {
		return circuito.abiertoHasta, true
	}
	return time.Time{}, false
}

// hacerEspacio exige c.mu tomado y deja sitio para una entrada
// nueva: primero purga vencidas y, si aún no hay sitio, desaloja
// la más vieja (positiva o negativa, la que lleve más tiempo).
func (c *BusquedaCache) hacerEspacio(ahora time.Time) {
	for clave, entrada := range c.positivas {
		if !ahora.Before(entrada.evidencia.ExpiraEn) {
			delete(c.positivas, clave)
		}
	}
	for clave, entrada := range c.negativas {
		if !ahora.Before(entrada.fallo.ReintentarEn) {
			delete(c.negativas, clave)
		}
	}
	for len(c.positivas)+len(c.negativas) >= c.maxEntradas {
		claveVieja, esPositiva, marcaVieja := "", true, time.Time{}
		for clave, entrada := range c.positivas {
			if claveVieja == "" || entrada.evidencia.ObtenidaEn.Before(marcaVieja) {
				claveVieja, esPositiva, marcaVieja = clave, true, entrada.evidencia.ObtenidaEn
			}
		}
		for clave, entrada := range c.negativas {
			if claveVieja == "" || entrada.fallo.RegistradoEn.Before(marcaVieja) {
				claveVieja, esPositiva, marcaVieja = clave, false, entrada.fallo.RegistradoEn
			}
		}
		if claveVieja == "" {
			return
		}
		if esPositiva {
			delete(c.positivas, claveVieja)
		} else {
			delete(c.negativas, claveVieja)
		}
	}
}

var httpCodigoRe = regexp.MustCompile(`http (\d{3})`)

// ClasificarFalloBusqueda clasifica un error del buscador. Un err
// nil con 0 resultados es ambiguo (sin resultados no prueba
// ausencia); nil con resultados no es fallo y devuelve "".
//
// El buscador agrega proveedores («búsqueda falló (searxng: HTTP
// 503; duckduckgo: sin resultados)»): se clasifica cada tramo y
// manda el más accionable — inseguro sobre todo (nunca reintenta),
// luego transitorio (otro proveedor puede recuperarse), luego
// ambiguo, y permanente solo si todo fue permanente.
func ClasificarFalloBusqueda(err error, resultados int) ClaseFallo {
	if err == nil {
		if resultados > 0 {
			return ""
		}
		return FalloAmbiguo
	}
	clase, _ := clasificarFallo(err)
	return clase
}

func clasificarFallo(err error) (ClaseFallo, string) {
	if err == nil {
		return FalloAmbiguo, "sin-resultados"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return FalloTransitorio, "timeout"
	}
	if errors.Is(err, context.Canceled) {
		// Canceló quien llamó: no es culpa del proveedor ni
		// prueba de nada; no reintenta ni abre el circuito.
		return FalloAmbiguo, "cancelado"
	}
	var errorRed net.Error
	if errors.As(err, &errorRed) && errorRed.Timeout() {
		return FalloTransitorio, "timeout"
	}

	texto := strings.ToLower(err.Error())
	// Tramos por proveedor dentro del error agregado. El código
	// que se devuelve es el del tramo que decidió la clase.
	tramos := strings.Split(texto, ";")
	claseFinal, codigoFinal := ClaseFallo(""), ""
	for _, tramo := range tramos {
		clase, codigo := clasificarTramo(tramo)
		if prioridadFallo(clase) > prioridadFallo(claseFinal) {
			claseFinal, codigoFinal = clase, codigo
		}
	}
	if codigoFinal == "" {
		codigoFinal = string(claseFinal)
	}
	return claseFinal, codigoFinal
}

func prioridadFallo(clase ClaseFallo) int {
	switch clase {
	case FalloInseguro:
		return 4
	case FalloTransitorio:
		return 3
	case FalloAmbiguo:
		return 2
	case FalloPermanente:
		return 1
	default:
		return 0
	}
}

func clasificarTramo(tramo string) (ClaseFallo, string) {
	// Inseguro primero: una fuente insegura no se reintenta
	// aunque el mismo tramo también traiga un 5xx.
	for _, marca := range []string{
		"ssrf", "ip privada", "private ip", "loopback", "link-local", "link local",
		"x509", "certificate", "certificado", "inseguro", "unsafe",
		"credenciales en", "credentials in url", "url con credenciales",
		"169.254.", "metadata endpoint",
	} {
		if strings.Contains(tramo, marca) {
			return FalloInseguro, "inseguro"
		}
	}
	if m := httpCodigoRe.FindStringSubmatch(tramo); m != nil {
		codigo := m[1]
		switch codigo {
		case "408", "425", "429", "500", "502", "503", "504":
			return FalloTransitorio, "http-" + codigo
		case "400", "401", "404", "410", "422":
			return FalloPermanente, "http-" + codigo
		case "403", "409":
			// 403 puede ser muro anti-bot o clave sin permiso:
			// ambiguo, no prueba ausencia ni autoriza reintentar ya.
			return FalloAmbiguo, "http-" + codigo
		default:
			if codigo[0] == '5' {
				return FalloTransitorio, "http-" + codigo
			}
			if codigo[0] == '4' {
				return FalloPermanente, "http-" + codigo
			}
			return FalloAmbiguo, "http-" + codigo
		}
	}
	for _, marca := range []string{
		"consulta vacía", "consulta vacia", "empty query",
		"apagada por el dueño", "apagada por el dueno", "disabled by owner",
		"invalid api key", "api key inválida", "api key invalida",
		"unauthorized", "no autorizado", "not found", "no such host", "nxdomain",
	} {
		if strings.Contains(tramo, marca) {
			return FalloPermanente, "permanente"
		}
	}
	for _, marca := range []string{
		"timeout", "timed out", "deadline", "connection reset",
		"connection refused", "broken pipe", ": eof", "temporary",
		"temporarily", "too many requests", "rate limit",
		"service unavailable", "bad gateway", "gateway timeout",
		"network is unreachable", "i/o timeout",
	} {
		if strings.Contains(tramo, marca) {
			if strings.Contains(marca, "timeout") || strings.Contains(marca, "deadline") {
				return FalloTransitorio, "timeout"
			}
			return FalloTransitorio, "red"
		}
	}
	if strings.Contains(tramo, "sin resultados") {
		return FalloAmbiguo, "sin-resultados"
	}
	// Respuesta inesperada, JSON roto, muro, captcha o cualquier
	// error desconocido: ambiguo. No reintenta de inmediato y no
	// se presenta como «no existe».
	return FalloAmbiguo, "ambiguo"
}

// EsRespuestaNoSe dice si una respuesta declara no saber: por ruta
// («…nose…»/«…no-se…») o porque el texto abre con «no sé».
func EsRespuestaNoSe(r Reply) bool {
	ruta := strings.ToLower(r.Route)
	if strings.Contains(ruta, "nose") || strings.Contains(ruta, "no-se") || strings.Contains(ruta, "no_se") {
		return true
	}
	texto := strings.Join(strings.Fields(strings.ToLower(r.Text)), " ")
	texto = strings.TrimLeft(texto, "¿¡\"'« ")
	return strings.HasPrefix(texto, "no sé") || strings.HasPrefix(texto, "no se ") ||
		strings.HasPrefix(texto, "no lo sé") || strings.HasPrefix(texto, "no lo se ")
}

// AuditarTokensNoSe impone la regla «no sé = 0 tokens»: una
// respuesta que declara no saber no pudo haber quemado modelo.
// Devuelve nil si la respuesta no es un «no sé» o si costó 0.
func AuditarTokensNoSe(r Reply) error {
	if !EsRespuestaNoSe(r) {
		return nil
	}
	if r.Input != 0 || r.Output != 0 {
		return fmt.Errorf("auditoría de tokens: «no sé» con tokens entrada=%d salida=%d; debe ser 0", r.Input, r.Output)
	}
	return nil
}

// RespuestaNoSeBusqueda arma el «no sé» honesto de una búsqueda
// sin evidencia, según la clase de fallo, siempre a 0 tokens y
// sin inventar enlaces ni datos.
func RespuestaNoSeBusqueda(consulta string, fallo FalloBusqueda) Reply {
	tema := strings.TrimSpace(consulta)
	if r := []rune(tema); len(r) > 120 {
		tema = string(r[:120]) + "…"
	}
	var texto string
	switch fallo.Clase {
	case FalloTransitorio:
		texto = fmt.Sprintf("No sé todavía 🐶: busqué «%s» y el buscador falló de forma temporal; no te invento el dato. Lo reintento en unos segundos si me lo pides de nuevo.", tema)
	case FalloPermanente:
		texto = fmt.Sprintf("No sé 🐶: no pude buscar «%s» porque la búsqueda quedó rechazada de forma permanente (configuración o consulta inválida); no te invento el dato.", tema)
	case FalloInseguro:
		texto = fmt.Sprintf("No sé 🐶: la fuente para «%s» resultó insegura y no la usé; no te invento el dato.", tema)
	default: // ambiguo: sin evidencia verificable no es «no existe»
		texto = fmt.Sprintf("No sé 🐶: busqué «%s» y no volvió evidencia verificable; eso no prueba que no exista y no te invento enlaces. Si me das más contexto, lo intento con otra consulta.", tema)
	}
	return Reply{Text: texto, Route: "web-nose", Input: 0, Output: 0}
}

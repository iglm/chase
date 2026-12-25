// Package redsegura es el patron seguro cosechado de free-home-line
// (Jonnyhlkw/free-home-line, MIT, verificado 2026-12-25) y de la
// puerta de auditoria de los siete candidatos del X de lwssfxhj,
// reescrito en Go propio sin copiar codigo ni texto de terceros.
//
// Lo que entra: reputacion multi-fuente declarando "no verificado"
// cuando no se pudo medir, fallar cerrado en vez de caer a una
// salida insegura, patrulla con observacion antes de promover,
// separar velocidad de confianza, manifiesto de procedencia con
// fecha y matematica honesta de cuotas gratuitas con caducidad.
//
// Lo que NO entra, por orden de Lucas: proxy residencial de
// terceros, multicuenta para multiplicar gratis, crear cuentas,
// obtener API ajenas, filtrar nodos ni instalar o ejecutar codigo
// de terceros. Este paquete no abre red, no guarda credenciales y
// no instala nada: solo decide y declara, a 0 tokens.
package redsegura

import (
	"fmt"
	"strings"
	"time"
)

// Uso clasifica la sensibilidad de lo que pasaria por una fuente.
type Uso int

const (
	// UsoPublico es lectura publica sin credenciales ni datos.
	UsoPublico Uso = iota
	// UsoSensible es banca, correo principal, Muse, GitHub, pagos
	// o cualquier sesion con credenciales: nunca por tercero.
	UsoSensible
)

// Fuente es una salida o servicio candidato con su procedencia.
type Fuente struct {
	Nombre string
	// Propia dice si la salida es del dueno (su servidor, su
	// conexion). Una salida de tercero nunca es de confianza
	// para uso sensible, por limpia que parezca su reputacion.
	Propia bool
	// Reputacion medida 0-100; nil significa no verificado y se
	// declara asi, nunca se inventa un numero.
	Reputacion *int
	// VelocidadMbps medida; velocidad no es confianza.
	VelocidadMbps float64
	Procedencia   string
	Fecha         time.Time
	Observaciones Observaciones
	Cuota         Cuota
}

// Observaciones es la patrulla: solo se promueve lo observado.
type Observaciones struct {
	Exitos int
	Fallos int
	Ultima time.Time
}

// Cuota es la matematica honesta de un nivel gratuito.
type Cuota struct {
	Limite    float64
	Usado     float64
	Unidad    string
	Vence     time.Time
	Declarada bool // false: cuota no verificada, se declara
}

// Restante devuelve lo que queda y si la cuota ya caduco.
func (c Cuota) Restante(ahora time.Time) (float64, bool) {
	if !c.Vence.IsZero() && ahora.After(c.Vence) {
		return 0, true
	}
	r := c.Limite - c.Usado
	if r < 0 {
		r = 0
	}
	return r, false
}

// Decision es el veredicto con su motivo declarado.
type Decision struct {
	Permitido     bool
	Elegida       string
	Motivo        string
	Declaraciones []string
}

// FrescuraMaxima es la edad maxima de una medicion de reputacion.
const FrescuraMaxima = 30 * 24 * time.Hour

func (f Fuente) reputacionValida(ahora time.Time) (int, string) {
	if f.Reputacion == nil {
		return 0, "reputacion no verificada"
	}
	if f.Procedencia == "" || f.Fecha.IsZero() {
		return 0, "sin procedencia ni fecha: no verificado"
	}
	if ahora.Sub(f.Fecha) > FrescuraMaxima {
		return 0, "medicion vencida: no verificado"
	}
	return *f.Reputacion, ""
}

// Promovible exige patrulla con observacion suficiente y reciente:
// minimo 3 observaciones, mayoria de exitos y ultima dentro de
// FrescuraMaxima. Sin observacion no hay promocion, solo hipotesis.
func (f Fuente) Promovible(ahora time.Time) bool {
	o := f.Observaciones
	total := o.Exitos + o.Fallos
	if total < 3 || o.Ultima.IsZero() || ahora.Sub(o.Ultima) > FrescuraMaxima {
		return false
	}
	return o.Exitos*2 > total
}

// Evaluar decide fail-closed: si ninguna fuente pasa, no se cae a
// una salida insegura; se declara el hueco y se detiene.
func Evaluar(fuentes []Fuente, uso Uso, ahora time.Time) Decision {
	var decl []string
	var mejor *Fuente
	mejorRep := -1
	for i := range fuentes {
		f := &fuentes[i]
		rep, problema := f.reputacionValida(ahora)
		if problema != "" {
			decl = append(decl, fmt.Sprintf("%s: %s", f.Nombre, problema))
			continue
		}
		if uso == UsoSensible && !f.Propia {
			decl = append(decl, fmt.Sprintf("%s: salida de tercero, nunca para uso sensible", f.Nombre))
			continue
		}
		if !f.Promovible(ahora) {
			decl = append(decl, fmt.Sprintf("%s: sin patrulla suficiente, no se promueve", f.Nombre))
			continue
		}
		if rest, caduco := f.Cuota.Restante(ahora); f.Cuota.Declarada && (caduco || rest <= 0) {
			decl = append(decl, fmt.Sprintf("%s: cuota gratuita agotada o caducada", f.Nombre))
			continue
		}
		// Confianza manda sobre velocidad: se elige por
		// reputacion; la velocidad solo desempata.
		if rep > mejorRep || (rep == mejorRep && mejor != nil && f.VelocidadMbps > mejor.VelocidadMbps) {
			mejor, mejorRep = f, rep
		}
	}
	if mejor == nil {
		return Decision{Permitido: false, Motivo: "fallar cerrado: ninguna fuente verificada y patrullada pasa; no se cae a una salida insegura", Declaraciones: decl}
	}
	return Decision{Permitido: true, Elegida: mejor.Nombre,
		Motivo:        fmt.Sprintf("elegida por confianza (reputacion %d, procedencia %s, %s), no por velocidad", mejorRep, mejor.Procedencia, mejor.Fecha.Format("2006-01-02")),
		Declaraciones: decl}
}

// Candidato es un proyecto externo evaluado por la puerta.
type Candidato struct {
	Nombre   string
	Repo     string
	Licencia string
	Uso      string
	Riesgo   string
}

// Veredicto de la puerta de auditoria.
type Veredicto struct {
	Candidato string
	// Estado: "concepto" (reescribir en Go propio con credito),
	// "idea" (solo idea, sin copiar), "bloqueado".
	Estado string
	Motivo string
	// RequiereConfirmacionDueno siempre true antes de instalar o
	// ejecutar cualquier cosa de terceros: la puerta nunca instala.
	RequiereConfirmacionDueno bool
}

// LicenciasPermisivas son las que permiten cosechar concepto y
// codigo reescrito con credito, segun la puerta de la casa.
var LicenciasPermisivas = map[string]bool{
	"MIT": true, "Apache-2.0": true, "BSD-2-Clause": true,
	"BSD-3-Clause": true, "ISC": true, "CC0-1.0": true,
}

// PuertaAuditoria clasifica un candidato sin instalarlo ni
// ejecutarlo. Licencia no comercial o especial: solo idea o
// bloqueado para uso comercial. Sin licencia clara: bloqueado.
func PuertaAuditoria(c Candidato) Veredicto {
	v := Veredicto{Candidato: c.Nombre, RequiereConfirmacionDueno: true}
	lic := strings.TrimSpace(c.Licencia)
	switch {
	case LicenciasPermisivas[lic]:
		v.Estado = "concepto"
		v.Motivo = lic + " verificada: cosechar patron reescrito en Go propio con credito; auditar seguridad y confirmar con el dueno antes de instalar o ejecutar nada"
	case strings.Contains(lic, "NC") || strings.Contains(strings.ToLower(lic), "noncommercial") || strings.Contains(strings.ToLower(lic), "no comercial"):
		v.Estado = "idea"
		v.Motivo = lic + ": no comercial; solo idea reescrita, nunca copiar texto ni usar en producto vendido sin autorizacion aparte"
	case lic == "" || strings.EqualFold(lic, "desconocida"):
		v.Estado = "bloqueado"
		v.Motivo = "sin licencia clara verificada: no copiar codigo ni texto distribuido"
	default:
		v.Estado = "idea"
		v.Motivo = lic + ": licencia especial; solo idea reescrita hasta verificar terminos y, si aplica, licencia de empresa"
	}
	if c.Riesgo != "" {
		v.Motivo += ". Riesgo declarado: " + c.Riesgo
	}
	return v
}

// SieteCandidatos es el catalogo verificado el 2026-12-25 del X de
// lwssfxhj (lectura en navegador vivo tras truncamiento de xkit;
// licencias contrastadas en cada repositorio). Es dato declarado
// con fecha, no una orden de instalar: la puerta decide.
func SieteCandidatos() []Candidato {
	return []Candidato{
		{"muse-active-learning", "shuo4476-ship-it/muse-active-learning", "MIT", "buscar metodos en GitHub al atascarse y guardar lo que funciona como memoria", "instala instrucciones persistentes en memoria: auditar antes; aprendizaje solo con confirmacion"},
		{"Lieflat Less AI Tone", "larashero3-dotcom/lieflat-less-ai-tone", "CC BY-NC 4.0", "reducir el aire de IA en escritura", "no comercial y corpus en chino: valor en espanol dudoso sin adaptar"},
		{"muse-xkit", "Jonnyhlkw/muse-xkit", "MIT", "leer X sin API key ni cookies", "depende de FxEmbed/Nitter/SearXNG/RSSHub: trunca y se cae; ya es la ruta de la casa"},
		{"find-skills", "vercel-labs/skills", "MIT", "descubrir e instalar skills de agentes", "instalar skills de terceros exige revision de seguridad por pieza"},
		{"muse-video-prompt-skill", "masonmosen/muse-video-prompt-skill", "MIT", "flujo de prompts para video con plantillas y verificacion por fotogramas", "generacion de video integrada bloqueada por region segun su README: metodologia, no motor"},
		{"Agent Reach", "Panniantong/Agent-Reach", "MIT", "leer X, Reddit, YouTube, GitHub y mas con una CLI", "algunos canales piden sesion o pago por uso; solapa con xkit, elegir uno"},
		{"Remotion", "remotion-dev/remotion", "especial Remotion", "video programatico con React", "puede exigir licencia de empresa: no presentarlo como gratuito comercial; plantilla propia sin Remotion"},
	}
}

// Plantilla es la respuesta determinista del comando /redsegura.
func Plantilla(arg string) string {
	var b strings.Builder
	b.WriteString("Red segura de Chase (patron free-home-line, sin proxy de terceros)\n\n")
	b.WriteString("Reglas: reputacion no medida se declara no verificada; si ninguna fuente verificada y patrullada pasa, se falla cerrado y no se cae a una salida insegura; la velocidad no es confianza; uso sensible (banca, correo, Muse, GitHub, pagos) nunca por salida de tercero; cuota gratuita con caducidad declarada; procedencia y fecha siempre.\n\n")
	b.WriteString("Puerta de auditoria de los siete candidatos (verificados 2026-12-25, nada instalado):\n")
	for _, c := range SieteCandidatos() {
		v := PuertaAuditoria(c)
		b.WriteString(fmt.Sprintf("- %s (%s, %s): %s. %s\n", c.Nombre, c.Repo, c.Licencia, v.Estado, v.Motivo))
	}
	b.WriteString("\nNada se instala ni se ejecuta sin auditoria de seguridad y confirmacion del dueno por pieza. Sin proxy residencial, sin multicuenta, sin crear cuentas.")
	if strings.TrimSpace(arg) != "" {
		b.WriteString("\n\nPedido recibido: " + strings.TrimSpace(arg) + ". Pasalo por la puerta: licencia verificada, riesgo declarado y confirmacion antes de cualquier instalacion.")
	}
	return b.String()
}

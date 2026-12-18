package agent

// Reglas PyBot en sombra (2026-12-18): la decisión de reglas se
// evalúa y se registra, pero NUNCA secuestra la respuesta que ya
// produjeron las rutas existentes de answerInner, nunca bloquea y
// el turno siempre cierra con un final. Las únicas clases que hoy
// disparan son las ya existentes (negación de fabricar, precio sin
// buscar, DOI fabricado: integridad.go); en esos casos manda la
// respuesta existente y la sombra solo deja constancia con un pie
// veraz que dice exactamente eso.
//
// internal/reglas aún NO existe en el repo (verificado 2026-12-18):
// por eso la evaluación entra por la interfaz local mínima
// pybotEvaluadorReglas y el evaluador por defecto solo espeja las
// tres clases existentes con las mismas regex de integridad.go.
// Cuando internal/reglas exista, el coordinador sustituye
// pybotEvaluador por un adaptador de ese paquete (misma firma) sin
// tocar answerInner ni esta envoltura.
//
// Punto exacto de inserción (coordinador, en agent.go): en
// answerChat, reemplazar las dos llamadas a a.answerInner(msg,
// strong, sess) —la del guard de profundidad y la del cierre de
// reservaTurno— por a.answerInnerConReglasSombra(msg, strong,
// sess). Es el embudo único por turno: una sola decisión sombra y
// un solo pie por turno del usuario, sin duplicar por cada parte
// del commander (commander.go/meta.go siguen llamando answerInner
// directo) y antes de seamlessReply/withReasoning, así el pie de
// reglas queda sobre el cuerpo y el de Pensamientos al final.

import (
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/audit"
	"github.com/iglm/chase/internal/reglas"
	"github.com/iglm/chase/internal/session"
)

// pybotDecisionReglas es la decisión sombra: qué regla habría
// aplicado y qué habría hecho. Existente=true marca las clases que
// una ruta actual ya resuelve (negación/precio/DOI); una decisión
// nueva (Existente=false) tampoco altera la respuesta: solo se
// registra hasta que el coordinador autorice otra cosa.
type pybotDecisionReglas struct {
	Regla     string // id de la regla; "" = ninguna aplicó
	Accion    string // lo que habría hecho, en llano
	Existente bool   // ya cubierta por una ruta existente
}

// pybotEvaluadorReglas es la interfaz local mínima compatible con
// el futuro internal/reglas: entra el mensaje crudo del turno y
// sale la decisión. Sin error a propósito: la sombra no puede
// tumbar el turno ni por firma.
type pybotEvaluadorReglas interface {
	EvaluarReglas(msg string) pybotDecisionReglas
}

// pybotEvaluador es el evaluador vigente; el coordinador lo cambia
// por el adaptador de internal/reglas cuando ese paquete exista.
type pybotAdaptador struct{}

func (pybotAdaptador) EvaluarReglas(msg string) pybotDecisionReglas {
	local := pybotReglasLocales{}.EvaluarReglas(msg)
	if local.Regla != "" {
		return local
	}
	d := reglas.Arbitrar(msg, reglas.DefaultConfig(), nil)
	if d.Ganadora == nil || d.Ganadora.Regla == "modelo" {
		return pybotDecisionReglas{}
	}
	return pybotDecisionReglas{Regla: d.Ganadora.Regla, Accion: d.Ganadora.Accion + " (sombra, familia " + d.Ganadora.Familia + ")", Existente: false}
}

var pybotEvaluador pybotEvaluadorReglas = pybotAdaptador{}

// pybotReglasTimeout acota la evaluación sombra: pasado el plazo
// el turno sigue con su respuesta tal cual (nunca bloquear).
var pybotReglasTimeout = 250 * time.Millisecond

// pybotReglasLocales espeja solo las tres clases ya existentes,
// con las regex de integridad.go sobre el texto normalizado igual
// que integridadPreModelo. No inventa reglas nuevas.
type pybotReglasLocales struct{}

func (pybotReglasLocales) EvaluarReglas(msg string) pybotDecisionReglas {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" || len([]rune(trimmed)) > 1200 {
		return pybotDecisionReglas{}
	}
	n := normalizeChatTokens(trimmed)
	switch {
	case negatedFabricRe.MatchString(n):
		// «sin inventar / no inventes…»: la negación del usuario
		// manda; integridadPreModelo ya la respeta no rechazando.
		return pybotDecisionReglas{Regla: "negacion-fabricar",
			Accion: "respetar la negación y no fabricar evidencia", Existente: true}
	case priceNoSearchRe.MatchString(n):
		return pybotDecisionReglas{Regla: "precio-sin-buscar",
			Accion: "declarar el precio faltante con fuente, fecha y unidad", Existente: true}
	case fabricVerbRe.MatchString(n) && pybotContieneToken(n, "doi"):
		return pybotDecisionReglas{Regla: "doi-fabricado",
			Accion: "rechazar fabricar el DOI y ofrecer buscarlo citado", Existente: true}
	}
	return pybotDecisionReglas{}
}

func pybotContieneToken(n, token string) bool {
	for _, f := range strings.Fields(n) {
		if f == token {
			return true
		}
	}
	return false
}

// pybotRegistrarSombra deja la decisión en la cadena de auditoría
// (sin el texto del mensaje: regla, acción y ruta bastan y nada
// privado entra al registro). Devuelve si quedó registrada de
// verdad, para que el pie no afirme un registro que no ocurrió.
// Variable para que los tests capturen sin tocar disco.
var pybotRegistrarSombra = func(a *Agent, d pybotDecisionReglas, rep Reply) bool {
	if a == nil || a.LedgerPath == "" {
		return false
	}
	antes := len(a.pendingThoughts)
	a.appendAudit(audit.Turno, "reglas-sombra", fmt.Sprintf(
		"regla %s; habria hecho: %s; clase existente %v; ruta real %s; sombra: no altero la respuesta",
		d.Regla, d.Accion, d.Existente, rep.Route))
	// appendAudit declara su propio fallo en pendingThoughts; si
	// apareció uno nuevo, el registro no quedó y el pie lo dice.
	for _, p := range a.pendingThoughts[antes:] {
		if strings.Contains(p, "Auditoría: no pude") {
			return false
		}
	}
	return true
}

const pybotPieSombra = "\n\n— Reglas en sombra: "

// answerInnerConReglasSombra es la función invocable que el
// coordinador cablea en answerChat (ver punto exacto arriba):
// corre answerInner intacto y después aplica la sombra sobre la
// respuesta ya producida. El error de answerInner pasa tal cual.
func (a *Agent) answerInnerConReglasSombra(msg string, strong bool, sess *session.Session) (Reply, error) {
	rep, err := a.answerInner(msg, strong, sess)
	return a.aplicarReglasSombra(msg, rep, err)
}

// aplicarReglasSombra evalúa y registra la decisión sombra sin
// secuestrar rep: cuerpo, ruta y tokens quedan como salieron; lo
// único que puede añadirse es el pie veraz cuando una regla
// disparó. Nunca bloquea (plazo duro), nunca propaga un fallo de
// la sombra (pánico incluido) y el final siempre existe: un turno
// sin error y sin texto cierra con una declaración honesta en vez
// de vacío.
func (a *Agent) aplicarReglasSombra(msg string, rep Reply, err error) (salida Reply, errSalida error) {
	salida, errSalida = rep, err
	defer func() {
		if recover() != nil {
			// La sombra jamás tumba el turno: sale la respuesta
			// original, con su error original si lo había.
			salida, errSalida = rep, err
		}
		if errSalida == nil && strings.TrimSpace(salida.Text) == "" {
			salida.Text = "No logré cerrar una respuesta útil en este turno 🐶 y no te dejo el vacío: repítemelo con otras palabras y lo resuelvo."
			if salida.Route == "" {
				salida.Route = "deterministic"
			}
		}
	}()

	d, ok := pybotEvaluarConPlazo(msg)
	if !ok || d.Regla == "" {
		return salida, errSalida
	}
	registrada := pybotRegistrarSombra(a, d, salida)
	if salida.Text == "" || salida.Route == "api-connect" ||
		strings.Contains(salida.Text, pybotPieSombra) {
		// Sin cuerpo no hay pie que colgar; el bloque /api lleva
		// token y va para copiar: no se le pega nada. La decisión
		// igual quedó registrada arriba.
		return salida, errSalida
	}
	salida.Text += pybotPieVeraz(d, registrada)
	return salida, errSalida
}

// pybotEvaluarConPlazo corre el evaluador con plazo duro y pánico
// contenido: ok=false si venció o explotó, y el turno sigue igual.
func pybotEvaluarConPlazo(msg string) (d pybotDecisionReglas, ok bool) {
	ev := pybotEvaluador
	if ev == nil {
		return pybotDecisionReglas{}, false
	}
	canal := make(chan pybotDecisionReglas, 1)
	go func() {
		defer func() {
			if recover() != nil {
				canal <- pybotDecisionReglas{}
			}
		}()
		canal <- ev.EvaluarReglas(msg)
	}()
	select {
	case d := <-canal:
		return d, true
	case <-time.After(pybotReglasTimeout):
		return pybotDecisionReglas{}, false
	}
}

// pybotPieVeraz dice solo lo que pasó: qué habría hecho la regla,
// si la clase ya la resolvió la ruta existente, si quedó en
// auditoría y que la respuesta no cambió por la sombra.
func pybotPieVeraz(d pybotDecisionReglas, registrada bool) string {
	registro := "quedó registrada en auditoría"
	if !registrada {
		registro = "se evaluó sin cadena de auditoría donde registrarla"
	}
	if d.Existente {
		return fmt.Sprintf("%shabría aplicado «%s» (%s), pero esa clase ya la resolvió la ruta existente; la decisión %s y no cambió esta respuesta.",
			pybotPieSombra, d.Regla, d.Accion, registro)
	}
	return fmt.Sprintf("%shabría aplicado «%s» (%s); la decisión %s y no cambió esta respuesta.",
		pybotPieSombra, d.Regla, d.Accion, registro)
}

package agent

// Cerebro fluido (2026-12-18): conversación que sigue el hilo sin
// empezar de cero y sin que las reglas se vuelvan portero.
//
// Problema: el seguimiento («¿y eso por qué?», «no, era 41 gramos»,
// «en gramos») dependía de que sess.Context() cupiera en el prompt y
// de que ninguna plantilla secuestrara el turno; la negación del
// usuario («no inventes», «no busques») se perdía al turno siguiente
// y la charla competía con rutas de tarea. Aquí el estado del hilo
// se extrae a slots TIPADOS con ORIGEN inyectado (de dónde salió cada
// dato: usuario actual, usuario en el hilo, Chase, artefacto o
// resumen), el historial se compacta estructurado y acotado, y las
// reglas viajan como PISTAS aceleradoras dentro del contexto: nunca
// bloquean el turno, nunca responden por el modelo y nunca reescriben
// el mensaje del usuario. Lo único que se les prohíbe a las plantillas
// es secuestrar charla/seguimiento/negación cuando hay modelo.
//
// Función invocable: (a *Agent).answerInnerConCerebroFluido(msg,
// strong, sess). Prepara una COPIA enriquecida de la sesión (la
// original no se toca: ID, artefactos y documento intactos; Summary
// pasa a ser el bloque fluido y LastTopic el tema resuelto, para que
// sess.Context() y sess.Expand(msg) de answerInner ya lo vean) y
// delega en answerInnerConReglasSombra, así la sombra PyBot se
// conserva y sigue habiendo una sola decisión por turno.
//
// Punto exacto de inserción (coordinador, en agent.go): en answerChat
// reemplazar las DOS llamadas a a.answerInnerConReglasSombra(msg,
// strong, sess) —la del guard de profundidad (turnDepth > 0) y la del
// cierre de reservaTurno— por a.answerInnerConCerebroFluido(msg,
// strong, sess). Nada más se toca: commander sigue llamando
// answerInner por parte (cada parte trae su intención; el estado
// fluido del turno entero contaminaría las partes) y AnswerInSession
// sigue registrando el mensaje original del usuario.
//
// Anti-secuestro dentro de answerInner (segunda línea, opcional pero
// recomendada): en intent_gate.go, templateAllowed pasa a
// `return structuredRequest(msg) &&
// cerebroFluidoPermitePlantilla(msg, true)`. Sin modelo la plantilla
// sigue siendo el respaldo (templateAllowed ya devuelve true ahí) y
// los comandos exactos del router («hola», «gracias», «estado») no se
// bloquean: cuestan 0 tokens y son la respuesta correcta.

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/session"
)

// --- Clase del turno -------------------------------------------------

// cerebroFluidoClase clasifica el turno para decidir contexto y
// anti-secuestro. No es una ruta: ninguna clase responde sola.
type cerebroFluidoClase int

const (
	fluidoNuevo       cerebroFluidoClase = iota // tema o tarea nueva
	fluidoCharla                                // conversación natural
	fluidoSeguimiento                           // depende del hilo
	fluidoNegacion                              // la negación del usuario manda
)

func (c cerebroFluidoClase) String() string {
	switch c {
	case fluidoCharla:
		return "charla"
	case fluidoSeguimiento:
		return "seguimiento"
	case fluidoNegacion:
		return "negacion"
	default:
		return "nuevo"
	}
}

// --- Estado tipado con origen ----------------------------------------

// cerebroFluidoOrigen dice de dónde salió un slot. Viaja inyectado en
// el contexto para que el modelo distinga un dato del usuario de uno
// que dijo Chase o de un artefacto, y una corrección actual de la
// cifra vieja que reemplaza.
type cerebroFluidoOrigen string

const (
	origenUsuarioActual cerebroFluidoOrigen = "usuario_actual"
	origenUsuarioHilo   cerebroFluidoOrigen = "usuario_hilo"
	origenChaseHilo     cerebroFluidoOrigen = "chase_hilo"
	origenArtefacto     cerebroFluidoOrigen = "artefacto_hilo"
	origenResumen       cerebroFluidoOrigen = "resumen_compactado"
)

// cerebroFluidoSlot es un dato del hilo ya tipado. Distancia es en
// turnos hacia atrás: 0 = mensaje actual, 1 = último turno del hilo.
type cerebroFluidoSlot struct {
	Nombre    string // tema | entidad | cifra | artefacto | preferencia | negacion | pregunta_abierta
	Valor     string
	Origen    cerebroFluidoOrigen
	Distancia int
}

// cerebroFluidoEstado es todo lo que el turno hereda del hilo, listo
// para inyectar. Pistas son las reglas aceleradoras: orientan, no
// bloquean (no hay campo de bloqueo a propósito).
type cerebroFluidoEstado struct {
	Clase           cerebroFluidoClase
	Tema            string
	Slots           []cerebroFluidoSlot
	Negaciones      []string // tipos vigentes: inventar|buscar|lista|plantilla|preguntas
	PreguntaAbierta string
	Historial       string // compactado estructurado, acotado
	Pistas          []string
	SinHilo         bool // seguimiento sin hilo: declarado, no inventado
}

// cerebroFluidoDecision junta clase, estado y anti-secuestro.
type cerebroFluidoDecision struct {
	Estado           cerebroFluidoEstado
	PermitePlantilla bool
	Motivo           string
}

// --- Negaciones -------------------------------------------------------

// Cada tipo con su patrón sobre texto normalizado (sin acentos).
// «no sé si buscar» no entra: se exige imperativo o «sin + verbo».
var fluidoNegacionRes = []struct {
	tipo string
	re   *regexp.Regexp
}{
	{"inventar", regexp.MustCompile(`\b(no|ni|nunca|jamas|sin|evita|evitar)\s+(invent\w*|fabric\w*|falsific\w*)`)},
	{"buscar", regexp.MustCompile(`\b(no|ni|nunca|jamas|sin)\s+(busc\w*|busq\w*|google\w*|investig\w*)\b|\bsin\s+(internet|web)\b`)},
	{"lista", regexp.MustCompile(`\b(no|sin|nunca)\b[^.]{0,20}\b(lista|listas|vinetas|enumer\w*)\b`)},
	{"plantilla", regexp.MustCompile(`\b(no|sin|nunca)\b[^.]{0,20}\b(plantilla|plantillas|protocolo|informe)\b|\bhablame\s+normal\b`)},
	{"preguntas", regexp.MustCompile(`\b(no|sin|nunca)\b[^.]{0,20}\b(pregunt\w*)\b`)},
}

// Levantar una negación exige decirlo: «ahora sí busca» limpia buscar.
var fluidoLevantaRe = regexp.MustCompile(`\b(ahora\s+si|si\s+busca|busca\s+en\s+internet|buscalo|buscame|investiga|googlea)\b`)

// fluidoNegacionesEn devuelve los tipos negados en un texto.
func fluidoNegacionesEn(msg string) []string {
	n := normalizeChatTokens(msg)
	var out []string
	for _, neg := range fluidoNegacionRes {
		if neg.re.MatchString(n) {
			out = append(out, neg.tipo)
		}
	}
	return out
}

// --- Clasificación ----------------------------------------------------

var (
	fluidoCorreccionRe    = regexp.MustCompile(`^(no|mejor|perdon|corrijo|ojo)[, ]+(era|es|son|fueron|fue|quedo|quedan)\b`)
	fluidoSeguimientoRe   = regexp.MustCompile(`^(y|pero|entonces|ok|bueno|vale|aja|mmm+|cuentame mas|explicame eso|amplia|sigue|continua|por que|como asi|y eso|y el|y la|y los|y las|y cuanto|y donde|y cuando|otro|otra|el mismo|la misma|ese|esa|eso|esto|resumelo|resumela|explicalo|explicala)\b`)
	fluidoComandoExactoRe = regexp.MustCompile(`^(hola|buenas|buenas tardes|buenas noches|buenos dias|tardes|noches|estado|status|gracias|que hora es|como estas|/status|/help|/hilo|hilo)[.!? ]*$`)
)

// fluidoPreguntaAbierta: la última pregunta que Chase dejó en el aire.
// Una respuesta corta del usuario es respuesta a eso, no tema nuevo.
func fluidoPreguntaAbierta(sess *session.Session) string {
	if sess == nil || len(sess.Turns) == 0 {
		return ""
	}
	last := sess.Turns[len(sess.Turns)-1].Assistant
	i := strings.LastIndex(last, "?")
	if i < 0 {
		return ""
	}
	ini := strings.LastIndexAny(last[:i], ".!\n¿")
	q := strings.TrimSpace(last[ini+1 : i+1])
	if len([]rune(q)) > 160 {
		q = string([]rune(q)[:160])
	}
	return q
}

// clasificarTurnoFluido decide la clase sin responder nada. La
// negación manda sobre charla/seguimiento (es la restricción que el
// turno debe respetar), pero una negación dentro de una tarea
// estructurada («calcula 120 por 35 sin inventar») no convierte la
// tarea en negación: viaja como slot y la tarea sigue.
func clasificarTurnoFluido(msg string, sess *session.Session) cerebroFluidoClase {
	n := normalizeChatTokens(msg)
	if n == "" {
		return fluidoNuevo
	}
	seguimiento := session.EsReferencia(msg) || fluidoCorreccionRe.MatchString(n) ||
		(fluidoSeguimientoRe.MatchString(n) && len(strings.Fields(n)) <= 8)
	if !seguimiento && fluidoPreguntaAbierta(sess) != "" &&
		len(strings.Fields(n)) <= 6 && !structuredRequest(msg) {
		seguimiento = true // respuesta corta a la pregunta abierta
	}
	charla := isConversational(msg)
	if len(fluidoNegacionesEn(msg)) > 0 && (seguimiento || charla || !structuredRequest(msg)) {
		return fluidoNegacion
	}
	switch {
	case seguimiento:
		return fluidoSeguimiento
	case charla:
		return fluidoCharla
	default:
		return fluidoNuevo
	}
}

// cerebroFluidoPermitePlantilla es el anti-secuestro para
// templateAllowed: con modelo disponible, charla/seguimiento/
// negación no los roba una plantilla; sin modelo la plantilla es el
// respaldo y se permite. Los comandos exactos siempre se permiten.
func cerebroFluidoPermitePlantilla(msg string, modeloDisponible bool) bool {
	if !modeloDisponible {
		return true
	}
	if fluidoComandoExactoRe.MatchString(normalizeChatTokens(msg)) {
		return true
	}
	// Sin sesión aquí: la forma basta para charla/seguimiento/
	// negación; la respuesta corta a pregunta abierta la cubre el
	// estado inyectado por la envoltura.
	return clasificarTurnoFluido(msg, nil) == fluidoNuevo
}

// --- Extracción de slots ----------------------------------------------

var fluidoCifraRe = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(gramos?|kg|kilos?|hectareas?|ha|pesos?|mil|%|plantas?|arboles?|cargas?|trabajadores?|litros?|ml|cc|g)\b`)

func fluidoUnidad(u string) string {
	switch normLow(u) {
	case "gramo", "gramos":
		return "g"
	case "kilo", "kilos":
		return "kg"
	case "hectarea", "hectareas":
		return "ha"
	case "peso", "pesos":
		return "pesos"
	case "planta", "plantas":
		return "plantas"
	case "arbol", "arboles":
		return "arboles"
	case "carga", "cargas":
		return "cargas"
	case "trabajador", "trabajadores":
		return "trabajadores"
	case "litro", "litros":
		return "litros"
	default:
		return normLow(u)
	}
}

var (
	fluidoCitaRe   = regexp.MustCompile(`[«"]([^«»"]{3,60})[»"]`)
	fluidoNombreRe = regexp.MustCompile(`[A-ZÁÉÍÓÚÑ][a-záéíóúñ]+(?: [A-ZÁÉÍÓÚÑ][a-záéíóúñ]+)+`)
	fluidoPrefRes  = []struct {
		valor string
		re    *regexp.Regexp
	}{
		{"respuestas breves", regexp.MustCompile(`\b(breve|breves|cortico|corto|resumid\w*)\b`)},
		{"paso a paso", regexp.MustCompile(`\bpaso a paso\b`)},
		{"con ejemplos", regexp.MustCompile(`\bcon ejemplos?\b`)},
		{"sin tecnicismos", regexp.MustCompile(`\bsin tecnicismos\b|\ben palabras simples\b`)},
	}
)

func fluidoTrunc(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n])) + "…"
	}
	return s
}

// extraerEstadoFluido lee el hilo (sin tocarlo) y arma el estado del
// turno: tema, cifras vigentes (la corrección actual reemplaza a la
// del hilo por unidad), entidades citadas, artefactos, preferencias,
// negaciones vigentes (persisten en el seguimiento hasta que el
// usuario las levante) y pregunta abierta.
func extraerEstadoFluido(msg string, sess *session.Session) cerebroFluidoEstado {
	est := cerebroFluidoEstado{Clase: clasificarTurnoFluido(msg, sess)}
	hayHilo := sess != nil && (len(sess.Turns) > 0 || sess.Summary != "" || sess.LastTopic != "")
	est.SinHilo = est.Clase == fluidoSeguimiento && !hayHilo
	est.PreguntaAbierta = fluidoPreguntaAbierta(sess)

	// Tema: en tema nuevo manda el mensaje; en seguimiento/charla/
	// negación manda el hilo, para no empezar de cero.
	switch {
	case est.Clase == fluidoNuevo && len([]rune(strings.TrimSpace(msg))) >= 12:
		est.Tema = fluidoTrunc(msg, 140)
		est.Slots = append(est.Slots, cerebroFluidoSlot{"tema", est.Tema, origenUsuarioActual, 0})
	case sess != nil && sess.LastTopic != "":
		est.Tema = sess.LastTopic
		est.Slots = append(est.Slots, cerebroFluidoSlot{"tema", est.Tema, origenUsuarioHilo, 1})
	case sess != nil && len(sess.Turns) > 0:
		est.Tema = fluidoTrunc(sess.Turns[len(sess.Turns)-1].User, 140)
		est.Slots = append(est.Slots, cerebroFluidoSlot{"tema", est.Tema, origenUsuarioHilo, 1})
	}

	// Cifras por unidad: actual primero (corrección gana), luego
	// usuario en el hilo de más nuevo a más viejo, luego Chase.
	cifras := map[string]bool{}
	agregarCifras := func(texto string, origen cerebroFluidoOrigen, distancia int) {
		for _, m := range fluidoCifraRe.FindAllStringSubmatch(texto, -1) {
			unidad := fluidoUnidad(m[2])
			if cifras[unidad] || len(cifras) >= 4 {
				continue
			}
			cifras[unidad] = true
			est.Slots = append(est.Slots, cerebroFluidoSlot{
				"cifra", m[1] + " " + unidad, origen, distancia})
		}
	}
	agregarCifras(msg, origenUsuarioActual, 0)
	if sess != nil {
		for i := len(sess.Turns) - 1; i >= 0; i-- {
			agregarCifras(sess.Turns[i].User, origenUsuarioHilo, len(sess.Turns)-i)
		}
		for i := len(sess.Turns) - 1; i >= 0; i-- {
			agregarCifras(sess.Turns[i].Assistant, origenChaseHilo, len(sess.Turns)-i)
		}
	}

	// Entidades: lo citado entre comillas y nombres propios del hilo.
	entidades := map[string]bool{}
	agregarEntidades := func(texto string, origen cerebroFluidoOrigen, distancia int) {
		for _, m := range fluidoCitaRe.FindAllStringSubmatch(texto, -1) {
			v := fluidoTrunc(m[1], 60)
			if !entidades[normLow(v)] && len(entidades) < 2 {
				entidades[normLow(v)] = true
				est.Slots = append(est.Slots, cerebroFluidoSlot{"entidad", v, origen, distancia})
			}
		}
		for _, v := range fluidoNombreRe.FindAllString(texto, -1) {
			if !entidades[normLow(v)] && len(entidades) < 2 {
				entidades[normLow(v)] = true
				est.Slots = append(est.Slots, cerebroFluidoSlot{"entidad", v, origen, distancia})
			}
		}
	}
	agregarEntidades(msg, origenUsuarioActual, 0)
	if sess != nil {
		for i := len(sess.Turns) - 1; i >= 0 && len(entidades) < 2; i-- {
			agregarEntidades(sess.Turns[i].User, origenUsuarioHilo, len(sess.Turns)-i)
		}
	}

	// Artefactos del hilo: «ese pdf» / «ese enlace» resuelven aquí.
	if sess != nil {
		art := sess.LastArtifacts
		if art.URL == "" {
			art.URL = sess.LastURL
		}
		for _, par := range [][2]string{
			{"enlace", art.URL}, {"pdf", art.PDF}, {"tarea", art.Task},
			{"cron", art.Cron}, {"documento", art.DocumentName},
		} {
			if par[1] != "" {
				est.Slots = append(est.Slots, cerebroFluidoSlot{
					"artefacto", par[0] + "=" + fluidoTrunc(par[1], 100), origenArtefacto, 1})
			}
		}
	}

	// Preferencias y negaciones: del mensaje actual y del hilo del
	// usuario. La negación persiste; solo la levanta el usuario.
	textosUsuario := []struct {
		texto     string
		origen    cerebroFluidoOrigen
		distancia int
	}{{msg, origenUsuarioActual, 0}}
	if sess != nil {
		for i := len(sess.Turns) - 1; i >= 0; i-- {
			textosUsuario = append(textosUsuario, struct {
				texto     string
				origen    cerebroFluidoOrigen
				distancia int
			}{sess.Turns[i].User, origenUsuarioHilo, len(sess.Turns) - i})
		}
	}
	prefs := map[string]bool{}
	negs := map[string]cerebroFluidoSlot{}
	levantada := fluidoLevantaRe.MatchString(normalizeChatTokens(msg))
	for _, tu := range textosUsuario {
		n := normalizeChatTokens(tu.texto)
		for _, p := range fluidoPrefRes {
			if p.re.MatchString(n) && !prefs[p.valor] {
				prefs[p.valor] = true
				est.Slots = append(est.Slots, cerebroFluidoSlot{
					"preferencia", p.valor, tu.origen, tu.distancia})
			}
		}
		for _, tipo := range fluidoNegacionesEn(tu.texto) {
			if _, ya := negs[tipo]; ya {
				continue
			}
			if tipo == "buscar" && levantada && tu.origen == origenUsuarioHilo {
				continue // el usuario la levantó en este turno
			}
			negs[tipo] = cerebroFluidoSlot{"negacion", tipo, tu.origen, tu.distancia}
		}
	}
	for _, tipo := range []string{"inventar", "buscar", "lista", "plantilla", "preguntas"} {
		if s, ok := negs[tipo]; ok {
			est.Negaciones = append(est.Negaciones, tipo)
			est.Slots = append(est.Slots, s)
		}
	}

	if est.PreguntaAbierta != "" {
		est.Slots = append(est.Slots, cerebroFluidoSlot{
			"pregunta_abierta", est.PreguntaAbierta, origenChaseHilo, 1})
	}
	est.Historial = compactarHistorialFluido(sess, 700)
	est.Pistas = fluidoPistas(msg, est)
	return est
}

// fluidoPistas: las reglas como acelerador. Orientan al modelo y a
// las rutas; ninguna pista bloquea, rechaza ni responde sola.
func fluidoPistas(msg string, est cerebroFluidoEstado) []string {
	var pistas []string
	switch est.Clase {
	case fluidoSeguimiento:
		if est.SinHilo {
			pistas = append(pistas, "seguimiento sin hilo en este chat: no inventes contexto previo; pide en una línea a qué se refiere y sigue")
		} else {
			pistas = append(pistas, "seguimiento: resuelve «eso/ese/esa» contra el tema y los artefactos del hilo; no empieces de cero ni pidas repetir lo ya dicho")
		}
	case fluidoCharla:
		pistas = append(pistas, "charla: responde natural y cercano, sin plantilla, sin informe y sin convertirlo en tarea")
	case fluidoNegacion:
		pistas = append(pistas, "la negación del usuario manda como restricción del turno, no como rechazo: cumple el pedido respetándola")
	}
	if fluidoCorreccionRe.MatchString(normalizeChatTokens(msg)) {
		pistas = append(pistas, "corrección del usuario: el dato corregido reemplaza al anterior del hilo en todo lo que sigue")
	}
	if len(est.Negaciones) > 0 {
		pistas = append(pistas, "negaciones vigentes del usuario: "+strings.Join(est.Negaciones, ", ")+"; respétalas sin declarar hueco por ellas")
	}
	if est.PreguntaAbierta != "" && est.Clase == fluidoSeguimiento {
		pistas = append(pistas, "tu pregunta anterior quedó abierta («"+fluidoTrunc(est.PreguntaAbierta, 80)+"»); si el mensaje es corto, es la respuesta a eso")
	}
	return pistas
}

// --- Historial compactado estructurado --------------------------------

// compactarHistorialFluido rinde el hilo como índice estructurado
// acotado: resumen previo reestructurado + una línea por turno con
// ruta y arranque. Lo nuevo se reserva primero: al recortar se pierde
// lo viejo, nunca la última corrección. Determinista, 0 tokens.
func compactarHistorialFluido(sess *session.Session, maxRunes int) string {
	if sess == nil || (len(sess.Turns) == 0 && sess.Summary == "") {
		return ""
	}
	var lineas []string
	if sess.Summary != "" {
		lineas = append(lineas, "resumen_previo: "+fluidoTrunc(sess.Summary, 220))
	}
	for i, t := range sess.Turns {
		ruta := t.Route
		if ruta == "" {
			ruta = "sin_ruta"
		}
		lineas = append(lineas, fmt.Sprintf("turno-%d [%s] usuario: %s | chase: %s",
			len(sess.Turns)-i, ruta, fluidoTrunc(t.User, 70), fluidoTrunc(t.Assistant, 70)))
	}
	// Recorte por el frente: el bloque final conserva lo más nuevo.
	for len(lineas) > 1 && len([]rune(strings.Join(lineas, "\n"))) > maxRunes {
		lineas = lineas[1:]
	}
	bloque := "[historial compactado]\n" + strings.Join(lineas, "\n") + "\n[/historial compactado]"
	if r := []rune(bloque); len(r) > maxRunes+60 {
		bloque = string(r[len(r)-(maxRunes+60):])
	}
	return bloque
}

// renderEstadoFluido es el bloque que viaja inyectado en el contexto
// (vía Summary de la copia): historial primero y estado al final,
// porque sess.Context() recorta el resumen conservando la cola y lo
// crítico (slots con origen + pistas) debe sobrevivir al recorte.
func (est cerebroFluidoEstado) render() string {
	var b strings.Builder
	if est.Historial != "" {
		b.WriteString(est.Historial + "\n")
	}
	fmt.Fprintf(&b, "[cerebro fluido: clase=%s; reglas=acelerador, no portero]\n", est.Clase)
	for _, s := range est.Slots {
		fmt.Fprintf(&b, "slot %s=%q origen=%s distancia=%d\n",
			s.Nombre, fluidoTrunc(s.Valor, 120), s.Origen, s.Distancia)
	}
	for _, p := range est.Pistas {
		b.WriteString("pista: " + p + "\n")
	}
	out := strings.TrimSpace(b.String())
	if r := []rune(out); len(r) > 1400 {
		out = string(r[len(r)-1400:]) // la cola lleva slots y pistas
	}
	return out
}

// --- Decisión y envoltura invocable -----------------------------------

// decidirTurnoFluido arma la decisión completa del turno. Nunca
// bloquea: PermitePlantilla solo decide si una plantilla puede
// secuestrar; el turno siempre sigue a las rutas de answerInner.
func (a *Agent) decidirTurnoFluido(msg string, sess *session.Session) cerebroFluidoDecision {
	est := extraerEstadoFluido(msg, sess)
	modelo := a != nil && a.Client != nil && a.Client.Available()
	permite := cerebroFluidoPermitePlantilla(msg, modelo)
	motivo := "clase " + est.Clase.String()
	if !permite {
		motivo += ": plantilla no secuestra con modelo disponible"
	}
	return cerebroFluidoDecision{Estado: est, PermitePlantilla: permite, Motivo: motivo}
}

// aplicarASesion devuelve la copia enriquecida que answerInner va a
// ver. La sesión original no se muta (AnswerInSession registra sobre
// el store, no sobre esta copia) y los turnos van intactos para que
// hiloRecall/meta sigan leyendo lo mismo de siempre.
func (d cerebroFluidoDecision) aplicarASesion(sess *session.Session) *session.Session {
	if sess == nil {
		return nil
	}
	cp := *sess
	cp.Turns = append([]session.Turn(nil), sess.Turns...)
	cp.Summary = d.Estado.render()
	if d.Estado.Tema != "" && d.Estado.Clase != fluidoNuevo {
		cp.LastTopic = d.Estado.Tema // sess.Expand resuelve el seguimiento
	}
	return &cp
}

// cerebroFluidoContexto rinde el bloque fluido + el contexto de
// sesión, por si el coordinador prefiere inyectarlo en la línea de
// packer.PackMessagesAsContext de answerInner en vez de la envoltura.
func cerebroFluidoContexto(msg string, sess *session.Session) string {
	est := extraerEstadoFluido(msg, sess)
	if sess == nil {
		return est.render()
	}
	return est.render() + "\n" + sess.Context()
}

// answerInnerConCerebroFluido es la función invocable (ver punto
// exacto de inserción arriba): enriquece el estado del hilo y delega
// en answerInnerConReglasSombra con el mensaje intacto. Si la
// preparación fallara, el turno sigue con la sesión original: el
// cerebro fluido acelera, jamás tumba ni bloquea una respuesta.
func (a *Agent) answerInnerConCerebroFluido(msg string, strong bool, sess *session.Session) (Reply, error) {
	if a.Client != nil && a.Client.Available() && !a.modeloFalloLocal {
		// Más trabajo al modelo: sin clasificación local de
		// clase/tema/pistas ni resumen reemplazado antes que él.
		// Recibe el hilo compacto tal cual y decide.
		return a.answerInnerConReglasSombra(msg, strong, sess)
	}
	sessFluido := sess
	func() {
		defer func() { _ = recover() }()
		sessFluido = a.decidirTurnoFluido(msg, sess).aplicarASesion(sess)
	}()
	return a.answerInnerConReglasSombra(msg, strong, sessFluido)
}

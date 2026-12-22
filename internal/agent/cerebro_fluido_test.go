package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/session"
)

func fluidoSlot(est cerebroFluidoEstado, nombre, valor string) (cerebroFluidoSlot, bool) {
	for _, s := range est.Slots {
		if s.Nombre == nombre && (valor == "" || s.Valor == valor) {
			return s, true
		}
	}
	return cerebroFluidoSlot{}, false
}

func fluidoSessCafe() *session.Session {
	return &session.Session{
		ID:        "chat-1",
		LastTopic: "dosis de fertilizante para el café de la finca",
		Turns: []session.Turn{
			{User: "estoy calculando la dosis de fertilizante para el café, son 40 gramos por planta",
				Assistant: "Con 40 gramos por planta la dosis queda en el rango bajo.", Route: "cheap"},
		},
	}
}

// El seguimiento hereda tema y cifra del hilo con su origen: no
// empieza de cero ni pide repetir lo ya dicho.
func TestFluidoSeguimientoNoEmpiezaDeCero(t *testing.T) {
	sess := fluidoSessCafe()
	est := extraerEstadoFluido("¿y eso por qué?", sess)
	if est.Clase != fluidoSeguimiento {
		t.Fatalf("clase = %s, want seguimiento", est.Clase)
	}
	tema, ok := fluidoSlot(est, "tema", "")
	if !ok || tema.Origen != origenUsuarioHilo || !strings.Contains(tema.Valor, "fertilizante") {
		t.Fatalf("slot tema = %+v ok=%v", tema, ok)
	}
	cifra, ok := fluidoSlot(est, "cifra", "40 g")
	if !ok || cifra.Origen != origenUsuarioHilo {
		t.Fatalf("slot cifra = %+v ok=%v", cifra, ok)
	}
	dec := cerebroFluidoDecision{Estado: est}
	cp := dec.aplicarASesion(sess)
	if cp.LastTopic == "" || !strings.Contains(cp.Summary, "origen=usuario_hilo") {
		t.Fatalf("copia sin estado inyectado:\n%s", cp.Summary)
	}
	if sess.Summary != "" {
		t.Fatalf("la sesión original se mutó: %q", sess.Summary)
	}
}

// La corrección del usuario reemplaza la cifra del hilo por unidad y
// su origen es el mensaje actual.
func TestFluidoCorreccionReemplazaCifra(t *testing.T) {
	est := extraerEstadoFluido("no, era 41 gramos", fluidoSessCafe())
	if est.Clase != fluidoSeguimiento {
		t.Fatalf("clase = %s, want seguimiento", est.Clase)
	}
	cifra, ok := fluidoSlot(est, "cifra", "41 g")
	if !ok || cifra.Origen != origenUsuarioActual || cifra.Distancia != 0 {
		t.Fatalf("slot cifra corregida = %+v ok=%v", cifra, ok)
	}
	if _, vieja := fluidoSlot(est, "cifra", "40 g"); vieja {
		t.Fatalf("la cifra vieja sobrevivió a la corrección: %+v", est.Slots)
	}
}

// Charla con modelo disponible: la plantilla no secuestra. Sin
// modelo, la plantilla es el respaldo y se permite. El comando
// exacto del router nunca se bloquea.
func TestFluidoCharlaSinSecuestro(t *testing.T) {
	a := conversationAgent(t) // modelo configurado
	dec := a.decidirTurnoFluido("hola parce, ¿cómo vas hoy? cuéntame algo", nil)
	if dec.Estado.Clase != fluidoCharla {
		t.Fatalf("clase = %s, want charla", dec.Estado.Clase)
	}
	if dec.PermitePlantilla {
		t.Fatal("charla con modelo no debe permitir secuestro de plantilla")
	}
	if !cerebroFluidoPermitePlantilla("hola parce, ¿cómo vas hoy? cuéntame algo", false) {
		t.Fatal("sin modelo la plantilla es el respaldo: debe permitirse")
	}
	if !cerebroFluidoPermitePlantilla("hola", true) || !cerebroFluidoPermitePlantilla("gracias", true) {
		t.Fatal("comando exacto del router bloqueado")
	}
}

// La negación manda como restricción, no como rechazo: clase
// negación, tipos registrados, plantilla fuera y el turno sigue.
func TestFluidoNegacionMandaSinBloquear(t *testing.T) {
	a := conversationAgent(t)
	msg := "no inventes ni busques en internet, dime lo que sepas de eso"
	dec := a.decidirTurnoFluido(msg, fluidoSessCafe())
	if dec.Estado.Clase != fluidoNegacion {
		t.Fatalf("clase = %s, want negacion", dec.Estado.Clase)
	}
	for _, tipo := range []string{"inventar", "buscar"} {
		found := false
		for _, n := range dec.Estado.Negaciones {
			found = found || n == tipo
		}
		if !found {
			t.Fatalf("negación %q no registrada: %v", tipo, dec.Estado.Negaciones)
		}
	}
	if dec.PermitePlantilla {
		t.Fatal("negación con modelo no debe permitir secuestro de plantilla")
	}
	// La envoltura no bloquea: sin modelo responde igual, con final.
	a.Client = nil
	old := fieldAnswerFunc
	t.Cleanup(func() { fieldAnswerFunc = old })
	fieldAnswerFunc = func(_ context.Context, _ string) localmodel.FieldReply { return localmodel.FieldReply{} }
	rep, err := a.answerInnerConCerebroFluido(msg, false, fluidoSessCafe())
	if err != nil || strings.TrimSpace(rep.Text) == "" {
		t.Fatalf("envoltura bloqueó el turno: rep=%+v err=%v", rep, err)
	}
}

// La negación persiste en el seguimiento siguiente y solo la levanta
// el usuario diciéndolo.
func TestFluidoNegacionPersisteYSeLevanta(t *testing.T) {
	sess := &session.Session{ID: "chat-2", LastTopic: "precio del fertilizante", Turns: []session.Turn{
		{User: "no busques en internet, respóndeme de memoria",
			Assistant: "De memoria: el último precio que registramos fue de referencia.", Route: "cheap"},
	}}
	est := extraerEstadoFluido("¿y cuánto vale el bulto?", sess)
	s, ok := fluidoSlot(est, "negacion", "buscar")
	if !ok || s.Origen != origenUsuarioHilo {
		t.Fatalf("negación no persistió en el seguimiento: %+v", est.Slots)
	}
	est2 := extraerEstadoFluido("ahora sí busca en internet el precio del bulto", sess)
	if _, ok := fluidoSlot(est2, "negacion", "buscar"); ok {
		t.Fatalf("negación levantada por el usuario sigue vigente: %+v", est2.Slots)
	}
	if est2.Clase == fluidoNegacion {
		t.Fatal("«ahora sí busca» clasificado como negación")
	}
}

// Respuesta corta a la pregunta abierta de Chase: seguimiento con la
// pregunta como slot de origen chase_hilo, no tema nuevo.
func TestFluidoRespuestaCortaAPreguntaAbierta(t *testing.T) {
	sess := &session.Session{ID: "chat-3", Turns: []session.Turn{
		{User: "quiero ajustar la dosis del café",
			Assistant: "Claro. ¿La quieres en gramos o en kilos por planta?", Route: "cheap"},
	}}
	est := extraerEstadoFluido("en gramos", sess)
	if est.Clase != fluidoSeguimiento {
		t.Fatalf("clase = %s, want seguimiento", est.Clase)
	}
	s, ok := fluidoSlot(est, "pregunta_abierta", "")
	if !ok || s.Origen != origenChaseHilo || !strings.Contains(s.Valor, "gramos o en kilos") {
		t.Fatalf("slot pregunta_abierta = %+v ok=%v", s, ok)
	}
}

// Artefactos del hilo como slots tipados con origen artefacto_hilo:
// «resúmelo» resuelve contra ese pdf, no contra la nada.
func TestFluidoArtefactoConOrigen(t *testing.T) {
	sess := fluidoSessCafe()
	sess.LastArtifacts.PDF = "/tmp/informe-cafe.pdf"
	sess.LastArtifacts.URL = "https://example.com/informe"
	est := extraerEstadoFluido("resúmelo", sess)
	if est.Clase != fluidoSeguimiento {
		t.Fatalf("clase = %s, want seguimiento", est.Clase)
	}
	s, ok := fluidoSlot(est, "artefacto", "pdf=/tmp/informe-cafe.pdf")
	if !ok || s.Origen != origenArtefacto {
		t.Fatalf("slot artefacto = %+v ok=%v", s, ok)
	}
	if !strings.Contains(est.render(), "origen=artefacto_hilo") {
		t.Fatalf("origen no inyectado en el bloque:\n%s", est.render())
	}
}

// Historial compactado estructurado y acotado: índice por turno con
// ruta, lo más nuevo sobrevive al recorte y el bloque total cabe.
func TestFluidoHistorialCompactadoEstructurado(t *testing.T) {
	sess := &session.Session{ID: "chat-4", Summary: "• dosis inicial → rango bajo"}
	for i := 0; i < 8; i++ {
		sess.Turns = append(sess.Turns, session.Turn{
			User:      strings.Repeat("pregunta larga sobre el cultivo ", 12),
			Assistant: strings.Repeat("respuesta larga de Chase ", 12),
			Route:     "cheap",
		})
	}
	sess.Turns[7].User = "corrección final: era 41 gramos por planta"
	h := compactarHistorialFluido(sess, 700)
	if !strings.HasPrefix(h, "[historial compactado]") || !strings.Contains(h, "[cheap]") {
		t.Fatalf("historial no estructurado:\n%s", h)
	}
	if !strings.Contains(h, "corrección final") {
		t.Fatalf("el recorte amputó lo más nuevo:\n%s", h)
	}
	if n := len([]rune(h)); n > 760 {
		t.Fatalf("historial sin acotar: %d runas", n)
	}
	est := extraerEstadoFluido("¿y eso por qué?", sess)
	if n := len([]rune(est.render())); n > 1400 {
		t.Fatalf("bloque fluido sin acotar: %d runas", n)
	}
	if !strings.Contains(est.render(), "reglas=acelerador, no portero") {
		t.Fatalf("bloque sin declarar reglas aceleradoras:\n%s", est.render())
	}
}

// Tarea nueva estructurada: clase nuevo, tema del mensaje actual y
// plantilla permitida (Go determinista gana en cálculo exacto). La
// negación dentro de la tarea viaja como slot sin secuestrarla.
func TestFluidoTareaNuevaPermitePlantilla(t *testing.T) {
	a := conversationAgent(t)
	dec := a.decidirTurnoFluido("calcula 120 por 35 sin inventar nada", nil)
	if dec.Estado.Clase != fluidoNuevo {
		t.Fatalf("clase = %s, want nuevo", dec.Estado.Clase)
	}
	if !dec.PermitePlantilla {
		t.Fatal("cálculo estructurado debe permitir la ruta determinista")
	}
	tema, ok := fluidoSlot(dec.Estado, "tema", "")
	if !ok || tema.Origen != origenUsuarioActual {
		t.Fatalf("slot tema = %+v ok=%v", tema, ok)
	}
	if _, ok := fluidoSlot(dec.Estado, "negacion", "inventar"); !ok {
		t.Fatalf("negación de la tarea no viajó como slot: %+v", dec.Estado.Slots)
	}
}

// Seguimiento sin hilo: se declara el hueco en la pista, no se
// inventa contexto; la envoltura con sesión nil no tumba el turno.
func TestFluidoSeguimientoSinHiloDeclarado(t *testing.T) {
	est := extraerEstadoFluido("¿y eso por qué?", nil)
	if est.Clase != fluidoSeguimiento || !est.SinHilo {
		t.Fatalf("clase=%s sinHilo=%v", est.Clase, est.SinHilo)
	}
	joined := strings.Join(est.Pistas, " ")
	if !strings.Contains(joined, "no inventes contexto") {
		t.Fatalf("pista sin declarar el hueco: %q", joined)
	}
	a := conversationAgent(t)
	a.Client = nil
	old := fieldAnswerFunc
	t.Cleanup(func() { fieldAnswerFunc = old })
	fieldAnswerFunc = func(_ context.Context, _ string) localmodel.FieldReply { return localmodel.FieldReply{} }
	rep, err := a.answerInnerConCerebroFluido("¿y eso por qué?", false, nil)
	if err != nil || strings.TrimSpace(rep.Text) == "" {
		t.Fatalf("envoltura con sesión nil: rep=%+v err=%v", rep, err)
	}
}

package whatsapp

import (
	"strings"
	"testing"
	"time"
)

// Saludo pelado de número autorizado: bienvenida de 2 opciones,
// 0 tokens. Pregunta real con «hola» adelante: al agente.
func TestBienvenidaWhatsApp(t *testing.T) {
	ch, fs := testChannel(t)
	owner := "573001112233"
	ch.Handle(Message{ID: "b1", From: owner, Text: "hola"})
	if len(fs.sent) != 1 || !strings.Contains(fs.sent[0], "1) Pregúntame algo") ||
		!strings.Contains(fs.sent[0], "2) Pídeme una tarea") {
		t.Fatalf("bienvenida WA wrong: %v", fs.sent)
	}
	// Extraño saludando: silencio, la bienvenida no abre la puerta.
	ch.Handle(Message{ID: "b2", From: "573009998877", Text: "hola"})
	if len(fs.sent) != 1 {
		t.Fatalf("stranger got bienvenida: %v", fs.sent)
	}
	// Pregunta real: no se interpone la bienvenida.
	ch.Handle(Message{ID: "b3", From: owner, Text: "hola, ¿qué hora es?"})
	ch.filita.WaitIdle(owner, 5*time.Second)
	if len(fs.sent) != 2 || !strings.Contains(fs.sent[1], "Son las") {
		t.Fatalf("pregunta real tras hola wrong: %v", fs.sent)
	}
}

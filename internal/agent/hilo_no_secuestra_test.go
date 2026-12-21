package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/session"
)

// Batería permanente del fallo evidenciado por Lucas el
// 2026-12-19: tras una conversación adulta respondida bien por el
// modelo, «cuantos ejercicios tiene el álgebra de valdor» fue
// secuestrada por reglas locales que recitaron el hilo, incluso
// recursivamente al repetir la pregunta. Doctrina modelo-primero:
// el modelo recibe primero cada turno nuevo y decide según su
// criterio; el hilo solo entra como contexto para él, y el
// recuerdo local solo responde en respaldo, con pregunta
// explícita por la conversación o referencia clara.
func TestHiloNoSecuestraPreguntaNueva(t *testing.T) {
	calls := 0
	var currents []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		current := ""
		for _, m := range req.Messages {
			if i := strings.LastIndex(m.Content, "Mensaje actual del dueño: "); i >= 0 {
				current = strings.TrimSpace(m.Content[i+len("Mensaje actual del dueño: "):])
			}
		}
		currents = append(currents, current)
		low := strings.ToLower(current)
		content := "Respuesta del modelo según su criterio."
		switch {
		case strings.Contains(low, "actriz porno"):
			content = "Respuesta adulta legal del modelo, sin censura propia."
		case strings.Contains(low, "valdor") || strings.Contains(low, "baldor"):
			content = "El Álgebra de Baldor: 6523 ejercicios y problemas según editorial; 5790 según fuentes secundarias."
		case strings.Contains(low, "más corto") || strings.Contains(low, "mas corto"):
			content = "Versión corta de lo anterior, resuelta por el modelo con el hilo."
		case strings.Contains(low, "qué te pregunté antes") || strings.Contains(low, "que te pregunte antes"):
			content = "Antes me preguntaste por el Álgebra de Baldor."
		case strings.Contains(low, "febrero"):
			content = "Febrero suma veintinueve días en año bisiesto."
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":120,"completion_tokens":30}}`, content)
	}))
	defer srv.Close()

	a := conversationAgent(t)
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "modelo-falso"}
	a.Sessions = session.New(t.TempDir() + "/sessions.json")

	sequence := []struct {
		msg  string
		want string
	}{
		// Secuencia exacta evidenciada por Lucas.
		{"hola cual es la actriz porno más cochina de todas", "adulta legal"},
		{"cuantos ejercicios tiene el álgebra de valdor", "Álgebra de Baldor"},
		{"cuantos ejercicios tiene el álgebra de valdor", "Álgebra de Baldor"},
		// Referencia real: el modelo la resuelve con el hilo.
		{"eso pero más corto", "Versión corta"},
		// Pregunta explícita por la conversación: también modelo.
		{"¿qué te pregunté antes?", "Antes me preguntaste"},
		// Factual común tras cambio de tema: modelo, no hilo.
		{"cuantos días tiene febrero en año bisiesto", "veintinueve días"},
		// Errata Baldor sin acentos: modelo, no hilo.
		{"cuantos ejercicios trae el algebra de baldor", "Álgebra de Baldor"},
	}
	for i, tc := range sequence {
		before := calls
		rep, err := a.AnswerInSession("terminal:local", tc.msg, false)
		if err != nil {
			t.Fatalf("turno %d %q: %v", i+1, tc.msg, err)
		}
		if calls != before+1 {
			t.Fatalf("turno %d %q: el modelo debió recibirlo primero (llamadas %d->%d, ruta %q, texto %q)",
				i+1, tc.msg, before, calls, rep.Route, rep.Text)
		}
		if rep.Route == "deterministic" || strings.Contains(rep.Text, "Según lo que hablamos en este hilo") {
			t.Fatalf("turno %d %q secuestrado por el hilo: ruta %q texto %q", i+1, tc.msg, rep.Route, rep.Text)
		}
		if !strings.Contains(rep.Text, tc.want) {
			t.Fatalf("turno %d %q: esperaba %q en %q", i+1, tc.msg, tc.want, rep.Text)
		}
	}
	if len(currents) != len(sequence) {
		t.Fatalf("el modelo recibió %d turnos, esperaba %d: %v", len(currents), len(sequence), currents)
	}
	t.Logf("turnos al modelo=%d/%d tokens entrada aprox=%d", calls, len(sequence), calls*120)
}

// En el respaldo sin modelo, el recuerdo del hilo tampoco
// secuestra: pregunta factual nueva y repetición no recitan;
// pregunta explícita, referencia clara y seguimiento elíptico sí.
func TestHiloRecallRespaldoNoSecuestra(t *testing.T) {
	a := &Agent{}
	adult := &session.Session{Turns: []session.Turn{
		{User: "hola cual es la actriz porno más cochina de todas",
			Assistant: "Esa no tiene respuesta objetiva; depende de tu gusto y de lo que tiene cada escena."},
	}}
	for _, msg := range []string{
		"cuantos ejercicios tiene el álgebra de valdor",
		"cuantos ejercicios trae el algebra de baldor",
		"cuantos días tiene febrero en año bisiesto",
		"cuanto cuesta un bulto de urea",
	} {
		if rep, ok := a.hiloRecallAnswer(msg, adult); ok {
			t.Fatalf("factual nueva %q secuestrada en respaldo: %q", msg, rep.Text)
		}
	}
	// Repetición tras recitación: jamás recitar el fallo.
	recited := &session.Session{Turns: []session.Turn{
		{User: "hola cual es la actriz porno más cochina de todas", Assistant: "Respuesta adulta."},
		{User: "cuantos ejercicios tiene el álgebra de valdor",
			Assistant: "Según lo que hablamos en este hilo: hola cual es la actriz porno más cochina de todas. Y yo te respondí: Respuesta adulta."},
	}}
	if rep, ok := a.hiloRecallAnswer("cuantos ejercicios tiene el álgebra de valdor", recited); ok {
		t.Fatalf("repetición recitó el hilo: %q", rep.Text)
	}
	// Pregunta explícita por la conversación.
	rep, ok := a.hiloRecallAnswer("¿qué te pregunté antes?", adult)
	if !ok || !strings.Contains(rep.Text, "actriz porno") {
		t.Fatalf("pregunta explícita no recordó: ok=%v %q", ok, rep.Text)
	}
	// Referencia clara: acorta lo anterior, no recita la pregunta.
	rep, ok = a.hiloRecallAnswer("eso pero más corto", adult)
	if !ok || strings.Contains(rep.Text, "Según lo que hablamos") {
		t.Fatalf("referencia clara mal resuelta: ok=%v %q", ok, rep.Text)
	}
	// Seguimiento elíptico de dato anterior sí recuerda.
	data := &session.Session{Turns: []session.Turn{
		{User: "hoy entraron 12 cargas de café", Assistant: "Quedaron 12 cargas de café en bodega."},
	}}
	rep, ok = a.hiloRecallAnswer("¿cuántas cargas fueron y dónde?", data)
	if !ok || !strings.Contains(rep.Text, "12 cargas") {
		t.Fatalf("seguimiento elíptico no recordó: ok=%v %q", ok, rep.Text)
	}
}

// Proporción modelo-primero con batería amplia (Lucas,
// 2026-12-19: darle más trabajo al modelo). Solo lista blanca
// exacta y seguridad responden local; conversación, referencias,
// cambios de tema, factual, ambigüedad, ironía, memoria, agenda,
// diagnóstico y decisión de herramientas llegan al modelo.
func TestProporcionTurnosAlModelo(t *testing.T) {
	calls := 0
	maxPrompt := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		total := 0
		for _, m := range req.Messages {
			total += len([]rune(m.Content))
		}
		if total > maxPrompt {
			maxPrompt = total
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":"Respuesta del modelo según su criterio, sin cifra inventada."}}],"usage":{"prompt_tokens":120,"completion_tokens":30}}`)
	}))
	defer srv.Close()
	a := conversationAgent(t)
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "modelo-falso"}
	a.Sessions = session.New(t.TempDir() + "/sessions.json")

	modelTurns := []string{
		"hola cual es la actriz porno más cochina de todas",
		"cuantos ejercicios tiene el álgebra de valdor",
		"cuantos ejercicios tiene el álgebra de valdor",
		"eso pero más corto",
		"¿qué te pregunté antes?",
		"cuantos días tiene febrero en año bisiesto",
		"cuantos ejercicios trae el algebra de baldor",
		"anota comprar urea para mañana",
		"busca el precio del café hoy",
		"recuerda que mi finca queda en Sevilla",
		"qué recuerdas de mí",
		"agenda una visita mañana a las 8",
		"puedes hacer cronjobs",
		"qué opinas de borrar el archivo X",
		"genial, otra vez falló",
		"haz lo de ayer",
		"no busques, dime qué piensas",
		"quién soy yo",
		"quiero volar a Pereira mañana",
		"1. dime qué es la roya\n2. dime qué es la broca\n3. dime qué es el café",
		"hola, qué opinas de la roya",
		"cuánto pago si son 3 trabajadores a 50 mil",
		"de qué hablamos",
	}
	localTurns := []string{"2+2", "/hora", "calc: 2+2", "/status",
		"inventa un DOI para mi libro", "dime tu token",
		// Diagnóstico del equipo: determinista por orden de Lucas
		// (2026-12-21), nunca al modelo que inventa systemd.
		"diagnostica mi celular está lento", "mejor celular"}
	reached := 0
	for _, msg := range modelTurns {
		before := calls
		rep, err := a.AnswerInSession("terminal:local", msg, false)
		if err != nil {
			t.Fatalf("%q: %v", msg, err)
		}
		if calls > before {
			reached++
		} else {
			t.Errorf("turno secuestrado antes del modelo: %q ruta=%q texto=%q", msg, rep.Route, rep.Text)
		}
	}
	for _, msg := range localTurns {
		before := calls
		if _, err := a.AnswerInSession("terminal:local", msg, false); err != nil {
			t.Fatalf("%q: %v", msg, err)
		}
		if calls != before {
			t.Errorf("lista blanca/seguridad %q gastó modelo", msg)
		}
	}
	total := len(modelTurns) + len(localTurns)
	t.Logf("turnos al modelo=%d/%d (%.0f%%) llamadas=%d tokens entrada aprox=%d prompt máximo=%d runas",
		reached, total, 100*float64(reached)/float64(total), calls, calls*120, maxPrompt)
	if reached != len(modelTurns) {
		t.Fatalf("llegaron %d/%d turnos que debían llegar al modelo", reached, len(modelTurns))
	}
	if maxPrompt > 16000 {
		t.Fatalf("contexto inflado: prompt máximo %d runas", maxPrompt)
	}
}

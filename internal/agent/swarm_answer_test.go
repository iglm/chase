package agent

import (
	"strings"
	"testing"
)

// Parallel local tools: several at once, 0 tokens, order kept.
func TestSwarmParallelToolsZeroTokens(t *testing.T) {
	a := testAgent(t, nil)
	rep, err := a.Answer("en paralelo: cuánto es 2+2; cuánto es el 15% de 200; cuánto es (15+5)*3", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "swarm" || rep.Input+rep.Output != 0 {
		t.Fatalf("route/tokens: %+v", rep)
	}
	for _, want := range []string{"3 trabajos en paralelo", "= 4", "es 30", "= 60", "3 subtareas con herramienta local"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("missing %q:\n%s", want, rep.Text)
		}
	}
	if strings.Index(rep.Text, "= 4") > strings.Index(rep.Text, "= 60") {
		t.Fatalf("order not preserved:\n%s", rep.Text)
	}
}

// A consequential subtask never runs inside the swarm.
func TestSwarmConsequentialHeldBack(t *testing.T) {
	a := testAgent(t, nil)
	rep, err := a.Answer("swarm: cuánto es 2+2; borra el archivo viejo; envía el correo al cliente", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "2 retenidas por consecuentes") {
		t.Fatalf("guard count wrong:\n%s", rep.Text)
	}
	if strings.Count(rep.Text, "No la ejecuté dentro del enjambre") != 2 {
		t.Fatalf("consequential subtasks not held:\n%s", rep.Text)
	}
}

// A subagent never spawns its own swarm.
func TestSwarmNoNesting(t *testing.T) {
	a := testAgent(t, nil)
	a.swarmDepth = 1
	rep, err := a.Answer("swarm: cuánto es 2+2; cuánto es 3+3", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "no despliego otro enjambre") {
		t.Fatalf("nested swarm not refused:\n%s", rep.Text)
	}
}

func TestSwarmHelpAndSingleAndNoHijack(t *testing.T) {
	a := testAgent(t, nil)
	rep, err := a.Answer("¿qué es swarm?", false)
	if err != nil || rep.Route != "swarm" || !strings.Contains(rep.Text, "en paralelo:") {
		t.Fatalf("help: %+v %v", rep, err)
	}
	rep, err = a.Answer("subagentes: cuánto es 2+2", false)
	if err != nil || !strings.Contains(rep.Text, "al menos dos subtareas") {
		t.Fatalf("single: %+v %v", rep, err)
	}
	// Ordinary chat mentioning parallel work is not hijacked.
	if _, ok := a.swarmAnswer("trabajemos en paralelo en la finca mañana", false); ok {
		t.Fatal("ordinary message hijacked into swarm")
	}
	if _, ok := a.swarmAnswer("cuánto es 2+2", false); ok {
		t.Fatal("plain tool message hijacked into swarm")
	}
}

// Ola 1 real failure C01-002: mixed memory+calculation request
// was split by the swarm and nobody computed 38×4=152. The
// deterministic calculation runs in Go and enters the synthesis.
func TestSwarmMixedMemoryCalcDeterministic(t *testing.T) {
	a := testAgent(t, nil)
	rep, err := a.Answer("Busca en tu memoria qué sabes de cosecha selectiva, cruza eso con un cálculo: si una hectárea rinde 38 cargas y tengo 4 hectáreas, ¿cuántas cargas espero? No inventes fuentes.", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "152") || !strings.Contains(rep.Text, "Cálculo determinista") {
		t.Fatalf("152 ausente:\n%s", rep.Text)
	}
}

func TestSwarmRecoveryStrategy(t *testing.T) {
	a := &Agent{}
	rep, ok := a.swarmAnswer("Si un subagente falla buscando renovación por zoca, ¿cómo recuperas sin devolverme la tarea? Declara la estrategia.", false)
	if !ok || !strings.Contains(rep.Text, "Estrategia") || !strings.Contains(rep.Text, "reintento") || !strings.Contains(rep.Text, "renovación por zoca") {
		t.Fatalf("rep=%+v ok=%v", rep, ok)
	}
}

// La ayuda general trae el enjambre y los límites declarados de
// voz/OCR/correo, sin perder la ayuda base del router.
func TestGeneralHelpIncludesSwarmAndDeclaredLimits(t *testing.T) {
	a := testAgent(t, nil)
	for _, ask := range []string{"/help", "/ayuda", "ayuda", "¿qué puedes hacer?"} {
		rep, err := a.Answer(ask, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"/status", "busca:", "en paralelo:", "subagentes:", "nunca corre dentro del enjambre",
			"Límites declarados", "Voz:", "OCR/fotos:", "Correo:", "nunca envío"} {
			if !strings.Contains(rep.Text, want) {
				t.Fatalf("%q: ayuda general sin %q:\n%s", ask, want, rep.Text)
			}
		}
	}
	rep, err := a.Answer("what can you do", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"swarm:", "Declared limits", "Voice:", "OCR/photos:", "Mail:"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("help EN sin %q:\n%s", want, rep.Text)
		}
	}
	// El onboarding declara los mismos límites en ES y EN.
	for _, guide := range []string{onboardingGuide(""), onboardingGuide("~/Libros")} {
		for _, want := range []string{"Límites declarados", "Voz:", "OCR/fotos:", "Correo:"} {
			if !strings.Contains(guide, want) {
				t.Fatalf("onboarding ES sin %q:\n%s", want, guide)
			}
		}
	}
	for _, guide := range []string{onboardingGuideEN(""), onboardingGuideEN("~/Books")} {
		if !strings.Contains(guide, "Declared limits") {
			t.Fatalf("onboarding EN sin límites:\n%s", guide)
		}
	}
}

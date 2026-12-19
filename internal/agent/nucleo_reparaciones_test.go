package agent

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/session"
)

// Audit M6: preguntas tópicas largas no son secuestradas por
// identidad/modelo/estado; las cortas sobre Chase pasan.
func TestRouterHijackGuard(t *testing.T) {
	if !routerHijackGuard("Explica qué modelo de regresión conviene para predecir la cosecha de café") {
		t.Fatal("modelo de regresión debió quedar fuera del router")
	}
	if !routerHijackGuard("¿Cuál es tu estado de ánimo cuando llueve en la finca?") {
		t.Fatal("estado de ánimo debió quedar fuera del router")
	}
	if routerHijackGuard("¿qué modelo eres?") || routerHijackGuard("¿quién eres?") {
		t.Fatal("pregunta corta de identidad no debe bloquearse")
	}
}

// Audit A8: el plazo del turno corta una llamada colgada.
func TestBoundedModelCallTimeout(t *testing.T) {
	start := time.Now()
	_, _, _, err := boundedModelCall(50*time.Millisecond, func(ctx context.Context) (string, int, int, error) {
		time.Sleep(2 * time.Second)
		return "tarde", 1, 1, nil
	})
	if err == nil || !strings.Contains(err.Error(), "plazo del turno") {
		t.Fatalf("sin error de plazo: %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("el plazo no cortó a tiempo")
	}
	ans, _, _, err := boundedModelCall(time.Second, func(ctx context.Context) (string, int, int, error) {
		return "ok", 1, 1, nil
	})
	if err != nil || ans != "ok" {
		t.Fatalf("llamada rápida mal: %q %v", ans, err)
	}
}

// Audit M4: «sigue» solo es del plan si el turno anterior lo habló.
func TestUltimoTurnoHablaDelPlan(t *testing.T) {
	if ultimoTurnoHablaDelPlan(nil) {
		t.Fatal("sin hilo no hay secuestro de «sigue»")
	}
	cafe := &session.Session{Turns: []session.Turn{{User: "cuéntame del café", Assistant: "El café pergamino…"}}}
	if ultimoTurnoHablaDelPlan(cafe) {
		t.Fatal("hilo de café no debe entregar «sigue» al plan")
	}
	plan := &session.Session{Turns: []session.Turn{{User: "crea plan: analizar datos", Assistant: "Plan creado, paso 1…"}}}
	if !ultimoTurnoHablaDelPlan(plan) {
		t.Fatal("hilo del plan sí debe entregar «sigue»")
	}
}

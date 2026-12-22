package agent

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
)

// Three tool steps resolved inside one turn: web search, calculate,
// final answer citing the evidence. Go executes, model only asks.
func TestToolLoopThreeSteps(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		switch call {
		case 1:
			return 200, `{"herramienta":"buscar_web","args":{"consulta":"dosis zxqwkj"}}`
		case 2:
			if !strings.Contains(prompt, "42 kilos") {
				return 200, "sin evidencia"
			}
			return 200, `{"herramienta":"calcular","args":{"expresion":"42*2"}}`
		default:
			return 200, "Son 42 kilos por hectárea [https://example.invalid/dato]; el doble es 84."
		}
	}, searchHit)
	rep, err := a.Answer("¿qué opinas de la dosis zxqwkj y su doble para el cultivo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 3 || !strings.Contains(rep.Text, "84") || strings.Contains(rep.Text, "no verificados") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
}

// Same tool+args twice: second is blocked with a warning injection,
// model then answers final. No infinite loop, no extra web hit.
func TestToolLoopAntiLoop(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if strings.Contains(prompt, "llamada repetida bloqueada") {
			return 200, "Con lo buscado basta: 42 kilos [https://example.invalid/dato]."
		}
		return 200, `{"herramienta":"buscar_web","args":{"consulta":"dosis zxqwkj"}}`
	}, searchHit)
	rep, err := a.Answer("¿qué opinas de la dosis zxqwkj para el cultivo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 3 || !strings.Contains(rep.Text, "42 kilos") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
}

// Invalid args and unknown/write tools are classified back to the
// model without raw traces; it can recover with a final answer.
func TestToolLoopInvalidArgsAndClosedCatalog(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		switch call {
		case 1:
			return 200, `{"herramienta":"borrar_archivo","args":{"ruta":"/etc/passwd"}}`
		case 2:
			if !strings.Contains(prompt, "PERMISSION_DENIED") {
				return 200, "sin clasificar"
			}
			return 200, `{"herramienta":"buscar_web","args":{"consulta":123}}`
		default:
			if !strings.Contains(prompt, "INVALID_ARGS") {
				return 200, "sin clasificar 2"
			}
			return 200, "No tengo ese dato y lo declaro sin inventarlo."
		}
	}, searchHit)
	rep, err := a.Answer("¿qué opinas del dato zxqwkj para el cultivo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 3 || !strings.Contains(rep.Text, "declaro") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
}

// Budget exhausted before the second pass: loop stops declared,
// no extra model call burns money.
func TestToolLoopBudgetStops(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, `{"herramienta":"buscar_web","args":{"consulta":"dosis zxqwkj"}}`
	}, searchHit)
	if err := a.Ledger.Record(budget.Entry{Input: a.Limits.MaxPerDay - 5700, Route: "cheap"}); err != nil {
		t.Fatal(err)
	}
	rep, err := a.Answer("¿qué opinas de la dosis zxqwkj para el cultivo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 || !strings.Contains(rep.Text, "presupuesto") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
}

// Plain answer without JSON is delivered exactly as before.
func TestToolLoopPlainAnswerUntouched(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, "Respuesta directa y completa."
	}, searchHit)
	rep, err := a.Answer("¿qué opinas del cultivo zxqwkj en general?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 || !strings.Contains(rep.Text, "Respuesta directa y completa.") {
		t.Fatalf("calls=%d rep=%+v", *calls, rep)
	}
}

// Caso exacto de Lucas (2026-12-22, «chase no está respondiendo»):
// el modelo pidió estado_chase 19 veces variando argumentos, en
// silencio y sumando ~90 mil tokens de entrada, porque la guarda
// solo cazaba la llamada exacta. Variar argumentos no es
// progresar: a la quinta petición de la misma herramienta el
// bucle corta y exige síntesis final con la evidencia obtenida.
func TestToolLoopMismaHerramientaVariandoArgsCorta(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if strings.Contains(prompt, "Responde final ahora") {
			return 200, "Con el estado que ya consulté te respondo y declaro lo que falte."
		}
		return 200, fmt.Sprintf(`{"herramienta":"estado_chase","args":{"consulta":"estado intento %d"}}`, call)
	}, searchHit)
	rep, err := a.Answer("¿qué opinas de cómo estás funcionando zxqwkj?", false)
	if err != nil {
		t.Fatal(err)
	}
	// Inicial + 4 ejecuciones con su pasada + síntesis forzada.
	if *calls > 6 {
		t.Fatalf("el bucle giró de más: calls=%d rep=%+v", *calls, rep)
	}
	if !strings.Contains(rep.Text, "te respondo") || strings.Contains(rep.Text, "herramienta") {
		t.Fatalf("rep=%+v", rep)
	}
}

// Tres errores clasificados seguidos cortan el bucle aunque cada
// llamada sea distinta: seguir pidiendo es girar, no progresar, y
// el usuario nunca recibe el JSON crudo de la herramienta.
func TestToolLoopErroresSeguidosCorta(t *testing.T) {
	a, calls := loopAgent(t, func(call int, prompt string) (int, string) {
		if strings.Contains(prompt, "Responde final ahora") {
			return 200, "No obtuve ese estado y lo declaro sin inventarlo."
		}
		return 200, fmt.Sprintf(`{"herramienta":"borrar_archivo_%d","args":{"ruta":"/etc/passwd"}}`, call)
	}, searchHit)
	rep, err := a.Answer("¿qué opinas del estado zxqwkj del cultivo?", false)
	if err != nil {
		t.Fatal(err)
	}
	if *calls > 6 {
		t.Fatalf("el bucle giró de más: calls=%d rep=%+v", *calls, rep)
	}
	if strings.Contains(rep.Text, `"herramienta"`) {
		t.Fatalf("JSON crudo de herramienta entregado al usuario: %+v", rep)
	}
}

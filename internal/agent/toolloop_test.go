package agent

import (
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
	if err := a.Ledger.Record(budget.Entry{Input: a.Limits.MaxPerDay - 4600, Route: "cheap"}); err != nil {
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

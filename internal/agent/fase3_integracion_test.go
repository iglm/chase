package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/audit"
	"github.com/iglm/chase/internal/localmodel"
)

// Pedido complejo: autocrítica visible sin ruido de roles.
// Pedido simple: ni informe ni línea de autocrítica.
func TestFase3CritiqueSoloComplejo(t *testing.T) {
	answer := "Hechos: el suelo manda. Supuesto: llueve normal. Desconocido: el precio. " +
		"Recomiendo el plan por pasos y dejo siguiente paso concreto con alternativa y riesgo mayor declarado. " +
		strings.Repeat("Desarrollo con dato propio y criterio de campo. ", 8)
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, answer
	}, searchHit)
	a.setShowReasoning(true) // informe/traza solo si el dueño lo pide (2026-12-19)
	complex := "Quiero tu opinión detallada sobre cómo organizar la siembra de la finca durante todo el año, " +
		"teniendo en cuenta las lluvias de cada mes, la mano de obra disponible en la vereda, el estado de los lotes, " +
		"la distancia al pueblo, el transporte de la cosecha y el cuidado del suelo en cada temporada del calendario agrícola."
	rep, err := a.Answer(complex, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Informe de Mejoras") ||
		!strings.Contains(rep.Text, "Autocrítica interna (6 roles)") {
		t.Fatalf("complejo sin informe/autocrítica: %s", rep.Text)
	}
	rep, err = a.Answer("¿qué opinas del clima de mañana en la finca?", false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Text, "Informe de Mejoras") ||
		strings.Contains(rep.Text, "Autocrítica interna") {
		t.Fatalf("simple con ruido de autocrítica: %s", rep.Text)
	}
}

// Turno y herramienta quedan encadenados y la cadena verifica.
func TestFase3AuditTurnoYHerramienta(t *testing.T) {
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		if call == 1 {
			return 200, `{"herramienta":"calcular","args":{"expresion":"40+2"}}`
		}
		return 200, "Son 42, calculado localmente."
	}, searchHit)
	dir := t.TempDir()
	a.LedgerPath = filepath.Join(dir, "ledger.jsonl")
	rep, err := a.Answer("¿cuánto es cuarenta más dos en tu opinión?", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "42") {
		t.Fatalf("rep=%+v", rep)
	}
	bad, count, err := audit.VerifyFile(filepath.Join(dir, "auditoria.jsonl"))
	if err != nil || bad != 0 || count < 2 {
		t.Fatalf("cadena: bad=%d count=%d err=%v", bad, count, err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "auditoria.jsonl"))
	if !strings.Contains(string(data), `"kind":"herramienta"`) ||
		!strings.Contains(string(data), `"kind":"turno"`) {
		t.Fatalf("faltan cierres en la cadena: %s", data)
	}
}

// Cadena rota: la respuesta no se tumba y el fallo se declara en
// Pensamientos.
func TestFase3AuditFalloDeclarado(t *testing.T) {
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, "Respuesta normal del modelo."
	}, searchHit)
	dir := t.TempDir()
	a.LedgerPath = filepath.Join(dir, "ledger.jsonl")
	if err := os.WriteFile(filepath.Join(dir, "auditoria.jsonl"),
		[]byte("esto no es una cadena válida\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := a.Answer("¿qué opinas del clima de mañana en la finca?", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Respuesta normal") ||
		!strings.Contains(rep.Text, "Auditoría: no pude abrir la cadena") {
		t.Fatalf("fallo de auditoría no declarado: %s", rep.Text)
	}
}

// Sin cliente API: modelo local offline responde antes de degradar;
// si no hay modelo local, degrada honesto como siempre.
func TestFase3FieldAntesDeDegradar(t *testing.T) {
	old := fieldAnswerFunc
	t.Cleanup(func() { fieldAnswerFunc = old })
	fieldAnswerFunc = func(_ context.Context, msg string) localmodel.FieldReply {
		return localmodel.FieldReply{Text: "Respuesta del modelo local offline.",
			Route: "modelo-local", Input: 10, Output: 5}
	}
	a, _ := loopAgent(t, func(call int, prompt string) (int, string) {
		return 200, "no debería llamarse"
	}, searchHit)
	a.Client = nil
	rep, err := a.Answer("¿qué opinas del clima de mañana en la finca?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "modelo-local" || !strings.Contains(rep.Text, "modelo local offline") {
		t.Fatalf("rep=%+v", rep)
	}
	fieldAnswerFunc = func(_ context.Context, msg string) localmodel.FieldReply {
		return localmodel.FieldReply{Route: "sin-modelo", Degraded: true}
	}
	rep, err = a.Answer("¿qué opinas del clima de mañana en la finca?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "degraded" || !strings.Contains(rep.Text, "no tengo modelo configurado") {
		t.Fatalf("degradación cambiada: %+v", rep)
	}
}

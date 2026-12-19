package agent

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
)

func usageAgent(t *testing.T, handler http.HandlerFunc) *Agent {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	return &Agent{
		Store: store, Ledger: budget.NewLedger(t.TempDir() + "/l.jsonl"),
		Limits: budget.Default(), Router: &router.Router{Store: store},
		Client: &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "modelo-barato"},
	}
}

// Every answered turn lands in the ledger exactly once, so the
// 14-day zero-token share has a measured denominator.
func TestTurnsRecordedOnce(t *testing.T) {
	a := usageAgent(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"respuesta abierta"}}],"usage":{"prompt_tokens":300,"completion_tokens":50}}`)
	})
	if _, err := a.Answer("/hora", false); err != nil {
		t.Fatal(err)
	}
	if _, err := a.AnswerInSession("telegram:1", "hola", false); err != nil {
		t.Fatal(err)
	}
	rep, err := a.Answer("explícame la fotosíntesis en detalle", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Input != 300 || rep.Output != 50 {
		t.Fatalf("uso del proveedor mal: %+v", rep)
	}
	report, err := a.Ledger.Report14(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if report.Turns != 3 || report.ZeroTurns != 1 || report.ModelTurns != 2 ||
		report.ModelCalls != 2 || report.Total() != 700 || report.ProviderIn != 600 {
		t.Fatalf("medición mal: %+v", report)
	}
	if report.Routes["cheap"] != 2 {
		t.Fatalf("rutas mal: %v", report.Routes)
	}
}

// When the API reports no usage, the ledger records a marked
// estimate instead of a fake zero.
func TestEstimatedUsageWhenProviderSilent(t *testing.T) {
	a := usageAgent(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"respuesta sin uso reportado, con algo de texto"}}]}`)
	})
	rep, err := a.Answer("explícame la fotosíntesis en detalle", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Input <= 0 || rep.Output <= 0 {
		t.Fatalf("debió estimar uso: %+v", rep)
	}
	report, _ := a.Ledger.Report14(time.Now())
	if report.EstimatedIn != rep.Input || report.ProviderIn != 0 || report.Total() != rep.Input+rep.Output {
		t.Fatalf("estimación no marcada: %+v", report)
	}
}

// A truncated attempt was billed: its usage is recorded even
// though the turn degrades elegantly, and the turn still counts.
func TestFailedAttemptUsageRecorded(t *testing.T) {
	a := usageAgent(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"cortada"},"finish_reason":"length"}],"usage":{"prompt_tokens":900,"completion_tokens":500}}`)
	})
	rep, err := a.Answer("explícame la fotosíntesis en detalle", false)
	if err != nil || rep.Route != "degraded" {
		t.Fatalf("debió degradar con elegancia: %+v %v", rep, err)
	}
	report, _ := a.Ledger.Report14(time.Now())
	if report.ModelCalls != 1 || report.Total() != 1400 || report.Turns != 1 || report.ModelTurns != 1 {
		t.Fatalf("intento fallido no medido: %+v", report)
	}
}

// The natural ask answers deterministically with the honest
// partial-window wording, in both languages.
func TestUsageReportNaturalAsk(t *testing.T) {
	a := usageAgent(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("el informe formal no debe llamar al modelo")
	})
	if _, err := a.Answer("/hora", false); err != nil {
		t.Fatal(err)
	}
	fakeToolEchoModel(t, a, "informe_uso")
	rep, err := a.Answer("informe de ahorro de 14 días", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "Medición de ahorro") ||
		!strings.Contains(rep.Text, "Ventana parcial") || !strings.Contains(rep.Text, "1 de 14 días") {
		t.Fatalf("informe ES mal: %s", rep.Text)
	}
	rep, err = a.Answer("14-day savings report", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Savings measurement") || !strings.Contains(rep.Text, "Partial window") {
		t.Fatalf("informe EN mal: %s", rep.Text)
	}
	// The report ask itself is a zero-token turn too.
	report, _ := a.Ledger.Report14(time.Now())
	if report.Turns != 3 || report.ZeroTurns != 1 || report.ModelTurns != 2 {
		t.Fatalf("turnos del informe mal: %+v", report)
	}
	// Avoidance with no model turns: declared not estimable.
	if !strings.Contains(rep.Text, "Estimated avoidance") {
		t.Fatalf("debió estimar con turnos modelo: %s", rep.Text)
	}
}

// Spanish totals group thousands with dots (1.234.567), English
// with commas; delegated turns are declared, never hidden inside
// the 0-token share.
func TestUsageReportSpanishTotalsAndDelegated(t *testing.T) {
	rep := budget.Report{
		Days: 14, From: "2026-12-02", To: "2026-12-15", Timezone: "America/Bogota",
		Turns: 1234, ZeroTurns: 1000, ModelTurns: 200, DelegatedTurns: 34,
		ModelCalls: 210, Input: 1000000, Output: 234567,
		DaysWithTurns: 14, Complete: true, ZeroShare: 1000.0 / 1234,
		AvoidedKnown: true, AvoidedEstimate: 2000000, BaselinePerTurn: 2000,
		BaselineSource: "observed",
		Rows:           []budget.DayUsage{{Date: "2026-12-15", Turns: 100, ZeroTurns: 80, ModelTurns: 20, ModelCalls: 21, Input: 100000, Output: 23456}},
	}
	es := FormatUsageReport(rep, "es")
	for _, want := range []string{"1.234.567 tokens", "1.000.000 entrada", "234.567 salida", "Turnos delegados: 34", "~2.000.000 tokens", "123.456"} {
		if !strings.Contains(es, want) {
			t.Errorf("informe ES: falta %q en:\n%s", want, es)
		}
	}
	en := FormatUsageReport(rep, "en")
	for _, want := range []string{"1,234,567 tokens", "Delegated turns: 34", "~2,000,000 tokens"} {
		if !strings.Contains(en, want) {
			t.Errorf("informe EN: falta %q en:\n%s", want, en)
		}
	}
}

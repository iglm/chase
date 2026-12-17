package model

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClassifyDifficultyTiers(t *testing.T) {
	simple := ClassifyDifficulty(DifficultySignals{Text: "hola, ¿qué hora es?", BudgetRemaining: -1})
	if simple.Tier != TierMicro || simple.Strong || simple.ReasoningEffort != "low" {
		t.Fatalf("chat simple no debe activar fuerte: %+v", simple)
	}
	medio := ClassifyDifficulty(DifficultySignals{Text: strings.Repeat("analiza la tabla de costos del lote ", 40), Steps: 3, BudgetRemaining: -1})
	if medio.Tier != TierEstandar || medio.ReasoningEffort != "medium" {
		t.Fatalf("tarea media mal clasificada: %+v", medio)
	}
	duro := ClassifyDifficulty(DifficultySignals{Text: "audita el código, encuentra la causa raíz del bug de concurrencia y optimiza el algoritmo", Steps: 6, VerifyFailed: true, BudgetRemaining: -1})
	if duro.Tier != TierFuerte || !duro.Strong || duro.ReasoningEffort != "high" {
		t.Fatalf("tarea dura mal clasificada: %+v", duro)
	}
	finanzas := ClassifyDifficulty(DifficultySignals{Text: "calcula la TIR y el VPN de la inversión con flujo de caja", Steps: 4, BudgetRemaining: -1})
	if finanzas.Tier == TierMicro {
		t.Fatalf("finanzas con pasos no es micro: %+v", finanzas)
	}
}

func TestClassifyDifficultyPresupuestoDuro(t *testing.T) {
	duro := DifficultySignals{Text: "audita el código y optimiza", Steps: 8, VerifyFailed: true, EstimatedCost: 4000}
	duro.BudgetRemaining = 1500
	dec := ClassifyDifficulty(duro)
	if !dec.Downgraded || dec.Tier == TierFuerte || !dec.Allowed {
		t.Fatalf("debió degradar por presupuesto: %+v", dec)
	}
	duro.BudgetRemaining = 100
	dec = ClassifyDifficulty(duro)
	if dec.Allowed {
		t.Fatalf("sin presupuesto suficiente no se llama: %+v", dec)
	}
	duro.BudgetRemaining = 0
	if ClassifyDifficulty(duro).Allowed {
		t.Fatal("presupuesto en cero debe frenar")
	}
}

func TestAskMessagesTierEffortYFreno(t *testing.T) {
	var gotEffort, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotEffort, gotModel = req.ReasoningEffort, req.Model
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "barato", Strong: "fuerte", Sleep: func(time.Duration) {}}
	_, _, _, dec, err := c.AskMessagesTier("", "audita el código, causa raíz del bug", DifficultySignals{Steps: 8, VerifyFailed: true, BudgetRemaining: -1}, 200)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Tier != TierFuerte || gotEffort != "high" || gotModel != "fuerte" {
		t.Fatalf("tier fuerte mal cableado: dec=%+v effort=%s model=%s", dec, gotEffort, gotModel)
	}
	// Sin presupuesto: no toca la red.
	gotModel = ""
	_, _, _, dec, err = c.AskMessagesTier("", "hola", DifficultySignals{BudgetRemaining: 0}, 100)
	if err == nil || dec.Allowed || gotModel != "" {
		t.Fatalf("freno de presupuesto mal: dec=%+v err=%v model=%s", dec, err, gotModel)
	}
}

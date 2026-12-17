package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
)

// Escalación cableada: chat simple nunca usa el modelo fuerte; un
// pedido duro con fallo previo del verificador sí escala.
func TestEscalationSimpleNeverStrong(t *testing.T) {
	var models []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		models = append(models, req.Model)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Respuesta breve y clara."}}],"usage":{"prompt_tokens":50,"completion_tokens":10}}`)
	}))
	defer srv.Close()
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	a := &Agent{
		Store: store, Ledger: budget.NewLedger(dir + "/l.jsonl"),
		Limits: budget.Default(), Router: &router.Router{Store: store},
		Client: &model.Client{BaseURL: srv.URL, APIKey: "test",
			Cheap: "modelo-barato", Strong: "modelo-fuerte"},
	}

	rep, err := a.Answer("¿qué opinas de la poesía de León de Greiff?", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "cheap" || len(models) == 0 || models[0] != "modelo-barato" {
		t.Fatalf("simple escaló: route=%s models=%v", rep.Route, models)
	}
	for _, m := range models {
		if m == "modelo-fuerte" {
			t.Fatalf("chat simple usó fuerte: %v", models)
		}
	}

	models = nil
	a.lastVerifyFailed = true
	rep, err = a.Answer("explica la causa raíz del bug de concurrencia en este código", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "strong" || len(models) == 0 || !strings.Contains(models[0], "fuerte") {
		t.Fatalf("duro+verificación no escaló: route=%s models=%v", rep.Route, models)
	}
	if a.lastVerifyFailed {
		t.Fatal("la señal de verificación debió consumirse")
	}
}

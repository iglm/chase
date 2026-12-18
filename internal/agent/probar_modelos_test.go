package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/model"
)

func TestProbarModelosEjecutaNoLista(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
				{"id": "bueno-flash"}, {"id": "malo-500"}, {"id": "embed-x"},
			}})
			return
		}
		var req struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Model == "malo-500" {
			w.WriteHeader(500)
			_, _ = w.Write([]byte(`{"error":"boom"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": "OK-CHASE"}, "finish_reason": "stop"}},
			"usage":   map[string]any{"prompt_tokens": 10, "completion_tokens": 2},
		})
	}))
	defer srv.Close()
	a := &Agent{Client: &model.Client{BaseURL: srv.URL + "/v1", APIKey: "k", Cheap: "bueno-flash"}}
	rep, ok := a.probarModelosAnswer("prueba cada modelo y dime cuáles son compatibles")
	if !ok {
		t.Fatal("no entró la ruta")
	}
	for _, want := range []string{"Prueba real de modelos terminada", "Compatibles: 1", "bueno-flash", "No compatibles: 1", "malo-500"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en:\n%s", want, rep.Text)
		}
	}
	if strings.Contains(rep.Text, "embed-x") {
		t.Fatal("embeddings no se prueban como chat")
	}
}

func TestFilitaPlazoFinalYSigue(t *testing.T) {
	t.Setenv("CHASE_FILITA_TIMEOUT_SECONDS", "1")
	var got []string
	done := make(chan struct{}, 1)
	a := &Agent{}
	f := NewFilita(a, "", func(chat string, rep Reply) {
		got = append(got, rep.Text)
		if strings.Contains(rep.Text, "segunda lista") {
			done <- struct{}{}
		}
	})
	f.runText = func(cl *Agent, session, msg string, strong bool) (Reply, error) {
		if strings.Contains(msg, "eterna") {
			time.Sleep(10 * time.Second)
			return Reply{Text: "tarde"}, nil
		}
		return Reply{Text: "segunda lista"}, nil
	}
	f.Submit("c1", "s1", "mision eterna que no termina", false)
	f.Submit("c1", "s1", "segunda peticion", false)
	f.Submit("c1", "s1", "segunda peticion", false) // duplicado: no encola
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("la filita no siguió tras el plazo; mensajes=%v", got)
	}
	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, "venció su plazo") || !strings.Contains(joined, "puesto 1") {
		t.Fatalf("sin final declarado o sin puesto:\n%s", joined)
	}
}

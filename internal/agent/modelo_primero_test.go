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
	"github.com/iglm/chase/internal/schedule"
)

// Batería modelo-primero: el modelo recibe primero y decide según
// su criterio; lo local ejecuta como herramienta invocada.
func TestModeloPrimeroBateria(t *testing.T) {
	calls := 0
	var systems []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
			Tools    []any                            `json:"tools"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		all := ""
		for _, m := range req.Messages {
			all += m.Content + "\n"
			if m.Role == "system" {
				systems = append(systems, m.Content)
			}
		}
		content := "Respuesta del modelo según su criterio."
		switch {
		case strings.Contains(all, "observación de herramienta"):
			content = "Síntesis final con la evidencia de la herramienta."
		case strings.Contains(strings.ToLower(all), "freebsd"):
			content = "FreeBSD sirve para servidores y sistemas embebidos: es un sistema operativo completo, estable y seguro."
		case strings.Contains(strings.ToLower(all), "cronjobs"):
			content = `{"herramienta":"capacidad_agenda","args":{"consulta":"puedes hacer cronjobs"}}`
		case strings.Contains(strings.ToLower(all), "celular está lento"):
			content = `{"herramienta":"diagnostico_equipo","args":{"consulta":"diagnostica mi celular"}}`
		case strings.Contains(strings.ToLower(all), "precio del café hoy"):
			content = `{"herramienta":"buscar_web","args":{"consulta":"precio del café hoy Colombia"}}`
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":120,"completion_tokens":30}}`, content)
	}))
	defer srv.Close()
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	a := &Agent{Store: store, Ledger: budget.NewLedger(dir + "/l.jsonl"),
		Limits: budget.Default(), Router: &router.Router{Store: store},
		Client:   &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "modelo-falso"},
		Schedule: &schedule.Store{Path: dir + "/s.json", LogPath: dir + "/s.log"}}

	// Frase exacta de Lucas: grosería incidental no secuestra.
	rep, err := a.Answer("para que putas sirve entonces freebsd", false)
	if err != nil || !strings.Contains(rep.Text, "FreeBSD sirve") ||
		strings.Contains(strings.ToLower(rep.Text), "escort") {
		t.Fatalf("freebsd: %+v %v", rep, err)
	}
	if calls == 0 {
		t.Fatal("el modelo debió recibir primero el turno")
	}
	// Capacidad: el modelo invoca la herramienta local.
	rep, err = a.Answer("consulta pueedes hacer cronjobs", false)
	if err != nil || rep.Text == "" {
		t.Fatalf("cronjobs: %+v %v", rep, err)
	}
	// Fast-path exacto: cero llamadas al modelo.
	before := calls
	rep, err = a.Answer("2+2", false)
	if err != nil || calls != before || !strings.Contains(rep.Text, "4") {
		t.Fatalf("fastpath aritmética: %+v calls %d->%d %v", rep, before, calls, err)
	}
	if !fastPathExacto("10.5281/zenodo.123456") || fastPathExacto("eso no, mejor lo de ayer") ||
		fastPathExacto("hola, ¿qué opinas de borrar X?") {
		t.Fatal("lista blanca cerrada mal aplicada")
	}
	// Catálogo viaja al modelo con máximo 12 candidatas.
	joined := strings.Join(systems, "\n")
	if !strings.Contains(joined, "descubrir_herramientas") {
		t.Fatal("catálogo de herramientas no viajó al modelo")
	}
	t.Logf("llamadas modelo=%d tokens entrada aprox=%d", calls, calls*120)
}

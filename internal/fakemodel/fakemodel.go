// Package fakemodel es un modelo OpenAI-compatible falso para
// pruebas de canales: decide herramientas como lo haría el modelo
// y sintetiza la observación cercada, sin red externa.
package fakemodel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/model"
)

func Attach(t *testing.T, a *agent.Agent) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		all := ""
		last := ""
		for _, m := range req.Messages {
			all += "\n" + m.Content
			if m.Role == "user" {
				last = m.Content
			}
		}
		current := last
		if i := strings.LastIndex(current, "Mensaje actual del dueño: "); i >= 0 {
			current = strings.TrimSpace(current[i+len("Mensaje actual del dueño: "):])
			if j := strings.Index(current, "\n"); j >= 0 {
				current = strings.TrimSpace(current[:j])
			}
		}
		low := strings.ToLower(current)
		answer := ""
		if strings.Contains(last, "Con esa observación:") { // observación nueva, no la del hilo
			obs := last
			if i := strings.LastIndex(obs, "observación de herramienta"); i >= 0 {
				obs = obs[i:]
			}
			// Sintetiza: conserva la evidencia útil sin el cerco.
			obs = strings.ReplaceAll(obs, "Con esa observación: pide otra herramienta SOLO con JSON si aún falta evidencia, o responde final citando la evidencia. No inventes resultados.", "")
			if len([]rune(obs)) > 1200 {
				obs = string([]rune(obs)[:1200])
			}
			answer = obs
			if strings.Contains(strings.ToLower(all), "comida favorita") && !strings.Contains(answer, "No sé") {
				answer = "No sé: no lo tengo en tu memoria. " + answer
			}
		} else {
			switch {
			case strings.Contains(low, "prompt largo") || strings.Contains(low, "resume esto"):
				answer = "Prompt largo recibido completo y resumido por el modelo falso."
			case strings.Contains(low, "qué hora es") || strings.Contains(low, "que hora es"):
				answer = "Son las 10:00 a. m., hora de este equipo."
			case strings.Contains(low, "de qué hablamos") || strings.Contains(low, "de que hablamos"):
				if strings.Contains(strings.ToLower(all), "cargas") {
					answer = "Hablamos de convertir 2 cargas a kilos: 250 kilos."
				} else {
					answer = "En esta sesión todavía no hablamos de nada."
				}
			case strings.Contains(low, "hola"):
				answer = "¡Hola! Soy Chase, tu agente liviano."
			case strings.Contains(low, "comida favorita"):
				answer = `{"herramienta":"memoria_chase","args":{"consulta":"cuál es mi comida favorita según tu memoria"}}`
			case strings.Contains(low, "qué puedes hacer") || strings.Contains(low, "que puedes hacer"):
				answer = `{"herramienta":"estado_chase","args":{"consulta":"qué puedes hacer a 0 tokens"}}`
			case strings.Contains(low, "cargas") || strings.Contains(low, "15 más 5") || strings.Contains(low, "arrobas") || strings.Contains(low, "14 * 180000"):
				answer = fmt.Sprintf(`{"herramienta":"herramientas_locales","args":{"consulta":%q}}`, current)
			default:
				answer = "Respuesta del modelo falso a tu mensaje actual."
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": answer}}},
			"usage":   map[string]int{"prompt_tokens": 120, "completion_tokens": 30},
		})
	}))
	t.Cleanup(srv.Close)
	a.Client = &model.Client{Provider: "openrouter", BaseURL: srv.URL, APIKey: "clave", Cheap: "deepseek-v4.1-flash", Strong: "deepseek-v4.1-flash"}
}

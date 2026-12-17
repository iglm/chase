package desktop

// Paridad de canales (frente 3): la batería compartida de
// internal/canal contra la API OpenAI-compatible, tal como la
// consumiría otra plataforma (Bearer + sesión por user).

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/iglm/chase/internal/canal"
)

func TestParidadAPI(t *testing.T) {
	s := newTestServer(t)
	s.AgentAPIToken = "token-paridad"
	enviar := func(sesion, mensaje string) (string, error) {
		body, _ := json.Marshal(map[string]any{
			"model": "chase", "user": sesion,
			"messages": []map[string]string{{"role": "user", "content": mensaje}},
		})
		rec := oaCall(t, s, "POST", "/v1/chat/completions", string(body),
			"token-paridad", "203.0.113.9:40000")
		if rec.Code != 200 {
			return "", fmt.Errorf("HTTP %d: %s", rec.Code, rec.Body.String())
		}
		var resp struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			return "", err
		}
		if len(resp.Choices) != 1 {
			return "", fmt.Errorf("choices = %d", len(resp.Choices))
		}
		return resp.Choices[0].Message.Content, nil
	}
	if fallos := canal.Ejecutar("api", enviar); len(fallos) > 0 {
		t.Fatalf("paridad API: %v", fallos)
	}
}

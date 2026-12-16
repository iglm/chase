package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Chase adds no content filters of its own: when the chosen
// provider/model filters or refuses by its own policy, the chain
// tries the next model, and if none answers the error declares
// plainly that it was the provider's decision — never disguised
// as a technical cut or as a Chase filter.
func TestProviderFilterDeclaredAndFallsToNextModel(t *testing.T) {
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"respuesta del respaldo"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`)
	}))
	defer good.Close()

	bads := map[string]http.HandlerFunc{
		"finish_reason content_filter": func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"x"},"finish_reason":"content_filter"}],"usage":{"prompt_tokens":9,"completion_tokens":1}}`)
		},
		"http 400 content policy": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"code":"content_policy_violation","message":"blocked by content policy"}}`)
		},
	}
	for name, handler := range bads {
		bad := httptest.NewServer(handler)
		c := &Client{BaseURL: bad.URL, APIKey: "k1", Cheap: "modelo-a",
			Fallbacks: []Endpoint{{BaseURL: good.URL, Model: "modelo-b", APIKey: "k2"}},
			Sleep:     func(time.Duration) {}}
		ans, _, _, err := c.AskMessages("sistema", "pregunta", false, 100)
		if err != nil || ans != "respuesta del respaldo" {
			t.Fatalf("%s: no cayó al respaldo: ans=%q err=%v", name, ans, err)
		}
		// No fallback left: the refusal is declared as the
		// provider's, in plain words.
		c2 := &Client{BaseURL: bad.URL, APIKey: "k1", Cheap: "modelo-a",
			Sleep: func(time.Duration) {}}
		ans, _, _, err = c2.AskMessages("sistema", "pregunta", false, 100)
		if err == nil || ans != "" ||
			!strings.Contains(err.Error(), "proveedor/modelo elegido") ||
			!strings.Contains(err.Error(), "no es un filtro de Chase") {
			t.Fatalf("%s: rechazo del proveedor no declarado: ans=%q err=%v", name, ans, err)
		}
		bad.Close()
	}
}

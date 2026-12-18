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

func TestFallback503UsaCatalogoVivo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			fmt.Fprint(w, `{"data":[{"id":"glm-5.3-flash","pricing":{"price_usd_per_mtok":0.025}},{"id":"deepseek-v4-flash-0731","pricing":{"price_usd_per_mtok":0.02}},{"id":"modelo-caro","pricing":{"price_usd_per_mtok":9}},{"id":"text-embedding-x","pricing":{"price_usd_per_mtok":0.001}}]}`)
			return
		}
		var req struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "deepseek-v4-flash-0731" {
			w.WriteHeader(503)
			fmt.Fprint(w, `{"error":{"message":"temporarily unavailable Reference code: UP-secreto"}}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"respuesta respaldo catalogo"},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":2}}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "glm-5.3-flash",
		Fallbacks: []Endpoint{{BaseURL: srv.URL, Model: "modelo-caro", APIKey: "k"}},
		Sleep:     func(time.Duration) {}}
	ans, _, _, err := c.Ask("¿SpO2 97% normal?", false, 100)
	if err != nil || ans != "respuesta respaldo catalogo" {
		t.Fatalf("ans=%q err=%v last=%s", ans, err, c.LastUsed)
	}
	if !strings.Contains(c.LastFallback, "HTTP 503") || strings.Contains(c.LastFallback, "UP-secreto") || !strings.Contains(c.LastFallback, "sin perder tu mensaje") {
		t.Fatalf("aviso=%q", c.LastFallback)
	}
}

func TestFallbackCatalogoVacioDeclaraSinPerder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			fmt.Fprint(w, `{"data":[]}`)
			return
		}
		w.WriteHeader(503)
		fmt.Fprint(w, "down")
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "glm-5.3-flash", Sleep: func(time.Duration) {}}
	if _, _, _, err := c.Ask("hola", false, 10); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("err=%v", err)
	}
}

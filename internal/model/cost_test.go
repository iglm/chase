package model

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type captureTransport struct{ body []byte }

func (t *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	t.body, _ = io.ReadAll(r.Body)
	resp := `{"choices":[{"message":{"content":"hola"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":3,"cost":0.00123}}`
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(resp)), Header: make(http.Header)}, nil
}

func TestOpenRouterAutoSortsByPriceAndReportsCost(t *testing.T) {
	tr := &captureTransport{}
	c := &Client{BaseURL: "https://openrouter.ai/api/v1", APIKey: "k", Cheap: "openrouter/auto",
		HTTP: &http.Client{Transport: tr}}
	ans, in, out, err := c.Ask("hola", false, 100)
	if err != nil || ans != "hola" || in != 10 || out != 3 {
		t.Fatalf("ask: %q %d %d %v", ans, in, out, err)
	}
	if !strings.Contains(string(tr.body), `"sort":"price"`) || !strings.Contains(string(tr.body), `"include":true`) {
		t.Fatalf("auto request must sort by price and ask usage cost: %s", tr.body)
	}
	if c.LastCostUSD != 0.00123 || c.LastAttempts != 1 {
		t.Fatalf("cost/attempts not captured: %v %d", c.LastCostUSD, c.LastAttempts)
	}
	// Non-OpenRouter hosts never receive OpenRouter prefs.
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"hola"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	defer srv.Close()
	c2 := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "openrouter/auto"}
	if _, _, _, err := c2.Ask("hola", false, 100); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gotBody), `"provider"`) || strings.Contains(string(gotBody), `"usage"`) {
		t.Fatalf("OpenRouter prefs leaked to other host: %s", gotBody)
	}
}

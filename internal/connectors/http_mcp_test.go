package connectors

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPMCPClientAllowlistAndCall(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcMsg
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
		case "tools/list":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{
				"tools": []map[string]string{{"name": "echo"}, {"name": "blocked"}},
			}})
		case "tools/call":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{
				"content": []map[string]string{{"type": "text", "text": "ok-http"}},
			}})
		}
	}))
	defer srv.Close()

	c := NewHTTPMCPClient("test-http", srv.URL, "", []string{"echo"})
	tools, err := c.ListTools(context.Background())
	if err != nil || len(tools) != 2 {
		t.Fatalf("ListTools: %v %v", tools, err)
	}
	if _, err := c.CallTool(context.Background(), "blocked", nil); err == nil {
		t.Fatal("blocked tool must be rejected")
	}
	out, err := c.CallTool(context.Background(), "echo", map[string]any{"x": 1})
	if err != nil || out != "ok-http" {
		t.Fatalf("CallTool echo: %q %v", out, err)
	}
}

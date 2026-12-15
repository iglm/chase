package gembridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeMCP is a tiny MCP streamable-HTTP server: JSON for initialize,
// SSE for tools/call, to prove both parsers.
func fakeMCP(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     *int   `json:"id"`
			Method string `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "sess-1")
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"protocolVersion":"2024-11-05"}}`, *req.ID)
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "tools/list":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":{"tools":[{"name":"workflow_queue_list"},{"name":"workflow_mission_delete"}]}}`, *req.ID)
		case "tools/call":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"cola: 3 misiones\"}]}}\n\n", *req.ID)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
}

func TestListAndCallReadOnly(t *testing.T) {
	srv := fakeMCP(t)
	defer srv.Close()
	c := New(Config{URL: srv.URL, Timeout: 2 * time.Second})
	tools, err := c.ListTools(context.Background())
	if err != nil || len(tools) != 2 {
		t.Fatalf("ListTools = %v, %v", tools, err)
	}
	out, err := c.CallTool(context.Background(), "workflow_queue_list", nil)
	if err != nil || !strings.Contains(out, "3 misiones") {
		t.Fatalf("CallTool = %q, %v", out, err)
	}
}

func TestWriteToolsDeniedByDefault(t *testing.T) {
	c := New(Config{URL: "http://127.0.0.1:1/mcp"})
	for _, name := range []string{"workflow_mission_delete", "files_write", "shell_exec", "mystery_tool"} {
		if _, err := c.CallTool(context.Background(), name, nil); !errors.Is(err, ErrToolNotAllowed) {
			t.Fatalf("%s must be denied, got %v", name, err)
		}
	}
	// Explicit allowlist is the owner's decision and wins.
	c2 := New(Config{URL: "http://x", AllowedTools: []string{"custom_thing"}})
	if !c2.AllowedTool("custom_thing") || c2.AllowedTool("workflow_queue_list") {
		t.Fatal("explicit allowlist must be exact")
	}
}

func TestDisabledAndCooldownFailSoft(t *testing.T) {
	off := New(Config{})
	if off.Enabled() {
		t.Fatal("no URL must mean disabled")
	}
	if _, err := off.ListTools(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("disabled must be ErrUnavailable, got %v", err)
	}
	// Dead server: first call errors, second is short-circuited.
	dead := New(Config{URL: "http://127.0.0.1:1/mcp", Timeout: 300 * time.Millisecond, Cooldown: time.Minute})
	if _, err := dead.ListTools(context.Background()); err == nil {
		t.Fatal("dead server must error")
	}
	start := time.Now()
	if _, err := dead.ListTools(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("cooldown must be ErrUnavailable, got %v", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatal("cooldown call must not dial again")
	}
}

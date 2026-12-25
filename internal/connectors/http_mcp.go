package connectors

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/gembridge"
)

// httpMCPClient speaks MCP JSON-RPC 2.0 over Streamable HTTP POST with
// explicit timeout, bounded response size, allowlist enforcement, and
// durable efectos logging.
type httpMCPClient struct {
	id     string
	url    string
	token  string
	tools  []string
	client *http.Client
}

// NewHTTPMCPClient creates a governed Streamable HTTP MCP client.
func NewHTTPMCPClient(id, endpoint, token string, allowedTools []string) *httpMCPClient {
	return &httpMCPClient{
		id:     id,
		url:    strings.TrimSpace(endpoint),
		token:  strings.TrimSpace(token),
		tools:  allowedTools,
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *httpMCPClient) AllowedTool(name string) bool {
	return gembridge.New(gembridge.Config{AllowedTools: c.tools}).AllowedTool(name)
}

func (c *httpMCPClient) call(ctx context.Context, id int, method string, params any) (json.RawMessage, error) {
	if !strings.HasPrefix(strings.ToLower(c.url), "https://") &&
		!strings.HasPrefix(strings.ToLower(c.url), "http://127.0.0.1") &&
		!strings.HasPrefix(strings.ToLower(c.url), "http://localhost") {
		return nil, fmt.Errorf("mcp http: URL insegura %q (usa https:// o loopback)", c.url)
	}
	payload, err := json.Marshal(rpcMsg{JSONRPC: "2.0", ID: &id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("mcp http %s: HTTP %d", method, resp.StatusCode)
	}
	var m rpcMsg
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("mcp http %s: respuesta JSON inválida", method)
	}
	if m.Error != nil {
		return nil, fmt.Errorf("mcp http %s: %s", method, m.Error.Message)
	}
	return m.Result, nil
}

func (c *httpMCPClient) ListTools(ctx context.Context) ([]string, error) {
	_, err := c.call(ctx, 1, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "chase", "version": buildinfo.Version},
	})
	if err != nil {
		return nil, err
	}
	raw, err := c.call(ctx, 2, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return nil, fmt.Errorf("mcp http: tools/list inválido")
	}
	names := make([]string, 0, len(out.Tools))
	for _, t := range out.Tools {
		names = append(names, t.Name)
		if len(names) >= 100 {
			break
		}
	}
	return names, nil
}

func (c *httpMCPClient) CallTool(ctx context.Context, name string, args map[string]any) (string, error) {
	if !c.AllowedTool(name) {
		return "", fmt.Errorf("herramienta MCP no permitida sin tu sí: %s", name)
	}
	if args == nil {
		args = map[string]any{}
	}
	argsJSON, _ := json.Marshal(args)
	return efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID:               efectos.NuevoID("mcp-http"),
		Herramienta:      "mcp." + name,
		Destino:          c.id,
		Resumen:          "herramienta MCP http " + name,
		ArgsHash:         efectos.HashArgs(string(argsJSON)),
		ManualConfirmado: true,
	}, func(ctx context.Context, _ string) (string, error) {
		raw, err := c.call(ctx, 3, "tools/call", map[string]any{"name": name, "arguments": args})
		if err != nil {
			return "", err
		}
		var out struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		text := ""
		if json.Unmarshal(raw, &out) == nil {
			var parts []string
			for _, p := range out.Content {
				if p.Text != "" {
					parts = append(parts, p.Text)
				}
			}
			text = strings.Join(parts, "\n")
			if out.IsError {
				return "", fmt.Errorf("mcp http %s: %s", name, text)
			}
		}
		if strings.TrimSpace(text) == "" {
			text = string(raw)
		}
		if r := []rune(text); len(r) > 6000 {
			text = string(r[:6000]) + "\n…[truncado por Chase]"
		}
		return text, nil
	})
}

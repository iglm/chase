package connectors

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/gembridge"
)

// stdioClient speaks MCP over a child process's stdin/stdout:
// one process per operation, fixed argv, no shell, env only from
// the entry's EnvFrom allowlist plus PATH/HOME basics.
type stdioClient struct {
	entry Entry
	tools []string
}

func (c *stdioClient) AllowedTool(name string) bool {
	return gembridge.New(gembridge.Config{AllowedTools: c.tools}).AllowedTool(name)
}

type rpcMsg struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  any             `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *stdioClient) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	if strings.ContainsAny(c.entry.Command, "|&;<>`$") {
		return nil, fmt.Errorf("comando MCP stdio inválido (sin shell)")
	}
	path, err := exec.LookPath(c.entry.Command)
	if err != nil {
		return nil, fmt.Errorf("%s no está instalado en este equipo", c.entry.Command)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, c.entry.Args...)
	env := []string{}
	for _, k := range append([]string{"PATH", "HOME", "TMPDIR", "SystemRoot", "USERPROFILE"}, c.entry.EnvFrom...) {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	cmd.Env = env
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() { _ = stdin.Close(); _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	enc := json.NewEncoder(stdin)
	dec := bufio.NewScanner(stdout)
	dec.Buffer(make([]byte, 64*1024), 4*1024*1024)
	send := func(id *int, method string, params any) error {
		return enc.Encode(rpcMsg{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	}
	readID := func(want int) (json.RawMessage, error) {
		for dec.Scan() {
			var m rpcMsg
			if json.Unmarshal(dec.Bytes(), &m) != nil || m.ID == nil || *m.ID != want {
				continue
			}
			if m.Error != nil {
				return nil, fmt.Errorf("mcp %s: %s", method, m.Error.Message)
			}
			return m.Result, nil
		}
		if err := dec.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("mcp stdio %s: sin respuesta", c.entry.ID)
	}
	one, two := 1, 2
	if err := send(&one, "initialize", map[string]any{
		"protocolVersion": "2024-11-05", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "chase", "version": buildinfo.Version},
	}); err != nil {
		return nil, err
	}
	if _, err := readID(one); err != nil {
		return nil, err
	}
	_ = send(nil, "notifications/initialized", map[string]any{})
	if err := send(&two, method, params); err != nil {
		return nil, err
	}
	return readID(two)
}

func (c *stdioClient) ListTools(ctx context.Context) ([]string, error) {
	raw, err := c.call(ctx, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return nil, fmt.Errorf("mcp stdio: tools/list inválido")
	}
	names := []string{}
	for _, t := range out.Tools {
		names = append(names, t.Name)
		if len(names) >= 100 {
			break
		}
	}
	return names, nil
}

func (c *stdioClient) CallTool(ctx context.Context, name string, args map[string]any) (string, error) {
	if !c.AllowedTool(name) {
		return "", fmt.Errorf("herramienta MCP no permitida sin tu sí: %s", name)
	}
	if args == nil {
		args = map[string]any{}
	}
	// Frente B: por el registro durable de efectos; lo incierto
	// va a cuarentena, nunca reintento ciego.
	argsJSON, _ := json.Marshal(args)
	return efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID: efectos.NuevoID("mcp-stdio"), Herramienta: "mcp." + name,
		Destino: c.entry.ID, Resumen: "herramienta MCP stdio " + name,
		ArgsHash:         efectos.HashArgs(string(argsJSON)),
		ManualConfirmado: true, // allowlist/confirmación del dueño
	}, func(ctx context.Context, _ string) (string, error) {
		return c.callToolRaw(ctx, name, args)
	})
}

func (c *stdioClient) callToolRaw(ctx context.Context, name string, args map[string]any) (string, error) {
	raw, err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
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
			return "", fmt.Errorf("mcp %s: %s", name, text)
		}
	}
	if strings.TrimSpace(text) == "" {
		text = string(raw)
	}
	if r := []rune(text); len(r) > 6000 {
		text = string(r[:6000]) + "\n…[truncado por Chase]"
	}
	return text, nil
}

// Package gembridge is Chase's OPTIONAL bridge to a GemBridge MCP
// server on the owner's machine: powerful hands when available, never
// a dependency. Without CHASE_GEMBRIDGE_URL the client is disabled
// and Chase answers locally (deterministic router + cerebro memory +
// budgeted model). If the server is down, slow or rejects a call, the
// caller falls back to that same local path and a short circuit
// breaker stops Chase from hammering a dead server on every message.
//
// Only read-only tools are callable by default. Write/execute tools
// require an explicit CHASE_GEMBRIDGE_TOOLS allowlist entry, and even
// then approval policy lives with the owner, not with the model.
package gembridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrUnavailable means the bridge is disabled or in cooldown. Callers
// must treat it as "answer locally", never as a fatal error.
var ErrUnavailable = errors.New("gembridge unavailable")

// ErrToolNotAllowed means the tool is outside the read-only allowlist.
var ErrToolNotAllowed = errors.New("gembridge tool not allowed")

// Config is read from the environment only. The token never lives in
// files, the repo or chat.
type Config struct {
	URL            string // CHASE_GEMBRIDGE_URL; empty = disabled
	Token          string // CHASE_GEMBRIDGE_TOKEN (optional bearer)
	Timeout        time.Duration
	Cooldown       time.Duration
	AllowedTools   []string // CHASE_GEMBRIDGE_TOOLS, comma-separated
	MaxResultBytes int
}

// FromEnv builds the config. No URL = disabled by design: Chase must
// work fully offline/local unless the owner opts in.
func FromEnv() Config {
	cfg := Config{
		URL:            strings.TrimSpace(os.Getenv("CHASE_GEMBRIDGE_URL")),
		Token:          os.Getenv("CHASE_GEMBRIDGE_TOKEN"),
		Timeout:        5 * time.Second,
		Cooldown:       30 * time.Second,
		MaxResultBytes: 6000,
	}
	if ms, err := strconv.Atoi(os.Getenv("CHASE_GEMBRIDGE_TIMEOUT_MS")); err == nil && ms > 0 {
		cfg.Timeout = time.Duration(ms) * time.Millisecond
	}
	for _, t := range strings.Split(os.Getenv("CHASE_GEMBRIDGE_TOOLS"), ",") {
		if t = strings.TrimSpace(t); t != "" {
			cfg.AllowedTools = append(cfg.AllowedTools, t)
		}
	}
	return cfg
}

// Client is a minimal MCP streamable-HTTP client (JSON-RPC 2.0),
// standard library only. It understands plain JSON and SSE replies.
type Client struct {
	cfg  Config
	HTTP *http.Client
	Now  func() time.Time

	mu          sync.Mutex
	sessionID   string
	initialized bool
	failUntil   time.Time
	nextID      int
}

// New returns a client; it never dials at construction time.
func New(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.Cooldown <= 0 {
		cfg.Cooldown = 30 * time.Second
	}
	if cfg.MaxResultBytes <= 0 {
		cfg.MaxResultBytes = 6000
	}
	return &Client{cfg: cfg, HTTP: httpx.Client(cfg.Timeout), Now: time.Now}
}

// FromEnvClient is the wiring used by the agent core.
func FromEnvClient() *Client { return New(FromEnv()) }

// Enabled reports whether the owner configured a bridge at all.
func (c *Client) Enabled() bool { return c != nil && c.cfg.URL != "" }

// Read-only classification by EXACT verb tokens (C4). The old
// substring heuristic let "check_and_pay", "status_pagar" and
// "listar_y_borrar" through as read-only: a read substring present,
// no English write substring. Now the name is split into tokens
// (snake_case, kebab-case, camelCase) and a tool is read-only only
// when some token is exactly a read verb and no token is exactly a
// write verb (English or Spanish). Anything else needs the owner's
// explicit allowlist or confirmation downstream.
var writeVerbs = map[string]bool{
	"create": true, "update": true, "delete": true, "remove": true,
	"write": true, "execute": true, "exec": true, "run": true,
	"send": true, "claim": true, "complete": true, "approve": true,
	"deploy": true, "restart": true, "kill": true, "upload": true,
	"move": true, "rename": true, "edit": true, "set": true,
	"add": true, "close": true, "pay": true, "transfer": true,
	"publish": true, "post": true, "put": true, "patch": true,
	"insert": true, "drop": true, "truncate": true, "grant": true,
	"revoke": true, "invite": true, "ban": true, "kick": true,
	"archive": true, "restore": true, "import": true, "export": true,
	"merge": true, "push": true, "commit": true, "apply": true,
	"start": true, "stop": true, "cancel": true, "reject": true,
	"borrar": true, "eliminar": true, "pagar": true,
	"transferir": true, "publicar": true, "enviar": true,
	"crear": true, "actualizar": true, "escribir": true,
	"ejecutar": true, "mover": true, "renombrar": true,
	"cerrar": true, "aprobar": true, "subir": true,
}

var readVerbs = map[string]bool{
	"list": true, "get": true, "read": true, "search": true,
	"status": true, "brief": true, "health": true, "ping": true,
	"view": true, "show": true, "info": true, "stats": true,
	"check": true, "fetch": true, "describe": true, "count": true,
	"exists": true, "peek": true, "lookup": true, "find": true,
	"listar": true, "leer": true, "buscar": true, "ver": true,
	"mostrar": true, "consultar": true, "revisar": true,
}

// toolTokens splits a tool name into lowercase verb tokens:
// "workflow_queue_list" -> [workflow queue list],
// "listAndDelete" -> [list and delete].
func toolTokens(name string) []string {
	var tokens []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			tokens = append(tokens, strings.ToLower(string(cur)))
			cur = nil
		}
	}
	prevLower := false
	for _, r := range name {
		switch {
		case r == '_' || r == '-' || r == '.' || r == '/' || r == ' ':
			flush()
			prevLower = false
		case r >= 'A' && r <= 'Z' && prevLower:
			flush()
			cur = append(cur, r)
			prevLower = false
		default:
			cur = append(cur, r)
			prevLower = r >= 'a' && r <= 'z'
		}
	}
	flush()
	return tokens
}

// AllowedTool: explicit allowlist wins; otherwise exact-token
// read-only classification (never substrings).
func (c *Client) AllowedTool(name string) bool {
	if len(c.cfg.AllowedTools) > 0 {
		for _, t := range c.cfg.AllowedTools {
			if t == name {
				return true
			}
		}
		return false
	}
	read := false
	for _, tok := range toolTokens(name) {
		if writeVerbs[tok] {
			return false
		}
		if readVerbs[tok] {
			read = true
		}
	}
	return read
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int   `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// fail trips the circuit breaker and drops the session so the next
// attempt after cooldown re-initializes cleanly.
func (c *Client) fail(err error) error {
	c.initialized = false
	c.sessionID = ""
	c.failUntil = c.now().Add(c.cfg.Cooldown)
	return err
}

// post sends one JSON-RPC message. id nil = notification.
func (c *Client) post(ctx context.Context, id *int, method string, params any) (*rpcResponse, error) {
	body, _ := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	}
	if c.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", c.sessionID)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("gembridge HTTP %d", resp.StatusCode)
	}
	if id == nil {
		return nil, nil // notification accepted
	}
	return parseRPC(data, *id)
}

// parseRPC accepts a plain JSON body or an SSE stream of data: lines
// and returns the response matching wantID (or the only response).
func parseRPC(data []byte, wantID int) (*rpcResponse, error) {
	var candidates [][]byte
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		candidates = append(candidates, trimmed)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "data:") {
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload != "" && payload != "[DONE]" {
				candidates = append(candidates, []byte(payload))
			}
		}
	}
	var fallback *rpcResponse
	for _, raw := range candidates {
		var r rpcResponse
		if json.Unmarshal(raw, &r) != nil {
			continue
		}
		if r.ID != nil && *r.ID == wantID {
			return &r, nil
		}
		if fallback == nil && (r.Result != nil || r.Error != nil) {
			cp := r
			fallback = &cp
		}
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, errors.New("gembridge: empty or unparseable response")
}

func (c *Client) ensureInit(ctx context.Context) error {
	if c.initialized {
		return nil
	}
	c.nextID++
	id := c.nextID
	resp, err := c.post(ctx, &id, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "chase", "version": "0.3.0"},
	})
	if err != nil {
		return err
	}
	if resp.Error != nil {
		return fmt.Errorf("gembridge initialize: %s", resp.Error.Message)
	}
	c.initialized = true
	// Best effort: some servers require it, none should fail us here.
	_, _ = c.post(ctx, nil, "notifications/initialized", map[string]any{})
	return nil
}

func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	if !c.Enabled() {
		return nil, ErrUnavailable
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.now().Before(c.failUntil) {
		return nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	if err := c.ensureInit(ctx); err != nil {
		return nil, c.fail(err)
	}
	c.nextID++
	id := c.nextID
	resp, err := c.post(ctx, &id, method, params)
	if err != nil {
		return nil, c.fail(err)
	}
	if resp.Error != nil {
		// Protocol-level error: server is alive, no cooldown.
		return nil, fmt.Errorf("gembridge %s: %s", method, resp.Error.Message)
	}
	return resp.Result, nil
}

// ListTools returns tool names only (capped), never full schemas:
// schemas are exactly the catalog weight Chase avoids in prompts.
func (c *Client) ListTools(ctx context.Context) ([]string, error) {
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
		return nil, errors.New("gembridge: bad tools/list result")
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

// CallTool invokes one allowlisted read-only tool and returns its text
// content truncated to MaxResultBytes, so a huge server reply can
// never blow up Chase's context or the channel message.
// Frente B: la llamada pasa por el registro durable de efectos
// (una herramienta de escritura solo llega aquí con allowlist
// explícita del dueño); si el desenlace es ambiguo queda en
// cuarentena y nadie la reintenta a ciegas.
func (c *Client) CallTool(ctx context.Context, name string, args map[string]any) (string, error) {
	if !c.AllowedTool(name) {
		return "", fmt.Errorf("%w: %s", ErrToolNotAllowed, name)
	}
	if args == nil {
		args = map[string]any{}
	}
	argsJSON, _ := json.Marshal(args)
	return efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID: efectos.NuevoID("mcp"), Herramienta: "mcp." + name,
		Destino: "gembridge", Resumen: "herramienta MCP " + name,
		ArgsHash:         efectos.HashArgs(string(argsJSON)),
		ManualConfirmado: true, // allowlist explícita del dueño
	}, func(ctx context.Context, _ string) (string, error) {
		return c.callToolRaw(ctx, name, args)
	})
}

func (c *Client) callToolRaw(ctx context.Context, name string, args map[string]any) (string, error) {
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
	if json.Unmarshal(raw, &out) == nil && len(out.Content) > 0 {
		var parts []string
		for _, p := range out.Content {
			if p.Text != "" {
				parts = append(parts, p.Text)
			}
		}
		text = strings.Join(parts, "\n")
		if out.IsError {
			return "", fmt.Errorf("gembridge tool %s: %s", name, truncate(text, 300))
		}
	}
	if text == "" {
		text = string(raw)
	}
	return truncate(text, c.cfg.MaxResultBytes), nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n…[truncado por Chase / truncated by Chase]"
}

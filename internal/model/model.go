// Package model is a tiny OpenAI-compatible client with two tiers
// (cheap daily, strong only when asked) and an automatic fallback
// chain, Hermes-style: if the primary API/model fails (network,
// auth, rate limit, 5xx, model not found), Chase tries the next
// configured model/API instead of dying. The chain is short and
// owner-configured — no infinite provider list.
//
// Configuration (environment only, keys never in files or chat):
//   - Primary: SEVENAPI_API_KEY (or CHASE_API_KEY), CHASE_API_BASE
//     (default https://7api.st/v1, 7API), CHASE_MODEL_CHEAP
//     (default deepseek-v4.1-flash), CHASE_MODEL_STRONG.
//   - Same-API fallback models: CHASE_FALLBACK_MODELS=model-a,model-b
//   - Other OpenAI-compatible APIs: CHASE_FALLBACKS entries separated
//     by ";" or newlines, each "https://api.example.com/v1|model|key".
package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/iglm/chase/internal/httpx"
)

// Endpoint is one fallback API+model+key in the chain.
type Endpoint struct {
	BaseURL string
	Model   string
	APIKey  string
}

type Client struct {
	BaseURL   string // default https://7api.st/v1 (7API, OpenAI-compatible)
	APIKey    string
	Cheap     string
	Strong    string
	Fallbacks []Endpoint
	HTTP      *http.Client
	// LastUsed names the endpoint that answered last (model@host),
	// never the key. Empty until a call succeeds.
	LastUsed string
}

// ParseFallbacks parses CHASE_FALLBACKS: entries separated by ";" or
// newlines, each "baseURL|model|apiKey". Invalid entries are skipped,
// never fatal: a typo in a fallback must not kill the primary.
func ParseFallbacks(v string) []Endpoint {
	var out []Endpoint
	for _, entry := range strings.FieldsFunc(v, func(r rune) bool { return r == ';' || r == '\n' }) {
		parts := strings.Split(strings.TrimSpace(entry), "|")
		if len(parts) != 3 {
			continue
		}
		base := strings.TrimRight(strings.TrimSpace(parts[0]), "/")
		model := strings.TrimSpace(parts[1])
		key := strings.TrimSpace(parts[2])
		if base == "" || model == "" || key == "" {
			continue
		}
		out = append(out, Endpoint{BaseURL: base, Model: model, APIKey: key})
	}
	return out
}

// FromEnv reads the configuration from the environment only.
// Missing key everywhere = deterministic-only mode.
func FromEnv() *Client {
	key := os.Getenv("SEVENAPI_API_KEY")
	if key == "" {
		key = os.Getenv("CHASE_API_KEY")
	}
	c := &Client{
		BaseURL: strings.TrimRight(getenv("CHASE_API_BASE", "https://7api.st/v1"), "/"),
		APIKey:  key,
		Cheap:   getenv("CHASE_MODEL_CHEAP", "deepseek-v4.1-flash"),
		Strong:  getenv("CHASE_MODEL_STRONG", ""),
		HTTP:    httpx.Client(60 * time.Second),
	}
	for _, m := range strings.Split(os.Getenv("CHASE_FALLBACK_MODELS"), ",") {
		if m = strings.TrimSpace(m); m != "" && key != "" {
			c.Fallbacks = append(c.Fallbacks, Endpoint{BaseURL: c.BaseURL, Model: m, APIKey: key})
		}
	}
	c.Fallbacks = append(c.Fallbacks, ParseFallbacks(os.Getenv("CHASE_FALLBACKS"))...)
	return c
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (c *Client) Available() bool {
	if c == nil {
		return false
	}
	if c.APIKey != "" && c.Cheap != "" {
		return true
	}
	return len(c.Fallbacks) > 0
}

// ChainNames lists primary + fallback models for status/identity,
// without keys: "deepseek-v4.1-flash → modelo-b → otro@api.example.com".
func (c *Client) ChainNames() []string {
	if c == nil {
		return nil
	}
	var out []string
	if c.Cheap != "" {
		out = append(out, c.Cheap)
	}
	for _, f := range c.Fallbacks {
		name := f.Model
		if f.BaseURL != c.BaseURL {
			host := strings.TrimPrefix(strings.TrimPrefix(f.BaseURL, "https://"), "http://")
			if i := strings.Index(host, "/"); i >= 0 {
				host = host[:i]
			}
			name += "@" + host
		}
		out = append(out, name)
	}
	return out
}

type chatReq struct {
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
	Messages  []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

type chatResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

type statusError struct {
	code int
	body string
}

func (e *statusError) Error() string { return fmt.Sprintf("model API %d: %s", e.code, e.body) }

// retryable: worth trying the next endpoint in the chain. A 400
// (bad request) would fail everywhere, so it does not burn the chain.
func retryable(err error) bool {
	se, ok := err.(*statusError)
	if !ok {
		return true // network/DNS/timeout: next API may work
	}
	switch {
	case se.code == 401 || se.code == 403 || se.code == 404 ||
		se.code == 408 || se.code == 409 || se.code == 425 || se.code == 429:
		return true
	case se.code >= 500:
		return true
	}
	return false
}

func (c *Client) attempts(strong bool) []Endpoint {
	var out []Endpoint
	seen := map[string]bool{}
	add := func(e Endpoint) {
		k := e.BaseURL + "|" + e.Model
		if e.BaseURL == "" || e.Model == "" || e.APIKey == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, e)
	}
	name := c.Cheap
	if strong && c.Strong != "" {
		name = c.Strong
	}
	add(Endpoint{BaseURL: c.BaseURL, Model: name, APIKey: c.APIKey})
	if strong && c.Cheap != "" {
		add(Endpoint{BaseURL: c.BaseURL, Model: c.Cheap, APIKey: c.APIKey})
	}
	for _, f := range c.Fallbacks {
		add(f)
	}
	if len(out) > 5 {
		out = out[:5] // hard cap: fallback must not become a token bonfire
	}
	return out
}

// Ask sends one packed prompt, walking the fallback chain on
// retryable failures. maxOutput is a hard cap, not a hint.
func (c *Client) Ask(prompt string, strong bool, maxOutput int) (answer string, inTok, outTok int, err error) {
	attempts := c.attempts(strong)
	if len(attempts) == 0 {
		return "", 0, 0, fmt.Errorf("no model configured")
	}
	var errs []string
	for _, ep := range attempts {
		answer, inTok, outTok, err = c.askOne(ep, prompt, maxOutput)
		if err == nil {
			host := strings.TrimPrefix(strings.TrimPrefix(ep.BaseURL, "https://"), "http://")
			if i := strings.Index(host, "/"); i >= 0 {
				host = host[:i]
			}
			c.LastUsed = ep.Model + "@" + host
			return answer, inTok, outTok, nil
		}
		errs = append(errs, ep.Model+": "+shortErr(err))
		if !retryable(err) {
			break
		}
	}
	if len(attempts) > 1 {
		return "", 0, 0, fmt.Errorf("model chain exhausted (%s)", strings.Join(errs, "; "))
	}
	return "", 0, 0, err
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 140 {
		s = s[:140] + "…"
	}
	return s
}

func (c *Client) askOne(ep Endpoint, prompt string, maxOutput int) (string, int, int, error) {
	var req chatReq
	req.Model = ep.Model
	req.MaxTokens = maxOutput
	req.Messages = append(req.Messages, struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}{"user", prompt})
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequest("POST", strings.TrimRight(ep.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+ep.APIKey)
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = httpx.Client(60 * time.Second)
	}
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", 0, 0, &statusError{resp.StatusCode, string(data[:min(len(data), 300)])}
	}
	var cr chatResp
	if err := json.Unmarshal(data, &cr); err != nil || len(cr.Choices) == 0 {
		return "", 0, 0, fmt.Errorf("empty model response")
	}
	return cr.Choices[0].Message.Content, cr.Usage.PromptTokens, cr.Usage.CompletionTokens, nil
}

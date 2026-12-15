// Package model is a tiny OpenAI-compatible client with two tiers:
// a cheap model for daily turns and a strong one only when asked.
// The API key comes from the environment, never from files or chat.
package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Client struct {
	BaseURL string // default https://7api.st/v1 (7API, OpenAI-compatible)
	APIKey  string
	Cheap   string
	Strong  string
	HTTP    *http.Client
}

// FromEnv reads the 7API configuration from the environment only:
// SEVENAPI_API_KEY (or CHASE_API_KEY), CHASE_API_BASE,
// CHASE_MODEL_CHEAP and CHASE_MODEL_STRONG. The key never lives in
// files or chat. Missing key = deterministic-only mode.
func FromEnv() *Client {
	key := os.Getenv("SEVENAPI_API_KEY")
	if key == "" {
		key = os.Getenv("CHASE_API_KEY")
	}
	return &Client{
		BaseURL: getenv("CHASE_API_BASE", "https://7api.st/v1"),
		APIKey:  key,
		Cheap:   getenv("CHASE_MODEL_CHEAP", "deepseek-v4.1-flash"),
		Strong:  getenv("CHASE_MODEL_STRONG", ""),
		HTTP:    &http.Client{Timeout: 60 * time.Second},
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (c *Client) Available() bool { return c != nil && c.APIKey != "" && c.Cheap != "" }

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

// Ask sends one packed prompt. maxOutput is a hard cap, not a hint.
func (c *Client) Ask(prompt string, strong bool, maxOutput int) (answer string, inTok, outTok int, err error) {
	name := c.Cheap
	if strong && c.Strong != "" {
		name = c.Strong
	}
	var req chatReq
	req.Model = name
	req.MaxTokens = maxOutput
	req.Messages = append(req.Messages, struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}{"user", prompt})
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequest("POST", c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", 0, 0, fmt.Errorf("model API %d: %s", resp.StatusCode, string(data[:min(len(data), 300)]))
	}
	var cr chatResp
	if err := json.Unmarshal(data, &cr); err != nil || len(cr.Choices) == 0 {
		return "", 0, 0, fmt.Errorf("empty model response")
	}
	return cr.Choices[0].Message.Content, cr.Usage.PromptTokens, cr.Usage.CompletionTokens, nil
}

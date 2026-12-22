package model

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// ProbeResult is one real compatibility test against one exact
// model: a tiny chat completion that must answer the exact token.
// Compatible means the model actually answered and followed the
// instruction through this API/key — never inferred from a list.
type ProbeResult struct {
	Model      string
	Compatible bool
	Latency    time.Duration
	InTokens   int
	OutTokens  int
	Reason     string
}

const ProbeToken = "OK-CHASE"

// ProbeModel tests ONE exact model on the configured API with a
// hard per-model timeout. It never walks the fallback chain: the
// verdict is about this model, not about whichever answered.
func (c *Client) ProbeModel(id string, timeout time.Duration) ProbeResult {
	start := time.Now()
	res := ProbeResult{Model: id}
	_, base, key, cheap, strong := c.config()
	if c == nil || base == "" || strings.TrimSpace(id) == "" {
		res.Reason = "sin API o sin modelo"
		return res
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	clone := &Client{BaseURL: base, APIKey: key, Cheap: cheap, Strong: strong,
		HTTP: &http.Client{Timeout: timeout}}
	ep := Endpoint{BaseURL: base, Model: id, APIKey: key}
	answer, in, out, err := clone.askOne(context.Background(), ep,
		"Eres una prueba de compatibilidad. Responde solo el token exacto que te pidan, sin explicación.",
		"Responde solo: "+ProbeToken, 16, "low")
	res.Latency = time.Since(start)
	res.InTokens, res.OutTokens = in, out
	if err != nil {
		res.Reason = shortErr(err)
		return res
	}
	clean := strings.TrimSpace(strings.Trim(answer, "`\"' \n\t"))
	if clean == "" {
		res.Reason = "respondió vacío"
		return res
	}
	if !strings.Contains(clean, ProbeToken) {
		res.Reason = "respondió pero no siguió la instrucción exacta"
		return res
	}
	res.Compatible = true
	res.Reason = "respondió el token exacto"
	return res
}

// IsChatModel reports whether a catalog entry is worth a chat
// probe: text/chat-shaped, not embeddings/image/audio/video/etc.
func IsChatModel(m ModelInfo) bool {
	low := strings.ToLower(m.ID + " " + m.Name)
	for _, bad := range []string{"embed", "tts", "whisper", "rerank", "speech", "transcri", "image-generation", "video-generation", "dall-e", "stable-diffusion", "flux"} {
		if strings.Contains(low, bad) {
			return false
		}
	}
	if len(m.OutputModalities) > 0 {
		for _, o := range m.OutputModalities {
			if strings.EqualFold(o, "text") {
				return true
			}
		}
		return false
	}
	return true
}

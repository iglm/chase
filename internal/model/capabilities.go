package model

// Matriz de capacidades y niveles: el modelo principal entiende
// y decide; el pequeño solo hace tareas mecánicas supervisadas
// tras la comprensión; el fuerte entra por ambigüedad, riesgo o
// fallo de verificación. Ningún clasificador local es portero.

import "strings"

type Capabilities struct {
	Conversation   bool
	ToolCalling    bool
	StructuredOut  bool
	Vision         bool
	LongContext    bool
	Reasoning      bool
	Streaming      bool
	PromptCaching  bool
	ContextTokens  int
	SpeedTier      string // rapido|principal|fuerte
	CostTier       string // bajo|medio|alto
}

func CapabilitiesFor(modelID, baseURL string) Capabilities {
	id := strings.ToLower(modelID)
	c := Capabilities{Conversation: true, ToolCalling: true, StructuredOut: true,
		Streaming: true, ContextTokens: 128000, SpeedTier: "principal", CostTier: "medio"}
	switch {
	case strings.Contains(id, "flash") || strings.Contains(id, "mini") ||
		strings.Contains(id, "small") || strings.Contains(id, "haiku"):
		c.SpeedTier, c.CostTier = "rapido", "bajo"
	case strings.Contains(id, "opus") || strings.Contains(id, "pro") ||
		strings.Contains(id, "reason") || strings.Contains(id, "r1"):
		c.SpeedTier, c.CostTier, c.Reasoning = "fuerte", "alto", true
	}
	if strings.Contains(id, "vision") || strings.Contains(id, "vl") ||
		strings.Contains(id, "gpt-4o") || strings.Contains(id, "gemini") {
		c.Vision = true
	}
	if strings.Contains(id, "gemini") || strings.Contains(id, "claude") {
		c.LongContext, c.ContextTokens = true, 1000000
	}
	// Prompt caching: Anthropic/OpenRouter lo soportan según
	// proveedor; se declara, no se promete ahorro sin medición.
	if strings.Contains(strings.ToLower(baseURL), "anthropic") ||
		strings.Contains(strings.ToLower(baseURL), "openrouter") {
		c.PromptCaching = true
	}
	return c
}

// TierForMission elige nivel por ambigüedad y riesgo, nunca por
// palabras clave que impidan entender: ante duda, principal.
func TierForMission(ambiguous, highRisk, verifyFailed, mechanical bool) string {
	switch {
	case ambiguous || highRisk || verifyFailed:
		return "fuerte"
	case mechanical:
		return "rapido"
	default:
		return "principal"
	}
}

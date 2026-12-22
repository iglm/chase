package model

import (
	"context"
	"os"
	"regexp"
	"strings"
)

// Managed model profiles (Lucas, 2026-12-15): because Chase spends
// so few tokens, two doors open at once.
//
//   - Tiny local models, even with NO agentic skills (no tool
//     calling, small context, weak instruction following): Chase
//     is the agent. Deterministic local tools, memory, graph and
//     planning run first at 0 tokens; the tiny model only ever
//     receives ONE micro-task with a shrunk context and a strict
//     output contract, its answer is cleaned and validated
//     locally, and one short repair call fixes format leakage.
//     That is what makes a real offline Chase possible on a
//     0.5B-4B model served by Ollama / llama.cpp / LM Studio /
//     Jan / GPT4All / LocalAI / vLLM on the owner's machine.
//   - Frontier models without fear: they are called rarely, with
//     the smallest useful context and a hard output cap, so their
//     quality is affordable precisely because Chase already did
//     the deterministic work locally.
//
// Profile selection: CHASE_MODEL_PROFILE=tiny|frontier|normal
// forces a profile; unset = auto (local runtime or a small-size
// model name -> tiny; strong tier -> frontier; else normal).
type Profile string

const (
	ProfileTiny     Profile = "tiny"
	ProfileNormal   Profile = "normal"
	ProfileFrontier Profile = "frontier"
)

var localRuntimes = map[string]bool{
	"ollama": true, "lmstudio": true, "llamacpp": true,
	"localai": true, "vllm": true, "jan": true, "gpt4all": true,
}

var tinySizeRe = regexp.MustCompile(`(?i)(^|[^0-9])(0\.[0-9]+|[1-4](\.[0-9]+)?)\s*b([^a-z0-9]|$)|mini|tiny|small|nano|micro|lite|haiku|flash-lite`)

// ProfileFor reports the managed profile for this client/tier.
func (c *Client) ProfileFor(strong bool) Profile {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CHASE_MODEL_PROFILE"))) {
	case "tiny", "small", "local", "offline":
		return ProfileTiny
	case "frontier", "frontera", "strong":
		return ProfileFrontier
	case "normal", "off", "none":
		return ProfileNormal
	}
	snap := c.Snapshot() // nil-safe: cliente nulo = perfil normal
	name := snap.Cheap
	if c != nil {
		// Local manda sobre strong: un turno fuerte sobre el
		// motor local sigue siendo tiny (ventana y tope de
		// salida reales); frontier lo dejaba sin recorte y
		// llama.cpp respondía 400 de contexto.
		if localRuntimes[snap.Provider] {
			return ProfileTiny
		}
		if isLoopbackBase(snap.BaseURL) && tinySizeRe.MatchString(name) {
			return ProfileTiny
		}
	}
	if strong {
		return ProfileFrontier
	}
	if tinySizeRe.MatchString(name) && isLoopbackBase(snap.BaseURL) {
		return ProfileTiny
	}
	return ProfileNormal
}

const tinyContract = "CONTRATO MICRO-TAREA (Chase es el agente, tú solo redactas): " +
	"responde SOLO la respuesta final, breve y directa, en el idioma de la pregunta. " +
	"Sin razonamiento visible, sin etiquetas <think>, sin JSON, sin llamadas a herramientas, " +
	"sin inventar que buscaste/leíste/ejecutaste algo. Si la evidencia citada no alcanza, dilo en una frase."

const frontierContract = "Trabajas sobre evidencia ya reunida por herramientas locales de Chase: " +
	"responde con calidad de frontera pero sin relleno, cita la evidencia cuando exista y " +
	"nunca afirmes resultados de herramientas que no estén en el prompt."

func capRunes(s string, head, tail int) string {
	r := []rune(s)
	if len(r) <= head+tail {
		return s
	}
	return string(r[:head]) + "\n[…contexto recortado por Chase para modelo pequeño…]\n" + string(r[len(r)-tail:])
}

var thinkRe = regexp.MustCompile(`(?is)<think>.*?(</think>|\z)|<thinking>.*?(</thinking>|\z)|<reasoning>.*?(</reasoning>|\z)`)

// CleanManagedAnswer strips reasoning blocks and tool-call leakage
// a non-agentic model may emit. It never edits substance.
var toolSyntaxRe = regexp.MustCompile(`(?i)\b(buscar_memoria|buscar_notas|buscar_web|leer_url|calcular|herramienta)\s*\{[^}]*\}`)

func CleanManagedAnswer(s string) string {
	s = thinkRe.ReplaceAllString(s, "")
	s = toolSyntaxRe.ReplaceAllString(s, "")
	lines := strings.Split(strings.TrimSpace(s), "\n")
	var out []string
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		low := strings.ToLower(t)
		if strings.HasPrefix(low, "<tool_call") || strings.HasPrefix(low, "</tool_call") ||
			strings.HasPrefix(low, "{\"tool") || strings.HasPrefix(low, "{\"function_call") ||
			strings.HasPrefix(low, "function_call:") {
			continue
		}
		out = append(out, ln)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func managedValid(s string) bool {
	t := strings.TrimSpace(s)
	if len([]rune(t)) < 2 {
		return false
	}
	low := strings.ToLower(t)
	return !strings.Contains(low, "<tool_call") && !strings.Contains(low, "\"tool_calls\"")
}

// ManagedAskMessages is AskMessages with Chase managing the model:
// profile contract, context shrink for tiny models, output cap,
// local cleaning/validation and ONE repair call when a
// non-agentic model leaks format. Token usage of every attempt
// is accumulated and returned, exactly like AskMessages.
func (c *Client) ManagedAskMessages(system, user string, strong bool, maxOutput int) (string, int, int, error) {
	return c.ManagedAskMessagesContext(context.Background(), system, user, strong, maxOutput)
}

// ManagedAskMessagesContext es ManagedAskMessages con cancelación
// propagada hasta la petición HTTP (auditoría de goroutines
// 2026-12-19): vencer el plazo corta el socket, sin goroutine ni
// cobro huérfanos.
func (c *Client) ManagedAskMessagesContext(ctx context.Context, system, user string, strong bool, maxOutput int) (string, int, int, error) {
	profile := c.ProfileFor(strong)
	switch profile {
	case ProfileTiny:
		system = tinyContract + "\n" + system
		if maxOutput <= 0 || maxOutput > 400 {
			maxOutput = 400
		}
	case ProfileFrontier:
		system = system + "\n" + frontierContract
	}
	// Page the call into the declared context window (tiny
	// assumes 2048): output reserved first, question verbatim,
	// evidence ranked and omission declared. If the real
	// window is smaller than declared, halve and retry twice
	// instead of failing the turn.
	window := c.ContextWindowTokens(strong)
	var answer string
	var inTok, outTok int
	var err error
	scale := 1.0
	for attempt := 0; attempt < 3; attempt++ {
		plan := planContext(system, user, maxOutput, window, scale)
		var aIn, aOut int
		answer, aIn, aOut, err = c.AskMessagesContext(ctx, plan.system, plan.user, strong, plan.maxOut)
		inTok += aIn
		outTok += aOut
		if err == nil || !isContextOverflow(err) || window <= 512 {
			break
		}
		scale /= 2
	}
	if err != nil {
		return answer, inTok, outTok, err
	}
	clean := CleanManagedAnswer(answer)
	if managedValid(clean) {
		return clean, inTok, outTok, nil
	}
	if profile == ProfileNormal {
		return clean, inTok, outTok, nil
	}
	// One repair micro-call: the model failed the contract, Chase
	// re-asks shorter instead of delivering leakage or giving up.
	repairUser := "Tu respuesta anterior no cumplió el formato. Responde de nuevo SOLO la respuesta final breve, sin razonamiento, sin JSON y sin herramientas.\n\nPregunta original:\n" + capRunes(user, 800, 2200)
	repairPlan := planContext(tinyContract, repairUser, maxOutput, window, scale)
	answer2, in2, out2, err2 := c.AskMessagesContext(ctx, repairPlan.system, repairPlan.user, strong, repairPlan.maxOut)
	inTok += in2
	outTok += out2
	if err2 != nil {
		if clean != "" {
			return clean, inTok, outTok, nil
		}
		return "", inTok, outTok, err2
	}
	clean2 := CleanManagedAnswer(answer2)
	if managedValid(clean2) || clean == "" {
		return clean2, inTok, outTok, nil
	}
	return clean, inTok, outTok, nil
}

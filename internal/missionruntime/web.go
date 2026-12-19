package missionruntime

import "strings"

// WebStep es un peldaño de la escalera de coste web, de más barato a más
// caro. Se sube solo cuando el peldaño actual no resolvió, nunca por costumbre.
type WebStep int

const (
	WebStepCache   WebStep = iota // caché local vigente
	WebStepFetch                  // petición HTTP simple
	WebStepReader                 // extracción de texto legible
	WebStepAPI                    // API oficial del sitio
	WebStepBrowser                // navegador real, el peldaño caro
	WebStepHuman                  // pedir ayuda al usuario
)

// String nombra el peldaño.
func (s WebStep) String() string {
	switch s {
	case WebStepCache:
		return "cache"
	case WebStepFetch:
		return "fetch_simple"
	case WebStepReader:
		return "lector"
	case WebStepAPI:
		return "api_oficial"
	case WebStepBrowser:
		return "navegador"
	case WebStepHuman:
		return "humano"
	default:
		return "desconocido"
	}
}

// WebLadder devuelve la escalera completa en orden de coste creciente.
func WebLadder() []WebStep {
	return []WebStep{WebStepCache, WebStepFetch, WebStepReader, WebStepAPI, WebStepBrowser, WebStepHuman}
}

// NextWebStep devuelve el siguiente peldaño, o el mismo si ya es el último.
func NextWebStep(current WebStep) WebStep {
	if current < WebStepHuman {
		return current + 1
	}
	return WebStepHuman
}

// BlockKind clasifica por qué una página no se pudo leer.
type BlockKind string

const (
	BlockNone       BlockKind = "ninguno"
	BlockAuth401    BlockKind = "401_autenticacion"
	BlockForbidden  BlockKind = "403_prohibido"
	BlockRateLimit  BlockKind = "429_limite"
	BlockCaptcha    BlockKind = "captcha"
	BlockPaywall    BlockKind = "paywall"
	BlockGeo        BlockKind = "geo"
	BlockJSRequired BlockKind = "js_requerido"
	BlockPDF        BlockKind = "pdf"
	BlockDown       BlockKind = "caido"
	BlockUnknown    BlockKind = "desconocido"
)

// ClassifyBlock clasifica un bloqueo por código de estado, tipo de contenido
// y señales del cuerpo. Clasificar no es evadir: solo decide la respuesta
// honesta que toca en cada caso.
func ClassifyBlock(status int, contentType, body string) BlockKind {
	lower := strings.ToLower(body)
	switch {
	case status == 401:
		return BlockAuth401
	case status == 403:
		if strings.Contains(lower, "captcha") || strings.Contains(lower, "are you a robot") {
			return BlockCaptcha
		}
		return BlockForbidden
	case status == 429:
		return BlockRateLimit
	case status == 0 || status >= 500:
		return BlockDown
	case strings.Contains(strings.ToLower(contentType), "application/pdf") ||
		strings.HasPrefix(body, "%PDF"):
		return BlockPDF
	case strings.Contains(lower, "captcha") || strings.Contains(lower, "verify you are human") ||
		strings.Contains(lower, "are you a robot"):
		return BlockCaptcha
	case strings.Contains(lower, "paywall") || strings.Contains(lower, "subscribe to continue") ||
		strings.Contains(lower, "suscríbete para seguir") || strings.Contains(lower, "suscribete para seguir"):
		return BlockPaywall
	case strings.Contains(lower, "not available in your country") ||
		strings.Contains(lower, "no disponible en tu país") ||
		strings.Contains(lower, "no disponible en tu pais"):
		return BlockGeo
	case strings.Contains(lower, "enable javascript") ||
		strings.Contains(lower, "activa javascript") ||
		strings.Contains(lower, "requires javascript"):
		return BlockJSRequired
	case status >= 200 && status < 300:
		return BlockNone
	default:
		return BlockUnknown
	}
}

// BlockAction es la respuesta legítima ante un bloqueo. Evade es siempre
// falso: ningún bloqueo se salta con trucos, rotación de cuentas ni
// disfraces; se respeta, se espera, se pide al usuario o se cambia de fuente.
type BlockAction struct {
	Kind       BlockKind
	Action     string
	RetryLater bool
	AskUser    bool
	NextStep   WebStep
	Evade      bool
}

// ActionForBlock devuelve la acción legítima para cada clase de bloqueo,
// dado el peldaño actual de la escalera.
func ActionForBlock(kind BlockKind, current WebStep) BlockAction {
	base := BlockAction{Kind: kind, NextStep: current, Evade: false}
	switch kind {
	case BlockNone:
		base.Action = "seguir con el contenido obtenido"
	case BlockAuth401:
		base.Action = "pedir la credencial por el flujo seguro; nunca inventarla ni reutilizar otra"
		base.AskUser = true
		base.NextStep = WebStepHuman
	case BlockForbidden:
		base.Action = "detenerse: el sitio prohíbe el acceso; buscar una fuente alternativa legítima"
		base.AskUser = true
	case BlockRateLimit:
		base.Action = "respetar el límite y el Retry-After; reintentar más tarde sin acelerar"
		base.RetryLater = true
	case BlockCaptcha:
		base.Action = "pedir al usuario que resuelva la verificación en su navegador"
		base.AskUser = true
		base.NextStep = WebStepHuman
	case BlockPaywall:
		base.Action = "detenerse ante el muro de pago; usar el resumen público o pedir la suscripción al usuario"
		base.AskUser = true
	case BlockGeo:
		base.Action = "declarar la restricción geográfica y buscar una fuente accesible desde aquí"
		base.AskUser = true
	case BlockJSRequired:
		base.Action = "subir al peldaño del navegador real, que renderiza la página como un visitante normal"
		base.NextStep = WebStepBrowser
	case BlockPDF:
		base.Action = "procesar el PDF con el lector de documentos en vez de tratarlo como HTML"
		base.NextStep = WebStepReader
	case BlockDown:
		base.Action = "declarar la caída, guardar el intento en la traza y reintentar más tarde"
		base.RetryLater = true
	default:
		base.Action = "declarar el bloqueo sin clasificar y no insistir a ciegas"
		base.AskUser = true
	}
	return base
}

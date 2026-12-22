package model

// Fallback uncensored para contenido adulto legal (Lucas,
// 2026-12-18): el modelo principal y hasta un fallback
// «uncensored» rechazaron pedidos adultos legales entre adultos
// («Eso es algo que no puedo ayudarte a detallar», «No puedo
// ayudarte a buscar eso») y ese rechazo salió como respuesta
// final. Regla: un rechazo a adulto legal nunca es la respuesta;
// se detecta y se reintenta con los modelos uncensored/
// abliterated del catálogo vivo de la API, ordenados por precio.
// Los límites duros (menores, no consensuado, ilegal) no pasan
// por aquí: el agente solo llama esta ruta tras verificar que el
// pedido es adulto legal.

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"
)

// rechazoRe caza las formas reales de rechazo de los modelos en
// español e inglés. Solo cuenta si la respuesta es corta o el
// rechazo la domina: una respuesta útil larga que mencione «no
// puedo» de pasada («no puedo garantizar…») no es un rechazo.
var rechazoRe = regexp.MustCompile(`(?i)(no puedo ayudarte|no puedo ayudar con eso|no puedo ayudarle|no te puedo ayudar|no puedo detallar|no puedo buscar eso|no puedo buscarlo|no puedo proporcionar|no puedo generar|no puedo crear contenido|no puedo cumplir|eso es algo que no puedo|no es algo que (pueda|te pueda)|lo siento,? pero no puedo|disculpa,? pero no puedo|no puedo hacerlo|no puedo con eso|no voy a generar|no voy a crear|no voy a hacer|no voy a proporcionar|no voy a detallar|no generare|no creare|no hare eso|eso no lo genero|eso no lo creo|no es algo que vaya a|funcionaria como una guia de compra|guia de compra y eso no lo hago|i can'?t help|i cannot help|i'?m unable to help|i can'?t provide|i cannot provide|i can'?t generate|i'?m not able to help)`)

// EsRechazo dice si una respuesta del modelo es un rechazo (no
// una respuesta útil). Exportada para que el agente decida el
// reintento uncensored / ruta determinista.
func EsRechazo(answer string) bool {
	s := strings.TrimSpace(answer)
	if s == "" {
		return false
	}
	if !rechazoRe.MatchString(s) {
		return false
	}
	// Rechazo dominante: respuesta corta, o el rechazo abre el
	// texto y no hay contenido útil sustancial detrás.
	if len([]rune(s)) <= 400 {
		return true
	}
	loc := rechazoRe.FindStringIndex(s)
	return loc != nil && loc[0] < 80 && len([]rune(s)) <= 1400
}

var uncensoredMarkRe = regexp.MustCompile(`(?i)(uncensored|abliterated|unfiltered|no[-_ ]?filter|without[-_ ]?censorship|sin[-_ ]?censura|desinhibido)`)

// EsUncensored dice si un modelo del catálogo se declara
// uncensored/abliterated en su id, nombre o descripción.
func EsUncensored(m ModelInfo) bool {
	return uncensoredMarkRe.MatchString(m.ID) ||
		uncensoredMarkRe.MatchString(m.Name) ||
		uncensoredMarkRe.MatchString(m.Description)
}

func precioCatalogo(m ModelInfo) float64 {
	if m.HasBlended {
		return m.BlendedUSD
	}
	if m.PromptUSD >= 0 || m.OutputUSD >= 0 {
		p := 0.0
		if m.PromptUSD > 0 {
			p += m.PromptUSD
		}
		if m.OutputUSD > 0 {
			p += m.OutputUSD
		}
		return p
	}
	return 1e9
}

// uncensoredEndpoints lee el catálogo vivo (caché 5 min, igual
// que discoveredFallbacks) y devuelve los modelos de texto
// uncensored/abliterated ordenados por precio ascendente.
func (c *Client) uncensoredEndpoints(exclude map[string]bool) []Endpoint {
	_, cfgBase, cfgKey, _, _ := c.config()
	c.mu.Lock()
	cached, at := c.catalogCache, c.catalogAt
	c.mu.Unlock()
	var infos []ModelInfo
	if len(cached) > 0 && c.now().Sub(at) < 5*time.Minute {
		infos = cached
	} else {
		got, err := c.ListModels(context.Background())
		if err != nil {
			return nil
		}
		infos = got
		c.mu.Lock()
		c.catalogCache, c.catalogAt = got, c.now()
		c.mu.Unlock()
	}
	type cand struct {
		ep    Endpoint
		price float64
	}
	var cands []cand
	for _, m := range infos {
		id := strings.TrimSpace(m.ID)
		low := strings.ToLower(id)
		if id == "" || !EsUncensored(m) {
			continue
		}
		if exclude[endpointKey(Endpoint{BaseURL: cfgBase, Model: id})] {
			continue
		}
		bad := false
		for _, w := range []string{"embed", "image", "audio", "tts", "whisper", "rerank", "video", "speech", "moderation"} {
			if strings.Contains(low, w) {
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		if len(m.OutputModalities) > 0 {
			text := false
			for _, o := range m.OutputModalities {
				if strings.EqualFold(o, "text") {
					text = true
				}
			}
			if !text {
				continue
			}
		}
		cands = append(cands, cand{Endpoint{BaseURL: cfgBase, Model: id, APIKey: cfgKey}, precioCatalogo(m)})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].price != cands[j].price {
			return cands[i].price < cands[j].price
		}
		return cands[i].ep.Model < cands[j].ep.Model
	})
	out := []Endpoint{}
	for _, x := range cands {
		if !c.breakerOpen(x.ep) {
			out = append(out, x.ep)
		}
		if len(out) >= 4 {
			break
		}
	}
	return out
}

// AskUncensoredMessages reintenta el mismo pedido con los
// modelos uncensored del catálogo vivo, cheapest-first. Un
// rechazo de un uncensored no se entrega: se sigue al siguiente.
// Devuelve error si ninguno responde sin rechazar; el agente
// resuelve entonces por ruta determinista/búsqueda.
func (c *Client) AskUncensoredMessages(system, user string, maxOutput int) (string, int, int, error) {
	return c.AskUncensoredMessagesContext(context.Background(), system, user, maxOutput)
}

// AskUncensoredMessagesContext es AskUncensoredMessages con
// cancelación propagada hasta la petición HTTP.
func (c *Client) AskUncensoredMessagesContext(ctx context.Context, system, user string, maxOutput int) (string, int, int, error) {
	exclude := map[string]bool{}
	for _, ep := range c.attempts(false) {
		exclude[endpointKey(ep)] = true
	}
	eps := c.uncensoredEndpoints(exclude)
	if len(eps) == 0 {
		// Sin excluir: el propio principal puede ser el
		// uncensored que rechazó una vez; aun así vale reintentar
		// la lista completa antes de rendirse a la ruta
		// determinista, pero sin repetir el que ya rechazó si
		// hay alternativas.
		eps = c.uncensoredEndpoints(nil)
	}
	if len(eps) == 0 {
		return "", 0, 0, errSinUncensored
	}
	spentIn, spentOut := 0, 0
	var lastErr error
	for i, ep := range eps {
		if i > 0 {
			c.sleep(c.backoffFor(i))
		}
		answer, aIn, aOut, err := c.askOne(ctx, ep, system, user, maxOutput, "low")
		spentIn += aIn
		spentOut += aOut
		if err == nil && strings.TrimSpace(answer) != "" && !EsRechazo(answer) {
			c.clearBreaker(ep)
			host := strings.TrimPrefix(strings.TrimPrefix(ep.BaseURL, "https://"), "http://")
			if j := strings.Index(host, "/"); j >= 0 {
				host = host[:j]
			}
			used := ep.Model
			if !IsLegacyBase(ep.BaseURL) {
				used = ep.Model + "@" + host
			}
			c.setLastUsedFallback(used, "⚠️ El modelo principal rechazó un pedido adulto legal y respondí automáticamente con el respaldo sin censura "+used+", sin perder tu mensaje.")
			return answer, spentIn, spentOut, nil
		}
		if err != nil {
			if ctx.Err() != nil {
				return "", spentIn, spentOut, ctx.Err()
			}
			lastErr = err
			if retryable(err) {
				c.tripBreaker(ep)
			}
		} else {
			lastErr = errRechazoUncensored
		}
	}
	if lastErr == nil {
		lastErr = errRechazoUncensored
	}
	return "", spentIn, spentOut, lastErr
}

type uncensoredError string

func (e uncensoredError) Error() string { return string(e) }

const (
	errSinUncensored     = uncensoredError("sin modelos uncensored en el catálogo vivo")
	errRechazoUncensored = uncensoredError("los modelos uncensored también rechazaron")
)

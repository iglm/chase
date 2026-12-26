package agent

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/modulos"
)

var (
	reURLInline = regexp.MustCompile(`https?://[^\s<>"']+`)

	reNaturalImg = regexp.MustCompile(`(?i)^(?:por favor\s+)?(?:hazme|haz|creame|créame|generame|genérame|genera|dibuja|dibujame|dibújame|pinta)\s+(?:una?\s+)?(?:imagen|foto|ilustraci[oó]n|dibujo)\s+(?:de|sobre|con)\s+(.+)$`)
	reNaturalVid = regexp.MustCompile(`(?i)^(?:por favor\s+)?(?:hazme|haz|creame|créame|generame|genérame|genera)\s+(?:un\s+)?(?:video|vídeo|clip)\s+(?:de|sobre|con)\s+(.+)$`)

	reNaturalPoblacion = regexp.MustCompile(`(?i)(?:plantas\s+(?:por|x|en)\s*(?:ha|hect[aá]rea)|densidad\s+de\s+siembra).*?(\d+(?:[.,]\d+)?)\s*(?:m\s*)?(?:por|x|×)\s*(\d+(?:[.,]\d+)?)`)
	reNaturalRiegoVol  = regexp.MustCompile(`(?i)(?:volumen\s+de\s+riego|riego).*?(\d+(?:[.,]\d+)?)\s*mm\s+(?:en|para)\s+(\d+(?:[.,]\d+)?)\s*(?:ha|hect[aá]reas?)`)
	reNaturalLamina    = regexp.MustCompile(`(?i)l[aá]mina\s+bruta.*?(\d+(?:[.,]\d+)?)\s*(?:mm)?\s+(?:con\s+|y\s+)?eficiencia\s+(?:de\s+)?(\d+(?:[.,]\d+)?)`)
)

// naturalMediaPrompt extracts a standard image or video prompt from natural
// conversational Spanish without requiring a rigid command prefix.
func naturalMediaPrompt(raw string) (kind, prompt string, ok bool) {
	t := strings.TrimSpace(strings.TrimRight(raw, ".!"))
	if m := reNaturalImg.FindStringSubmatch(t); len(m) == 2 {
		return "image", strings.TrimSpace(m[1]), true
	}
	if m := reNaturalVid.FindStringSubmatch(t); len(m) == 2 {
		return "video", strings.TrimSpace(m[1]), true
	}
	return "", "", false
}

// naturalSinIATool triggers safe, deterministic 0-token tools from natural
// Spanish conversation without hijacking open-ended chat.
func naturalSinIATool(raw, low string) (Reply, bool) {
	// 1. Hardware / equipo natural
	if (strings.Contains(low, "que equipo tengo") || strings.Contains(low, "qué equipo tengo") ||
		strings.Contains(low, "cuanta ram tengo") || strings.Contains(low, "cuánta ram tengo") ||
		strings.Contains(low, "mi pc aguanta") || strings.Contains(low, "mi equipo aguanta") ||
		strings.Contains(low, "como esta mi equipo") || strings.Contains(low, "cómo está mi equipo") ||
		strings.Contains(low, "perfil de mi pc") || strings.Contains(low, "perfil de mi equipo")) &&
		len(raw) <= 120 {
		hw := localmodel.Detect()
		ramMiB := int(hw.RAMGB * 1024)
		p := CalcularPerfilEquipo(ramMiB, hw.CPUs)
		gpu := hw.GPUName
		if gpu == "" {
			gpu = "ninguna/desconocida"
		}
		txt := fmt.Sprintf("Perfil de tu equipo (%s/%s, 0 tokens):\n- RAM detectada: %.1f GiB · CPUs: %d · GPU: %s\n- Nivel: %s · workers=%d · contexto=%d tokens · caché=%d · offload pesado=%v",
			hw.OS, hw.Arch, hw.RAMGB, p.CPUs, gpu, p.Tier, p.MaxWorkers, p.MaxContextTokens, p.MaxCacheEntries, p.OffloadHeavy)
		return Reply{Text: txt, Route: "sinia-hardware"}, true
	}

	// 2. Limpiar URL de tracking en lenguaje natural
	if strings.Contains(low, "http://") || strings.Contains(low, "https://") {
		if strings.Contains(low, "limpia") || strings.Contains(low, "tracking") || strings.Contains(low, "rastreo") ||
			(strings.Contains(low, "quita") && (strings.Contains(low, "utm") || strings.Contains(low, "link") || strings.Contains(low, "url") || strings.Contains(low, "enlace"))) {
			if u := reURLInline.FindString(raw); u != "" {
				clean := LimpiarURLTracking(u)
				if clean != u {
					return Reply{Text: "URL limpia (0 tokens):\n" + clean, Route: "sinia-url"}, true
				}
				return Reply{Text: "Esa URL no tenía parámetros de rastreo ni claves sensibles conocidas:\n" + u, Route: "sinia-url"}, true
			}
		}
	}

	// 3. Revisar secretos en lenguaje natural (solo si hay intención de revisión o secreto detectado + palabra clave)
	hasSecretAsk := (strings.Contains(low, "revisa") || strings.Contains(low, "revisame") || strings.Contains(low, "revísame") ||
		strings.Contains(low, "detecta") || strings.Contains(low, "hay alguna") || strings.Contains(low, "tiene alguna") || strings.Contains(low, "se filtro") || strings.Contains(low, "se filtró")) &&
		(strings.Contains(low, "secreto") || strings.Contains(low, "clave") || strings.Contains(low, "token") || strings.Contains(low, "api key") || strings.Contains(low, "apikey"))
	if hasSecretAsk {
		red, hits := RedactarSecretos(raw)
		sens := ClasificarSensibilidad(raw)
		if len(hits) > 0 {
			return Reply{Text: fmt.Sprintf("Detectados %d patrón(es): %s · Sensibilidad: %s\nVersión redactada:\n%s",
				len(hits), strings.Join(hits, ", "), sens, red), Route: "sinia-secretos"}, true
		}
		if strings.Contains(raw, ":") || strings.Contains(raw, "=") {
			return Reply{Text: fmt.Sprintf("No encontré patrones de secretos conocidos en ese texto. Sensibilidad estimada: %s.", sens), Route: "sinia-secretos"}, true
		}
	}

	// 4. Redactar PII en lenguaje natural
	if (strings.Contains(low, "oculta") || strings.Contains(low, "ocultame") || strings.Contains(low, "ocúltame") ||
		strings.Contains(low, "redacta") || strings.Contains(low, "tapa")) &&
		(strings.Contains(low, "correo") || strings.Contains(low, "email") || strings.Contains(low, "ruta")) &&
		(reEmail.MatchString(raw) || reHomeAbs.MatchString(raw)) {
		return Reply{Text: RedactarPII(raw), Route: "sinia-pii"}, true
	}

	// 5. Cálculos seguros de campo en lenguaje natural -> modulos.RunSafe (0 tokens)
	if m := reNaturalPoblacion.FindStringSubmatch(raw); len(m) == 3 {
		a := strings.ReplaceAll(m[1], ",", ".")
		b := strings.ReplaceAll(m[2], ",", ".")
		if out, err := modulos.RunSafe([]string{"poblacion", a, b}); err == nil {
			return Reply{Text: fmt.Sprintf("Densidad de siembra (%s × %s m): %s (0 tokens).", a, b, out), Route: "sinia-modulos"}, true
		}
	}
	if m := reNaturalRiegoVol.FindStringSubmatch(raw); len(m) == 3 {
		mm := strings.ReplaceAll(m[1], ",", ".")
		ha := strings.ReplaceAll(m[2], ",", ".")
		if out, err := modulos.RunSafe([]string{"riego-vol", mm, ha}); err == nil {
			return Reply{Text: fmt.Sprintf("Volumen de riego (%s mm en %s ha): %s (0 tokens).", mm, ha, out), Route: "sinia-modulos"}, true
		}
	}
	if m := reNaturalLamina.FindStringSubmatch(raw); len(m) == 3 {
		neta := strings.ReplaceAll(m[1], ",", ".")
		ef := strings.ReplaceAll(m[2], ",", ".")
		if out, err := modulos.RunSafe([]string{"lamina-bruta", neta, ef}); err == nil {
			return Reply{Text: fmt.Sprintf("Lámina bruta (%s mm, eficiencia %s): %s (0 tokens).", neta, ef, out), Route: "sinia-modulos"}, true
		}
	}

	return Reply{}, false
}

package agent

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/modulos"
	"github.com/iglm/chase/internal/tools"
)

var (
	reURLInline = regexp.MustCompile(`https?://[^\s<>"']+`)

	reNaturalImg = regexp.MustCompile(`(?i)^(?:por favor\s+)?(?:hazme|haz|creame|créame|generame|genérame|genera|dibuja|dibujame|dibújame|pinta)\s+(?:una?\s+)?(?:imagen|foto|ilustraci[oó]n|dibujo)\s+(?:de|sobre|con)\s+(.+)$`)
	reNaturalVid = regexp.MustCompile(`(?i)^(?:por favor\s+)?(?:hazme|haz|creame|créame|generame|genérame|genera)\s+(?:un\s+)?(?:video|vídeo|clip)\s+(?:de|sobre|con)\s+(.+)$`)

	reNaturalPoblacion = regexp.MustCompile(`(?i)(?:plantas\s+(?:por|x|en)\s*(?:ha|hect[aá]rea)|densidad\s+de\s+siembra).*?(\d+(?:[.,]\d+)?)\s*(?:m\s*)?(?:por|x|×)\s*(\d+(?:[.,]\d+)?)`)
	reNaturalRiegoVol  = regexp.MustCompile(`(?i)(?:volumen\s+de\s+riego|riego).*?(\d+(?:[.,]\d+)?)\s*mm\s+(?:en|para)\s+(\d+(?:[.,]\d+)?)\s*(?:ha|hect[aá]reas?)`)
	reNaturalLamina    = regexp.MustCompile(`(?i)l[aá]mina\s+bruta.*?(\d+(?:[.,]\d+)?)\s*(?:mm)?\s+(?:con\s+|y\s+)?eficiencia\s+(?:de\s+)?(\d+(?:[.,]\d+)?)`)

	reNumSeries       = regexp.MustCompile(`(?:-?\d+(?:\.\d+)?\s*[,;\n]\s*){4,}-?\d+(?:\.\d+)?`)
	reBizKV           = regexp.MustCompile(`(?i)\b(arpu|margen|churn|cac|caja|burn|embudo)\s*=\s*([0-9]+(?:[.,/][0-9]+)*)`)
	reGraficoDataKV   = regexp.MustCompile(`([A-Za-zÁÉÍÓÚáéíóúÑñÜü0-9_-]{1,24})\s*=\s*(-?\d+(?:\.\d+)?)`)
	reBacktestFastLow = regexp.MustCompile(`(?i)\b(r[aá]pida|lenta)\s*=\s*(\d+)`)
	reGraficoMeta     = regexp.MustCompile(`(?i)\b(tipo|t[ií]tulo)\s*=\s*([^|,]+)`)
	reNaturalRegex    = regexp.MustCompile(`(?i)(?:prueba|pru[eé]bame|probar|testea|test|valida|comprueba|verifica|aplica)\s+(?:esta\s+|el\s+|la\s+)?(?:regex|expresi[oó]n\s+regular)(?:\s*:\s*|\s+)(.+)$`)
	reNaturalRAG      = regexp.MustCompile(`(?i)(?:busca|recupera|rankea|consulta|ordena|usa|usando|con|haz|hazme)\s+(?:en\s+)?(?:un\s+)?(?:rag(?:\s+local)?|bm25)(?:\s+local)?(?:\s*:\s*|\s+)(.+)$`)
	reNaturalLote     = regexp.MustCompile(`(?i)(?:ejecuta|corre|calcula|haz|hazme|procesa)\s+(?:esto\s+|estas?\s+(?:tareas?|operaciones?|comandos?)\s+)?(?:en\s+paralelo|en\s+lote)(?:\s*:\s*|\s+)(.+)$`)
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

	// 6. Herramientas locales avanzadas (solo con intención explícita + delimitador estructural duro)
	if rep, ok := naturalLocalPowerTool(raw, low); ok {
		return rep, true
	}

	return Reply{}, false
}

func isConceptualQuestion(header string) bool {
	h := strings.ToLower(strings.TrimSpace(header))
	for _, marker := range []string{
		"que es ", "qué es ", "que son ", "qué son ",
		"que significa", "qué significa",
		"explica", "explícame", "explicame",
		"como funciona", "cómo funciona",
		"para que sirve", "para qué sirve",
		"diferencia entre", "definicion", "definición",
		"de ejemplo", "ejemplo de", "tutorial",
	} {
		if strings.Contains(h, marker) {
			return true
		}
	}
	return false
}

func tryToolOK(cmd, route string) (Reply, bool) {
	out, ok := tools.Try(cmd)
	if !ok || strings.HasPrefix(out, "Error en ") {
		return Reply{}, false
	}
	return Reply{Text: out, Route: route}, true
}

func naturalLocalPowerTool(raw, low string) (Reply, bool) {
	// 6a. probar-regex: intención explícita de regex + delimitador duro '||'
	if strings.Contains(raw, "||") {
		if m := reNaturalRegex.FindStringSubmatch(raw); len(m) == 2 {
			idx := strings.Index(raw, m[1])
			header := ""
			if idx > 0 {
				header = raw[:idx]
			}
			body := strings.TrimSpace(m[1])
			if !isConceptualQuestion(header) {
				if sep := strings.Index(body, "||"); sep > 0 {
					left := strings.TrimSpace(body[:sep])
					right := strings.TrimSpace(body[sep+2:])
					if left != "" && right != "" {
						if rep, ok := tryToolOK("probar-regex: "+body, "sinia-probar-regex"); ok {
							return rep, true
						}
					}
				}
			}
		}
	}

	// 6b. rag-local-bm25: intención explícita de BM25/RAG + delimitador duro '||'
	if strings.Contains(raw, "||") {
		if m := reNaturalRAG.FindStringSubmatch(raw); len(m) == 2 {
			idx := strings.Index(raw, m[1])
			header := ""
			if idx > 0 {
				header = raw[:idx]
			}
			body := strings.TrimSpace(m[1])
			if !isConceptualQuestion(header) {
				if sep := strings.Index(body, "||"); sep > 0 {
					left := strings.TrimSpace(body[:sep])
					right := strings.TrimSpace(body[sep+2:])
					if left != "" && right != "" {
						if rep, ok := tryToolOK("rag-local-bm25: "+body, "sinia-rag-bm25"); ok {
							return rep, true
						}
					}
				}
			}
		}
	}

	// 6c. lote-paralelo: intención explícita en paralelo/lote + delimitador duro '||' (>=2 tareas)
	if strings.Contains(raw, "||") {
		if m := reNaturalLote.FindStringSubmatch(raw); len(m) == 2 {
			idx := strings.Index(raw, m[1])
			header := ""
			if idx > 0 {
				header = raw[:idx]
			}
			body := strings.TrimSpace(m[1])
			if !isConceptualQuestion(header) &&
				!strings.Contains(strings.ToLower(header), "regex") &&
				!strings.Contains(strings.ToLower(header), "bm25") &&
				!strings.Contains(strings.ToLower(header), "rag") {
				parts := strings.Split(body, "||")
				nonEmpty := 0
				for _, p := range parts {
					if strings.TrimSpace(p) != "" {
						nonEmpty++
					}
				}
				if nonEmpty >= 2 {
					if rep, ok := tryToolOK("lote-paralelo: "+body, "sinia-lote-paralelo"); ok {
						return rep, true
					}
				}
			}
		}
	}

	// 6d. perfil-datos: intención explícita + JSON '[{' o CSV multilínea con comas
	hasPerfilVerb := strings.Contains(low, "perfila") || strings.Contains(low, "perfilame") ||
		strings.Contains(low, "perfílame") || strings.Contains(low, "perfil ") ||
		strings.Contains(low, "perfil de") || strings.Contains(low, "analiza ") ||
		strings.Contains(low, "resume ") || strings.Contains(low, "inspecciona ")
	hasPerfilNoun := strings.Contains(low, "datos") || strings.Contains(low, "csv") ||
		strings.Contains(low, "json") || strings.Contains(low, "tabla") ||
		strings.Contains(low, "dataset")
	if hasPerfilVerb && hasPerfilNoun {
		if jStart := strings.Index(raw, "[{"); jStart >= 0 {
			header := raw[:jStart]
			if !isConceptualQuestion(header) {
				if jEnd := strings.LastIndex(raw, "]"); jEnd > jStart {
					body := strings.TrimSpace(raw[jStart : jEnd+1])
					if rep, ok := tryToolOK("perfil-datos: "+body, "sinia-perfil-datos"); ok {
						return rep, true
					}
				}
			}
		} else if nl := strings.Index(raw, "\n"); nl >= 0 {
			header := raw[:nl]
			if !isConceptualQuestion(header) {
				csvStart := nl + 1
				if colon := strings.Index(header, ":"); colon >= 0 && strings.Contains(header[colon+1:], ",") {
					csvStart = colon + 1
				}
				body := strings.TrimSpace(raw[csvStart:])
				lines := strings.Split(body, "\n")
				commaLines := 0
				for _, ln := range lines {
					if strings.Contains(ln, ",") {
						commaLines++
					}
				}
				if commaLines >= 2 {
					if rep, ok := tryToolOK("perfil-datos: "+body, "sinia-perfil-datos"); ok {
						return rep, true
					}
				}
			}
		}
	}

	// 6e. backtest-paper: intención explícita de backtest/cruce SMA + serie numérica mínima
	hasBacktestIntent := strings.Contains(low, "backtest") || strings.Contains(low, "cruce sma") ||
		strings.Contains(low, "cruce de medias") || strings.Contains(low, "simula un cruce") ||
		strings.Contains(low, "simular cruce")
	if hasBacktestIntent {
		if series := reNumSeries.FindString(raw); series != "" {
			header := raw[:strings.Index(raw, series)]
			if !isConceptualQuestion(header) {
				nums := countSeriesNums(series)
				var params []string
				for _, pm := range reBacktestFastLow.FindAllStringSubmatch(header, -1) {
					key := strings.ToLower(pm[1])
					if key == "rápida" {
						key = "rapida"
					}
					params = append(params, key+"="+pm[2])
				}
				if nums >= 8 || (len(params) > 0 && nums >= 5) {
					cmd := "backtest-paper: " + series
					if len(params) > 0 {
						cmd = "backtest-paper: " + strings.Join(params, ", ") + " | " + series
					}
					if rep, ok := tryToolOK(cmd, "sinia-backtest-paper"); ok {
						return rep, true
					}
				}
			}
		}
	}

	// 6f. indicadores-paper: intención explícita de indicadores/RSI/MACD/Bollinger + >=5 precios
	hasIndIntent := strings.Contains(low, "indicadores") || strings.Contains(low, "rsi") ||
		strings.Contains(low, "macd") || strings.Contains(low, "bollinger") ||
		(strings.Contains(low, "sma") && strings.Contains(low, "ema"))
	if hasIndIntent && !hasBacktestIntent {
		if series := reNumSeries.FindString(raw); series != "" {
			header := raw[:strings.Index(raw, series)]
			if !isConceptualQuestion(header) && countSeriesNums(series) >= 5 {
				if rep, ok := tryToolOK("indicadores-paper: "+series, "sinia-indicadores-paper"); ok {
					return rep, true
				}
			}
		}
	}

	// 6g. grafico-svg: acción explícita de gráfico + pares clave=número (nunca "de ejemplo")
	hasGrafVerb := strings.Contains(low, "haz") || strings.Contains(low, "genera") ||
		strings.Contains(low, "genérame") || strings.Contains(low, "crea") ||
		strings.Contains(low, "créame") || strings.Contains(low, "dibuja") ||
		strings.Contains(low, "dibújame") || strings.Contains(low, "muestra") ||
		strings.Contains(low, "muéstrame") || strings.Contains(low, "pinta") ||
		strings.Contains(low, "grafica")
	hasGrafNoun := strings.Contains(low, "gráfico") || strings.Contains(low, "grafico") ||
		strings.Contains(low, "chart") || strings.Contains(low, "svg") ||
		strings.Contains(low, "gráfica") || strings.Contains(low, "grafica")
	if hasGrafVerb && hasGrafNoun && !isConceptualQuestion(low) {
		var dataPairs []string
		for _, pm := range reGraficoDataKV.FindAllStringSubmatch(raw, -1) {
			k := strings.ToLower(pm[1])
			switch k {
			case "tipo", "titulo", "título", "rapida", "rápida", "lenta", "k", "chunk",
				"arpu", "margen", "churn", "cac", "caja", "burn", "embudo":
				continue
			}
			dataPairs = append(dataPairs, pm[1]+"="+pm[2])
		}
		if len(dataPairs) >= 2 {
			chartType := "barras"
			if strings.Contains(low, "línea") || strings.Contains(low, "linea") || strings.Contains(low, "line ") {
				chartType = "linea"
			}
			title := ""
			for _, mm := range reGraficoMeta.FindAllStringSubmatch(raw, -1) {
				mk := strings.ToLower(mm[1])
				mv := strings.TrimSpace(mm[2])
				if mk == "tipo" {
					if strings.HasPrefix(strings.ToLower(mv), "linea") || strings.HasPrefix(strings.ToLower(mv), "línea") {
						chartType = "linea"
					} else if strings.HasPrefix(strings.ToLower(mv), "bar") {
						chartType = "barras"
					}
				} else if mk == "titulo" || mk == "título" {
					title = mv
				}
			}
			var parts []string
			parts = append(parts, "tipo="+chartType)
			if title != "" {
				parts = append(parts, "titulo="+title)
			}
			parts = append(parts, strings.Join(dataPairs, ", "))
			if rep, ok := tryToolOK("grafico-svg: "+strings.Join(parts, " | "), "sinia-grafico-svg"); ok {
				return rep, true
			}
		}
	}

	// 6h. analitica-negocio: >=2 métricas de negocio clave=valor distintas (sin preguntas conceptuales)
	if !isConceptualQuestion(low) {
		matches := reBizKV.FindAllStringSubmatch(raw, -1)
		if len(matches) >= 2 {
			seen := map[string]bool{}
			var kvPairs []string
			for _, m := range matches {
				k := strings.ToLower(m[1])
				if !seen[k] {
					seen[k] = true
					kvPairs = append(kvPairs, k+"="+m[2])
				}
			}
			if len(seen) >= 2 {
				if rep, ok := tryToolOK("analitica-negocio: "+strings.Join(kvPairs, ", "), "sinia-analitica-negocio"); ok {
					return rep, true
				}
			}
		}
	}

	return Reply{}, false
}

func countSeriesNums(s string) int {
	clean := strings.ReplaceAll(s, "\n", ",")
	clean = strings.ReplaceAll(clean, ";", ",")
	n := 0
	for _, tok := range strings.Split(clean, ",") {
		if strings.TrimSpace(tok) != "" {
			n++
		}
	}
	return n
}

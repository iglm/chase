package agent

import (
	"fmt"
	"strings"

	langpkg "github.com/iglm/chase/internal/lang"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/modulos"
	"github.com/iglm/chase/internal/repomap"
	"github.com/iglm/chase/internal/semsearch"
)

// sinIAToolsAnswer ejecuta herramientas deterministas de código, seguridad,
// privacidad, ahorro de tokens y hardware a 0 tokens, sin invocar ningún modelo
// de IA. Solo reclama comandos explícitos/cerrados para no secuestrar conversación.
func (a *Agent) sinIAToolsAnswer(msg string) (Reply, bool) {
	raw := strings.TrimSpace(msg)
	low := normLow(raw)

	// Diagnóstico honesto de idioma
	if low == "/idioma" || low == "idioma" || low == "/lang" {
		return Reply{Text: langpkg.Diagnostic(langpkg.FromEnv()), Route: "sinia-idioma"}, true
	}

	// Catálogo de herramientas sin IA
	if low == "/sinia" || low == "sin ia" || low == "herramientas sin ia" ||
		low == "que haces sin ia" || low == "qué haces sin ia" {
		txt := "Herramientas locales a 0 tokens (sin depender de la IA):\n" +
			"- `perfil equipo` — RAM/CPU detectados y topes recomendados.\n" +
			"- `/idioma` — diagnóstico honesto del idioma activo (CHASE_LANG).\n" +
			"- `revisar secretos: <texto>` — detecta y redacta claves sin mostrar valores.\n" +
			"- `redactar pii: <texto>` — oculta correos y rutas /home/<user>.\n" +
			"- `limpiar url: <url>` — quita tracking (utm_*, fbclid, gclid) y redacta query keys sensibles.\n" +
			"- `compactar texto: <texto>` — normaliza, deduplica y mide ahorro real en bytes/tokens.\n" +
			"- `chequear honestidad: <texto>` — detecta afirmaciones sin evidencia, TODO/FIXME y SHA-256.\n" +
			"- `evaluar freno: <verbo> <ruta>` — verifica si una acción requiere confirmación explícita.\n" +
			"- `mapa repo [ruta]` — mapa AST acotado del repositorio.\n" +
			"- `buscar codigo: <patron>` — búsqueda paralela de texto en código.\n" +
			"- `buscar simbolo: <nombre>` — búsqueda AST de símbolos Go.\n" +
			"- `inspeccionar git [status|diff|log]` — inspección git segura sin shell.\n" +
			"- `rerank: <consulta> || <doc1> | <doc2> | ...` — re-ranking híbrido local (embedding + BM25 + RRF + MMR).\n" +
			"- `decidir: <consulta> || <op1> | <op2> | ...` — tomador de decisiones calibrado con evidencia y margen.\n" +
			"- `modulo: <cmd> [args...]` (o `modulos help`) — ejecuta cualquiera de los 115 módulos Go puros.\n" +
			"- `mi uso` / `aprende: <texto>` / `automejora proponer` — automejora gobernada por uso.\n" +
			"CLI adicional: `chase filosofia`, `chase config`, `chase repomap`, `chase patch preview|apply|rollback`, `chase compact`, `chase modulos`."
		return Reply{Text: txt, Route: "sinia"}, true
	}

	// Ejecución directa de cualquiera de los 115 módulos Go puros (0 tokens)
	if low == "modulos" || low == "módulos" || low == "modulos help" || low == "módulos help" || low == "/modulos" {
		return Reply{Text: modulos.Help(), Route: "sinia-modulos"}, true
	}
	if payload, ok := cutAnyPrefix(raw, "modulo:", "módulo:", "/modulo "); ok {
		args := strings.Fields(payload)
		out, err := modulos.Run(args)
		if err != nil {
			return Reply{Text: "Error en módulo: " + err.Error(), Route: "sinia-modulos"}, true
		}
		return Reply{Text: out, Route: "sinia-modulos"}, true
	}

	// Re-ranking híbrido local (embeddings + BM25 + RRF + MMR) a 0 tokens
	if payload, ok := cutAnyPrefix(raw, "rerank:", "/rerank "); ok {
		parts := strings.SplitN(payload, "||", 2)
		if len(parts) != 2 {
			return Reply{Text: "Uso: `rerank: <consulta> || <doc1> | <doc2> | <doc3>`", Route: "sinia-rerank"}, true
		}
		q := strings.TrimSpace(parts[0])
		rawDocs := strings.Split(parts[1], "|")
		var docs []string
		for _, d := range rawDocs {
			if t := strings.TrimSpace(d); t != "" {
				docs = append(docs, t)
			}
		}
		if q == "" || len(docs) == 0 {
			return Reply{Text: "Uso: `rerank: <consulta> || <doc1> | <doc2> | <doc3>`", Route: "sinia-rerank"}, true
		}
		ranked := semsearch.RerankHybridMMR(q, docs, len(docs), 0.72)
		var b strings.Builder
		fmt.Fprintf(&b, "Re-ranking híbrido local (RRF+MMR, 0 tokens) para «%s»:\n", q)
		for i, r := range ranked {
			fmt.Fprintf(&b, "%d. [score=%.2f · vec=%.2f · bm25=%.2f] %s\n", i+1, r.Score, r.VectorSim, r.BM25Score, r.Text)
		}
		return Reply{Text: strings.TrimSpace(b.String()), Route: "sinia-rerank"}, true
	}

	// Tomador de decisiones calibrado local a 0 tokens
	if payload, ok := cutAnyPrefix(raw, "decidir:", "decide:", "/decidir "); ok {
		parts := strings.SplitN(payload, "||", 2)
		if len(parts) != 2 {
			return Reply{Text: "Uso: `decidir: <consulta> || <opcion1> | <opcion2> | <opcion3>`", Route: "sinia-decidir"}, true
		}
		q := strings.TrimSpace(parts[0])
		rawOpts := strings.Split(parts[1], "|")
		var cands []semsearch.DecisionCandidate
		for _, o := range rawOpts {
			if t := strings.TrimSpace(o); t != "" {
				cands = append(cands, semsearch.DecisionCandidate{
					Name:        t,
					Description: t,
					HasEvidence: true,
					Risk:        "bajo",
				})
			}
		}
		res := semsearch.Decide(q, cands)
		txt := fmt.Sprintf("Veredicto: %s · Ganador: %s · Confianza: %.0f%% (score=%.2f, margen=%.2f)\n%s",
			strings.ToUpper(res.Verdict), res.Winner, res.Confidence*100, res.Score, res.Margin, res.Reason)
		return Reply{Text: txt, Route: "sinia-decidir"}, true
	}

	// Perfil de equipo real (RAM/CPU)
	if low == "perfil equipo" || low == "perfil de equipo" || low == "mi equipo" {
		hw := localmodel.Detect()
		ramMiB := int(hw.RAMGB * 1024)
		p := CalcularPerfilEquipo(ramMiB, hw.CPUs)
		gpu := hw.GPUName
		if gpu == "" {
			gpu = "ninguna/desconocida"
		}
		txt := fmt.Sprintf("Perfil de equipo (%s/%s, 0 tokens):\n- RAM detectada: %.1f GiB · CPUs: %d · GPU: %s\n- Tier: %s · workers=%d · contexto=%d tokens · caché=%d · indexador=%s · offload pesado=%v",
			hw.OS, hw.Arch, hw.RAMGB, p.CPUs, gpu, p.Tier, p.MaxWorkers, p.MaxContextTokens, p.MaxCacheEntries, p.IndexerInterval, p.OffloadHeavy)
		return Reply{Text: txt, Route: "sinia-hardware"}, true
	}

	// Revisar y redactar secretos (sin imprimir nunca el secreto)
	if payload, ok := cutAnyPrefix(raw, "revisar secretos:", "detectar secretos:", "/secretos "); ok {
		if payload == "" {
			return Reply{Text: "Uso: `revisar secretos: <texto>`", Route: "sinia-secretos"}, true
		}
		red, hits := RedactarSecretos(payload)
		sens := ClasificarSensibilidad(payload)
		if len(hits) == 0 {
			return Reply{Text: fmt.Sprintf("Sin patrones de secretos conocidos. Sensibilidad estimada: %s.", sens), Route: "sinia-secretos"}, true
		}
		return Reply{Text: fmt.Sprintf("Detectados %d patrón(es): %s · Sensibilidad: %s\nVersión redactada:\n%s",
			len(hits), strings.Join(hits, ", "), sens, red), Route: "sinia-secretos"}, true
	}

	// Redactar PII (correos y rutas /home/<user>)
	if payload, ok := cutAnyPrefix(raw, "redactar pii:", "/pii "); ok {
		if payload == "" {
			return Reply{Text: "Uso: `redactar pii: <texto>`", Route: "sinia-pii"}, true
		}
		return Reply{Text: RedactarPII(payload), Route: "sinia-pii"}, true
	}

	// Limpiar URL de tracking y claves sensibles
	if payload, ok := cutAnyPrefix(raw, "limpiar url:", "/limpiarurl "); ok {
		if payload == "" {
			return Reply{Text: "Uso: `limpiar url: <url>`", Route: "sinia-url"}, true
		}
		return Reply{Text: LimpiarURLTracking(payload), Route: "sinia-url"}, true
	}

	// Compactar texto y medir ahorro real
	if payload, ok := cutAnyPrefix(raw, "compactar texto:", "ahorro tokens:", "/compactar "); ok {
		if payload == "" {
			return Reply{Text: "Uso: `compactar texto: <texto>`", Route: "sinia-compactar"}, true
		}
		norm := NormalizarEntrada(payload)
		dedup, dups := DeduplicarLineas(norm)
		saved, pct := AhorroMedido(payload, dedup)
		tokAntes := EstimarTokensDiferenciado(payload)
		tokDespues := EstimarTokensDiferenciado(dedup)
		return Reply{Text: fmt.Sprintf("Ahorro medido: %d bytes (%.1f%%) · tokens aprox %d→%d · duplicadas quitadas: %d\n\n%s",
			saved, pct, tokAntes, tokDespues, dups, dedup), Route: "sinia-compactar"}, true
	}

	// Chequear honestidad técnica
	if payload, ok := cutAnyPrefix(raw, "chequear honestidad:", "/honestidad "); ok {
		if payload == "" {
			return Reply{Text: "Uso: `chequear honestidad: <texto>`", Route: "sinia-honestidad"}, true
		}
		hasSHA := ContieneSHA256Valido(payload)
		claims := DetectarAfirmacionesSinEvidencia(payload, hasSHA)
		ph := DetectarPlaceholders(payload)
		inj := DetectarInyeccionPrompt(payload)
		var out strings.Builder
		fmt.Fprintf(&out, "SHA-256 hex válido: %v · Inyección de prompt detectada: %v\n", hasSHA, inj)
		if len(claims) == 0 && len(ph) == 0 && !inj {
			out.WriteString("Sin alertas de honestidad o marcadores sin resolver.")
		} else {
			for _, c := range claims {
				fmt.Fprintf(&out, "- %s\n", c)
			}
			for _, p := range ph {
				fmt.Fprintf(&out, "- placeholder sin resolver: %s\n", p)
			}
		}
		return Reply{Text: strings.TrimSpace(out.String()), Route: "sinia-honestidad"}, true
	}

	// Evaluar freno de acción sensible
	if payload, ok := cutAnyPrefix(raw, "evaluar freno:", "/freno "); ok {
		parts := strings.Fields(payload)
		if len(parts) == 0 {
			return Reply{Text: "Uso: `evaluar freno: <verbo> [ruta]`", Route: "sinia-freno"}, true
		}
		verbo := parts[0]
		ruta := ""
		if len(parts) > 1 {
			ruta = parts[1]
		}
		okAct, motivo := EvaluarFrenoAccion(verbo, ruta, 0)
		if okAct {
			return Reply{Text: fmt.Sprintf("Permitida sin freno extra: %s %s", verbo, ruta), Route: "sinia-freno"}, true
		}
		return Reply{Text: fmt.Sprintf("Frenada: %s\nPara aprobarla escribe exactamente: %s", motivo, FraseConfirmacion(verbo, ruta)), Route: "sinia-freno"}, true
	}

	// Mapa AST del repositorio sin IA
	if low == "mapa repo" || strings.HasPrefix(low, "mapa repo ") {
		dir := "."
		if len(raw) > len("mapa repo") {
			if d := strings.TrimSpace(raw[len("mapa repo"):]); d != "" {
				safe, err := safeToolDir(d)
				if err != nil {
					return Reply{Text: err.Error(), Route: "sinia-repomap"}, true
				}
				dir = safe
			}
		}
		sums, err := repomap.Build(dir, repomap.Options{MaxTokens: 1200})
		if err != nil {
			return Reply{Text: "Error generando mapa del repo: " + err.Error(), Route: "sinia-repomap"}, true
		}
		return Reply{Text: repomap.Render(sums, 1200), Route: "sinia-repomap"}, true
	}

	// Búsqueda de texto en código sin IA
	if payload, ok := cutAnyPrefix(raw, "buscar codigo:", "buscar código:"); ok {
		out, errStr := a.buscarCodigoTool(payload)
		if errStr != "" {
			return Reply{Text: errStr, Route: "sinia-codigo"}, true
		}
		return Reply{Text: out, Route: "sinia-codigo"}, true
	}

	// Búsqueda AST de símbolos Go sin IA
	if payload, ok := cutAnyPrefix(raw, "buscar simbolo:", "buscar símbolo:"); ok {
		out, errStr := a.buscarSimboloGoTool(payload)
		if errStr != "" {
			return Reply{Text: errStr, Route: "sinia-simbolo"}, true
		}
		return Reply{Text: out, Route: "sinia-simbolo"}, true
	}

	// Inspección git segura sin shell y sin IA
	if low == "inspeccionar git" || strings.HasPrefix(low, "inspeccionar git ") {
		arg := "status"
		if len(raw) > len("inspeccionar git") {
			if s := strings.TrimSpace(raw[len("inspeccionar git"):]); s != "" {
				arg = s
			}
		}
		out, errStr := a.inspeccionarGitTool(arg)
		if errStr != "" {
			return Reply{Text: errStr, Route: "sinia-git"}, true
		}
		return Reply{Text: out, Route: "sinia-git"}, true
	}

	if rep, ok := naturalSinIATool(raw, low); ok {
		return rep, true
	}

	return Reply{}, false
}

// cutAnyPrefix compara prefijos en minúsculas sin perder mayúsculas del contenido.
func cutAnyPrefix(raw string, prefixes ...string) (string, bool) {
	low := strings.ToLower(raw)
	for _, p := range prefixes {
		pl := strings.ToLower(p)
		if strings.HasPrefix(low, pl) {
			return strings.TrimSpace(raw[len(pl):]), true
		}
	}
	return "", false
}

package tools

// Anticipatory local tools for auxiliary model categories
// (Lucas 2026-12-15): prepare, filter and audit locally at 0
// tokens before any text/image/video/speech/transcription/
// rerank/audio_decision/embeddings model is consulted.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func AuxiliaryLocalCatalog() []Tool {
	return []Tool{
		{Name: "preparador-texto-chunks", Aliases: []string{"prepara chunks", "trocea texto"}, Description: "Trocea texto local con tamaño/solape, conteos y SHA-256 por trozo antes de texto/embeddings/rerank, 0 tokens.", Examples: []string{"preparador-texto-chunks: tamano=500 solape=50 | texto…"}},
		{Name: "inspector-media-local", Aliases: []string{"inspecciona media", "ficha media"}, Description: "Inspecciona imagen/audio/video local por magic bytes, tamaño, dimensiones y hash dentro de raíz autorizada, 0 tokens.", Examples: []string{"inspector-media-local: foto.jpg"}},
		{Name: "filtro-candidatos-local", Aliases: []string{"filtra candidatos", "preselecciona candidatos"}, Description: "Preselecciona candidatos por relevancia lexical local antes de rerank/embeddings, 0 tokens.", Examples: []string{"filtro-candidatos-local: café pergamino | té\ncafé pergamino seco"}},
		{Name: "preparador-guion-voz", Aliases: []string{"prepara guion voz", "guion para voz"}, Description: "Limpia y segmenta guion para TTS local/auxiliar con duración estimada, 0 tokens.", Examples: []string{"preparador-guion-voz: Hola. Hoy hablamos de café."}},
		{Name: "auditor-transcripcion-local", Aliases: []string{"audita transcripcion", "revisa transcripción"}, Description: "Audita transcripción: palabras, ritmo, muletillas, repeticiones, marcas e inaudibles, 0 tokens.", Examples: []string{"auditor-transcripcion-local: [00:01] hola hola eh café"}},
		{Name: "presupuesto-auxiliares", Aliases: []string{"presupuesto auxiliares", "costo auxiliares"}, Description: "Estima tokens/costo por categoría auxiliar y ahorro por resolver local primero, 0 tokens.", Examples: []string{"presupuesto-auxiliares: text=4000,2 embeddings=8000,0.1 local=3"}},
	}
}

func TryAuxiliaryLocal(input, allowedRoot string) (string, bool) {
	if utf8.RuneCountInString(input) > MaxUniversalInputRunes {
		return fmt.Sprintf("Entrada excede el límite seguro de %d caracteres; trocea/filtra local por partes.", MaxUniversalInputRunes), true
	}
	low := fold(strings.TrimSpace(input))
	for _, name := range []string{"preparador-texto-chunks", "inspector-media-local", "filtro-candidatos-local", "preparador-guion-voz", "auditor-transcripcion-local", "presupuesto-auxiliares"} {
		if strings.HasPrefix(low, name) {
			payload := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(input)[len(name):], ":"))
			switch name {
			case "preparador-texto-chunks":
				return runChunkPrep(payload), true
			case "inspector-media-local":
				out, err := InspectMediaLocal(allowedRoot, payload)
				if err != nil {
					return "Inspección media denegada/fallida: " + err.Error(), true
				}
				return out, true
			case "filtro-candidatos-local":
				return runCandidateFilter(payload), true
			case "preparador-guion-voz":
				return runVoiceScript(payload), true
			case "auditor-transcripcion-local":
				return runTranscriptAudit(payload), true
			case "presupuesto-auxiliares":
				return runAuxBudget(payload), true
			}
		}
	}
	return "", false
}

func splitOptions(payload string) (map[string]string, string) {
	opts := map[string]string{}
	if i := strings.Index(payload, "|"); i >= 0 {
		for _, f := range strings.Fields(payload[:i]) {
			if k, v, ok := strings.Cut(f, "="); ok {
				opts[fold(k)] = v
			}
		}
		return opts, strings.TrimSpace(payload[i+1:])
	}
	return opts, payload
}
func optInt(opts map[string]string, key string, def int) int {
	if v, err := strconv.Atoi(opts[key]); err == nil {
		return v
	}
	return def
}

func runChunkPrep(payload string) string {
	opts, text := splitOptions(payload)
	size, overlap := optInt(opts, "tamano", 1200), optInt(opts, "solape", 120)
	if size < 50 {
		size = 50
	}
	if overlap < 0 || overlap >= size {
		overlap = size / 10
	}
	r := []rune(strings.TrimSpace(text))
	if len(r) == 0 {
		return "preparador-texto-chunks: falta texto tras «|»."
	}
	var b strings.Builder
	n := 0
	for start := 0; start < len(r); {
		end := min(len(r), start+size)
		// Prefer sentence/space boundary in last fifth.
		if end < len(r) {
			for j := end - 1; j > start+size*4/5; j-- {
				if r[j] == '.' || r[j] == '\n' || r[j] == ' ' {
					end = j + 1
					break
				}
			}
		}
		chunk := strings.TrimSpace(string(r[start:end]))
		sum := sha256.Sum256([]byte(chunk))
		n++
		fmt.Fprintf(&b, "\n[%d] %d runas · sha256 %s\n%s", n, len([]rune(chunk)), hex.EncodeToString(sum[:])[:12], chunk)
		if end == len(r) {
			break
		}
		start = max(start+1, end-overlap)
	}
	return fmt.Sprintf("preparador-texto-chunks (0 tokens): %d trozos, tamaño≤%d, solape=%d. Local primero; auxiliar solo si hace falta.%s", n, size, overlap, b.String())
}

var sensitiveMediaName = regexp.MustCompile(`(?i)(^|[/\\._-])(\.env|.*\.(pem|key|p12|pfx)|id_rsa|credentials?|secrets?|tokens?)($|[/\\._-])`)

func InspectMediaLocal(allowedRoot, relPath string) (string, error) {
	if sensitiveMediaName.MatchString(relPath) {
		return "", fmt.Errorf("archivo sensible rechazado")
	}
	path, err := ResolveSafePath(allowedRoot, relPath)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("es carpeta, no media")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	head := make([]byte, 64<<10)
	n, _ := f.Read(head)
	head = head[:n]
	kind := detectMedia(head, filepath.Ext(path))
	extra := ""
	if cfg, format, err := image.DecodeConfig(bytes.NewReader(head)); err == nil {
		extra = fmt.Sprintf(" · %s %dx%d", format, cfg.Width, cfg.Height)
	}
	if kind == "audio WAV" && len(head) >= 44 {
		rate := binary.LittleEndian.Uint32(head[24:28])
		byteRate := binary.LittleEndian.Uint32(head[28:32])
		if rate > 0 && byteRate > 0 {
			extra = fmt.Sprintf(" · %d Hz · duración aprox. %.1f s", rate, float64(max(int64(0), info.Size()-44))/float64(byteRate))
		}
	}
	sum := sha256.Sum256(head)
	return fmt.Sprintf("inspector-media-local (0 tokens): %s · %s · %d bytes%s · sha256(cabecera) %s · ruta validada dentro de raíz autorizada", filepath.Base(path), kind, info.Size(), extra, hex.EncodeToString(sum[:])[:16]), nil
}

func detectMedia(h []byte, ext string) string {
	switch {
	case bytes.HasPrefix(h, []byte{0x89, 'P', 'N', 'G'}):
		return "imagen PNG"
	case bytes.HasPrefix(h, []byte{0xff, 0xd8, 0xff}):
		return "imagen JPEG"
	case bytes.HasPrefix(h, []byte("GIF8")):
		return "imagen GIF"
	case len(h) > 12 && string(h[:4]) == "RIFF" && string(h[8:12]) == "WEBP":
		return "imagen WebP"
	case len(h) > 12 && string(h[:4]) == "RIFF" && string(h[8:12]) == "WAVE":
		return "audio WAV"
	case bytes.HasPrefix(h, []byte("ID3")) || bytes.HasPrefix(h, []byte{0xff, 0xfb}):
		return "audio MP3"
	case bytes.HasPrefix(h, []byte("OggS")):
		return "audio/video Ogg"
	case len(h) > 12 && string(h[4:8]) == "ftyp":
		return "video MP4/MOV"
	case bytes.HasPrefix(h, []byte("%PDF")):
		return "documento PDF"
	case utf8.Valid(h):
		return "texto UTF-8"
	default:
		return "binario desconocido (" + strings.ToLower(ext) + ")"
	}
}

func tokensFold(s string) []string {
	return strings.FieldsFunc(fold(s), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') })
}

func runCandidateFilter(payload string) string {
	opts, rest := splitOptions(payload)
	// Without options, first segment before | is query.
	query := ""
	candsText := rest
	if len(opts) == 0 {
		if i := strings.Index(payload, "|"); i >= 0 {
			query, candsText = strings.TrimSpace(payload[:i]), payload[i+1:]
		}
	} else {
		query = opts["consulta"]
	}
	if query == "" {
		return "filtro-candidatos-local: usa «consulta | candidato1\\ncandidato2»."
	}
	limit := optInt(opts, "limite", 5)
	if limit < 1 {
		limit = 5
	}
	q := map[string]bool{}
	for _, t := range tokensFold(query) {
		if len(t) > 2 {
			q[t] = true
		}
	}
	type cand struct {
		text  string
		score float64
	}
	seen := map[string]bool{}
	var cands []cand
	for _, line := range strings.FieldsFunc(candsText, func(r rune) bool { return r == '\n' || r == ';' }) {
		line = strings.TrimSpace(line)
		key := fold(line)
		if line == "" || seen[key] {
			continue
		}
		seen[key] = true
		hits := 0
		for _, t := range tokensFold(line) {
			if q[t] {
				hits++
			}
		}
		score := 0.0
		if len(q) > 0 {
			score = float64(hits) / math.Sqrt(float64(len(tokensFold(line))+1))
		}
		cands = append(cands, cand{line, score})
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].score > cands[j].score })
	if len(cands) > limit {
		cands = cands[:limit]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "filtro-candidatos-local (0 tokens) para «%s»: %d preseleccionados; rerank/embeddings solo sobre estos si hace falta.", query, len(cands))
	for i, c := range cands {
		fmt.Fprintf(&b, "\n%d. [%.3f] %s", i+1, c.score, c.text)
	}
	return b.String()
}

var (
	mdLinkRe   = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	urlRe      = regexp.MustCompile(`https?://\S+`)
	spaceRe    = regexp.MustCompile(`\s+`)
	sentenceRe = regexp.MustCompile(`[^.!?…]+[.!?…]?`)
)

func runVoiceScript(payload string) string {
	text := mdLinkRe.ReplaceAllString(payload, "$1")
	text = urlRe.ReplaceAllString(text, "")
	text = strings.NewReplacer("#", "", "*", "", "_", "", "`", "", ">", "").Replace(text)
	text = spaceRe.ReplaceAllString(strings.TrimSpace(text), " ")
	if text == "" {
		return "preparador-guion-voz: falta texto."
	}
	var segs []string
	for _, s := range sentenceRe.FindAllString(text, -1) {
		s = strings.TrimSpace(s)
		for len([]rune(s)) > 180 {
			r := []rune(s)
			cut := 180
			for cut > 100 && r[cut] != ' ' && r[cut] != ',' {
				cut--
			}
			segs = append(segs, strings.TrimSpace(string(r[:cut+1])))
			s = strings.TrimSpace(string(r[cut+1:]))
		}
		if s != "" {
			segs = append(segs, s)
		}
	}
	words := len(strings.Fields(text))
	var b strings.Builder
	fmt.Fprintf(&b, "preparador-guion-voz (0 tokens): %d palabras, %d segmentos, duración aprox. %.1f min a 150 ppm. TTS del dispositivo primero; auxiliar speech solo si falta.", words, len(segs), float64(words)/150)
	for i, s := range segs {
		fmt.Fprintf(&b, "\n%d. %s", i+1, s)
	}
	return b.String()
}

var (
	stampRe  = regexp.MustCompile(`\[(\d{1,2}):(\d{2})(?::(\d{2}))?\]`)
	fillerRe = regexp.MustCompile(`(?i)\b(eh|este|pues|o sea|digamos|mmm+|ajá)\b`)
	inaudRe  = regexp.MustCompile(`(?i)\[(inaudible|ruido|silencio)[^\]]*\]`)
)

func runTranscriptAudit(payload string) string {
	if strings.TrimSpace(payload) == "" {
		return "auditor-transcripcion-local: falta transcripción."
	}
	words := len(strings.Fields(stampRe.ReplaceAllString(payload, " ")))
	stamps := stampRe.FindAllStringSubmatch(payload, -1)
	dur := 0
	if len(stamps) > 0 {
		last := stamps[len(stamps)-1]
		a, _ := strconv.Atoi(last[1])
		b, _ := strconv.Atoi(last[2])
		if last[3] != "" {
			c, _ := strconv.Atoi(last[3])
			dur = a*3600 + b*60 + c
		} else {
			dur = a*60 + b
		}
	}
	wpm := "sin marcas de tiempo"
	if dur > 0 {
		wpm = fmt.Sprintf("%.0f ppm en %d s", float64(words)*60/float64(dur), dur)
	}
	return fmt.Sprintf("auditor-transcripcion-local (0 tokens): %d palabras · %s · %d marcas · %d muletillas · %d repeticiones · %d inaudibles/ruidos. Revisa local antes de gastar en transcription/audio_decision.", words, wpm, len(stamps), len(fillerRe.FindAllString(payload, -1)), countRepeatedWords(payload), len(inaudRe.FindAllString(payload, -1)))
}

func runAuxBudget(payload string) string {
	cats := map[string]bool{"text": true, "image": true, "video": true, "speech": true, "transcription": true, "rerank": true, "audio_decision": true, "embeddings": true}
	var b strings.Builder
	totalTok, totalCost, local := 0.0, 0.0, 0
	for _, f := range strings.Fields(payload) {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		k = fold(k)
		if k == "local" {
			local, _ = strconv.Atoi(v)
			continue
		}
		if !cats[k] {
			continue
		}
		parts := strings.Split(v, ",")
		chars, _ := strconv.ParseFloat(parts[0], 64)
		price := 0.0
		if len(parts) > 1 {
			price, _ = strconv.ParseFloat(parts[1], 64)
		}
		tok := math.Ceil(chars / 4)
		cost := tok / 1e6 * price
		totalTok += tok
		totalCost += cost
		fmt.Fprintf(&b, "\n• %s: %.0f caracteres ≈ %.0f tokens · costo estimado US$%.6f", k, chars, tok, cost)
	}
	if b.Len() == 0 {
		return "presupuesto-auxiliares: usa «text=4000,2 embeddings=8000,0.1 local=3» (caracteres,precio por 1M tokens)."
	}
	return fmt.Sprintf("presupuesto-auxiliares (0 tokens): total ≈ %.0f tokens · US$%.6f · %d tareas resueltas local primero (ahorro antes de auxiliar).%s", totalTok, totalCost, local, b.String())
}

func countRepeatedWords(s string) int {
	words := tokensFold(s)
	n := 0
	for i := 1; i < len(words); i++ {
		if words[i] == words[i-1] {
			n++
		}
	}
	return n
}

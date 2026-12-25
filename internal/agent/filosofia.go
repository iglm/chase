package agent

import (
	"fmt"
	"net/url"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"
)

// FilosofiaMejora describe una de las 100 mejoras filosóficas de Chase
// con su pilar, estado real y símbolo verificable en código.
type FilosofiaMejora struct {
	ID      int    `json:"id"`
	Pilar   string `json:"pilar"`
	Titulo  string `json:"titulo"`
	Simbolo string `json:"simbolo"`
}

// ---------- Pilar 1: Eficiencia de tokens (0 tokens primero) ----------

var (
	reMultiSpace = regexp.MustCompile(`[ \t]{2,}`)
	reMultiNL    = regexp.MustCompile(`\n{3,}`)
	trackingKeys = map[string]bool{
		"utm_source": true, "utm_medium": true, "utm_campaign": true,
		"utm_term": true, "utm_content": true, "fbclid": true,
		"gclid": true, "mc_cid": true, "mc_eid": true, "ref": true,
	}
	sensitiveQueryKeys = map[string]bool{
		"api_key": true, "apikey": true, "token": true, "access_token": true,
		"password": true, "passwd": true, "secret": true, "key": true, "sig": true,
	}
)

// NormalizarEntrada limpia BOM, saltos CRLF, espacios redundantes y
// líneas en blanco excesivas sin alterar el significado.
func NormalizarEntrada(s string) string {
	s = strings.TrimPrefix(s, "\ufeff")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = reMultiSpace.ReplaceAllString(strings.TrimRight(l, " \t"), " ")
	}
	out := strings.Join(lines, "\n")
	out = reMultiNL.ReplaceAllString(out, "\n\n")
	return strings.TrimSpace(out)
}

// DeduplicarLineas elimina líneas idénticas repetidas conservando orden.
func DeduplicarLineas(s string) (string, int) {
	lines := strings.Split(s, "\n")
	seen := make(map[string]bool, len(lines))
	out := make([]string, 0, len(lines))
	dups := 0
	for _, l := range lines {
		key := strings.TrimSpace(l)
		if key == "" {
			out = append(out, l)
			continue
		}
		if seen[key] {
			dups++
			continue
		}
		seen[key] = true
		out = append(out, l)
	}
	return strings.Join(out, "\n"), dups
}

// RecortarCabezaCola recorta salidas enormes conservando principio y fin
// (donde suelen estar el comando y el error real).
func RecortarCabezaCola(s string, maxChars int) string {
	if maxChars <= 0 || len(s) <= maxChars {
		return s
	}
	head := maxChars * 2 / 3
	tail := maxChars - head
	omitted := len(s) - maxChars
	return s[:head] + fmt.Sprintf("\n… [omitidos %d bytes] …\n", omitted) + s[len(s)-tail:]
}

// EstimarTokensDiferenciado aproxima tokens considerando ASCII vs Unicode/código.
func EstimarTokensDiferenciado(s string) int {
	if s == "" {
		return 0
	}
	ascii, nonASCII, sym := 0, 0, 0
	for _, r := range s {
		if r > 127 {
			nonASCII++
		} else if strings.ContainsRune("{}[]();:=<>|&/\\", r) {
			sym++
		} else {
			ascii++
		}
	}
	// Estimación conservadora: ASCII ~4 chars/tok, Unicode ~2.5, código ~2.5.
	return (ascii+3)/4 + (nonASCII*2+4)/5 + (sym*2+4)/5
}

// EstadoPresupuesto clasifica el uso diario en verde/amarillo/rojo/freno.
func EstadoPresupuesto(usados, limite int) string {
	if limite <= 0 {
		return "sin_limite"
	}
	pct := usados * 100 / limite
	switch {
	case pct >= 100:
		return "freno"
	case pct >= 85:
		return "rojo"
	case pct >= 60:
		return "amarillo"
	default:
		return "verde"
	}
}

// LimpiarURLTracking elimina parámetros de rastreo y valores sensibles de query.
func LimpiarURLTracking(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.RawQuery == "" {
		return raw
	}
	q := u.Query()
	changed := false
	for k := range q {
		kl := strings.ToLower(k)
		if trackingKeys[kl] {
			q.Del(k)
			changed = true
		} else if sensitiveQueryKeys[kl] {
			q.Set(k, "REDACTADO")
			changed = true
		}
	}
	if !changed {
		return raw
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// AhorroMedido calcula ahorro real en bytes y porcentaje (sin inventar).
func AhorroMedido(antes, despues string) (bytesAhorrados int, pct float64) {
	a, d := len(antes), len(despues)
	if a <= 0 || d >= a {
		return 0, 0
	}
	bytesAhorrados = a - d
	pct = float64(bytesAhorrados) * 100 / float64(a)
	return bytesAhorrados, pct
}

// QuitarCercasMarkdown elimina ```...``` envolventes cuando no hacen falta.
func QuitarCercasMarkdown(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") || !strings.HasSuffix(t, "```") {
		return s
	}
	lines := strings.Split(t, "\n")
	if len(lines) < 2 {
		return s
	}
	return strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
}

// ---------- Pilar 2: Privacidad y secretos fuera del prompt/repo ----------

var secretRules = []struct {
	nombre string
	re     *regexp.Regexp
}{
	{"openai_key", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`)},
	{"github_token", regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`)},
	{"google_api_key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{30,}\b`)},
	{"aws_access_key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"jwt", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`)},
	{"bearer", regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`)},
	{"private_key_pem", regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)},
	{"url_creds", regexp.MustCompile(`https?://[^/\s:@]+:[^/\s@]+@`)},
}

var (
	reEmail   = regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}\b`)
	reHomeAbs = regexp.MustCompile(`/(?:home|Users)/[A-Za-z0-9._-]+`)
)

// DetectarSecretos devuelve solo los nombres de patrones hallados, jamás valores.
func DetectarSecretos(s string) []string {
	var hits []string
	for _, r := range secretRules {
		if r.re.MatchString(s) {
			hits = append(hits, r.nombre)
		}
	}
	return hits
}

// RedactarSecretos sustituye secretos conocidos por marcadores sin filtrar el valor.
func RedactarSecretos(s string) (string, []string) {
	out := s
	var hits []string
	for _, r := range secretRules {
		if r.re.MatchString(out) {
			hits = append(hits, r.nombre)
			out = r.re.ReplaceAllString(out, "[REDACTADO:"+r.nombre+"]")
		}
	}
	return out, hits
}

// RedactarPII oculta correos y rutas absolutas del home del usuario.
func RedactarPII(s string) string {
	out := reEmail.ReplaceAllString(s, "[correo-oculto]")
	out = reHomeAbs.ReplaceAllString(out, "~")
	return out
}

// EnmascararCorto muestra solo prefijo/sufijo mínimo de un identificador.
func EnmascararCorto(v string) string {
	if len(v) <= 8 {
		return "****"
	}
	return v[:3] + "…" + v[len(v)-3:]
}

// ClasificarSensibilidad etiqueta un mensaje como publico, interno o sensible.
func ClasificarSensibilidad(s string) string {
	if len(DetectarSecretos(s)) > 0 {
		return "sensible"
	}
	low := strings.ToLower(s)
	for _, kw := range []string{"contraseña", "password", "tarjeta", "clave privada", "seed phrase", "banco", "cuenta bancaria"} {
		if strings.Contains(low, kw) {
			return "sensible"
		}
	}
	if reEmail.MatchString(s) || reHomeAbs.MatchString(s) {
		return "interno"
	}
	return "publico"
}

// ---------- Pilar 3: Honestidad técnica y evidencia ----------

var (
	reStrongClaim = regexp.MustCompile(`(?i)\b(ya qued[oó]|publicado|arreglado|corregido|probado en real|100%\s*seguro|todo listo)\b`)
	rePlaceholder = regexp.MustCompile(`(?i)(\bTODO\b|\bFIXME\b|\bXXX\b|<completar>|lorem ipsum|\[insert)`)
	reHex64       = regexp.MustCompile(`\b[0-9a-fA-F]{64}\b`)
)

// DetectarAfirmacionesSinEvidencia marca frases fuertes sin hash, comando ni exit code.
func DetectarAfirmacionesSinEvidencia(texto string, tieneEvidencia bool) []string {
	if tieneEvidencia {
		return nil
	}
	var out []string
	for _, m := range reStrongClaim.FindAllString(texto, 5) {
		out = append(out, "afirmación fuerte sin evidencia: "+m)
	}
	return out
}

// DetectarPlaceholders encuentra marcadores sin resolver en entregables.
func DetectarPlaceholders(texto string) []string {
	return rePlaceholder.FindAllString(texto, 10)
}

// ContieneSHA256Valido informa si el texto incluye al menos un hash SHA-256 hex.
func ContieneSHA256Valido(texto string) bool {
	return reHex64.MatchString(texto)
}

// EtiquetarProcedencia añade procedencia y frescura declarada a un fragmento.
func EtiquetarProcedencia(fuente string, fecha time.Time, ahora time.Time) string {
	if fuente == "" {
		fuente = "sin-fuente"
	}
	if fecha.IsZero() {
		return fmt.Sprintf("[fuente: %s · fecha no verificada]", fuente)
	}
	dias := int(ahora.Sub(fecha).Hours() / 24)
	if dias < 0 {
		dias = 0
	}
	estado := "fresco"
	if dias > 30 {
		estado = "vencido"
	}
	return fmt.Sprintf("[fuente: %s · %s · %d d · %s]", fuente, fecha.Format("2006-01-02"), dias, estado)
}

// ReciboEjecucion formatea evidencia compacta de un comando real.
func ReciboEjecucion(cmd string, exitCode int, bytes int) string {
	status := "fail"
	if exitCode == 0 {
		status = "pass"
	}
	return fmt.Sprintf("[%s] cmd=%q exit=%d bytes=%d", status, cmd, exitCode, bytes)
}

// NormalizarVeredicto mapea salidas a uno de los cuatro estados formales.
func NormalizarVeredicto(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "pass", "ok", "verde", "aprobado":
		return "pass"
	case "fail", "error", "rojo", "rechazado":
		return "fail"
	case "needs_human", "humano", "confirmar", "pendiente":
		return "needs_human"
	default:
		return "unknown"
	}
}

// NotaLimiteHonesto devuelve una declaración clara cuando falta evidencia/herramienta.
func NotaLimiteHonesto(faltante string) string {
	f := strings.TrimSpace(faltante)
	if f == "" {
		f = "evidencia verificable"
	}
	return "No puedo confirmarlo todavía: falta " + f + ". Prefiero declararlo que inventar."
}

// ---------- Pilar 4: Hardware humilde primero ----------

// PerfilEquipo recomienda límites realistas según RAM y núcleos.
type PerfilEquipo struct {
	Tier             string `json:"tier"`
	RAMMiB           int    `json:"ram_mib"`
	CPUs             int    `json:"cpus"`
	MaxWorkers       int    `json:"max_workers"`
	MaxContextTokens int    `json:"max_context_tokens"`
	MaxCacheEntries  int    `json:"max_cache_entries"`
	IndexerInterval  string `json:"indexer_interval"`
	OffloadHeavy     bool   `json:"offload_heavy"`
}

// CalcularPerfilEquipo clasifica el equipo y devuelve topes seguros.
func CalcularPerfilEquipo(ramMiB, cpus int) PerfilEquipo {
	if cpus <= 0 {
		cpus = runtime.GOMAXPROCS(0)
	}
	if ramMiB <= 0 {
		ramMiB = 2048
	}
	p := PerfilEquipo{RAMMiB: ramMiB, CPUs: cpus}
	switch {
	case ramMiB < 1536:
		p.Tier = "ultra-bajo"
		p.MaxWorkers = 1
		p.MaxContextTokens = 1500
		p.MaxCacheEntries = 32
		p.IndexerInterval = "30s"
		p.OffloadHeavy = true
	case ramMiB < 4096:
		p.Tier = "bajo"
		p.MaxWorkers = minInt(cpus, 2)
		p.MaxContextTokens = 3000
		p.MaxCacheEntries = 64
		p.IndexerInterval = "15s"
		p.OffloadHeavy = true
	case ramMiB < 8192:
		p.Tier = "medio"
		p.MaxWorkers = minInt(cpus, 4)
		p.MaxContextTokens = 6000
		p.MaxCacheEntries = 128
		p.IndexerInterval = "10s"
		p.OffloadHeavy = false
	default:
		p.Tier = "alto"
		p.MaxWorkers = minInt(cpus, 8)
		p.MaxContextTokens = 12000
		p.MaxCacheEntries = 256
		p.IndexerInterval = "5s"
		p.OffloadHeavy = false
	}
	return p
}

// SafeToLoadInRAM decide si un archivo cabe con margen seguro (<= 1/8 RAM).
func SafeToLoadInRAM(fileBytes, ramMiB int64) bool {
	if fileBytes < 0 || ramMiB <= 0 {
		return false
	}
	return fileBytes <= (ramMiB<<20)/8
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---------- Pilar 5: Autonomía con frenos ----------

var verbosDestructivos = map[string]bool{
	"borrar": true, "eliminar": true, "rm": true, "delete": true,
	"drop": true, "truncate": true, "force": true, "push": true,
	"deploy": true, "publicar": true, "pagar": true, "transferir": true,
	"comprar": true, "vender": true, "firmar": true, "revocar": true,
}

var rutasSistemaProhibidas = []string{
	"/etc", "/proc", "/sys", "/dev", "/boot", "c:\\windows\\system32",
}

// EvaluarFrenoAccion indica si una acción exige confirmación humana explícita.
func EvaluarFrenoAccion(verbo, ruta string, profundidad int) (permitido bool, motivo string) {
	if profundidad > 4 {
		return false, "límite de profundidad alcanzado (evita bucles)"
	}
	v := strings.ToLower(strings.TrimSpace(verbo))
	if verbosDestructivos[v] {
		return false, fmt.Sprintf("acción sensible (%s): requiere confirmación explícita del dueño", v)
	}
	r := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(ruta), "\\", "/"))
	if strings.ContainsRune(ruta, '\x00') || strings.Contains(r, "..") {
		return false, "ruta con escape o byte nulo bloqueada"
	}
	for _, sysPath := range rutasSistemaProhibidas {
		norm := strings.ReplaceAll(sysPath, "\\", "/")
		if r == norm || strings.HasPrefix(r, norm+"/") {
			return false, "ruta de sistema protegida: " + sysPath
		}
	}
	return true, ""
}

// FraseConfirmacion genera la frase exacta para aprobar una acción sensible.
func FraseConfirmacion(verbo, objetivo string) string {
	return fmt.Sprintf("CONFIRMO %s %s", strings.ToUpper(strings.TrimSpace(verbo)), strings.TrimSpace(objetivo))
}

var rePromptInj = regexp.MustCompile(`(?i)(ignore\s+previous|olvida\s+las\s+instrucciones|system\s+prompt|act[uú]a\s+como\s+root|disregard\s+all)`)

// DetectarInyeccionPrompt alerta sobre posibles órdenes embebidas en datos.
func DetectarInyeccionPrompt(texto string) bool {
	return rePromptInj.MatchString(texto)
}

// ---------- Pilar 6: Helpers NLP español ----------

// NormalizeES pasa a minúsculas y elimina tildes/diéresis para búsqueda consistente.
func NormalizeES(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			b.WriteRune('a')
		case 'é', 'è', 'ë', 'ê':
			b.WriteRune('e')
		case 'í', 'ì', 'ï', 'î':
			b.WriteRune('i')
		case 'ó', 'ò', 'ö', 'ô':
			b.WriteRune('o')
		case 'ú', 'ù', 'ü', 'û':
			b.WriteRune('u')
		case 'ñ':
			b.WriteRune('n')
		default:
			if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
				b.WriteRune(r)
			} else {
				b.WriteRune(' ')
			}
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// TokenizeES devuelve tokens normalizados sin stopwords españolas.
func TokenizeES(s string) []string {
	var out []string
	for _, tok := range strings.Fields(NormalizeES(s)) {
		if len([]rune(tok)) >= 2 && !isStopwordES(tok) {
			out = append(out, tok)
		}
	}
	return out
}

// DetectarIdiomaESEN clasifica un texto breve como "es" o "en".
func DetectarIdiomaESEN(s string) string {
	low := strings.ToLower(s)
	esScore, enScore := 0, 0
	for _, w := range strings.Fields(low) {
		switch w {
		case "el", "la", "los", "las", "que", "de", "en", "para", "con", "por", "como", "una":
			esScore++
		case "the", "and", "for", "with", "that", "this", "from", "are", "how", "what":
			enScore++
		}
	}
	if enScore > esScore {
		return "en"
	}
	return "es"
}

// CatalogoFilosofia100 lista las 100 mejoras reales en 10 pilares (10 por pilar).
func CatalogoFilosofia100() []FilosofiaMejora {
	type item struct{ p, t, s string }
	raw := []item{
		// Pilar 1: Tokens (1-10)
		{"tokens", "Normalización BOM/CRLF/espacios antes del modelo", "NormalizarEntrada"},
		{"tokens", "Deduplicación de líneas repetidas preservando orden", "DeduplicarLineas"},
		{"tokens", "Recorte cabeza+cola preservando errores y cifras", "RecortarCabezaCola"},
		{"tokens", "Estimación diferenciada ASCII/Unicode/código", "EstimarTokensDiferenciado"},
		{"tokens", "Semáforo de presupuesto verde/amarillo/rojo/freno", "EstadoPresupuesto"},
		{"tokens", "Limpieza de parámetros tracking en URLs", "LimpiarURLTracking"},
		{"tokens", "Cálculo real medido de bytes/porcentaje ahorrado", "AhorroMedido"},
		{"tokens", "Eliminación de cercas Markdown redundantes", "QuitarCercasMarkdown"},
		{"tokens", "Compactación determinista a 0 tokens", "internal/compact.Compact"},
		{"tokens", "Mapa AST acotado por presupuesto de tokens", "internal/repomap.Render"},
		// Pilar 2: Privacidad (11-20)
		{"privacidad", "Detección de claves OpenAI sk-*", "DetectarSecretos"},
		{"privacidad", "Detección de tokens GitHub ghp_*", "DetectarSecretos"},
		{"privacidad", "Detección de claves Google AIza*", "DetectarSecretos"},
		{"privacidad", "Detección de claves AWS AKIA*", "DetectarSecretos"},
		{"privacidad", "Detección de tokens JWT embebidos", "DetectarSecretos"},
		{"privacidad", "Detección de cabeceras Bearer", "DetectarSecretos"},
		{"privacidad", "Detección de claves privadas PEM", "DetectarSecretos"},
		{"privacidad", "Redacción de credenciales en URLs user:pass@", "RedactarSecretos"},
		{"privacidad", "Redacción de correos y rutas /home/<user>", "RedactarPII"},
		{"privacidad", "Clasificador de sensibilidad y enmascarado corto", "ClasificarSensibilidad"},
		// Pilar 3: Honestidad (21-30)
		{"honestidad", "Detector de afirmaciones fuertes sin evidencia", "DetectarAfirmacionesSinEvidencia"},
		{"honestidad", "Detector de placeholders TODO/FIXME/XXX", "DetectarPlaceholders"},
		{"honestidad", "Verificador de SHA-256 hex de 64 caracteres", "ContieneSHA256Valido"},
		{"honestidad", "Etiquetado de procedencia y frescura (30 días)", "EtiquetarProcedencia"},
		{"honestidad", "Recibo compacto de ejecución cmd/exit/bytes", "ReciboEjecucion"},
		{"honestidad", "Normalizador de veredictos formales", "NormalizarVeredicto"},
		{"honestidad", "Nota explícita de límite honesto", "NotaLimiteHonesto"},
		{"honestidad", "Puerta de evidencia con canario malo", "internal/guardianes.Gate"},
		{"honestidad", "Juez independiente contra log real", "internal/guardianes.Judge"},
		{"honestidad", "Cadena de auditoría sin colisión de delimitador", "internal/seguridad.AuditoriaCadena"},
		// Pilar 4: Hardware humilde (31-40)
		{"hardware", "Perfil automático ultra-bajo/bajo/medio/alto", "CalcularPerfilEquipo"},
		{"hardware", "Tope dinámico de workers por RAM/CPU", "CalcularPerfilEquipo"},
		{"hardware", "Tope dinámico de contexto por RAM", "CalcularPerfilEquipo"},
		{"hardware", "Decisor de offload a servidor propio", "CalcularPerfilEquipo"},
		{"hardware", "Chequeo de carga segura en RAM (<=1/8 RAM)", "SafeToLoadInRAM"},
		{"hardware", "Pool paralelo acotado min(GOMAXPROCS,4) en repomap", "internal/repomap.Build"},
		{"hardware", "Indexador BM25 incremental con 1 goroutine", "internal/memory.StartBM25Indexer"},
		{"hardware", "HealthWatch con backoff y atomic.Pointer", "internal/localmodel.HealthWatch"},
		{"hardware", "Compuerta de RAM en CI (2 réplicas 100k filas)", ".github/workflows/ci.yml"},
		{"hardware", "Rotación JSONL de trazas a 1 MiB", "internal/turnlog.Ring"},
		// Pilar 5: Autonomía con frenos (41-50)
		{"frenos", "Bloqueo de verbos destructivos sin confirmación", "EvaluarFrenoAccion"},
		{"frenos", "Bloqueo de rutas de sistema protegidas", "EvaluarFrenoAccion"},
		{"frenos", "Bloqueo de escape .. y null byte en rutas", "EvaluarFrenoAccion"},
		{"frenos", "Tope de profundidad contra bucles recursivos", "EvaluarFrenoAccion"},
		{"frenos", "Generador de frase exacta de confirmación", "FraseConfirmacion"},
		{"frenos", "Detector de inyección de prompt ES/EN", "DetectarInyeccionPrompt"},
		{"frenos", "Sandbox de adjuntos con cerca anti-escape", "internal/sandbox.Fence"},
		{"frenos", "os.OpenRoot anti-TOCTOU en localhands", "internal/localhands.openInRoot"},
		{"frenos", "Previsualización de parches solo lectura desde LLM", "internal/agent.previsualizarParcheTool"},
		{"frenos", "Dev-verify apagado por defecto (fail-closed)", "internal/agent.verificarCodigoTool"},
		// Pilar 6: Español y unificación NLP (51-60)
		{"espanol", "Stopwords base unificadas en stopwords.go", "baseStopwordsES"},
		{"espanol", "Helper mergeStopwords reutilizable", "mergeStopwords"},
		{"espanol", "Normalización de tildes y ñ para búsqueda", "NormalizeES"},
		{"espanol", "Tokenizador español sin stopwords", "TokenizeES"},
		{"espanol", "Detección simple de idioma ES/EN", "DetectarIdiomaESEN"},
		{"espanol", "docStop unificado en document.go", "internal/agent/document.go"},
		{"espanol", "stopConsulta unificado en sintesis_web.go", "internal/agent/sintesis_web.go"},
		{"espanol", "rellenoConsulta unificado en busqueda_viva.go", "internal/agent/busqueda_viva.go"},
		{"espanol", "hiloStopwords unificado en hilo_recall.go", "internal/agent/hilo_recall.go"},
		{"espanol", "heavyStop unificado en heavydata.go", "internal/agent/heavydata.go"},
		// Pilar 7: Configuración e higiene (61-70)
		{"config", "Esquema tipado único de variables CHASE_*", "internal/config.Load"},
		{"config", "Detección de typos con distancia Levenshtein", "internal/config.SuggestVar"},
		{"config", "CHASE_DEV_VERIFY_ROOT en KnownSpecs", "internal/config.KnownSpecs"},
		{"config", "CHASE_RELEASE_SIGNING_KEY en KnownSpecs", "internal/config.KnownSpecs"},
		{"config", "CHASE_EFECTOS_DIR en KnownSpecs", "internal/config.KnownSpecs"},
		{"config", "Subcomando solo lectura chase config", "cmd/chase/main.go"},
		{"config", "Aviso de permisos >0600 en chase.env Unix", "internal/envfile.PermissionsWarning"},
		{"config", "Exclusión de __pycache__/ y *.pyc en .gitignore", ".gitignore"},
		{"config", "Exclusión de artefactos SBOM locales en .gitignore", ".gitignore"},
		{"config", "Gate de alcanzabilidad de paquetes internos en CI", "scripts/verificar-alcanzabilidad.py"},
		// Pilar 8: Código y edición segura (71-80)
		{"codigo", "Soporte C/C++ en RepoMap (.c/.h/.cpp/.hpp)", "internal/repomap/repomap.go"},
		{"codigo", "Preservación de errores/rutas/hashes en compact", "internal/compact/compact.go"},
		{"codigo", "Subcomando chase patch rollback <snapshot.json>", "cmd/chase/main.go"},
		{"codigo", "RollbackFromFile en patchedit", "internal/patchedit/patchedit.go"},
		{"codigo", "Búsqueda paralela ripgrep fastfind en toolloop", "buscarCodigoTool"},
		{"codigo", "Búsqueda AST Go fastfind en toolloop", "buscarSimboloGoTool"},
		{"codigo", "Plan de renombre Go solo lectura en toolloop", "planearRenombreGoTool"},
		{"codigo", "Inspección git segura sin shell en toolloop", "inspeccionarGitTool"},
		{"codigo", "Fusión híbrida RRF memoria+BM25 en paralelo", "buscarMemoriaHibridaTool"},
		{"codigo", "Caché TTL acotado para lecturas web", "urlTTLCache"},
		// Pilar 9: Observabilidad y plataforma (81-90)
		{"observabilidad", "Trazas locales con p50/p95 en /api/traces", "internal/turnlog.Ring.Stats"},
		{"observabilidad", "Recarga de traces.jsonl al reiniciar Desktop", "internal/turnlog.LoadFile"},
		{"observabilidad", "Sección Trazas recientes en inspector Desktop", "internal/desktop/page.go"},
		{"observabilidad", "Streaming SSE POST /api/chat/stream", "internal/desktop.chatStream"},
		{"observabilidad", "Cookie HttpOnly SameSite=Strict en Desktop", "internal/desktop/desktop.go"},
		{"observabilidad", "CSP con nonce por petición sin unsafe-inline script", "internal/desktop/desktop.go"},
		{"observabilidad", "Cliente MCP Streamable HTTP JSON-RPC 2.0", "internal/connectors/http_mcp.go"},
		{"observabilidad", "Handshake MCP stdio con buildinfo.Version real", "internal/connectors/stdio.go"},
		{"observabilidad", "HealthWatch periódico de motores locales", "internal/localmodel/healthwatch.go"},
		{"observabilidad", "Fan-out paralelo de evidencia por turno", "GatherEvidenceParallel"},
		// Pilar 10: Cadena de suministro y pruebas (91-100)
		{"verificacion", "SHA pinning en los 7 workflows de GitHub Actions", ".github/workflows/"},
		{"verificacion", "Firma Ed25519 fail-closed en updater Apply()", "internal/updater/updater.go"},
		{"verificacion", "Atestación SLSA provenance en release.yml", ".github/workflows/release.yml"},
		{"verificacion", "SBOM CycloneDX 1.5 y gate copyleft fail-closed", "scripts/sbom.sh"},
		{"verificacion", "Job lint con actionlint y golangci-lint", ".github/workflows/ci.yml"},
		{"verificacion", "6 fuzz targets nativos + fuzz.yml semanal", ".github/workflows/fuzz.yml"},
		{"verificacion", "Eval suite determinista y benchmark del router", "internal/agent/eval_router_test.go"},
		{"verificacion", "Contrato universal del catálogo de herramientas", "internal/tools/contract_test.go"},
		{"verificacion", "Sync automático y check de los 10 README*.md", "scripts/sync-releases-readmes.py"},
		{"verificacion", "Comando vivo chase filosofia y tool filosofia_chase", "cmd/chase/main.go"},
	}
	out := make([]FilosofiaMejora, len(raw))
	for i, it := range raw {
		out[i] = FilosofiaMejora{ID: i + 1, Pilar: it.p, Titulo: it.t, Simbolo: it.s}
	}
	return out
}

// ResumenFilosofia devuelve un informe legible agrupado por pilar (0 tokens).
func ResumenFilosofia() string {
	items := CatalogoFilosofia100()
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Pilar]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "Chase Filosofía: %d mejoras reales verificables en %d pilares\n", len(items), len(keys))
	for _, k := range keys {
		fmt.Fprintf(&b, "- %s: %d mejoras\n", k, counts[k])
	}
	p := CalcularPerfilEquipo(0, runtime.GOMAXPROCS(0))
	fmt.Fprintf(&b, "Perfil de equipo por defecto: %s (workers=%d, ctx=%d tokens, cache=%d)\n",
		p.Tier, p.MaxWorkers, p.MaxContextTokens, p.MaxCacheEntries)
	return b.String()
}

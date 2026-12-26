// Package tools is Chase's embedded catalog of safe, local,
// deterministic tools: calculator, unit conversions (including the
// Colombian coffee arroba/carga), dates, percentages, simple and
// compound interest, planting density, fertilizer dose, text
// utilities, SHA-256, UUIDs, generated passwords, JSON, Base64 and
// URL encoding.
//
// Everything here is pure Go standard library, runs in-process and
// costs 0 tokens: no shell, no external scripts, no network, no
// filesystem access. The agent can offer Try() every incoming
// message before spending model tokens; Try only claims a message
// when it clearly matches a tool (a bare arithmetic expression, an
// explicit "convierte…", "sha256 de…", …) and returns ok=false for
// ordinary conversation so the model still gets it. When the intent
// is clear but the data is invalid (division by zero, a broken JSON,
// an unknown unit), Try returns ok=true with a Spanish error message
// instead of letting the model improvise a wrong answer.
//
// The natural-language parser is deliberately basic Spanish/English:
// keyword patterns over accent-folded text, numbers with decimal
// comma or point. It is a fast path, not an NLP engine.
package tools

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Tool describes one embedded tool for catalogs, help text and the
// agent's routing decisions. Every tool in this package is local, so
// CostTokens is always 0 and NeedsNetwork always false; the fields
// exist so the catalog can sit next to network/model tools in one
// uniform listing.
type Tool struct {
	Name         string
	Aliases      []string
	Description  string
	Examples     []string
	CostTokens   int
	NeedsNetwork bool
}

// catalogCache is built once (0.38): the catalog is immutable
// program data, rebuilding it (with fresh alias/example slices)
// on every help/status/validation call was pure garbage in
// long-lived processes.
var (
	catalogOnce  sync.Once
	catalogCache []Tool
)

// Catalog returns the full list of embedded tools, built once and
// cached; each call returns a deep-enough copy (slice + aliases +
// examples) so callers may sort/filter/mutate without poisoning
// the cache, without rebuilding the catalog itself.
func Catalog() []Tool {
	catalogOnce.Do(func() { catalogCache = buildCatalog() })
	out := make([]Tool, len(catalogCache))
	for i, t := range catalogCache {
		t.Aliases = append([]string(nil), t.Aliases...)
		t.Examples = append([]string(nil), t.Examples...)
		out[i] = t
	}
	return out
}

func buildCatalog() []Tool {
	src := catalog
	out := make([]Tool, 0, len(src)+30)
	for _, t := range src {
		t.Aliases = append([]string(nil), t.Aliases...)
		t.Examples = append([]string(nil), t.Examples...)
		out = append(out, t)
	}
	for _, u := range UniversalCatalog() {
		out = append(out, Tool{Name: u.Name, Aliases: []string{u.Name}, Description: u.Description, Examples: []string{u.Example}})
	}
	for _, u := range AdvancedCatalog() {
		out = append(out, Tool{Name: u.Name, Aliases: []string{u.Name}, Description: u.Description, Examples: []string{u.Example}})
	}
	out = append(out, AuxiliaryLocalCatalog()...)
	out = append(out, Expansion60Catalog()...)
	out = append(out, Oleadas234Catalog()...)
	out = append(out, Oleada5Catalog()...)
	out = append(out, Oleada6Catalog()...)
	out = append(out, Oleada7Catalog()...)
	out = append(out, Oleada8Catalog()...)
	out = append(out, Oleada9Catalog()...)
	out = append(out, ZeroAIExtraCatalog()...)
	out = append(out, LocalPowerSuiteCatalog()...)
	out = append(out, WiredSuiteCatalog()...)
	out = append(out, BlueprintSuiteCatalog()...)
	out = append(out, PolyglotGoSuiteCatalog()...)
	out = append(out, Wave20SuiteCatalog()...)
	out = append(out, Tool{Name: "catalogo-maestro-120", Aliases: []string{"catalogo-120", "herramientas 120"}, Description: "120 herramientas deterministas en Go en 12 familias (contexto, decisión, búsqueda local, código, datos, documentos, tiempo, finanzas, salud referencia, viajes, aprendizaje, seguridad), despacho por nombre explícito «nombre: datos», 0 tokens. Escribe «catalogo-120» para la lista completa.", Examples: []string{"catalogo-120", "matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10"}})
	out = append(out,
		Tool{Name: "chase-negocios", Aliases: []string{"valor ganado", "ruta crítica", "kpi", "pareto", "rfm", "punto de equilibrio", "salud del proyecto"},
			Description: "Chase Negocios local y libre, 0 tokens: ruta crítica CPM con holguras, PERT, valor ganado (CPI/SPI/EAC/VAC), salud de proyecto con reglas visibles, KPIs con fórmula segura y semáforo, Pareto/ABC, RFM desde CSV pegado, punto de equilibrio y margen. Sin inventar datos: división por cero o variable ausente = sin_dato declarado.",
			Examples:    []string{"valor ganado: bac=100 pv=50 ev=40 ac=50", "ruta crítica: permiso:3; obra:5>permiso; apertura:1>obra", "kpi margen_bruto_pct ingreso=1000 costo=700", "pareto: cafe=80 panela=15 cacao=5"}},
		Tool{Name: "chase-trading-analitico-paper", Aliases: []string{"correlación", "franja de trading", "calendario económico", "línea base ar"},
			Description: "Trading analítico paper, 0 tokens: correlación Pearson/Spearman, franjas operar/precaución/no operar desde el calendario que el usuario carga (sin scraping ni eventos inventados) y línea base AR(p) honesta con intervalo y error walk-forward (no es ARIMA completo). Solo análisis/paper/registro: cero dinero real, cero promesas de ganancia.",
			Examples:    []string{"correlación: 1 2 3 4 5 | 2 4 6 8 10", "franja de trading XAUUSD", "línea base ar: 100 101 102 … (21+ precios)"}},
		Tool{Name: "gestion", Aliases: []string{"contabilidad", "cuentas por cobrar", "cuentas por pagar", "balance del mes", "caficultores", "ficha de contacto"},
			Description: "Gestión general local, 0 tokens: contabilidad de finca o cualquier negocio (ingresos, gastos, categorías, lote/centro de costo, cuentas por cobrar/pagar con abonos, balance devengado y de caja, flujo por periodo, exportable CSV/JSON), notas de gestión con etiquetas y recordatorios, y contactos de cualquier tipo (caficultor, cliente, proveedor) con fincas/lotes, visitas, historial y compromisos. Datos locales por usuario con respaldo zip sha256 y restauración validada. Se usa en el chat en palabras ordinarias o vía herramienta_gestion del modelo; no se prueba desde el desktop porque necesita identidad de usuario.",
			Examples:    []string{"gestion: vendí café por 2 millones en el lote 3", "gestion: me deben 500 mil de la cosecha", "gestion: balance de este mes", "gestion: mis caficultores"}},
		Tool{Name: "ciencia-datos", Aliases: []string{"ciencia de datos", "estadistica inferencial", "prueba t", "anova", "chi-cuadrado", "serie de tiempo", "mapa idw", "diagrama de caja"},
			Description: "Ciencia de datos local, 0 tokens: prueba t (Welch/Student/pareada), ANOVA, chi-cuadrado, intervalos de confianza y regresión múltiple con p; series de tiempo con remuestreo, estacionalidad y pronóstico con intervalo; lote geo (área/perímetro/centroide) y mapa IDW de suelos; caja de Tukey y barras agrupadas/PNG. Despacho explícito «ciencia-datos: …» o herramientas del modelo analizar_tabla/prueba_estadistica/serie_tiempo/geo_finca/graficar_datos con adjuntos.",
			Examples:    []string{"ciencia-datos: prueba t: A: 10 12 11 13; B: 14 15 13 16", "ciencia-datos: anova: A: 10 12 11; B: 14 15 13; C: 9 10 11", "ciencia-datos: chi-cuadrado: 10 20; 30 40", "ciencia-datos: serie: 2026-01-01=10 2026-02-01=12 2026-03-01=11 pronostica 2 mensual"}},
	)
	return out
}

// Counts is the honest tool count, computed from the real
// catalogs — never a hard-coded figure. Catalog() holds Entries
// entries; one of them (catalogo-maestro-120) dispatches the
// Master sub-tools by name, so the callable named tools are
// Named = Entries - 1 + Master - Overlaps (today 252 named over
// 133 entries). Help and status quote this, and
// readme_count_test.go pins README to the same numbers.
type Counts struct {
	Entries  int // len(Catalog())
	Master   int // len(MasterCatalog120())
	Overlaps int // master names already present in Catalog()
	Named    int // callable named tools: Entries-1+Master-Overlaps
}

// ToolCounts computes Counts from the live catalogs.
func ToolCounts() Counts {
	cat := Catalog()
	master := MasterCatalog120()
	names := make(map[string]bool, len(cat))
	for _, t := range cat {
		names[t.Name] = true
	}
	overlaps := 0
	for _, m := range master {
		if names[m.Name] {
			overlaps++
		}
	}
	return Counts{
		Entries:  len(cat),
		Master:   len(master),
		Overlaps: overlaps,
		Named:    len(cat) - 1 + len(master) - overlaps,
	}
}

// CountLineES is the one-line honest count for help/status.
func CountLineES() string {
	c := ToolCounts()
	return "🧰 " + itoa(c.Named) + " herramientas nombradas invocables (" +
		itoa(c.Entries) + " entradas en el catálogo; el maestro despacha " +
		itoa(c.Master) + " por nombre), locales a 0 tokens."
}

// CountLineEN is CountLineES in English.
func CountLineEN() string {
	c := ToolCounts()
	return "🧰 " + itoa(c.Named) + " callable named tools (" +
		itoa(c.Entries) + " catalog entries; the master dispatches " +
		itoa(c.Master) + " by name), local at 0 tokens."
}

func itoa(n int) string { return strconv.Itoa(n) }

var catalog = []Tool{
	{
		Name:        "calculadora",
		Aliases:     []string{"calculator", "calcular", "cuanto es", "cuánto es", "how much is"},
		Description: "Calculadora segura: + - * / % ^, paréntesis, raíz, sqrt, abs, ln, log10, sen/cos/tan (grados), pi. Sin shell ni eval.",
		Examples:    []string{"2+2", "cuánto es (15+5)*3", "raíz de 144", "sqrt(2)^2"},
	},
	{
		Name:        "conversiones",
		Aliases:     []string{"convertir", "convierte", "convert", "unidades", "units"},
		Description: "Conversión de unidades: longitud, masa (incluye arroba = 12,5 kg y carga de café = 125 kg), volumen, temperatura y área (incluye hectárea y fanegada = 6.400 m²).",
		Examples:    []string{"convierte 5 km a millas", "10 arrobas a kg", "convert 100 f to c", "2 hectáreas en fanegadas"},
	},
	{
		Name:        "fechas",
		Aliases:     []string{"dates", "dias entre", "días entre", "days between"},
		Description: "Días entre dos fechas, día de la semana de una fecha, sumar/restar días a una fecha y días que faltan para una fecha.",
		Examples:    []string{"días entre 2026-01-01 y 2026-02-01", "qué día es 2026-12-25", "suma 30 días a 2026-12-15"},
	},
	{
		Name:        "porcentaje",
		Aliases:     []string{"percent", "percentage", "%"},
		Description: "Porcentaje de una cantidad, qué porcentaje es una parte del total, aumento y descuento porcentual.",
		Examples:    []string{"15% de 200", "qué porcentaje es 30 de 200", "200 con 15% de descuento"},
	},
	{
		Name:        "interes-simple",
		Aliases:     []string{"interés simple", "simple interest"},
		Description: "Interés simple: capital, tasa anual y plazo en años o meses; devuelve interés y total.",
		Examples:    []string{"interés simple de 1000000 al 12% anual por 2 años"},
	},
	{
		Name:        "interes-compuesto",
		Aliases:     []string{"interés compuesto", "compound interest"},
		Description: "Interés compuesto anual: capital, tasa anual y plazo en años o meses; devuelve interés y total.",
		Examples:    []string{"interés compuesto de 1000000 al 12% anual por 2 años"},
	},
	{
		Name:        "densidad-siembra",
		Aliases:     []string{"densidad de siembra", "planting density", "plantas por hectárea"},
		Description: "Plantas por hectárea según distancia entre surcos y entre plantas (cuadro o tresbolillo).",
		Examples:    []string{"densidad de siembra 1,5 x 1 m", "densidad tresbolillo a 2 m"},
	},
	{
		Name:        "dosis-fertilizante",
		Aliases:     []string{"dosis de fertilizante", "fertilizer dose", "bultos por hectárea"},
		Description: "Dosis en kg/ha llevada a kilos totales y bultos para un área, o a gramos por planta según densidad.",
		Examples:    []string{"dosis 200 kg/ha en 2 hectáreas", "dosis 200 kg/ha con 5000 plantas/ha"},
	},
	{
		Name:        "regla-de-tres",
		Aliases:     []string{"regla de 3", "rule of three"},
		Description: "Regla de tres simple directa: si a equivale a b, cuánto equivale c.",
		Examples:    []string{"regla de tres: 5 kg cuestan 20000, cuánto cuestan 8"},
	},
	{
		Name:        "promedio",
		Aliases:     []string{"average", "media"},
		Description: "Promedio (media aritmética) de una lista de números.",
		Examples:    []string{"promedio de 10, 20 y 30"},
	},
	{
		Name:        "texto",
		Aliases:     []string{"text", "contar palabras", "word count", "mayúsculas", "uppercase"},
		Description: "Contar palabras/caracteres, pasar a mayúsculas, minúsculas o título e invertir un texto.",
		Examples:    []string{"cuenta palabras: hola mundo cruel", "mayúsculas: hola mundo"},
	},
	{
		Name:        "hash-sha256",
		Aliases:     []string{"sha256", "hash"},
		Description: "Hash SHA-256 (hexadecimal) de un texto.",
		Examples:    []string{"sha256 de hola mundo"},
	},
	{
		Name:        "uuid",
		Aliases:     []string{"guid", "identificador único"},
		Description: "Genera un UUID versión 4 aleatorio (crypto/rand).",
		Examples:    []string{"genera un uuid"},
	},
	{
		Name:        "contrasena",
		Aliases:     []string{"contraseña", "password", "clave segura"},
		Description: "Genera una contraseña aleatoria segura (crypto/rand), 16 caracteres por defecto, entre 8 y 128.",
		Examples:    []string{"genera una contraseña de 20 caracteres"},
	},
	{
		Name:        "json",
		Aliases:     []string{"json válido", "formatear json", "validate json"},
		Description: "Valida, formatea (indentado) o minifica un JSON.",
		Examples:    []string{`json válido: {"a":1}`, `formatea json: {"a":1}`},
	},
	{
		Name:        "base64",
		Aliases:     []string{"b64"},
		Description: "Codifica y decodifica Base64 (estándar, con relleno).",
		Examples:    []string{"base64 codifica hola mundo", "decodifica base64 aG9sYQ=="},
	},
	{
		Name:        "url",
		Aliases:     []string{"url encode", "url decode", "codificar url"},
		Description: "Codifica y decodifica texto para URL (percent-encoding, espacio como +).",
		Examples:    []string{"url encode hola mundo", "url decode hola+mundo"},
	},
	{
		Name:        "encadenamiento-multi-paso",
		Aliases:     []string{"multi-step chaining", "calculo encadenado", "vpn", "regresion", "credito cuotas"},
		Description: "Problemas serios multi-paso resueltos encadenando herramientas locales sin modelo, con cada paso y su verificación: finanzas (crédito en cuotas, VPN, tasa real de Fisher, equilibrio, flujo de caja, matriz de utilidad, depreciación, recolectores, precio por carga), regresión y estadística (mínimos cuadrados, binomial, AUDPC, programación lineal) y dosis/café (nutrientes→fuentes→bultos→costo, densidad→mortalidad→resiembra, cereza→cargas→ingreso, broca, dilución, riego, secado, intercalado, lote trapezoidal, tanque de aplicación, conversión múltiple). Solo reclama el mensaje si todos los datos están presentes.",
		Examples:    []string{"crédito de 18000000 en 36 cuotas mensuales al 1.4% mensual, calcula cuota, total e intereses", "x=[1200, 1400, 1600], y=[18, 22, 27], ajusta por mínimos cuadrados y predice a 1700"},
	},
}

// maxInputRunes caps every tool input. These are chat-sized helpers,
// not document processors; anything bigger belongs to the model or a
// dedicated package.
const maxInputRunes = 8000

// Try attempts to answer text with a local tool. It returns the
// answer (or a Spanish error message when the intent was clear but
// the data invalid) and true, or "", false when no tool clearly
// matches and the caller should fall through to the model.
func Try(text string) (string, bool) { return TryIn(text, "") }

// TryIn is Try plus safe file inspection rooted at allowedRoot.
func TryIn(text, allowedRoot string) (ans string, matched bool) {
	defer func() {
		if r := recover(); r != nil {
			ans = "No pude ejecutar la herramienta local por un error interno recuperado."
			matched = true
			_ = r
		}
	}()
	orig := strings.TrimSpace(text)
	if orig == "" || len([]rune(orig)) > maxInputRunes {
		return "", false
	}
	// A leading "¿"/"¡" is sentence punctuation, not part of the
	// command: "¿cuánto es 2+2?" and "¡genera un uuid!" must match
	// the same handlers as the bare forms. Strip it (and any spaces
	// after it) before matching. Only the message-initial marks go;
	// a "¿" inside a payload ("mayúsculas: ¿hola") stays.
	orig = strings.TrimLeft(orig, "¿¡ ")
	if orig == "" {
		return "", false
	}
	// Two views of the message, rune-aligned at the start:
	//   - trimmed, for matching: trailing sentence punctuation
	//     ("?", "!", ".") removed, so exact/anchored patterns work.
	//   - payload, handed to handlers as orig: trailing "?" and "!"
	//     removed, but a final "." KEPT. The period is content for
	//     payload tools ("sha256 de hola." hashes "hola.", not
	//     "hola"; "mayúsculas: hola mundo." keeps its period), so it
	//     must not be mutilated here. Handlers whose payload cannot
	//     contain a final period (calculator, JSON, Base64 decode)
	//     trim it themselves. folded is fold(trimmed), a rune-prefix
	//     of payload, so payloadAfter indices still line up.
	trimmed := stripSentenceEnd(orig, true)
	payload := stripSentenceEnd(orig, false)
	if trimmed == "" {
		return "", false
	}
	folded := fold(trimmed)

	// Mención conversacional sin slots (frente 5, corpus dorado
	// negativo): «qué opinas de X», «háblame de X» es conversación
	// para el modelo, no un comando; ninguna herramienta la
	// secuestra por el solo nombre.
	if opinionMentionRe.MatchString(folded) {
		return "", false
	}

	// Descubrimiento/ayuda (ayuda.go): «herramientas» por
	// categorías sin volcar el catálogo, ficha por nombre, búsqueda
	// por tema y sugerencia ante typo sin ejecutar. Va primero
	// porque «herramienta <nombre>»/«ayuda <nombre>» no deben caer
	// en un despachador por el solo nombre; sus formas exactas no
	// capturan las listas completas («herramientas 120/nuevas/
	// avanzadas») ni la conversación ordinaria.
	if out, ok := tryAyudaHerramientas(payload, folded); ok {
		return out, true
	}

	// Multi-step chains first: a complete serious problem (loan,
	// regression, dose→bags→cost…) must be chained whole, never
	// partially claimed by a single-step tool below. tryChain only
	// claims when every input it needs is present.
	// Explicit keyword tools next: their payloads may contain
	// numbers, operators or JSON that must not reach the calculator.
	if out, ok := tryCienciaDatos(payload, folded); ok {
		return out, true
	}
	if out, ok := tryGestion(payload, folded); ok {
		return out, true
	}
	if out, ok := tryZeroAIExtra(payload, folded, allowedRoot); ok {
		return out, true
	}
	if out, ok := tryLocalPowerSuite(payload, folded); ok {
		return out, true
	}
	if out, ok := tryWiredSuite(payload, folded); ok {
		return out, true
	}
	if out, ok := tryBlueprintSuite(payload, folded); ok {
		return out, true
	}
	if out, ok := tryPolyglotGoSuite(payload, folded); ok {
		return out, true
	}
	if out, ok := tryWave20Suite(payload, folded); ok {
		return out, true
	}
	if out, ok := tryOleadas234(payload, folded); ok {
		return out, true
	}
	if out, ok := tryOleada5(payload, folded); ok {
		return out, true
	}
	if out, ok := tryOleada6(payload, folded); ok {
		return out, true
	}
	if out, ok := tryOleada7(payload, folded); ok {
		return out, true
	}
	if out, ok := tryOleada8(payload, folded); ok {
		return out, true
	}
	if out, ok := tryOleada9(payload, folded); ok {
		return out, true
	}
	if out, ok := TryAuxiliaryLocal(payload, allowedRoot); ok {
		return out, true
	}
	if out, ok := tryChain(payload, folded); ok {
		return out, true
	}
	// Chase Negocios + Trading analítico paper (M-316): intenciones
	// claras en español natural, antes que herramientas genéricas
	// que podrían reclamar los números sueltos.
	if out, ok := tryBizTrading(payload, folded); ok {
		return out, true
	}
	if out, ok := TryExpansion60(payload); ok {
		return out, true
	}
	if out, ok := TryMasterCatalog120(payload, allowedRoot); ok {
		return out, true
	}
	if out, ok := TryAdvancedSuite(payload, allowedRoot); ok {
		return out, true
	}
	if out, ok := TryUniversal(payload, allowedRoot); ok {
		return out, true
	}
	for _, h := range []func(string, string) (string, bool){
		tryUUID, tryPassword, tryHash, tryBase64, tryURL, tryJSON, tryText,
		tryDates, tryAgro, tryInterest, tryPercent, tryConvert,
		tryRuleOfThree, tryAverage, tryCalc,
	} {
		if out, ok := h(payload, folded); ok {
			return out, true
		}
	}
	return "", false
}

// opinionMentionRe: pregunta de opinión o charla sobre un tema,
// sin comando ni slots. El registro único lo declara negativo
// dorado para toda herramienta.
var opinionMentionRe = regexp.MustCompile(`^(que opinas|que piensas|opinion sobre|(hablame|cuentame|que sabes|explicame)( de| del| sobre)?)\b`)

// stripSentenceEnd removes trailing sentence punctuation. With
// stripPeriod it also removes final periods (the matching view);
// without it the final period survives (the payload view). A
// trailing "!" is sentence punctuation ("¡genera un uuid!") unless
// it follows a digit or ")" where it is factorial ("5!").
func stripSentenceEnd(s string, stripPeriod bool) string {
	cutset := "?¿¡ "
	if stripPeriod {
		cutset = "?¿¡. "
	}
	s = strings.TrimRight(s, cutset)
	if strings.HasSuffix(s, "!") {
		r := []rune(s)
		if len(r) < 2 || (r[len(r)-2] < '0' || r[len(r)-2] > '9') && r[len(r)-2] != ')' {
			s = strings.TrimRight(s, "! ")
		}
	}
	return s
}

// fold lowercases and strips accents rune by rune, preserving the
// rune count so indices into the folded text map 1:1 onto the
// original runes. That lets handlers match on folded text while
// slicing payloads (hash input, JSON, …) out of the original.
func fold(s string) string {
	r := []rune(s)
	for i, c := range r {
		r[i] = foldRune(c)
	}
	return string(r)
}

func foldRune(c rune) rune {
	c = unicode.ToLower(c)
	switch c {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	}
	return c
}

// payloadAfter returns the part of orig that follows the first
// occurrence of keyword in folded (both rune-indexed), skipping a
// separating colon and spaces. ok=false when keyword is absent.
func payloadAfter(orig, folded, keyword string) (string, bool) {
	idx := strings.Index(folded, keyword)
	if idx < 0 {
		return "", false
	}
	origRunes := []rune(orig)
	start := len([]rune(folded[:idx])) + len([]rune(keyword))
	if start > len(origRunes) {
		return "", false
	}
	rest := strings.TrimSpace(string(origRunes[start:]))
	rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	return rest, true
}

// Number patterns for folded text. Spanish thousands grouping with
// '.' ("1.000.000", "1.000.000,25") must tokenize as ONE number:
// a plain `\d+(?:[.,]\d+)?` would read "1.000.000" as 1000 followed
// by 000, silently corrupting every numbersIn consumer (interest
// capital, rule of three, averages, day counts). English grouping
// with ',' is accepted only with two or more groups
// ("1,000,000") or a '.' decimal ("1,000.25"), so a lone Spanish
// decimal comma keeps its meaning ("3,500" is 3,5, not 3500).
// parseNumber gives the grouped forms their value.
const (
	numberPattern         = `(?:-?\d{1,3}(?:\.\d{3})+(?:,\d+)?|-?\d{1,3}(?:,\d{3}){2,}(?:\.\d+)?|-?\d{1,3}(?:,\d{3})+\.\d+|-?\d+(?:[.,]\d+)?)`
	unsignedNumberPattern = `(?:\d{1,3}(?:\.\d{3})+(?:,\d+)?|\d{1,3}(?:,\d{3}){2,}(?:\.\d+)?|\d{1,3}(?:,\d{3})+\.\d+|\d+(?:[.,]\d+)?)`
)

var numberRe = regexp.MustCompile(numberPattern)

var thousandsDotRe = regexp.MustCompile(`^-?\d{1,3}(?:\.\d{3})+$`)

// parseNumber parses "3,5", "3.5", "1.000.000,25" (ES) and
// "1,000,000.25" (EN): when both separators appear the last one is
// the decimal mark; a lone comma is decimal; a lone point is decimal.
func parseNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	hasDot := strings.Contains(s, ".")
	hasComma := strings.Contains(s, ",")
	switch {
	case hasDot && hasComma:
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(s, ".", "")
			s = strings.Replace(s, ",", ".", 1)
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case hasDot && thousandsDotRe.MatchString(s):
		// "1.000.000" with no decimal comma: Spanish thousands.
		s = strings.ReplaceAll(s, ".", "")
	case hasComma:
		if strings.Count(s, ",") > 1 {
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.Replace(s, ",", ".", 1)
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// numbersIn extracts every number in folded text, in order.
func numbersIn(folded string) []float64 {
	var out []float64
	for _, m := range numberRe.FindAllString(folded, -1) {
		if v, ok := parseNumber(m); ok {
			out = append(out, v)
		}
	}
	return out
}

// nonFiniteMsg is the shared error for a computation whose result
// overflowed to ±Inf or went NaN. Handlers return it with ok=true
// (the intent was clear, the numbers were not usable) instead of
// dressing "+Inf"/"NaN" up as an answer.
const nonFiniteMsg = "Ese cálculo da un resultado no finito (demasiado grande o demasiado pequeño); revisa los números."

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// formatNumber renders v Spanish-style: '.' thousands, ',' decimal,
// at most 10 decimal places, trailing zeros trimmed. Very large or
// tiny magnitudes fall back to scientific notation with comma.
// A non-finite v never renders as a plausible number: handlers are
// expected to check isFinite and return nonFiniteMsg first, and
// this is the last line of defense if one forgets.
func formatNumber(v float64) string {
	if !isFinite(v) {
		return "un valor no finito"
	}
	if v == 0 {
		return "0"
	}
	av := math.Abs(v)
	if av >= 1e15 || av < 1e-9 {
		s := strconv.FormatFloat(v, 'g', 10, 64)
		return strings.Replace(s, ".", ",", 1)
	}
	// Shortest round-trip form first: a total like 23038519.10 is
	// stored as 23038519.1000000015 in binary, and fixed 10-decimal
	// formatting would print that noise in Spanish totals
	// ("23.038.519,1000000015"). Only genuinely long fractions
	// (1/3) fall back to 10 decimals.
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 && len(s)-i-1 > 10 {
		s = strconv.FormatFloat(v, 'f', 10, 64)
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if fracPart != "" {
		b.WriteByte(',')
		b.WriteString(fracPart)
	}
	return b.String()
}

// roundTo rounds v to the given decimal places, for display values
// like plant density where ten decimals would be noise.
func roundTo(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

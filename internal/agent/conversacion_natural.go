package agent

// Conversación natural (queja real de Lucas, 2026-12-17): Chase
// parecía un buscador de resultados y no se podía hablar con él.
// Ejemplo: «como te cambio de roveesor.de api?» respondió una
// frase genérica de verificación del protocolo interno, y hasta
// «hola parce, como vas hoy?» caía en plantilla de hueco.
//
// Causas raíz cazadas:
//  1. promptfix inyectaba el protocolo estructurado (Objetivo /
//     Contexto / Restricciones / Salida / Verificación) en TODA
//     pregunta abierta; el modelo pequeño repetía una línea.
//  2. La intención de cambio de proveedor no toleraba typos ni
//     la forma «cómo te cambio de…?».
//  3. honestyGuard + evidenceLoop convertían charla en búsqueda
//     fallida con hueco declarado.
//  4. El catálogo de herramientas y el bloque Pensamientos de
//     tres líneas metían ruido en cada turno de charla.
//
// Regla nueva: la charla natural va al modelo con personalidad,
// hilo y sin protocolo; las plantillas quedan para tareas.

import (
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/model"
)

// --- Intención de proveedor con typos -----------------------------

var providerTypoTokens = map[string]string{
	"roveesor": "proveedor", "provedor": "proveedor",
	"probeedor": "proveedor", "proveedro": "proveedor",
	"proovedor": "proveedor", "proveedoor": "proveedor",
	"proovedores": "proveedores", "provedores": "proveedores",
	"appi": "api", "apii": "api", "aapi": "api",
	"cambair": "cambiar", "canbiar": "cambiar", "cambairme": "cambiarme",
	"canbio": "cambio", "cambias": "cambiar", "cambie": "cambiar",
	"openruter": "openrouter", "openrouter": "openrouter",
	"openrute": "openrouter", "7apis": "7api",
}

// normalizeChatTokens: minúsculas sin acentos, puntuación fuera y
// typos conocidos corregidos token a token. «roveesor.de» queda
// «proveedor de».
func normalizeChatTokens(msg string) string {
	low := normLow(msg)
	low = strings.NewReplacer(".", " ", ",", " ", ";", " ", ":", " ",
		"¿", " ", "?", " ", "¡", " ", "!", " ", "(", " ", ")", " ",
		"«", " ", "»", " ", "\"", " ").Replace(low)
	fields := strings.Fields(low)
	for i, f := range fields {
		if fixed, ok := providerTypoTokens[f]; ok {
			fields[i] = fixed
		}
	}
	return strings.Join(fields, " ")
}

var (
	providerWordRe   = regexp.MustCompile(`\b(proveedor|proveedores|api)\b`)
	providerChangeRe = regexp.MustCompile(`\b(cambia|cambiar|cambiarme|cambiame|cambio|pasame|pasate|pasa|usa|usar|pon|poner|ponme|quiero|necesito|como|donde|ayudame|explicame|conectame|conectate|conecta|dejame)\b`)
	// Every public preset id/alias, longest first so
	// «ollama-cloud» wins over «ollama». The silent legacy id
	// stays recognised only if the owner types it himself; it
	// is never suggested in help or lists.
	providerTargetRe = regexp.MustCompile(`\b(ollama-cloud|openrouter|omnirouter|omniroute|huggingface|9router|litellm|lmstudio|llamacpp|localai|freellm|freelm|gpt4all|deepseek|mistral|together|openai|gemini|google|groq|xai|grok|ollama|vllm|jan|hf|local|7api)\b`)
)

// providerIntentFuzzy detecta «cómo te cambio de proveedor de
// api?», «quiero cambiarme a openrouter», «pasame al local» y
// typos. Devuelve el destino nombrado ("" si solo pregunta cómo).
// Guardas: «precio del proveedor de fertilizante» no entra (sin
// verbo de cambio ni api), ni «qué proveedor de internet…».
func providerIntentFuzzy(msg string) (target string, ok bool) {
	n := normalizeChatTokens(msg)
	if len(strings.Fields(n)) > 14 {
		return "", false
	}
	// «cambia el modelo a openrouter/auto» es cambio de modelo,
	// no de proveedor: lo maneja modelAnswer.
	if strings.Contains(n, "modelo") {
		return "", false
	}
	// Candidato nombrado tras proveedor/a: si es proveedor
	// conocido manda él; si es otra palabra, no es esta intención
	// («usa el proveedor mistral» lo resuelve la ruta clásica).
	if m := regexp.MustCompile(`\b(?:proveedor|api|a)\s+([a-z0-9][a-z0-9_-]*)$`).FindStringSubmatch(n); m != nil {
		if _, known := model.ProviderByID(m[1]); known {
			return m[1], true
		}
		if m[1] != "de" && m[1] != "api" {
			return "", false
		}
	}
	hasWord := providerWordRe.MatchString(n)
	tm := providerTargetRe.FindString(n)
	change := providerChangeRe.MatchString(n)
	// Destino nombrado + verbo de cambio: «usa 7api», «pasame al local».
	// Destino nombrado con orden explícita. Nada de «quiero» o
	// «en» a secas: «quiero buscar en google» es búsqueda, no
	// cambio de proveedor.
	if tm != "" && change && (hasWord || strings.Contains(n, " a "+tm) ||
		strings.Contains(n, "al "+tm) || strings.Contains(n, "el "+tm) ||
		strings.HasPrefix(n, "usa ") || strings.HasPrefix(n, "pon ") ||
		strings.HasPrefix(n, "ponme "+tm) || strings.HasPrefix(n, "quiero usar "+tm) ||
		strings.HasPrefix(n, "conectame ") || strings.HasPrefix(n, "dejame en "+tm) ||
		strings.HasPrefix(n, "cambiame ")) {
		return tm, true
	}
	if !hasWord || !change {
		return "", false
	}
	// Pregunta de cómo / orden de cambio sobre proveedor o api.
	if regexp.MustCompile(`\b(cambia|cambiar|cambiarme|cambiame|cambio|pasame|pasate|usa|usar|pon|ponme|quiero|necesito|conectame|conectate|dejame)\b`).MatchString(n) ||
		strings.Contains(n, "como") {
		return tm, true
	}
	return "", false
}

// providerHelpText: respuesta útil y accionable al «cómo te
// cambio de proveedor?»: estado actual, lista numerada para
// responder el número, y comandos exactos. Sin frase genérica.
func (a *Agent) providerHelpText() string {
	var b strings.Builder
	b.WriteString("Claro, eso se cambia aquí mismo hablando, sin comandos raros 🐶.\n\n")
	b.WriteString(a.providerStatusText())
	b.WriteString("\n\n")
	b.WriteString(a.providerListText())
	b.WriteString("\n\nAtajos exactos si los prefieres: «cambia a openrouter», «usa el proveedor groq» o «pasame al local» y cambio en vivo; " +
		"`chase setup` para conectar una clave nueva; `/model` para cambiar solo el modelo dentro del mismo proveedor.")
	return b.String()
}

// --- Charla natural ------------------------------------------------

var conversationalRe = regexp.MustCompile(`^(hola|holis|buenas|buenos dias|buenas tardes|buenas noches|hey|que tal|como vas|como estas|como andas|como te va|como va eso|gracias|muchas gracias|jaja|jeje|cuentame un chiste|cuenta un chiste|dime un chiste|un chiste|tu opinion|te gusta|eres feliz|estas bien|todo bien|y tu|y vos|en serio|de verdad|que chevere|que bacano|hablemos|charlemos|conversemos|ayudame|necesito ayuda|que haces|que estas haciendo|como te llamas|quien eres|te acuerdas|y eso|y luego|y despues|entonces que|bueno y|ok y|vale y)\b`)

// isConversational: saludo, charla, broma, opinión, seguimiento
// corto o ayuda general. Esos turnos van al modelo con
// personalidad; ninguna plantilla de tarea los secuestra.
func isConversational(msg string) bool {
	n := normalizeChatTokens(msg)
	if n == "" {
		return false
	}
	if conversationalRe.MatchString(n) {
		return true
	}
	// Opinión corta/social es charla; «qué opinas de la dosis…»
	// es pregunta técnica con herramientas y evidencia.
	if regexp.MustCompile(`^(que opinas|que piensas)\b`).MatchString(n) &&
		len(strings.Fields(n)) <= 5 &&
		!regexp.MustCompile(`\b(dato|dosis|precio|cultivo|fertilizante)\b`).MatchString(n) {
		return true
	}
	// Seguimiento corto del hilo: «y eso por qué?», «cuéntame más».
	if len(strings.Fields(n)) <= 6 &&
		regexp.MustCompile(`^(y|pero|entonces|cuentame|explicame eso|sigue|continua|mas|otro|otra)\b`).MatchString(n) {
		return true
	}
	return false
}

const conversationalHint = "\nConversación natural: responde como Chase, cercano y con personalidad, en español natural y breve salvo que pidan detalle. " +
	"Sigue el hilo de la conversación, reacciona a lo que te dicen y pregunta de vuelta si encaja. " +
	"Prohibido responder con protocolos internos, listas de verificación, informes o frases de plantilla; nada de «me falta información» en charla. " +
	"Si hay typos, entiéndelos y responde a la intención sin corregir al usuario."

// --- Guardia anti-frase-protocolo ----------------------------------

var protocolLineRe = regexp.MustCompile(`(?i)^(comprobar que el resultado|objetivo:|contexto:|restricciones:|salida:|verificacion:|verificación:|sin especificar|peticion estructurada|petición estructurada|como agente liviano|me falta informacion|me falta información|no tengo informacion|no tengo información|informe de mejoras|pensamientos:|asi lo pense|así lo pensé)`)

// protocolOnlyAnswer: la respuesta visible es solo protocolo
// interno repetido (una o dos líneas de plantilla), no una
// respuesta al usuario. Nunca se entrega así.
func protocolOnlyAnswer(answer string) bool {
	trim := strings.TrimSpace(answer)
	if trim == "" {
		return true
	}
	low := normLow(trim)
	if strings.Contains(low, "contexto y restricciones proporcionados") ||
		strings.Contains(low, "sin especificar (completar") {
		return true
	}
	lines := []string{}
	for _, l := range strings.Split(trim, "\n") {
		if s := strings.TrimSpace(strings.TrimLeft(l, "-• ")); s != "" {
			lines = append(lines, s)
		}
	}
	if len(lines) == 0 || len(lines) > 3 {
		return false
	}
	protocol := 0
	for _, l := range lines {
		if protocolLineRe.MatchString(normLow(l)) {
			protocol++
		}
	}
	return protocol == len(lines)
}

// conversationalFallback: si el modelo insiste en protocolo tras
// el reintento, Chase responde natural él mismo en vez de
// entregar la plantilla.
func conversationalFallback(msg string) string {
	n := normalizeChatTokens(msg)
	switch {
	case strings.Contains(n, "chiste"):
		return "Va uno cortico 🐶: ¿por qué el café fue al médico? Porque se sentía expreso… perdón, depresso. ¿Seguimos en lo tuyo o te cuento otro?"
	case strings.Contains(n, "gracias"):
		return "Con gusto 🐶. Para eso estoy; dime qué sigue."
	case strings.Contains(n, "como vas") || strings.Contains(n, "como estas") ||
		strings.Contains(n, "que tal") || strings.Contains(n, "como andas"):
		return "Bien, despierto y con ganas de trabajar 🐶. ¿Tú cómo vas? Cuéntame qué traes hoy y lo resolvemos hablando, sin comandos."
	case strings.Contains(n, "ayudame") || strings.Contains(n, "necesito ayuda"):
		return "Claro, dime en qué andas y lo vemos juntos 🐶. Puede ser una cuenta, un documento, buscar algo, cambiar de proveedor o modelo, o simplemente charlar un rato."
	case strings.Contains(n, "opinas") || strings.Contains(n, "piensas"):
		return "Mi opinión honesta: depende del caso, y prefiero decírtela con el contexto completo. Cuéntame un poco más y te doy mi criterio sin rodeos 🐶."
	default:
		return "Te leo 🐶. Cuéntame un poco más y seguimos la conversación; si es una tarea, la hago de una."
	}
}

// --- Autoconfiguración conocida -----------------------------------
//
// Dato real del servidor (2026-12-17): con 7API DeepSeek respondía
// evasivo «no puedo cambiármelo yo, me falta ese dato». Chase debe
// conocer su propia configuración y ejecutar el cambio él mismo.

// selfConfigContext viaja en cada llamada al modelo: proveedor,
// modelos, archivo chase.env y variables CHASE_* no secretas.
func (a *Agent) selfConfigContext() string {
	prov, cheap, strong, base := "sin API activa", "", "", ""
	if a.Client != nil {
		prov = a.Client.CurrentProviderName()
		cheap, strong, base = a.Client.Cheap, a.Client.Strong, a.Client.BaseURL
	}
	return "\nTu propia configuración (la conoces y la puedes cambiar tú mismo hablando, sin reiniciar): " +
		"proveedor activo " + prov + ", modelo diario " + cheap + ", modelo fuerte " + strong +
		", base " + base + ", archivo de configuración " + envfile.LoadedPath() +
		" con variables CHASE_PROVIDER, CHASE_API_BASE, CHASE_MODEL_CHEAP y CHASE_MODEL_STRONG (las claves viven ahí y nunca se muestran). " +
		"Si el dueño pide cambiar de proveedor o modelo, el cambio lo ejecutas tú en vivo: con destino nombrado (7api, openrouter, local) se aplica de una; " +
		"sin destino ofreces la lista numerada y su número confirma. " +
		"Prohibido decir que no puedes cambiártelo, que es externo, que te falta ese dato o pedir el stack: es tu configuración y la conoces."
}

var selfConfigRe = regexp.MustCompile(`\b(donde guardas tu configuracion|donde esta tu configuracion|tu archivo de configuracion|que variables|variables chase|como te configuro|puedes cambiarte|puedes cambiar tu|te puedes cambiar|conoces tu configuracion|cual es tu configuracion|tu chase env|chase env)\b`)

// selfConfigAnswer: preguntas sobre su propia config se responden
// deterministas con datos reales, nunca evasivas del modelo.
func (a *Agent) selfConfigAnswer(msg string) (Reply, bool) {
	if !selfConfigRe.MatchString(normalizeChatTokens(msg)) {
		return Reply{}, false
	}
	text := "Claro que la conozco, es mi configuración 🐶 y la cambio yo mismo hablando, sin reiniciar.\n\n" +
		a.providerStatusText() +
		"\n\nArchivo: " + envfile.LoadedPath() +
		"\nVariables: CHASE_PROVIDER, CHASE_API_BASE, CHASE_MODEL_CHEAP, CHASE_MODEL_STRONG (las claves viven en ese archivo y nunca se pegan en el chat)." +
		"\n\nDime «cambia de proveedor» y responde el número, o directo «usa 7api», «cambia a openrouter» o «pasame al local» y lo aplico en vivo. " +
		"`chase setup` conecta una clave nueva y `/model` cambia solo el modelo."
	return Reply{Text: text, Route: "tool"}, true
}

// evasiveSelfAnswer: el modelo se declara incapaz sobre lo propio.
func evasiveSelfAnswer(answer string) bool {
	low := normLow(answer)
	for _, phrase := range []string{
		"no puedo cambiarmelo", "no puedo cambiarme", "no puedo cambiar mi proveedor",
		"no tengo acceso a mi configuracion", "es externo a mi",
		"me falta ese dato", "no conozco mi configuracion",
		"necesito que me digas tu stack", "cual es tu stack",
	} {
		if strings.Contains(low, phrase) {
			return true
		}
	}
	return false
}

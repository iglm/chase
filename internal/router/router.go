// Package router answers frequent intents deterministically, with
// zero model tokens: greetings and small talk, identity, which model
// is configured, real status, time, date, budget, memory search and
// help. The model is the last resort, not the first step — and a
// greeting must never drag irrelevant memory snippets into a prompt.
// This is the single biggest token saver versus a history-stuffing
// agent, and it is also what makes Chase feel like Chase.
package router

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	langpkg "github.com/iglm/chase/internal/lang"
	"github.com/iglm/chase/internal/memory"
)

// Result of routing one message.
type Result struct {
	Handled bool // true = answered without the model (0 tokens)
	Answer  string
	Route   string // deterministic | memory | model
}

// Router holds the dependencies deterministic answers need. Identity
// and Status are injected by the agent so "what model are you?" and
// "/status" answer with the real configuration, never a guess.
type Router struct {
	Store       *memory.Store
	BudgetToday func() (used, limit int)
	Now         func() time.Time
	Identity    func(lang string) string // who Chase is + configured model
	Status      func(lang string) string // real status: model, budget, memory, bridge
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

// norm lowercases, strips accents and punctuation for intent matching.
func norm(s string) string {
	s = accents.Replace(strings.ToLower(strings.TrimSpace(s)))
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune("¿?¡!.,;:()\"'«»", r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func has(q string, phrases ...string) bool {
	for _, p := range phrases {
		if q == p || strings.Contains(" "+q+" ", " "+p+" ") {
			return true
		}
	}
	return false
}

var greetingsES = []string{"hola", "holis", "holi", "holas", "buenas", "buenos dias", "buenas tardes", "buenas noches", "que tal", "como estas", "como va", "hey", "saludos"}
var greetingsEN = []string{"hello", "hi", "hey there", "good morning", "good afternoon", "good evening", "how are you"}

// Greetings in the other setup languages, so a bare greeting is
// answered deterministically (in the configured language) too.
var greetingsOther = []string{"ola", "bonjour", "salut", "hallo", "ciao", "goedendag", "привет", "здравствуйте", "你好", "您好", "こんにちは", "សួស្តី", "안녕하세요", "नमस्ते", "مرحبا", "xin chào", "สวัสดี", "halo", "merhaba", "cześć", "привіт", "доброго дня"}

// stripGreeting removes a leading greeting so "hola, ¿qué hora es?"
// still routes the real question instead of only greeting back.
func stripGreeting(q string) (rest string, greeted bool) {
	all := append(append(append([]string{}, greetingsES...), greetingsEN...), greetingsOther...)
	// Exact match first, then longest prefix: "buenas tardes" is a
	// greeting, not "buenas" + a question about "tardes".
	for _, g := range all {
		if q == g {
			return "", true
		}
	}
	best := ""
	for _, g := range all {
		if strings.HasPrefix(q, g+" ") && len(g) > len(best) {
			best = g
		}
	}
	if best != "" {
		return strings.TrimSpace(strings.TrimPrefix(q, best)), true
	}
	return q, false
}

func langOf(q string) string {
	// Bare "status" is Lucas's command word in Spanish chat too;
	// default Spanish, English needs real English words around it.
	if q == "status" || q == "/status" {
		return "es"
	}
	if has(q, "hello", "hi", "what", "which", "who", "how", "thanks", "thank you", "help", "status", "good morning", "good afternoon") &&
		!has(q, "hola", "que", "como", "gracias", "ayuda", "estado") {
		return "en"
	}
	return "es"
}

func det(answer string) Result { return Result{true, answer, "deterministic"} }

// Route tries deterministic intents first, then explicit memory
// search. Only when both miss does the caller spend tokens.
func (r *Router) Route(msg string) Result {
	q := norm(msg)
	lang := langOf(q)
	// The language chosen in chase setup (CHASE_LANG) wins for the
	// deterministic main messages; Spanish/unset keeps the historic
	// es/en detection untouched.
	if configured := langpkg.FromEnv(); configured != "es" {
		lang = configured
	}
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}

	// Slash commands are deterministic, always. An unknown command
	// gets a friendly pointer, never a model call with memory dump.
	// Strict command grammar: a second "/" means a path
	// (/tmp/chase-doc-.../seguimiento.xlsx), never a command (M-318).
	firstTok := ""
	if f := strings.Fields(strings.TrimSpace(msg)); len(f) > 0 {
		firstTok = f[0]
	}
	if strings.HasPrefix(firstTok, "/") && !strings.Contains(firstTok[1:], "/") {
		cmd := strings.Fields(q)
		name := ""
		if len(cmd) > 0 {
			name = strings.TrimPrefix(cmd[0], "/")
			if i := strings.Index(name, "@"); i >= 0 {
				name = name[:i]
			}
		}
		switch name {
		case "start", "help", "ayuda":
			return det(r.help(lang))
		case "status", "estado":
			return det(r.status(lang))
		case "model", "modelo":
			return det(r.identity(lang))
		default:
			return det(fmt.Sprintf(pickMain(lang, "unknown",
				"Ese comando no lo conozco todavía: /%s 🐶. Prueba /help o /status.",
				"I don't know /%s yet 🐶. Try /help or /status."), name))
		}
	}

	rest, greeted := stripGreeting(q)
	if greeted && rest == "" {
		return det(r.greeting(lang, now()))
	}
	if greeted {
		// Route the real question; prepend nothing, answer naturally.
		q = rest
		if langpkg.FromEnv() == "es" {
			lang = langOf(q)
		}
	}

	// Explicit memory search is the agent's web/memory layer, not
	// a budget readout: "busca en tu memoria presupuesto tokens"
	// contains both words and must stay a memory search.
	if has(q, "en tu memoria", "en la memoria", "busca en memoria") {
		return Result{Handled: false, Route: "model"}
	}

	short := len(strings.Fields(q)) <= 6
	// Emoji-only or one-letter noise gets a friendly pointer at
	// 0 tokens, never a web search or a memory dump.
	if q == "" || strings.IndexFunc(q, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 || (len([]rune(q)) <= 2 && !strings.ContainsAny(q, "0123456789")) {
		return det(pickMain(lang, "empty",
			"Soy Chase 🐶. Pregúntame en palabras normales: prueba /help, «¿qué hora es?» o pégame un enlace.",
			"I'm Chase 🐶. Ask me in plain words — try /help, «what time is it?» or paste a link."))
	}
	switch {
	case short && has(q, "gracias", "muchas gracias", "thanks", "thank you", "obrigado", "obrigada", "merci", "danke", "grazie", "dank je", "спасибо", "谢谢", "ありがとう", "អរគុណ", "감사합니다", "धन्यवाद", "شكرا", "cảm ơn", "ขอบคุณ", "terima kasih", "teşekkürler", "dziękuję", "дякую"):
		return det(pickMain(lang, "thanks",
			"¡Con gusto! 🐶 Lo que necesites, pregúntame.",
			"You're welcome! 🐶 Anything else, just ask."))
	case short && has(q, "chao", "adios", "hasta luego", "nos vemos", "bye", "goodbye", "see you", "tchau", "au revoir", "tschüss", "arrivederci", "tot ziens", "пока", "再见", "さようなら", "លាហើយ", "안녕히 가세요", "अलविदा", "مع السلامة", "tạm biệt", "ลาก่อน", "sampai jumpa", "görüşürüz", "do zobaczenia", "до побачення"):
		return det(pickMain(lang, "bye",
			"¡Nos vemos! 🐶 Aquí quedo, atento.",
			"See you! 🐶 I'll be here, attentive."))
	case short && has(q, "ayuda", "help", "que puedes hacer", "what can you do", "para que sirves"):
		return det(r.help(lang))
	case has(q, "quien eres", "como te llamas", "que eres", "tu nombre", "cual es tu nombre", "eres hermes", "eres chase", "who are you", "your name", "what are you"):
		return det(r.identity(lang))
	case has(q, "que modelo", "cual modelo", "modelo eres", "modelo usas", "modelo tienes",
		"what model", "which model", "que proveedor", "que api usas", "which provider"):
		return det(r.identity(lang))
	case q == "status" || q == "estado" || has(q, "tu estado", "como va todo", "estado del agente", "agent status"):
		return det(r.status(lang))
	case short && has(q, "que hora", "la hora", "what time") || q == "hora":
		return det(pickMain(lang, "time", "Son las ", "It's ") + now().Format("15:04") + ".")
	case short && has(q, "que dia", "que fecha", "la fecha", "what day", "what date") || q == "fecha":
		return det(pickMain(lang, "date", "Hoy es ", "Today is ") + now().Format("2006-01-02") + ".")
	case isBudgetQuestion(q) && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg)), "busca:") &&
		!strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg)), "search:"):
		if r.BudgetToday != nil {
			used, limit := r.BudgetToday()
			pct := 0.0
			if limit > 0 {
				pct = 100 * float64(used) / float64(limit)
			}
			return det(fmt.Sprintf(pickMain(lang, "budget",
				"Tokens hoy: %d de %d (%.0f%%). Lo frecuente cuesta 0 y lo abierto va con presupuesto cerrado.",
				"Tokens today: %d of %d (%.0f%%). Frequent asks cost 0; open questions run under a hard budget."), used, limit, pct))
		}
		return det(r.status(lang))
	case strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg)), "busca:") ||
		strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg)), "search:"):
		// "busca <tema>" without colon is natural WEB search and is
		// handled by the agent before the router; only the explicit
		// "busca:" / "busca en tu memoria" forms mean cerebro memory.
		topic := msg
		if i := strings.Index(msg, ":"); i >= 0 {
			topic = strings.TrimSpace(msg[i+1:])
		} else {
			topic = strings.TrimSpace(msg[strings.Index(msg, " ")+1:])
		}
		if r.Store != nil {
			snips := r.Store.Search(topic, 4000)
			if len(snips) == 0 {
				if s, ok := mainText(lang, "memoryNone"); ok {
					return Result{true, s + topic + ".", "memory"}
				}
				if lang != "es" {
					return Result{true, "Nothing in memory about: " + topic + ". Try other words, or ask me openly.", "memory"}
				}
				return Result{true, "No encontré nada en la memoria sobre: " + topic + ". Prueba con otras palabras o pregúntame abierto.", "memory"}
			}
			var b strings.Builder
			b.WriteString(pickMain(lang, "memoryHead", "Esto encontré en la memoria:\n", "From memory:\n"))
			for _, s := range snips {
				fmt.Fprintf(&b, "\n%s %s\n", s.Citation(), s.Text)
			}
			return Result{true, strings.TrimSpace(b.String()), "memory"}
		}
	}
	return Result{Handled: false, Route: "model"}
}

// isBudgetQuestion matches spending questions only. "¿Cómo ahorro
// tokens?" is an open question for the model, not a budget readout —
// hijacking it was a real bad-experience bug.
func isBudgetQuestion(q string) bool {
	if has(q, "como ahorro", "como ahorrar", "how to save", "ahorrar tokens", "save tokens") {
		return false
	}
	return has(q, "presupuesto", "budget", "cuantos tokens", "gasto de tokens",
		"tokens hoy", "tokens gastados", "how many tokens", "token usage", "cuanto has gastado")
}

func (r *Router) greeting(lang string, now time.Time) string {
	if s, ok := mainText(lang, "greeting"); ok {
		return s
	}
	if lang == "en" {
		return "Hi! I'm Chase 🐶, your lightweight agent — small and loyal. " +
			"Ask me anything, in plain words. Try /status or /help."
	}
	saludo := "¡Hola!"
	switch h := now.Hour(); {
	case h < 5:
		saludo = "¡Buenas noches!"
	case h < 12:
		saludo = "¡Buenos días!"
	case h < 19:
		saludo = "¡Buenas tardes!"
	default:
		saludo = "¡Buenas noches!"
	}
	return saludo + " Soy Chase 🐶, tu agente liviano: pequeño y fiel. " +
		"Pregúntame lo que necesites, en palabras normales. Prueba /status o /help."
}

// Help es la ayuda general del router (capacidades en palabras
// ordinarias); /help la suma al registro central de comandos.
func (r *Router) Help(lang string) string { return r.help(lang) }

func (r *Router) help(lang string) string {
	if s, ok := mainText(lang, "help"); ok {
		return s
	}
	if lang == "en" {
		return "I'm Chase 🐶. I answer the frequent stuff myself, at 0 tokens:\n" +
			"• /status — real status: model, today's tokens, memory\n" +
			"• /api — I generate the token, start my API and hand you the copy-ready block for your platform\n" +
			"• /cli — the chase agent command, ready to connect over CLI\n" +
			"• \"what model are you?\" — identity and configured model\n" +
			"• \"what time is it?\" / \"what day is it?\"\n" +
			"• \"search who is…\" / \"search coffee price\" — web, cited, no commands to learn\n" +
			"• paste any link — I read it (X/Facebook too, no account, 0 tokens)\n" +
			"• \"remind me tomorrow at 7 to…\" — safe cron, no shell\n" +
			"• \"vendí café por 2 millones en el lote 3\" / \"me deben 500 mil\" / \"balance de este mes\" / \"mis caficultores\" — accounting, notes and contacts, local per user, 0 tokens\n" +
			"• \"ask Gemini to…\" — big task in the shared workspace (lease + verification)\n" +
			"• \"search: <topic>\" — cerebro memory only\n" +
			"• \"gembridge: status\" — optional server hands, read-only\n" +
			"• \"estado bacteriano\" / \"haz espora\" — bacterial design: spore, CRISPR memory, skill plasmids (0 tokens)\n" +
			"• \"big task: <description>\" — leave it in the shared workspace for Gemini (lease + verification)\n" +
			"• \"web: <query>\" / \"research: <query>\" / \"fetch: <url>\" — internet, cited, cheap\n" +
			"• \"x: <query>\" / \"facebook:\" — official APIs only, read-only, no cookies\n" +
			"• \"schedule: daily 07:00 :: web: <query>\" / \"crons\" — safe cron, no shell\n" +
			"Anything else goes to the model with only the relevant memory snippets and a hard token budget."
	}
	return "Soy Chase 🐶. Lo frecuente lo respondo yo mismo, con 0 tokens:\n" +
		"• /status — estado real: modelo, tokens de hoy, memoria\n" +
		"• /api — te genero el token, arranco mi API y te doy el bloque listo para pegar en tu plataforma\n" +
		"• /cli — el comando chase agent listo para conectar por CLI\n" +
		"• «¿qué modelo eres?» — identidad y modelo configurado\n" +
		"• «¿qué hora es?» / «¿qué día es hoy?»\n" +
		"• «busca quién es…» / «busca precio del café» — web citada, sin comandos que aprender\n" +
		"• «diagnostica mi celular» / «repara mi celular» — diagnóstico real del equipo donde corro, a 0 tokens, con plan para no comprar uno nuevo\n" +
		"• pégame cualquier enlace — lo leo (X/Facebook también, sin cuenta, 0 tokens)\n" +
		"• «recuérdame mañana a las 7…» — cron seguro, sin shell\n" +
		"• «vendí café por 2 millones en el lote 3» / «me deben 500 mil» / «balance de este mes» / «mis caficultores» — contabilidad, notas y contactos locales por usuario, 0 tokens\n" +
		"• «encárgale a Gemini que…» — tarea grande en el espacio conjunto (lease + verificación)\n" +
		"• «busca: <tema>» — solo memoria cerebro\n" +
		"• «web: <consulta>» / «investiga: <consulta>» / «lee: <url>» — internet citado y barato\n" +
		"• «x: <consulta>» / «facebook:» — solo APIs oficiales, lectura, sin cookies\n" +
		"• «programa: diario 07:00 :: web: <consulta>» / «crons» — cron seguro, sin shell\n" +
		"• «gembridge: estado» — manos opcionales en el servidor, solo lectura\n" +
		"• «estado bacteriano» / «haz espora» / «germina la espora» — diseño bacteriano: espora verificable, memoria CRISPR, plásmidos de habilidades (0 tokens)\n" +
		"• «tarea grande: <descripción>» — la dejo en el espacio conjunto para Gemini (lease + verificación)\n" +
		"Lo demás va al modelo solo con los fragmentos de memoria relevantes y presupuesto cerrado de tokens."
}

func (r *Router) identity(lang string) string {
	if r.Identity != nil {
		return r.Identity(lang)
	}
	if lang != "es" {
		return "I'm Chase 🐶, a lightweight Go agent with cerebro memory and a hard token budget. No model is wired into this router, so I answer deterministically."
	}
	return "Soy Chase 🐶, un agente liviano en Go con memoria cerebro y presupuesto cerrado de tokens. En este router no hay modelo conectado, así que respondo determinista."
}

func (r *Router) status(lang string) string {
	if r.Status != nil {
		return r.Status(lang)
	}
	used, limit := 0, 0
	if r.BudgetToday != nil {
		used, limit = r.BudgetToday()
	}
	paras, terms := 0, 0
	if r.Store != nil {
		paras, terms = r.Store.Stats()
	}
	if lang != "es" {
		return fmt.Sprintf("🐶 Chase status\n• Tokens today: %d of %d\n• Memory: %d paragraphs, %d terms\n• Model: not wired into this router", used, limit, paras, terms)
	}
	return fmt.Sprintf("🐶 Estado de Chase\n• Tokens hoy: %d de %d\n• Memoria: %d párrafos, %d términos\n• Modelo: no conectado en este router", used, limit, paras, terms)
}

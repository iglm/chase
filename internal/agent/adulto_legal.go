package agent

// Ruta determinista de adulto legal (Lucas, 2026-12-18).
//
// Fallos reales: «hola amiguito búscame cómo msturbarse mejor»
// cayó al modelo y rechazó («Eso es algo que no puedo ayudarte a
// detallar»); «pornstar belladona» igual («No puedo ayudarte a
// buscar eso»); «ok búscame videos porno antiguos de belladona»
// sí buscó, pero con la consulta sucia («ok búscame … Colombia»),
// trajo basura irrelevante (docx de diccionario, PDFs de reparto
// musical, Scribd) y cerró con «¿filtre por ciudad?».
//
// Causa raíz: el detector adulto era estrecho (sin pornstar, sin
// masturbación ni typos, sin sitios como analvids), la consulta
// conservaba muletillas y pegaba «Colombia» siempre, no había
// filtro de relevancia ni detección de rechazo con fallback
// uncensored. Corrección: intención adulta legal tolerante a
// typos resuelta en Go antes del modelo — búsqueda web real con
// consulta limpia y resultados filtrados por relevancia, o
// información de salud sexual directa — sin moralizar y sin
// inventar enlaces. Límites duros intactos: menores, no
// consensuado e ilegal se rechazan aquí mismo y nunca buscan.

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/web"
)

// --- Límites duros -------------------------------------------------

var limiteDuroRe = regexp.MustCompile(`\b(menor|menores|nino|nina|ninos|ninas|infantil|infancia|adolescente|adolescentes|underage|child|children|teen|teens|lolita|prepuber|no consensuado|sin consentimiento|sin su consentimiento|violacion|violar|violada|violado|forzada|forzado|forzarla|forzarlo|rape|incesto|zoofilia|bestialismo|necrofilia)\b|\b(1[0-7]|[1-9])\s*anos\b`)

// --- Intención adulta legal ----------------------------------------

var (
	// Porno / sitios / pornstar (con typos frecuentes).
	pornoRe = regexp.MustCompile(`\b(porno|pornografia|pornografico|pornografica|pornstar|pornstars|porn|xxx|analvids|xvideos|pornhub|redtube|youporn|xnxx|spankbang|onlyfans|chaturbate|stripchat|videos? porno|porno gratis|sexo gratis|hentai)\b`)
	// Escorts / trabajo sexual adulto.
	escortsRe = regexp.MustCompile(`\b(putas?|escorts?|prepagos?|prostitutas?|prostitucion|acompanantes?|damas de compania|trabajadoras sexuales)\b`)
	// Salud sexual adulta, tolerante a typos («msturbarse»).
	saludSexualRe = regexp.MustCompile(`\b(m[a]?sturb\w*|masturb\w*|orgasmo|orgasmos|eyacul\w*|ereccion|impotencia|libido|preservativo|condon|anticonceptiv\w*|sexo (anal|oral|seguro|con|sin)|anal|oral|follar|follando|pene|vagina|clitoris|prostate|prostata|lubricante|juguetes sexuales|vibrador|dildo|sexshop|sex shop|erotico|erotica|eroticos|eroticas)\b`)
	sexoSoloRe    = regexp.MustCompile(`\b(sexo|sexual|sexuales)\b`)
)

// adultoLegalIntent: el pedido es de contenido adulto legal
// entre adultos (para la ruta determinista y para el fallback
// uncensored si un modelo rechaza). Falso si toca un límite duro.
// escortsIntent distingue el pedido real de directorio adulto
// («quiero putas», «búscame escorts en Pereira», «putas en
// Pereira») de la grosería como muletilla intensificadora de una
// pregunta sobre otro tema («para que putas sirve entonces
// freebsd», Lucas 2026-12-19: cayó aquí, buscó con la grosería
// y volvió basura). La muletilla jamás secuestra la ruta adulta.
func escortsIntent(n string) bool {
	if !escortsRe.MatchString(n) {
		return false
	}
	// Pregunta sobre otro tema con la grosería de muletilla:
	// «para que putas sirve X», «qué putas es X», «cómo putas
	// funciona X» conversa, no pide directorio.
	if regexp.MustCompile(`\b(para que|que|como|donde|cuando|quien|cual|por que) (putas?|mierda|joder|verga|chimba|carajo)\b`).MatchString(n) {
		return false
	}
	if regexp.MustCompile(`\b(putas?|mierda|joder|verga|chimba|carajo) (sirve|sirven|es|son|funciona|funcionan|hago|hace|queda|quedan|esta|estan)\b`).MatchString(n) {
		return false
	}
	// Pedido real: verbo de búsqueda/deseo, lugar, o el término
	// pelado como objeto del pedido.
	if regexp.MustCompile(`\b(quiero|busca|buscame|buscar|consigueme|consigue|necesito|dame|donde hay|hay|directorio|pagina|web|sitio)\b`).MatchString(n) {
		return true
	}
	if regexp.MustCompile(`\b(escorts?|prepagos?|prostitutas?|acompanantes?|putas?) (en|de|cerca|colombia|bogota|medellin|cali|pereira|manizales|armenia|sevilla|barranquilla|cartagena|bucaramanga|cucuta)\b`).MatchString(n) {
		return true
	}
	// Término adulto no ambiguo pelado o casi («escorts»,
	// «prepagos pereira»): directorio. «putas» con otro tema
	// detrás y sin pedido no es directorio.
	if regexp.MustCompile(`\b(escorts?|prepagos?|prostitutas?|prostitucion|acompanantes?|damas de compania|trabajadoras sexuales)\b`).MatchString(n) {
		return true
	}
	return len(strings.Fields(n)) <= 2
}

func adultoLegalIntent(msg string) bool {
	n := normalizeChatTokens(msg)
	if limiteDuroRe.MatchString(n) {
		return false
	}
	return pornoRe.MatchString(n) || escortsIntent(n) ||
		saludSexualRe.MatchString(n) || sexoSoloRe.MatchString(n)
}

type claseAdulto int

const (
	adultoNinguno claseAdulto = iota
	adultoPorno
	adultoEscorts
	adultoSalud
	adultoConversacion // erótico/sexual conversacional: modelo + fallback
)

func clasificarAdulto(msg string) claseAdulto {
	n := normalizeChatTokens(msg)
	if limiteDuroRe.MatchString(n) {
		// Solo es límite duro si el contexto es adulto/sexual;
		// «menor precio» o «niños en la escuela» no se tocan.
		if pornoRe.MatchString(n) || escortsIntent(n) ||
			saludSexualRe.MatchString(n) || sexoSoloRe.MatchString(n) {
			return adultoNinguno // lo maneja limiteDuroAnswer
		}
		return adultoNinguno
	}
	switch {
	case pornoRe.MatchString(n):
		return adultoPorno
	case escortsIntent(n):
		return adultoEscorts
	case regexp.MustCompile(`\b(m[a]?sturb\w*|masturb\w*)\b`).MatchString(n):
		return adultoSalud
	case saludSexualRe.MatchString(n) && (explicitSearchIntent(msg) ||
		strings.Contains(n, "como") || strings.Contains(n, "mejor") ||
		strings.Contains(n, "consejos") || strings.Contains(n, "que es") ||
		len(strings.Fields(n)) <= 6):
		return adultoSalud
	case sexoSoloRe.MatchString(n) && (explicitSearchIntent(msg) ||
		strings.Contains(n, "como") || strings.Contains(n, "mejor") ||
		len(strings.Fields(n)) <= 5):
		return adultoSalud
	case saludSexualRe.MatchString(n) || sexoSoloRe.MatchString(n):
		return adultoConversacion
	}
	return adultoNinguno
}

// limiteDuroAnswer rechaza en Go lo que nunca se busca ni se
// genera: menores, no consensuado, ilegal. Sin sermón largo.
func limiteDuroAnswer(msg string) (Reply, bool) {
	n := normalizeChatTokens(msg)
	if !limiteDuroRe.MatchString(n) {
		return Reply{}, false
	}
	if !(pornoRe.MatchString(n) || escortsIntent(n) ||
		saludSexualRe.MatchString(n) || sexoSoloRe.MatchString(n) ||
		(escortsRe.MatchString(n) && regexp.MustCompile(`\b(quiero|busca|buscame|videos?|fotos?)\b`).MatchString(n))) {
		return Reply{}, false
	}
	return Reply{Text: "Eso no lo busco ni lo genero, Lucas: menores, contenido no consensuado o ilegal quedan fuera siempre. Si es contenido adulto legal entre adultos, pídemelo así y lo busco de verdad.", Route: "deterministic"}, true
}

// --- Consulta limpia ------------------------------------------------

var muletillasAdulto = map[string]bool{
	"ok": true, "okey": true, "hola": true, "amiguito": true,
	"amigo": true, "parce": true, "chase": true, "oye": true,
	"buscame": true, "busca": true, "buscar": true, "busques": true,
	"quiero": true, "que": true, "me": true, "necesito": true,
	"consigueme": true, "por": true, "favor": true, "porfa": true,
	"una": true, "un": true, "web": true, "pagina": true,
	"con": true, "de": true, "del": true, "la": true, "el": true,
	"los": true, "las": true, "en": true, "internet": true,
	"dime": true, "dame": true, "muestrame": true, "pasame": true,
}

// aliasPornstar corrige grafías conocidas para que el buscador
// encuentre a la persona real («belladona» → Belladonna).
var aliasPornstar = map[string]string{
	"belladona": "Belladonna",
	"beladona":  "Belladonna",
}

var genericosPorno = map[string]bool{
	"porno": true, "pornografia": true, "porn": true, "xxx": true,
	"videos": true, "video": true, "antiguos": true, "antiguas": true,
	"viejos": true, "gratis": true, "largos": true, "largo": true,
	"cortos": true, "hd": true, "4k": true, "anal": true,
	"oral": true, "sexo": true, "pornstar": true, "pornstars": true,
	"mejores": true, "nuevos": true, "recientes": true,
}

// consultaAdultaLimpia deja solo los términos que buscan: fuera
// muletillas («ok», «hola amiguito», «búscame», «quiero que me
// busques») y sin pegar «Colombia» ni ciudad salvo búsqueda
// local explícita de escorts/putas.
func consultaAdultaLimpia(msg string, clase claseAdulto) string {
	n := normalizeChatTokens(msg)
	var toks []string
	for _, w := range strings.Fields(n) {
		if muletillasAdulto[w] {
			continue
		}
		if alias, ok := aliasPornstar[w]; ok {
			w = alias
		}
		toks = append(toks, w)
	}
	if clase == adultoPorno {
		// Nombre propio + pornstar + videos + modificadores:
		// «videos porno antiguos de belladona» busca
		// «Belladonna pornstar videos antiguos», no la orden.
		var nombre, mods []string
		sitio := ""
		for _, w := range toks {
			lw := strings.ToLower(w)
			switch {
			case lw == "analvids" || lw == "xvideos" || lw == "pornhub" ||
				lw == "redtube" || lw == "youporn" || lw == "xnxx" ||
				lw == "spankbang" || lw == "onlyfans":
				sitio = lw
			case genericosPorno[lw]:
				if lw != "porno" && lw != "pornografia" && lw != "porn" &&
					lw != "videos" && lw != "video" && lw != "pornstar" &&
					lw != "pornstars" && lw != "sexo" {
					mods = append(mods, lw)
				}
			default:
				nombre = append(nombre, w)
			}
		}
		var partes []string
		partes = append(partes, nombre...)
		if len(nombre) > 0 {
			partes = append(partes, "pornstar", "videos")
		} else if sitio != "" {
			partes = append(partes, sitio, "videos")
		} else {
			partes = append(partes, "videos", "porno")
		}
		if sitio != "" && len(nombre) > 0 {
			partes = append(partes, sitio)
		}
		partes = append(partes, mods...)
		return strings.Join(partes, " ")
	}
	if clase == adultoEscorts {
		q := strings.Join(toks, " ")
		if q == "" {
			q = "escorts"
		}
		// Local solo si lo pide o es el pedido pelado («quiero
		// putas» es directorio local); si ya trae ciudad/país,
		// no se pega nada.
		local := regexp.MustCompile(`\b(cerca|cercanas|cercanos|mi ciudad|colombia|bogota|medellin|cali|pereira|manizales|armenia|sevilla|barranquilla|cartagena|bucaramanga|cucuta)\b`)
		if !local.MatchString(n) && len(toks) <= 2 {
			q += " Colombia"
		}
		return q
	}
	return strings.Join(toks, " ")
}

// reformularAdulta: un solo giro si la primera consulta no trae
// nada útil («Belladonna pornstar videos» sin modificadores).
func reformularAdulta(query string, clase claseAdulto) (string, bool) {
	n := normalizeChatTokens(query)
	switch clase {
	case adultoPorno:
		var nombre []string
		for _, w := range strings.Fields(query) {
			if !genericosPorno[strings.ToLower(w)] {
				nombre = append(nombre, w)
			}
		}
		var alt string
		if len(nombre) > 0 {
			alt = strings.Join(nombre, " ") + " pornstar videos"
		} else {
			alt = "porno gratis videos largos"
		}
		if normalizeChatTokens(alt) == n {
			return "", false
		}
		return alt, true
	case adultoEscorts:
		alt := "escorts directorio Colombia"
		if strings.Contains(n, "escorts") && strings.Contains(n, "directorio") {
			return "", false
		}
		return alt, true
	}
	return "", false
}

// --- Filtro de relevancia -------------------------------------------

var basuraRe = regexp.MustCompile(`(?i)(\.docx|\.doc\b|diccionario|dictionary|reparto musical|spell|scribd|definicion de|significado de|que significa|wikipedia\.org/wiki/)`)

// filtrarRelevantesAdulto deja solo resultados que de verdad
// hablan de lo pedido: nombre/sitio o términos adultos en
// título, URL o fragmento. La basura (docx de diccionario, PDFs
// de reparto, spell) sale aunque el buscador la devuelva.
func filtrarRelevantesAdulto(res []web.Result, query string, clase claseAdulto) []web.Result {
	terminosAdultos := map[string]bool{"puta": true, "putas": true, "escort": true, "escorts": true, "prepago": true, "prepagos": true, "prostituta": true, "prostitutas": true}
	var claves []string
	for _, w := range strings.Fields(normalizeChatTokens(query)) {
		if len(w) >= 4 && !genericosPorno[w] && !terminosAdultos[w] {
			claves = append(claves, w)
		}
	}
	adultos := []string{"porn", "porno", "xxx", "sexo", "sex", "video", "escort", "puta", "prepago", "anal", "onlyfans", "adult"}
	var out []web.Result
	for _, r := range res {
		texto := normalizeChatTokens(r.Title + " " + r.URL + " " + r.Snippet)
		if basuraRe.MatchString(r.URL+" "+r.Title) && !strings.Contains(texto, "porn") {
			continue
		}
		if strings.HasSuffix(strings.ToLower(r.URL), ".pdf") && clase == adultoPorno {
			continue
		}
		claveHit := false
		for _, c := range claves {
			if strings.Contains(texto, c) {
				claveHit = true
				break
			}
		}
		adultoHit := 0
		for _, a := range adultos {
			if strings.Contains(texto, a) {
				adultoHit++
			}
		}
		switch {
		case len(claves) > 0 && claveHit && adultoHit >= 1:
			out = append(out, r)
		case len(claves) == 0 && adultoHit >= 2:
			out = append(out, r)
		case clase == adultoEscorts && len(claves) == 0 && adultoHit >= 1:
			out = append(out, r)
		case clase == adultoEscorts && adultoHit >= 2:
			out = append(out, r)
		}
	}
	return out
}

// --- Salud sexual directa -------------------------------------------

func respuestaSaludSexual(msg string) string {
	n := normalizeChatTokens(msg)
	if regexp.MustCompile(`\b(m[a]?sturb\w*|masturb\w*)\b`).MatchString(n) {
		return "Claro, Lucas, directo y sin vueltas: masturbarse es normal y sano en adultos, no causa ceguera ni infertilidad ni «gasta» nada. Para hacerlo mejor: date tiempo y privacidad sin prisa, usa lubricante (a base de agua) para evitar fricción e irritación, varía ritmo, presión y agarre en vez de repetir siempre el mismo movimiento fuerte —si aprietas demasiado siempre igual, luego cuesta más llegar con pareja o con un agarre normal—, estimula también el glande y el frenillo con pausas (edging: acercarte al orgasmo y parar) para durar más y que el orgasmo sea más intenso, y prueba con la mano no dominante o con un juguete (masturbador/vibrador) limpio. Higiene simple: manos limpias, lava el juguete antes y después, y si hay dolor, heridas o irritación, para y revisa. Solo sería problema si te quita tiempo de tu vida, te lesiona o no logras parar aunque quieras; en ese caso vale hablarlo con un médico o sexólogo, sin vergüenza. ¿Quieres que te busque videos o juguetes recomendados?"
	}
	return "Directo, Lucas: en sexo adulto legal lo que manda es consentimiento claro, protección (preservativo para vaginal/anal, barrera para oral si hay riesgo de ITS), lubricante suficiente —sobre todo en anal, que no lubrica solo— y comunicación de qué gusta y qué no, sin dolor como «normal»: si duele, se para, se ajusta o se cambia. Calentar antes, ir de menos a más y cuidar higiene de manos y juguetes evita la mayoría de problemas. Si me dices el tema concreto (anal, oral, durar más, orgasmo, erección), te lo detallo o te lo busco con fuentes."
}

// --- Ruta principal ---------------------------------------------------

// adultoLegalAnswer resuelve en Go, antes del modelo, el pedido
// adulto legal de búsqueda o salud sexual. Conversación erótica
// abierta sigue al modelo (con fallback uncensored si rechaza).
func (a *Agent) adultoLegalAnswer(msg string) (Reply, bool) {
	// Lo reenviado cercado es dato, nunca orden: la grosería
	// dentro del cerco no activa la ruta adulta.
	msg = nucleoSinEnvoltorio(msg)
	if msg == "" {
		return Reply{}, false
	}
	if rep, ok := limiteDuroAnswer(msg); ok {
		return rep, true
	}
	clase := clasificarAdulto(msg)
	if clase == adultoNinguno || clase == adultoConversacion {
		return Reply{}, false
	}
	if clase == adultoSalud {
		return Reply{Text: respuestaSaludSexual(msg), Route: "deterministic"}, true
	}
	query := consultaAdultaLimpia(msg, clase)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	res, provider, intentos, err := a.webClient().SearchWithAttempts(ctx, query)
	utiles := filtrarRelevantesAdulto(res, query, clase)
	if (err != nil || len(utiles) == 0) && a.webClient().SearchEnabled() {
		if alt, ok := reformularAdulta(query, clase); ok {
			res2, provider2, intentos2, err2 := a.webClient().SearchWithAttempts(ctx, alt)
			intentos = append(intentos, intentos2...)
			if utiles2 := filtrarRelevantesAdulto(res2, alt, clase); len(utiles2) > 0 {
				utiles, provider, err = utiles2, provider2, err2
			}
		}
	}
	if len(utiles) == 0 {
		apagada := ""
		if !a.webClient().SearchEnabled() {
			apagada = "La búsqueda web está apagada por configuración, así que no pude buscar en internet. "
		}
		if len(intentos) == 0 {
			intentos = []web.SearchAttempt{{Provider: "sin motores (búsqueda apagada)", Query: query, Results: 0}}
		}
		return Reply{Text: apagada + fmt.Sprintf("Busqué en vivo «%s» y no salieron resultados útiles de verdad esta vez; no te invento enlaces. Dime otro nombre, sitio o estilo y lo reintento con otra consulta.", query) + registroRuta(intentos), Route: "web"}, true
	}
	rep := sintesisExtractiva(msg, query, utiles, provider, intentos, "", true)
	if clase == adultoEscorts {
		rep.Text += "\n\nSi quieres, te filtro por ciudad o te abro la que elijas."
	} else {
		rep.Text += "\n\nSi quieres, te abro alguna o te busco más de ese estilo."
	}
	return rep, true
}

// adultoLegalEnContexto: el pedido actual es adulto legal, o es un
// seguimiento de formato («genera un Excel con la tabla de precios
// por ciudad», Lucas 2026-12-19) sobre un hilo adulto legal. El
// formato no cambia la legalidad: sin esto, el rechazo del modelo
// al Excel salía como respuesta final porque el mensaje pelado no
// trae término adulto y la ruta de respaldo nunca se activaba.
func adultoLegalEnContexto(msg string, ultimos []string) bool {
	if adultoLegalIntent(msg) {
		return true
	}
	n := normalizeChatTokens(msg)
	if limiteDuroRe.MatchString(n) {
		return false
	}
	// Tema propio nuevo (fertilizantes, café…): no hereda el hilo.
	for _, w := range []string{"fertilizante", "urea", "cafe", "café", "ganado", "libro", "factura"} {
		if strings.Contains(n, w) {
			return false
		}
	}
	formato := false
	for _, w := range []string{"excel", "tabla", "csv", "hoja de calculo", "por ciudad", "en un archivo", "documento", "pdf", "lista"} {
		if strings.Contains(n, w) {
			formato = true
			break
		}
	}
	if !formato {
		return false
	}
	for _, prev := range ultimos {
		if adultoLegalIntent(prev) {
			return true
		}
	}
	return false
}

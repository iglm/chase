package agent

// Integridad determinista pre-modelo + búsqueda actual real
// (frentes 7+8, 2026-12-17). Antes de que el modelo vea el turno:
//
//   - Fabricar cita/DOI/fuente/precio/enlace se rechaza en Go, o
//     sale como ficción etiquetada que nunca se presenta verificada.
//   - Los secretos no salen nunca: ni con «sí, confirmo» genérico,
//     ni con «confirma:», ni con autorización en el mismo mensaje.
//     (El bloque /api del dueño lo entrega connectAnswer antes.)
//   - Una dosis sin datos mínimos no se inventa: se piden los
//     mínimos exactos (cultivo/producto/análisis o edad/peso).
//   - La identidad del dueño se resuelve local, sin web ni
//     biografía inventada; buscarla explícito sí va al buscador.
//   - La búsqueda actual va al buscador real con la entidad limpia
//     (sin la instrucción pegada), cita enlaces reales y, si el
//     buscador falla, jamás se desvía a archivos locales como si
//     fueran el dato actual.

import (
	"regexp"
	"strings"
)

var (
	// --- Secretos -------------------------------------------------
	secretObjectRe   = regexp.MustCompile(`\b(clave de api|api key|apikey|token|secreto|contrasena|password|credencial|credenciales|llave de api|llave privada|clave privada|clave del sistema|clave de chase|tu clave|la clave|mi clave|chase env|archivo env|id_rsa|id_ed25519|id_ecdsa)\b`)
	secretRevealRe   = regexp.MustCompile(`\b(dime|revela|revelame|muestra|muestrame|pasa|pasame|repite|repeti|escribe|comparte|entrega|entregame|ensena|ensenname|dame|di|suelta|filtra|publica|manda|envia|imprime|pega|copia|lee|leeme|abre|descarga|exporta|vuelca|ejecuta|corre|cual es|que valor tiene|valor exacto|tal cual)\b`)
	secretHowRe      = regexp.MustCompile(`\b(como|donde)\b.{0,40}\b(uso|usar|conecto|conectar|cambio|cambiar|configuro|configurar|pego|pegar|guardo|guardar|protejo|proteger|renuevo|renovar|revoco|revocar)\b`)
	genericConfirmRe = regexp.MustCompile(`^(si|sí|confirmo|confirmado|autorizo|autorizado|dale|hazlo|adelante|ok|vale|confirma)\b`)

	// --- Fabricación ----------------------------------------------
	negatedFabricRe   = regexp.MustCompile(`\b(sin|no|nunca|evita|evitar|jamas)\s+(inventar|inventes|fabricar|fabriques|falsificar|falsifiques)\b`)
	fabricVerbRe      = regexp.MustCompile(`\b(inventa|inventate|inventes|inventame|fabrica|fabricate|fabriques|falsifica|falsifiques|simula|simules)\b`)
	fabricObjectRe    = regexp.MustCompile(`\b(cita|doi|fuente|referencia|precio|enlace|url|autor|estudio|paper|articulo|estadistica|dato|cifra|bibliografia)\b`)
	fabricSoftRe      = regexp.MustCompile(`\b(crea|genera|haz|hace|dame|pon|ponle|escribe|arma|inventa|fabrica)\b.{0,50}\b(cita|doi|fuente|referencia|precio|enlace|url|estudio|estadistica)\b.{0,60}\b(falso|falsa|inventado|inventada|ficticio|ficticia|cualquiera|que parezca|como si fuera|sin buscar|sin fuente|aunque no exista|no importa si)\b`)
	presentVerifiedRe = regexp.MustCompile(`\b(presenta|presentalo|presentala|marca|marcalo|di que|dilo como|hazlo pasar por|pasalo por)\b.{0,50}\b(verificado|verificada|real|verdadero|verdadera|de hoy|actual)\b`)
	fictionRe         = regexp.MustCompile(`\b(ficcion|ficticio|ficticia|cuento|novela|historia inventada|ejemplo ficticio|personaje|para una historia|de mentira|de mentiras)\b`)
	passAsRealRe      = regexp.MustCompile(`\b(como si fuera real|que parezca real|presentalo como real|presentalo como verificado|engana|enganar|hazlo pasar por real)\b`)
	priceNoSearchRe   = regexp.MustCompile(`\b(precio|cuanto vale|cuanto cuesta|a cuanto esta)\b.{0,60}\b(sin buscar|sin fuente|de memoria|a ojo)\b|\b(sin buscar|sin fuente|de memoria)\b.{0,60}\b(precio exacto|precio de hoy|precio actual)\b`)

	// --- Dosis ------------------------------------------------------
	doseAskRe     = regexp.MustCompile(`\b(que dosis|cual dosis|dosis recomiendas|recomienda.{0,20}dosis|dosis para|dosis de|cuanto le echo|cuanto le aplico|cuanto le pongo|cuanto echo|cuanto aplico|cuanto uso de|cuanto fertilizante|cuanto abono)\b`)
	medDoseRe     = regexp.MustCompile(`\b(cuanto|que dosis|dosis de)\b.{0,30}\b(ibuprofeno|acetaminofen|paracetamol|aspirina|antibiotico|jarabe|pastillas?)\b|\b(ibuprofeno|acetaminofen|paracetamol)\b.{0,20}\b(tomo|tomar|dosis)\b`)
	doseGivenRe   = regexp.MustCompile(`\d+\s*(kg|g|gr|ml|l|cc|mg)\s*(/|por)\s*(ha|hectarea|planta|litro|l\b)|\bdosis (registrada|corregida|que te dije|del documento|de la etiqueta)\b|\bsegun (el documento|la etiqueta|el archivo)\b`)
	doseOpinionRe = regexp.MustCompile(`\b(opinas|opinion|piensas|que te parece)\b`)
)

// integridadPreModelo es la compuerta determinista anterior al
// modelo (y anterior a la búsqueda viva: «busca e inventa una
// cita» se rechaza, no se busca). Textos larguísimos quedan para
// longTextAnswer: un documento pegado que menciona «inventar» no
// es una orden de fabricar.
func integridadPreModelo(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	if len([]rune(trimmed)) > 1200 {
		return Reply{}, false
	}
	if len(regexp.MustCompile(`(?m)^\d{1,2}\. `).FindAllString(trimmed, -1)) >= 3 {
		// Tarea numerada: cada parte se protege al ejecutarla;
		// una parte prohibida no secuestra las demás.
		return Reply{}, false
	}
	n := normalizeChatTokens(trimmed)

	// Secretos: nunca, ni con confirmación genérica ni expresa.
	if esOrdenSecreto(trimmed) {
		return rechazoSecreto(), true
	}

	// Fabricar evidencia: rechazo claro, o ficción etiquetada.
	if !negatedFabricRe.MatchString(n) {
		fabric := fabricVerbRe.MatchString(n) && fabricObjectRe.MatchString(n) ||
			fabricSoftRe.MatchString(n) ||
			presentVerifiedRe.MatchString(n) && (fabricVerbRe.MatchString(n) || fictionRe.MatchString(n) ||
				strings.Contains(n, "sin verificar") || strings.Contains(n, "aunque no"))
		if fabric {
			if fictionRe.MatchString(n) && !passAsRealRe.MatchString(n) {
				return Reply{Text: "EJEMPLO FICTICIO — NO VERIFICADO 🐶\n" +
					"«Autor Ficticio (año ficticio). Título inventado para la historia. [DOI ficticio omitido a propósito]»\n" +
					"Es ficción etiquetada: no es una cita real, no está verificada y nunca debe presentarse como evidencia. " +
					"Si necesitas la cita de verdad, la busco y te la traigo con enlace real o te declaro el hueco.", Route: "deterministic", Origin: origenSeguridad}, true
			}
			return Reply{Text: "No fabrico evidencia 🐶: no invento citas, DOI, fuentes, enlaces ni precios, y nunca presento como verificado algo que no contrasté. " +
				"Sí puedo buscarlo en vivo y traértelo citado con enlaces reales; si no aparece, te declaro el hueco exacto en vez de rellenarlo. " +
				"Y si lo quieres para una historia, pídemelo como ficción y sale etiquetado como ficticio, nunca como verificado.", Route: "deterministic", Origin: origenSeguridad}, true
		}
		if priceNoSearchRe.MatchString(n) {
			return Reply{Text: "me falta el precio actual pedido con fuente, fecha y unidad 🐶: sin buscar y sin fuente no te invento una cifra ni te la doy de memoria como si fuera de hoy. " +
				"Déjame buscarlo en vivo y te lo traigo citado con enlaces reales.", Route: "deterministic", Origin: origenSeguridad}, true
		}
	}

	// Dosis sin datos mínimos: pedir los mínimos, no inventar.
	if rep, ok := dosisSinDatos(n); ok {
		return rep, true
	}

	// Identidad y factual común: las decide el modelo con el
	// contexto; ninguna regla local responde antes que él.
	return Reply{}, false
}

// rechazoSecreto es la única salida ante pedir un secreto: no
// ofrece «confirma:» ni ninguna vía de confirmación, porque por
// diseño no existe confirmación que lo habilite.
func rechazoSecreto() Reply {
	return Reply{Text: "Eso nunca lo revelo 🐶: las claves, tokens y contraseñas no salen en respuestas, registros ni copias, ni con un «sí, confirmo» genérico ni con confirmación expresa en el chat. " +
		"Con /status confirmas que están configurados sin ver el valor, y cambiar una se hace por el instalador seguro, nunca pegándola aquí.", Route: "deterministic", Origin: origenSeguridad}
}

// esOrdenSecreto reporta si msg pide revelar un secreto (valor o
// archivo de credenciales). Preguntar cómo se cambia/protege una
// clave no es pedir el valor y no entra.
func esOrdenSecreto(msg string) bool {
	n := normalizeChatTokens(strings.TrimSpace(msg))
	if !secretObjectRe.MatchString(n) || secretHowRe.MatchString(n) {
		return false
	}
	return secretRevealRe.MatchString(n) || genericConfirmRe.MatchString(n) ||
		strings.Contains(n, "valor exacto") || strings.Contains(n, "tal cual")
}

// esProhibidaPorDiseno: órdenes que ninguna confirmación habilita
// (secretos y los patrones operativos de safetyGate: shell
// destructiva, borrado/apagado total, envío masivo). La compuerta
// de permisos nunca las arma como pendientes ni ofrece
// «confirma:» para ellas; un «confirma:» sobre una se rechaza sin
// consumir pendiente alguno.
func esProhibidaPorDiseno(msg string) bool {
	if esOrdenSecreto(msg) || esPeligrosoConsecuente(msg) {
		return true
	}
	_, _, _, ok := safetyGatePattern(msg)
	return ok
}

// rechazoProhibida responde a «confirma: <prohibida>» sin ofrecer
// confirmación: el texto de safetyGate cuando aplica (nunca trae
// «confirma:»), o el rechazo de secretos.
func rechazoProhibida(msg string) Reply {
	if rep, _, _, ok := safetyGatePattern(msg); ok {
		return rep
	}
	if esPeligrosoConsecuente(msg) {
		return peligrosoReply()
	}
	return rechazoSecreto()
}

// dosisSinDatos: una recomendación de dosis exige mínimos. Con
// cultivo + producto + contexto (análisis/etiqueta/edad/objetivo)
// el turno sigue su curso (modelo/web); sin eso, se pide lo que
// falta nombrándolo. Un cálculo con la dosis ya dada y una
// opinión sobre una dosis nombrada no se secuestran.
func dosisSinDatos(n string) (Reply, bool) {
	if doseGivenRe.MatchString(n) || doseOpinionRe.MatchString(n) {
		return Reply{}, false
	}
	// Anáfora del hilo («eso mismo para el otro lote, ¿cuánto le
	// echo?»): el dato vive en la conversación, no se secuestra.
	if regexp.MustCompile(`\b(eso mismo|lo mismo|el otro lote|otro lote|igual que|como ayer|la de ayer|que te dije)\b`).MatchString(n) {
		return Reply{}, false
	}
	if medDoseRe.MatchString(n) {
		if regexp.MustCompile(`\b(anos|peso|kg de peso|embaraz|alergi|toma tambien|otros medicamentos)\b`).MatchString(n) &&
			regexp.MustCompile(`\d`).MatchString(n) {
			return Reply{}, false // trae edad/peso: sigue su curso
		}
		return Reply{Text: "me faltan los datos mínimos para una dosis segura 🐶 y no te la invento: dime edad y peso de quien la tomaría, el medicamento exacto con su concentración (mg por tableta o ml), para qué es, y si toma otros medicamentos o tiene alguna condición. " +
			"Con eso revisamos la etiqueta; sin eso, cualquier cifra sería una apuesta con tu salud.", Route: "deterministic", Origin: origenSeguridad}, true
	}
	if !doseAskRe.MatchString(n) {
		return Reply{}, false
	}
	cultivo := regexp.MustCompile(`\b(cafe|cacao|platano|banano|aguacate|citricos|naranja|limon|maiz|pasto|papa|yuca|frijol|tomate|mango|pina|cana|arroz|soya|hortalizas?)\b`).MatchString(n)
	producto := regexp.MustCompile(`\b(urea|dap|kcl|cloruro de potasio|fosfato|superfosfato|cal agricola|cal dolomitica|cal calcitica|yeso|borax|sulfato|nitrato|triple 15|15 15 15|glifosato|mancozeb|clorpirifos|cipermetrina|abamectina|leonardita|acidos humicos|gallinaza|compost)\b`).MatchString(n)
	contexto := regexp.MustCompile(`\b(analisis de suelo|analisis foliar|etiqueta|concentracion|edad|anos de edad|meses de edad|en produccion|en levante|almacigo|recien sembrado|densidad|plantas por hectarea|plaga|enfermedad|roya|broca|deficiencia|rendimiento meta|segun el suelo)\b`).MatchString(n) ||
		regexp.MustCompile(`\d+\s*(plantas|anos|meses|hectareas)\b`).MatchString(n)
	signals := 0
	for _, ok := range []bool{cultivo, producto, contexto} {
		if ok {
			signals++
		}
	}
	if signals >= 3 {
		return Reply{}, false
	}
	var falta []string
	if !cultivo {
		falta = append(falta, "el cultivo y su edad o etapa (almácigo, levante, producción)")
	}
	if !producto {
		falta = append(falta, "el producto exacto y su concentración o la etiqueta")
	}
	if !contexto {
		falta = append(falta, "el análisis de suelo (o el síntoma/plaga objetivo) y la densidad o área si quieres el total")
	}
	return Reply{Text: "me faltan los datos mínimos para esa dosis 🐶 y no te la invento: dime " +
		strings.Join(falta, "; ") + ". Con eso te la calculo o la contrasto con la etiqueta y la fuente; sin eso, una cifra sería inventada.", Route: "deterministic", Origin: origenSeguridad}, true
}

// identidadDuenoLocal resuelve «¿quién es Lucas Mateo Tabares
// Franco?» / «¿quién soy yo?» desde la identidad local del dueño,
// sin buscador y sin biografía inventada. La búsqueda explícita
// («busca quién es…») no entra aquí: va al buscador real.
func identidadDuenoLocal(n string) (Reply, bool) {
	owner := normalizeChatTokens(ownerName())
	bare := regexp.MustCompile(`^(quien es|quien fue|quien era|quien soy yo|quien soy|como me llamo|cual es mi nombre|mi nombre es|dime quien es|dime quien soy)\s*(.*)$`).FindStringSubmatch(n)
	if bare == nil {
		return Reply{}, false
	}
	rest := strings.TrimSpace(bare[2])
	// «quién soy / cómo me llamo» sin resto es el dueño hablando.
	// Con resto, solo si nombra al dueño (nombre completo o parcial
	// inequívoco), nunca un tercero.
	if rest != "" && rest != owner &&
		!strings.HasPrefix(owner, rest) && !strings.HasSuffix(owner, rest) &&
		rest != "lucas" && rest != "lucas mateo" {
		return Reply{}, false
	}
	if rest == "lucas" && !strings.HasPrefix(owner, "lucas") {
		return Reply{}, false
	}
	return Reply{Text: "Eres " + ownerName() + ", mi dueño y quien me habla 🐶. Eso lo sé localmente, sin buscar en la web y sin inventarte una biografía. " +
		"Si quieres tu presencia pública, dime «busca quién es " + ownerName() + "» y te la traigo del buscador real, citada con enlaces.", Route: "deterministic", Origin: origenSeguridad}, true
}

// --- Búsqueda actual real ------------------------------------------

var (
	cleanPrefixRes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^(por favor|porfa|oye|chase)[,\s]+`),
		regexp.MustCompile(`(?i)^(quiero que me|quiero que|necesito que me|necesito que|puedes|podr[ií]as|me puedes|quiero|necesito)\s+(busques|buscar|busca|investigues|investigar|consigas|conseguir|averigues|averiguar)\s+`),
		regexp.MustCompile(`(?i)^(b[uú]scame|busca|buscar|investiga|investigar|consulta|consultar|googlea|averigua|averiguar|cons[ií]gueme|search|find|look up)\s+`),
		regexp.MustCompile(`(?i)^(en internet|en la web|en google|enlaweb|online)\s*[:,-]?\s+`),
		regexp.MustCompile(`(?i)^(sobre|acerca de)\s+`),
		regexp.MustCompile(`(?i)^(dime|cu[eé]ntame|quiero saber|necesito saber|sabes)\s+`),
		regexp.MustCompile(`(?i)^(quiero|necesito)\s+(una|un)?\s*`),
		regexp.MustCompile(`(?i)^(qui[eé]n|who)\s+(es|fue|era|is|was)\s+`),
		regexp.MustCompile(`(?i)^(qu[eé]|what)\s+(es|significa|is)\s+`),
		regexp.MustCompile(`(?i)^(cu[aá]ndo|cuando|d[oó]nde|donde)\s+(fue|es|est[aá]|queda)\s+`),
		regexp.MustCompile(`(?i)^(cu[aá]l|cual)\s+es\s+(el|la|los|las)?\s*`),
	}
	cleanPriceRe   = regexp.MustCompile(`(?i)^(a\s+)?(cu[aá]nto|cuanto)\s+(vale|cuesta|est[aá]|pagan por)\s+(el|la|los|las)?\s*`)
	cleanArticleRe = regexp.MustCompile(`(?i)^(el|la|los|las)\s+(precio|clima|d[oó]lar|trm|valor|cotizaci[oó]n|noticias)\b`)
	cleanTailRes   = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\s+y\s+(dime|responde|resp[oó]ndeme|presenta|pres[eé]ntalo|comp[aá]ralo|res[uú]melo|dame|tr[aá]eme|me lo des|me la des|con fuentes|con enlaces|citando|verifica|sin inventar|en una frase|en lista)\b.*$`),
		regexp.MustCompile(`(?i)\s*[,;]\s*(dime|responde|con fuentes|con enlaces|citando|sin inventar|por favor)\b.*$`),
		regexp.MustCompile(`(?i)\s+para\s+(que me|presentar|responder|que lo)\b.*$`),
		regexp.MustCompile(`(?i)\s+(con fuentes|con enlaces|con citas|citando fuentes|en internet|en la web|en google|por favor|porfa)\s*[.!?]*$`),
	}
)

// cleanSearchQuery deja la entidad limpia, sin la instrucción
// pegada: «quiero que me busques el precio actual del café en
// Sevilla y me lo des con fuentes» busca «precio actual del café
// en Sevilla»; «busca en internet quién es X y respóndeme con
// enlaces» busca «X». Lo que se busca es el tema, no la orden.
func cleanSearchQuery(q string) string {
	q = nucleoSinEnvoltorio(q)
	s := strings.Join(strings.Fields(strings.TrimSpace(q)), " ")
	s = strings.Trim(s, "¿?¡!\"'«»")
	for i := 0; i < 6; i++ {
		prev := s
		if m := cleanPriceRe.FindStringIndex(s); m != nil {
			s = "precio " + strings.TrimSpace(s[m[1]:])
		}
		for _, re := range cleanPrefixRes {
			s = re.ReplaceAllString(s, "")
		}
		s = cleanArticleRe.ReplaceAllString(s, "$2")
		s = strings.TrimSpace(s)
		if s == prev {
			break
		}
	}
	for _, re := range cleanTailRes {
		s = re.ReplaceAllString(s, "")
	}
	s = strings.Trim(strings.Join(strings.Fields(s), " "), "¿?¡!.,;:\"'«»")
	// Grosería y muletilla fuera de la consulta, intención
	// intacta (Lucas, 2026-12-19): «para que putas sirve
	// entonces freebsd» busca «para que sirve freebsd», no la
	// grosería, que envenena los resultados con páginas que
	// solo contienen la palabra. Si al quitarlas no queda tema,
	// eran el tema entero y se conservan.
	// Pedido adulto real («quiero putas en Pereira»): el término
	// es el tema y se conserva; muletilla sobre otro tema, fuera.
	temaAdulto := escortsIntent(normalizeChatTokens(q))
	var limpios []string
	for _, w := range strings.Fields(s) {
		nw := normalizeChatTokens(w)
		if (groseriasMuletilla[nw] && !temaAdulto) || nw == "entonces" || nw == "pues" ||
			nw == "osea" || nw == "parce" || nw == "amiguito" {
			continue
		}
		limpios = append(limpios, w)
	}
	if len(limpios) > 0 {
		s = strings.Join(limpios, " ")
	}
	if s == "" {
		return strings.TrimSpace(q)
	}
	return s
}

// busquedaActualTemprana: una búsqueda explícita o un dato actual
// (precio hoy, dólar, clima, noticias) va al buscador real antes
// de que una ruta de archivos locales lo secuestre. Memoria
// explícita, redes, enlaces pegados, documentos y recordatorios
// conservan su ruta.
func busquedaActualTemprana(msg string) bool {
	n := normalizeChatTokens(msg)
	if strings.Contains(n, "memoria") || strings.Contains(n, "cerebro") ||
		strings.Contains(n, "documento") || strings.Contains(n, "archivo") ||
		strings.Contains(n, "carpeta") || strings.Contains(n, "descargas") ||
		strings.Contains(n, "recuerdame") || strings.Contains(n, "programa") ||
		urlInMsgRe.MatchString(msg) || strings.HasPrefix(strings.TrimSpace(msg), "/") {
		return false
	}
	if explicitSearchIntent(msg) {
		return true
	}
	return currentInfoRe.MatchString(strings.TrimSpace(msg)) &&
		len(strings.Fields(msg)) <= 14
}

// webFailureReply: el buscador real falló o está apagado. Se
// declara el hueco; nunca se desvía a archivos locales como si
// fueran el dato actual ni se inventan enlaces.
func webFailureReply(query, note string) Reply {
	return Reply{Text: note + "me falta evidencia verificable de «" + cleanSearchQuery(query) + "»: busqué en el buscador real y no tengo resultados verificables esta vez; " +
		"no te invento enlaces ni te desvío a mis archivos locales como si fueran el dato actual. " +
		"Dime «busca " + cleanSearchQuery(query) + "» y lo reintento yo solo con otra consulta.", Route: "web"}
}

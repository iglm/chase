package agent

// Búsqueda en vivo y estado web real (fallo real Lucas 2026-12-17):
// «quiero putas» inventó un enlace del hilo y dijo no tener web;
// «por que no tienes conexion a la web?» cayó en plantilla.
// Regla: pedido de búsqueda (adulta legal entre adultos incluida,
// sin moralizar) ejecuta el buscador real y trae enlaces reales
// verificados; nunca inventa evidencia; la conexión se prueba en
// vivo antes de responder su estado.

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/precios"
	"github.com/iglm/chase/internal/web"
)

var busquedaCacheGlobal = NuevaBusquedaCache(OpcionesBusquedaCache{})

var (
	adultSearchRe = regexp.MustCompile(`\b(putas?|escorts?|prepago|prostitutas?|acompanantes?|porno|pornografia|xxx|sexo gratis)\b`)
	liveSearchRe  = regexp.MustCompile(`\b(quiero que me busques|consigueme|quiero una web|quiero una pagina|busca en la web|busca en internet|buscame en la web|buscame en internet)\b`)
	webStatusRe   = regexp.MustCompile(`(conexion a la web|tienes internet|tienes web|sin web|no tienes web|conectado a internet|acceso a internet)`)
)

func (a *Agent) busquedaVivaAnswer(msg string) (Reply, bool) {
	n := normalizeChatTokens(msg)
	if webStatusRe.MatchString(n) {
		return a.webStatusLive(), true
	}
	// Precedencia del router: esta ruta corre en answerInner antes
	// de las plantillas, del cálculo determinista y del modelo, así
	// que una intención actual detectada aquí va al buscador real
	// con 0 tokens de modelo y nunca se responde de memoria. Las
	// guardas del detector (no busques, documento/pdf, cálculo
	// puro, memoria personal, comillas citando) devuelven false y
	// el mensaje sigue a su ruta propia.
	actual, comparativa := intencionActual(msg)
	if !actual && (strings.Contains(n, "documento") || strings.Contains(n, "archivo") || strings.Contains(n, "excel")) {
		return Reply{}, false // buscar EN el documento no es web
	}
	adult := adultSearchRe.MatchString(n)
	live := liveSearchRe.MatchString(n) || actual
	// busca:/search: con dato actual (TRM, última versión, precio
	// hoy) va a web, no a memoria; busca: de tema propio sigue
	// siendo memoria documentada. El prefijo se mira en el mensaje
	// crudo: la normalización ya quitó los dos puntos.
	rawLow := strings.ToLower(strings.TrimSpace(msg))
	if strings.HasPrefix(rawLow, "busca:") || strings.HasPrefix(rawLow, "search:") {
		rest := strings.TrimSpace(msg[strings.Index(msg, ":")+1:])
		if actual || currentInfoRe.MatchString(rest) || strings.Contains(normalizeChatTokens(rest), "ultima version") || strings.Contains(normalizeChatTokens(rest), "trm") {
			live = true
		} else {
			return Reply{}, false
		}
	}
	if !adult && !live {
		return Reply{}, false
	}
	// El tope corto es para la búsqueda viva genérica; la intención
	// actual trae su propio tope en el detector (un pedido tipo
	// «precios de Flamma, la más barata y la más cara» pasa de 16
	// palabras y no debe caer al modelo por largo).
	if len(strings.Fields(n)) > 16 && !adult && !actual {
		return Reply{}, false
	}
	// Entidad limpia, sin la instrucción pegada («quiero que me
	// busques X» busca X, no la orden entera).
	query := cleanSearchQuery(msg)
	if comparativa && !strings.Contains(normalizeChatTokens(query), "precio") {
		query += " precio"
	}
	if adult && !strings.Contains(normalizeChatTokens(query), "colombia") {
		query += " Colombia"
	}
	clase := EvidenciaGeneral
	if comparativa || precioRe.MatchString(n) {
		clase = EvidenciaPrecio
	}
	if strings.Contains(n, "trm") {
		clase = EvidenciaTRM
	}
	if ev, ok := busquedaCacheGlobal.Obtener(query, clase); ok {
		res, provider := ev.Resultados, ev.Proveedor+" (caché "+ev.ObtenidaEn.Format("2006-01-02 15:04 MST")+")"
		if comparativa {
			return Reply{Text: tablaComparativaPrecios(res, provider), Route: "web"}, true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "🌐 Resultados web vía %s.\n", provider)
		for i, r := range res {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "\n%d. %s\n   %s\n   %s", i+1, r.Title, r.URL, r.Snippet)
		}
		return Reply{Text: b.String(), Route: "web"}, true
	}
	if _, ok := busquedaCacheGlobal.ObtenerNegativa(query, clase); ok && actual && a.webClient().SearchEnabled() {
		return Reply{Text: "Busqué en vivo hace poco «" + query + "» y no hubo resultados verificables; ese «no sé» cuesta 0 tokens y no te invento el dato. Lo reintento cuando pase la espera o cambies la consulta.", Route: "web"}, true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	res, provider, err := a.webClient().Search(ctx, query)
	if (err != nil || len(res) == 0) && adult {
		alt := adultSearchRe.ReplaceAllString(normalizeChatTokens(query), "escorts")
		res, provider, err = a.webClient().Search(ctx, alt+" directorio")
	}
	if err == nil && len(res) > 0 {
		busquedaCacheGlobal.Guardar(query, clase, provider, res)
		busquedaCacheGlobal.RegistrarExito(provider)
	}
	if err != nil || len(res) == 0 {
		busquedaCacheGlobal.RegistrarFallo(query, clase, provider, err, 0)
		// Declaración honesta: sin evidencia del buscador no se
		// inventan precios, enlaces ni un orden barata/cara, y
		// tampoco se desvía al modelo ni a archivos locales como
		// si fueran el dato actual.
		apagada := ""
		if !a.webClient().SearchEnabled() {
			apagada = "La búsqueda web está apagada por configuración, así que no pude buscar en internet. "
		}
		if comparativa {
			return Reply{Text: apagada + fmt.Sprintf("Busqué en vivo «%s» y el buscador no devolvió resultados verificables esta vez; no te invento precios ni enlaces ni te digo cuál es la más barata o la más cara sin evidencia ni te desvío a mis archivos locales como si fueran el dato actual. Dime la presentación o la ciudad y lo reintento con otra consulta.", query), Route: "web"}, true
		}
		if actual {
			return Reply{Text: apagada + fmt.Sprintf("Busqué en vivo «%s» y el buscador no devolvió resultados verificables esta vez; no te invento el dato actual ni enlaces ni te desvío a mis archivos locales como si fueran el dato actual. Lo reintento con otra consulta cuando quieras.", query), Route: "web"}, true
		}
		return Reply{Text: fmt.Sprintf("Busqué en vivo «%s» y el buscador no devolvió resultados verificables esta vez; no te invento enlaces. Dime la ciudad y lo intento con otra consulta.", query), Route: "web"}, true
	}
	if comparativa {
		return Reply{Text: tablaComparativaPrecios(res, provider), Route: "web"}, true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🌐 Resultados web vía %s. Esto es lo que encontré de verdad:\n", provider)
	for i, r := range res {
		if i >= 5 {
			break
		}
		fmt.Fprintf(&b, "\n%d. %s\n   %s", i+1, r.Title, r.URL)
		if r.Snippet != "" {
			fmt.Fprintf(&b, "\n   %s", r.Snippet)
		}
	}
	b.WriteString("\n\n¿Quieres que abra alguno o que filtre por ciudad?")
	return Reply{Text: b.String(), Route: "web"}, true
}

// --- Detector de intención actual ----------------------------------
//
// Un dato que cambia con el tiempo (precio, hoy, última versión,
// clima, TRM, disponibilidad, más barata/cara, noticias, horarios,
// stock) no se responde de memoria ni con el modelo: va al
// buscador real antes que cualquier plantilla o cálculo. El
// detector es determinista (0 tokens) y sus guardas mandan sobre
// la señal: «no busques», buscar en ese pdf/documento, cálculo
// puro con cifras dadas, memoria personal y texto entre comillas
// citado devuelven false para que cada uno siga su ruta.

var (
	// Guardas: se evalúan antes que cualquier señal positiva.
	noBuscarRe      = regexp.MustCompile(`\b(no busques|no buscar|sin buscar|no quiero que busques|no consultes (internet|la web)|no uses (internet|la web|el buscador)|no googlees|responde sin buscar|sin consultar internet)\b`)
	explicitWebRe   = regexp.MustCompile(`\b(busca|buscame|consulta|mira|revisa) en (internet|la web|google)\b`)
	documentoRe     = regexp.MustCompile(`\b(documento|archivo|excel)\b|\b(en|segun|del|de) (ese|este|el|la|esa|esta) (pdf|texto|hoja)\b|\b(pdf|documento|archivo|texto) que te (pase|subi|mande|envie)\b|\ben (ese|este) (pdf|documento|archivo)\b`)
	memoriaPersRe   = regexp.MustCompile(`\b(en tu memoria|en el cerebro|busca en (tu |la |mi )?memoria|que recuerdas|recuerdas (de|que|cuando)|que sabes de mi|como me llamo|quien soy|mi nombre|mi cumpleanos|donde vivo|como se llama mi perro|que hay en mi agenda|mis recordatorios|cuanto pague|cuanto me costo|precio que te (dije|conte|pase)|que te dije|lo que te conte|mi horario de (trabajo|clases)|mi disponibilidad)\b`)
	calculoPuroRe   = regexp.MustCompile(`\b(calcula|calcular|cuanto es|cuanto da|cuanto seria|cuanto pago|cuanto pagaria|suma|resta|multiplica|divide|promedio de|porcentaje de)\b[^?]*\d|\d+\s*(mas|menos|por|entre|\+|\*|/)\s*\d+|\d+\s*(%|por ciento)\s*de\s*\d+`)
	calculoBaseRe   = regexp.MustCompile(`\d{4,}[^?]*\d+\s*(%|por ciento)|\d+\s*(%|por ciento)\s*de\s*\d{4,}|\d+\s*(mas|menos|por|entre|\+|\*|/)\s*\d+`)
	definicionalRe  = regexp.MustCompile(`^(que es|que significa|define|defineme|explicame que es|explica que es|como funciona|que son)\b`)
	historicoRe     = regexp.MustCompile(`\b(ayer|semana pasada|mes pasado|ano pasado|historico|historica)\b|\b(en|del|de) (19|20)\d\d\b`)
	recordatorioRe  = regexp.MustCompile(`^(recuerdame|avisame|programa|agenda|ponme un recordatorio)\b|\b(cada dia|todos los dias|diariamente|automatizacion|automatizaciones)\b|^crea (una |un )?(automatizacion|recordatorio|evento|tarea)\b|\bcada \d+ (horas|minutos)\b`)
	opinionRe       = regexp.MustCompile(`\b(que opinas|tu opinion|que piensas|que te parece|crees que)\b`)
	metaInstruccRe  = regexp.MustCompile(`^si (una herramienta|falla|no puedes|no encuentras|el buscador)\b|\b(cambia de estrategia|declara que dato te falta|en vez de devolverme la tarea)\b`)
	crearHorarioRe  = regexp.MustCompile(`\b(crea|creame|haz|hazme|hacer|arma|armame|disena|disename|organiza|organizame|prepara|preparame|monta)\b[^?]*\bhorarios?\b`)
	estoyDisponibRe = regexp.MustCompile(`\b(estoy|yo estoy|quedo|quede) disponible\b`)

	// Señales positivas sobre el texto normalizado (sin acentos).
	comparativaRe  = regexp.MustCompile(`\bmas (barat[oa]s?|car[oa]s?|economic[oa]s?)\b|\b(menor|mayor) precio\b|\bprecio mas (bajo|alto)\b|\bdonde (es|sale|esta) mas barato\b|\bcheapest\b|\bmost expensive\b`)
	precioRe       = regexp.MustCompile(`\b(precios?|tarifas?|cotizacion|cotizaciones)\b|\bcuanto (vale|cuesta|esta|pagan)\b|\ba cuanto (esta|sale)\b|\ba como esta\b|\bvalor (actual|de hoy|del dolar|de la trm)\b|\bcosto actual\b|\bprice today\b|\bhow much (is|does)\b`)
	versionRe      = regexp.MustCompile(`\b(ultima|mas reciente|nueva) version\b|\bversion (actual|mas reciente|nueva|vigente)\b|\bque version (de|hay|salio|va)\b|\bactualizacion mas reciente\b|\blatest version\b`)
	climaRe        = regexp.MustCompile(`\bclima\b|\bpronostico (del tiempo|del clima|de lluvia)\b|\bva a llover\b|\btemperatura (hoy|actual|en|de hoy)\b|\bcomo esta el tiempo\b|\bweather\b`)
	trmRe          = regexp.MustCompile(`\btrm\b|\btasa de cambio\b|\b(dolar|euro) (hoy|actual|a como|cuanto)\b|\bcuanto esta el (dolar|euro)\b|\bvalor del (dolar|euro)\b`)
	disponibRe     = regexp.MustCompile(`\bdisponibilidad\b|\b(esta|sigue|hay|queda|quedan|tienen|tiene) disponibles?\b|\bdisponibles? (en|hoy|ahora|para)\b|\bdisponibles?\s*$|\bquedan unidades\b|\bhay existencias\b|\bin stock\b|\bout of stock\b`)
	noticiasRe     = regexp.MustCompile(`^noticias$|\b(ultimas|recientes) noticias\b|\bnoticias (de hoy|de|del|sobre|recientes)\b|\btitulares (de hoy|del dia)\b|\bque paso hoy\b|\bultima hora\b|\b(latest|today) news\b|\bnews today\b`)
	horariosRe     = regexp.MustCompile(`^horarios?$|\bhorarios? del \w+\b|\bhorarios? de (atencion|apertura|cierre|la|el|los|las|una|un)\b|\bhorarios?\b[^?]*\b(hoy|manana|atencion|apertura)\b|\ba que hora (abre|cierra|abren|cierran)\b|\bhora de (apertura|cierre)\b|\besta (abierto|cerrado)\b|\bopening hours\b`)
	stockRe        = regexp.MustCompile(`\bstock\b|\bexistencias (de|en|hay)\b`)
	hoyDatoRe      = regexp.MustCompile(`\b(precio|precios|clima|noticias|trm|dolar|euro|vale|cuesta|horarios?|disponibles?|disponibilidad|stock|version|temperatura|lluvia|que paso|como esta|a cuanto|valor|cotizacion|abierto|cerrado|resultado|tarifas?)\b`)
	fuerteActualRe = regexp.MustCompile(`\b(hoy|actual|ultima version|disponibles?|disponibilidad|stock|mas barat[oa]s?|mas car[oa]s?|horarios? de atencion)\b`)
	citaRe         = regexp.MustCompile(`"[^"]*"|“[^”]*”|«[^»]*»|'[^']{8,}'`)
)

// intencionActual dice si el mensaje pide un dato actual que debe
// ir a la web antes que al modelo, y si además es una comparativa
// de precios (más barata/cara). Las guardas tienen precedencia
// sobre las señales.
func intencionActual(msg string) (actual, comparativa bool) {
	// Comillas citando: lo citado no dispara; solo cuenta lo que
	// el usuario pide fuera de la cita («explica la frase "el
	// precio de hoy subió"» no busca; «precio de "Flamma 500" hoy»
	// sí, porque precio/hoy están fuera).
	if sinCita := citaRe.ReplaceAllString(msg, " "); sinCita != msg {
		return intencionActualSinCitas(sinCita)
	}
	return intencionActualSinCitas(msg)
}

func intencionActualSinCitas(msg string) (actual, comparativa bool) {
	n := normalizeChatTokens(msg)
	// Pedido compuesto o larguísimo: es trabajo mixto para el
	// modelo con herramientas, no una consulta actual corta.
	if len(strings.Fields(n)) > 36 {
		return false, false
	}
	if urlInMsgRe.MatchString(msg) {
		return false, false // enlace pegado: ruta de lectura
	}
	explicitWeb := explicitWebRe.MatchString(n)
	if noBuscarRe.MatchString(n) && !explicitWeb {
		return false, false
	}
	if documentoRe.MatchString(n) && !explicitWeb {
		return false, false
	}
	if memoriaPersRe.MatchString(n) && !explicitWeb {
		return false, false
	}
	if recordatorioRe.MatchString(n) {
		return false, false
	}
	// Opinión y meta-instrucción hipotética no son pedido del dato:
	// «qué opinas del clima de mañana» conversa; «si una
	// herramienta falla al buscar el precio… declara qué falta»
	// instruye conducta, no pide el precio ahora.
	if (opinionRe.MatchString(n) || metaInstruccRe.MatchString(n)) && !explicitWeb {
		return false, false
	}
	if estoyDisponibRe.MatchString(n) {
		return false, false
	}
	comparativa = comparativaRe.MatchString(n)
	// Cálculo puro con cifras dadas: determinista local, salvo que
	// el dato externo sea el que falta (precio hoy, TRM, stock…).
	if calculoPuroRe.MatchString(n) && !trmRe.MatchString(n) &&
		!climaRe.MatchString(n) && !noticiasRe.MatchString(n) &&
		!disponibRe.MatchString(n) && !stockRe.MatchString(n) && !comparativa &&
		(!fuerteActualRe.MatchString(n) || calculoBaseRe.MatchString(n)) {
		return false, false
	}
	// Histórico sin señal de hoy: no es dato actual.
	if historicoRe.MatchString(n) && !strings.Contains(n, "hoy") &&
		!strings.Contains(n, "actual") && !versionRe.MatchString(n) {
		return false, false
	}
	// Definición («qué es el precio de equilibrio», «qué es la
	// TRM»): concepto, no dato de hoy.
	if definicionalRe.MatchString(n) && !fuerteActualRe.MatchString(n) {
		return false, false
	}
	if crearHorarioRe.MatchString(n) && !strings.Contains(n, "atencion") &&
		!strings.Contains(n, "apertura") {
		return false, false
	}
	// busca:/search: es memoria documentada salvo dato actual
	// fuerte; «busca: precio que anoté» no sale a internet.
	rawLow := strings.ToLower(strings.TrimSpace(msg))
	if (strings.HasPrefix(rawLow, "busca:") || strings.HasPrefix(rawLow, "search:")) &&
		!fuerteActualRe.MatchString(n) && !trmRe.MatchString(n) &&
		!climaRe.MatchString(n) && !noticiasRe.MatchString(n) && !comparativa {
		return false, false
	}
	if comparativa || precioRe.MatchString(n) || versionRe.MatchString(n) ||
		climaRe.MatchString(n) || trmRe.MatchString(n) || disponibRe.MatchString(n) ||
		noticiasRe.MatchString(n) || horariosRe.MatchString(n) || stockRe.MatchString(n) {
		return true, comparativa
	}
	// «hoy» solo dispara con un dato externo al lado: «hoy estoy
	// cansado» o «qué día es hoy» no salen a la web.
	if strings.Contains(n, "hoy") && hoyDatoRe.MatchString(n) {
		return true, comparativa
	}
	return false, false
}

// tablaComparativaPrecios presenta la comparativa (caso Flamma:
// precios, la más barata y la más cara) como tabla de enlaces
// reales del buscador, 0 tokens de modelo. El orden barata/cara
// solo se afirma entre precios visibles en los fragmentos; si no
// hay precios comparables visibles, se declara y no se inventa.
func tablaComparativaPrecios(res []web.Result, provider string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🌐 Resultados web vía %s. Esto es lo que encontré de verdad:\n\n", provider)
	b.WriteString("| # | Fuente | Enlace | Dato visible |\n|---|---|---|---|\n")
	type precioVisible struct {
		texto string
		valor float64
		url   string
	}
	var precios []precioVisible
	for i, r := range res {
		if i >= 5 {
			break
		}
		fmt.Fprintf(&b, "| %d | %s | %s | %s |\n", i+1,
			celdaTabla(r.Title, 80), r.URL, celdaTabla(r.Snippet, 180))
		for _, m := range precioVisibleRe.FindAllString(r.Title+" "+r.Snippet, -1) {
			if v, ok := parsePrecioVisible(m); ok {
				precios = append(precios, precioVisible{texto: strings.TrimSpace(m), valor: v, url: r.URL})
			}
		}
	}
	if len(precios) >= 2 {
		menor, mayor := precios[0], precios[0]
		for _, p := range precios[1:] {
			if p.valor < menor.valor {
				menor = p
			}
			if p.valor > mayor.valor {
				mayor = p
			}
		}
		if menor.valor < mayor.valor {
			fmt.Fprintf(&b, "\nEntre los precios visibles en los fragmentos, el menor es %s (%s) y el mayor es %s (%s). Verifica presentación, vigencia y envío en cada enlace antes de comprar: el fragmento puede mezclar presentaciones y no es la ficha completa.",
				menor.texto, menor.url, mayor.texto, mayor.url)
			return b.String()
		}
	}
	b.WriteString("\nCon estos fragmentos no puedo afirmar cuál es la más barata ni la más cara: no traen precios comparables visibles. Te dejo los enlaces reales para verificarlos y no te invento el orden.")
	return b.String()
}

var precioVisibleRe = regexp.MustCompile(`(?i)(?:\$|COP\s*|USD\s*)\s*\d[\d.,]*|\d[\d.,]*\s*(?:pesos|COP)\b`)

// parsePrecioVisible lee un monto visible en formato colombiano
// ($45.900, 45.900 pesos) o plano ($45900, $9.99) sin adivinar:
// lo que no parsea limpio no entra a la comparativa.
func parsePrecioVisible(s string) (float64, bool) {
	num := regexp.MustCompile(`\d[\d.,]*`).FindString(s)
	num = strings.Trim(num, ".,")
	if num == "" {
		return 0, false
	}
	if regexp.MustCompile(`^\d{1,3}(\.\d{3})+(,\d+)?$`).MatchString(num) {
		num = strings.ReplaceAll(num, ".", "")
		num = strings.Replace(num, ",", ".", 1)
	} else if regexp.MustCompile(`^\d{1,3}(,\d{3})+(\.\d+)?$`).MatchString(num) {
		num = strings.ReplaceAll(num, ",", "")
	} else {
		num = strings.Replace(num, ",", ".", 1)
	}
	if strings.Contains(s, "$") || strings.Contains(strings.ToUpper(s), "COP") || strings.Contains(strings.ToLower(s), "pesos") {
		cent, err := precios.ParseCOP(s)
		if err != nil || cent <= 0 {
			return 0, false
		}
		return float64(cent) / 100, true
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || v <= 0 || v > 1e10 {
		return 0, false
	}
	return v, true
}

func celdaTabla(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", "/")
	if r := []rune(s); len(r) > maxRunes {
		s = string(r[:maxRunes]) + "…"
	}
	if s == "" {
		return "—"
	}
	return s
}

func (a *Agent) webStatusLive() Reply {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	res, provider, err := a.webClient().Search(ctx, "cafe Colombia hoy")
	if err == nil && len(res) > 0 {
		return Reply{Text: fmt.Sprintf("Sí tengo conexión a la web, Lucas, y te lo acabo de probar en vivo: busqué «cafe Colombia hoy» vía %s y volvieron %d resultados reales, el primero %s. Si antes te dije que no, fue un error mío.", provider, len(res), res[0].URL), Route: "web"}
	}
	return Reply{Text: fmt.Sprintf("Sí tengo conexión a la web configurada, Lucas; probé en vivo y el buscador falló esta vez (%v). No es que no tenga web: tengo buscador configurado (%s), pero la consulta no respondió; lo reintento cuando quieras.", err, a.webClient().Status("es")), Route: "web"}
}

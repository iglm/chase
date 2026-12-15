// Package promptfix mejora un pedido o prompt mal escrito sin
// gastar tokens y sin inventar datos: corrige errores de tecleo
// comunes en español con un diccionario prudente (solo palabras
// completas e inequívocas), ordena el pedido en Objetivo, Contexto,
// Restricciones, Salida y Verificación, y pregunta cuando detecta
// ambigüedad ("eso", "lo otro", "grande" sin medida) en vez de
// adivinar. Lo que el texto no dice queda marcado como sin
// especificar; nunca se rellena con datos inventados.
package promptfix

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Result es el pedido original, su versión mejorada, la lista de
// cambios aplicados y las preguntas para aclarar lo ambiguo.
type Result struct {
	Original  string
	Mejorado  string
	Cambios   []string
	Preguntas []string
}

// correcciones es el diccionario prudente: clave en minúsculas y sin
// acentos, valor tal como debe quedar. Solo entran palabras cuyo
// error es inequívoco; quedan fuera pares donde ambas formas existen
// y significan cosas distintas (echo/hecho, hay/ay, si/sí, mas/más),
// porque "corregir" eso sería adivinar.
var correcciones = map[string]string{
	// Prompt y tecnología.
	"promo": "prompt", "promos": "prompts", "promt": "prompt",
	"pront": "prompt", "promp": "prompt", "propmt": "prompt",
	"githup": "GitHub", "gihub": "GitHub",
	"wasap": "WhatsApp", "wasapp": "WhatsApp", "whasapp": "WhatsApp",
	"whatsap": "WhatsApp", "guasap": "WhatsApp",
	"telegran": "Telegram", "youtuve": "YouTube", "yutu": "YouTube",
	"intenet": "internet", "interned": "internet", "interent": "internet",
	"exel": "Excel", "excell": "Excel", "ecsell": "Excel",
	"aplicasion": "aplicación", "aplicacion": "aplicación",
	"programasion": "programación", "programacion": "programación",
	"codigo": "código", "funcion": "función", "telefono": "teléfono",
	"pagina": "página", "numero": "número", "archibo": "archivo",
	"carpta": "carpeta", "configurasion": "configuración",
	"configuracion": "configuración", "instalasion": "instalación",
	"instalacion": "instalación", "actualisacion": "actualización",
	"actualizacion": "actualización",

	// Verbos y palabras de todos los días mal tecleadas.
	"peobar": "probar", "peoba": "prueba", "peobes": "pruebes",
	"peobe": "pruebe", "peobando": "probando", "probra": "probar",
	"aser": "hacer", "haser": "hacer", "hase": "hace",
	"kiero": "quiero", "quieroo": "quiero", "ke": "que",
	"nesecito": "necesito", "nesesito": "necesito", "necesitto": "necesito",
	"correjir": "corregir", "correji": "corregí", "arreglarr": "arreglar",
	"entonses": "entonces", "despues": "después", "tambien": "también",
	"tmb": "también", "tb": "también", "xq": "porque", "xque": "porque",
	"pq": "porque", "porfa": "por favor", "xfavor": "por favor",
	"grasias": "gracias", "gracais": "gracias", "holaa": "hola",
	"dnd": "dónde", "cuand": "cuando",
	"explicame": "explícame", "espanol": "español", "ingles": "inglés", "dimee": "dime", "revisame": "revísame",
	"ayudame": "ayúdame", "mandame": "mándame", "pasame": "pásame",

	// Acentos que cambian la lectura y casi nunca son otra palabra.
	"informacion": "información", "revision": "revisión",
	"verificacion": "verificación", "explicacion": "explicación",
	"solucion": "solución", "atencion": "atención",
	"tecnico": "técnico", "practico": "práctico", "basico": "básico",
	"automatico": "automático", "electronico": "electrónico",
	"capitulo": "capítulo", "parrafo": "párrafo", "titulo": "título",
	"platano": "plátano", "cafe": "café", "hectarea": "hectárea",
	"hectareas": "hectáreas", "fertilisante": "fertilizante",
	"docuemnto": "documento", "documneto": "documento",
	"libor": "libro", "infrome": "informe", "resuemn": "resumen",
	"presupeusto": "presupuesto", "presuouesto": "presupuesto",
}

// Improve mejora un texto. Un texto vacío devuelve Mejorado vacío y
// una pregunta: no se inventa un pedido de la nada. Un texto que ya
// trae las secciones Objetivo/Contexto/... no se vuelve a envolver;
// solo se le corrigen los errores de tecleo.
func Improve(texto string) Result {
	original := texto
	limpio := strings.TrimSpace(texto)
	if limpio == "" {
		return Result{
			Original:  original,
			Preguntas: []string{"¿Qué quieres pedir exactamente? Escríbelo en una frase y lo ordeno."},
		}
	}

	corregido, cambios := corregirTypos(limpio)
	if corregido != limpio {
		// corregirTypos ya registró cada palabra cambiada.
	} else {
		cambios = nil
	}
	if ordenado, cambioEspacios := ordenarEspacios(corregido); cambioEspacios {
		corregido = ordenado
		cambios = append(cambios, "Se ordenaron los espacios y la puntuación")
	}
	preguntas := detectarAmbiguedad(corregido)

	if yaEstructurado(corregido) {
		return Result{Original: original, Mejorado: corregido, Cambios: cambios, Preguntas: preguntas}
	}

	objetivo := capitalizarPrimera(corregido)
	if !strings.HasSuffix(objetivo, ".") && !strings.HasSuffix(objetivo, "?") &&
		!strings.HasSuffix(objetivo, "!") && !strings.HasSuffix(objetivo, "…") {
		objetivo += "."
		cambios = append(cambios, "Se cerró la frase del objetivo con punto final")
	}
	cambios = append(cambios, "Se ordenó el pedido en Objetivo, Contexto, Restricciones, Salida y Verificación, sin inventar datos")

	var b strings.Builder
	b.WriteString("Objetivo:\n")
	b.WriteString(objetivo + "\n\n")
	b.WriteString("Contexto:\n")
	b.WriteString("- Sin especificar (completar si aplica: archivos, lote, fechas o antecedentes)\n\n")
	b.WriteString("Restricciones:\n")
	restricciones := extraerRestricciones(corregido)
	if len(restricciones) == 0 {
		b.WriteString("- Sin especificar (completar si aplica: presupuesto, plazo, qué no hacer)\n")
	} else {
		for _, r := range restricciones {
			b.WriteString("- " + r + "\n")
		}
	}
	b.WriteString("\nSalida:\n")
	if salida := extraerSalida(corregido); salida != "" {
		b.WriteString("- " + salida + "\n")
	} else {
		b.WriteString("- Sin especificar (completar si aplica: texto, tabla, PDF, audio, lista)\n")
	}
	b.WriteString("\nVerificación:\n")
	b.WriteString("- Comprobar que el resultado cumple el objetivo antes de entregarlo, y decir qué se verificó\n")
	if len(preguntas) > 0 {
		b.WriteString("\nPreguntas por aclarar:\n")
		for _, p := range preguntas {
			b.WriteString("- " + p + "\n")
		}
	}
	return Result{
		Original:  original,
		Mejorado:  strings.TrimRight(b.String(), "\n"),
		Cambios:   cambios,
		Preguntas: preguntas,
	}
}

// corregirTypos aplica el diccionario palabra por palabra, sin tocar
// enlaces, correos, rutas ni lo que va entre comillas invertidas
// (código): ahí una "corrección" rompería el dato.
func corregirTypos(texto string) (string, []string) {
	var b strings.Builder
	var cambios []string
	registrado := map[string]bool{}
	runas := []rune(texto)
	enCodigo := false
	for i := 0; i < len(runas); {
		r := runas[i]
		if r == '`' {
			enCodigo = !enCodigo
			b.WriteRune(r)
			i++
			continue
		}
		if enCodigo || !(unicode.IsLetter(r)) {
			b.WriteRune(r)
			i++
			continue
		}
		j := i
		for j < len(runas) && (unicode.IsLetter(runas[j]) || unicode.IsNumber(runas[j])) {
			j++
		}
		palabra := string(runas[i:j])
		// Si la palabra es parte de un enlace, correo o ruta
		// (vecina de /, @ o . seguido de letras), no se toca.
		vecinoPeligroso := (i > 0 && (runas[i-1] == '/' || runas[i-1] == '@' || runas[i-1] == '.' || runas[i-1] == '_')) ||
			(j < len(runas) && (runas[j] == '/' || runas[j] == '@'))
		clave := strings.ToLower(palabra)
		correccion, ok := correcciones[clave]
		if ok && !vecinoPeligroso && correccion != palabra {
			b.WriteString(aplicarCapitalizacion(palabra, correccion))
			etiqueta := fmt.Sprintf("«%s» → «%s»", palabra, aplicarCapitalizacion(palabra, correccion))
			if !registrado[etiqueta] {
				registrado[etiqueta] = true
				cambios = append(cambios, etiqueta)
			}
		} else {
			b.WriteString(palabra)
		}
		i = j
	}
	return b.String(), cambios
}

// aplicarCapitalizacion conserva el estilo de la palabra original:
// PROMO -> PROMPT, Promo -> Prompt. Las marcas (WhatsApp, GitHub,
// YouTube, Excel) conservan su forma canónica salvo en mayúsculas.
func aplicarCapitalizacion(original, correccion string) string {
	if original == strings.ToUpper(original) && original != strings.ToLower(original) {
		return strings.ToUpper(correccion)
	}
	primera, _ := utf8.DecodeRuneInString(original)
	if unicode.IsUpper(primera) {
		r, size := utf8.DecodeRuneInString(correccion)
		return string(unicode.ToUpper(r)) + correccion[size:]
	}
	return correccion
}

// ordenarEspacios colapsa espacios repetidos y quita el espacio
// antes de , . ; : ? ! sin tocar saltos de línea.
func ordenarEspacios(texto string) (string, bool) {
	var b strings.Builder
	espacioPendiente := false
	for _, r := range texto {
		if r == ' ' || r == '\t' {
			espacioPendiente = true
			continue
		}
		if espacioPendiente && b.Len() > 0 && r != '\n' &&
			!strings.ContainsRune(",.;:?!", r) {
			b.WriteByte(' ')
		}
		espacioPendiente = false
		b.WriteRune(r)
	}
	resultado := strings.TrimSpace(b.String())
	return resultado, resultado != texto
}

func capitalizarPrimera(texto string) string {
	r, size := utf8.DecodeRuneInString(texto)
	if r == utf8.RuneError {
		return texto
	}
	return string(unicode.ToUpper(r)) + texto[size:]
}

// yaEstructurado detecta un texto que ya trae las secciones, para no
// envolverlo dos veces.
func yaEstructurado(texto string) bool {
	norm := normalize(texto)
	return strings.Contains(norm, "objetivo") &&
		strings.Contains(norm, "contexto") &&
		strings.Contains(norm, "verificacion")
}

// restriccionesConocidas: frases que, si el texto las dice, se copian
// como restricción tal cual. Solo se extrae lo dicho; nada se deduce.
var restriccionesConocidas = []struct{ frase, texto string }{
	{"sin gastar tokens", "Sin gastar tokens (resolver con herramientas locales)"},
	{"sin gastar plata", "Sin gastar plata"},
	{"sin gastar dinero", "Sin gastar dinero"},
	{"gratis", "Gratis"},
	{"en espanol", "En español"},
	{"en ingles", "En inglés"},
	{"paso a paso", "Explicar paso a paso"},
	{"con ejemplos", "Con ejemplos"},
	{"ejemplos de finca", "Con ejemplos de finca"},
	{"no publiques", "No publicar nada sin autorización"},
	{"no envies", "No enviar nada a terceros sin autorización"},
	{"no borres", "No borrar nada"},
	{"respuesta corta", "Respuesta corta"},
	{"respuesta breve", "Respuesta breve"},
	{"detallado", "Respuesta detallada"},
	{"respuesta larga", "Respuesta larga y completa"},
	{"sin inventar", "Sin inventar datos: solo lo que esté en la fuente"},
	{"offline", "Debe funcionar sin internet (offline)"},
	{"sin internet", "Debe funcionar sin internet"},
}

func extraerRestricciones(texto string) []string {
	norm := " " + normalize(texto) + " "
	var out []string
	for _, r := range restriccionesConocidas {
		if strings.Contains(norm, " "+r.frase+" ") || strings.Contains(norm, " "+r.frase+",") {
			out = append(out, r.texto)
		}
	}
	return out
}

var salidasConocidas = []struct{ frase, texto string }{
	{"en pdf", "Entregar en PDF"},
	{"un pdf", "Entregar en PDF"},
	{"en excel", "Entregar en Excel"},
	{"un excel", "Entregar en Excel"},
	{"una tabla", "Entregar como tabla"},
	{"como tabla", "Entregar como tabla"},
	{"una lista", "Entregar como lista"},
	{"en audio", "Entregar en audio"},
	{"un audio", "Entregar en audio"},
	{"una presentacion", "Entregar como presentación"},
	{"un informe", "Entregar como informe"},
}

func extraerSalida(texto string) string {
	norm := " " + normalize(texto) + " "
	for _, s := range salidasConocidas {
		if strings.Contains(norm, " "+s.frase+" ") {
			return s.texto
		}
	}
	return ""
}

// detectarAmbiguedad pregunta en vez de adivinar: referencias sin
// antecedente, tamaños sin medida y plazos sin fecha.
func detectarAmbiguedad(texto string) []string {
	norm := normalize(texto)
	palabras := map[string]bool{}
	for _, w := range strings.Fields(norm) {
		palabras[w] = true
	}
	contiene := func(frases ...string) bool {
		for _, f := range frases {
			if strings.Contains(f, " ") {
				if strings.Contains(" "+norm+" ", " "+f+" ") {
					return true
				}
			} else if palabras[f] {
				return true
			}
		}
		return false
	}

	var preguntas []string
	if contiene("eso", "esto", "lo otro", "la otra cosa", "el otro", "la otra", "lo mismo", "igual que antes", "como siempre", "ya sabes", "esa cosa") {
		preguntas = append(preguntas, "¿A qué te refieres con eso? Dime el nombre, el archivo o el lote exacto.")
	}
	tieneNumero := strings.ContainsAny(texto, "0123456789")
	if !tieneNumero && contiene("grande", "pequeno", "mucho", "poco", "varios", "algunos", "rapido", "lento", "barato", "caro", "mejor", "peor") {
		preguntas = append(preguntas, "¿Cuánto es eso en números (cantidad, tamaño, precio o tiempo)? Sin medida, cada quien entiende algo distinto.")
	}
	if contiene("pronto", "urgente", "luego", "despues", "ahorita") && !tieneNumero &&
		!contiene("hoy", "manana", "lunes", "martes", "miercoles", "jueves", "viernes", "sabado", "domingo") {
		preguntas = append(preguntas, "¿Para cuándo lo necesitas? Dame el día o la hora.")
	}
	if contiene("cosas", "algo asi", "etcetera") {
		preguntas = append(preguntas, "¿Qué cosas exactamente? Una lista corta evita que falte justo la importante.")
	}
	return preguntas
}

var accentFold = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'ç': 'c',
}

// normalize pliega para comparar frases: minúsculas, sin acentos,
// puntuación como espacios.
func normalize(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.TrimSpace(s) {
		r = unicode.ToLower(r)
		if folded, ok := accentFold[r]; ok {
			r = folded
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			space = false
		} else if !space && b.Len() > 0 {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

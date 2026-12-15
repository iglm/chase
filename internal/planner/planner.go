// Package planner convierte un pedido en lenguaje natural en un plan
// concreto y verificable, sin llamar a ningún modelo: clasificación
// por palabras, pasos fijos por tipo de tarea, herramientas locales,
// presupuesto de tokens, riesgos, verificación y preguntas cuando el
// pedido es ambiguo o le falta un dato clave. Todo es determinista y
// cuesta 0 tokens; el presupuesto que declara es el techo que la
// ejecución posterior debería respetar (0 cuando una herramienta
// local basta, nunca más de 2000).
package planner

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Tipo es la clase de tarea detectada en el pedido.
type Tipo string

const (
	TipoDatos     Tipo = "datos"
	TipoDocumento Tipo = "documento"
	TipoWeb       Tipo = "web"
	TipoCodigo    Tipo = "codigo"
	TipoFinca     Tipo = "finca"
	TipoGeneral   Tipo = "general"
)

// MaxPresupuestoTokens es el techo duro de cualquier plan: si una
// tarea no cabe en esto, hay que partirla, no gastar más.
const MaxPresupuestoTokens = 2000

// Plan es el resultado de planificar un pedido. Los campos se
// serializan en español porque internal/goal guarda el plan dentro
// de su archivo JSON, que el dueño puede abrir e inspeccionar.
type Plan struct {
	Objetivo          string   `json:"objetivo"`
	Tipo              Tipo     `json:"tipo"`
	Pasos             []string `json:"pasos"`
	Herramientas      []string `json:"herramientas"`
	PresupuestoTokens int      `json:"presupuesto_tokens"`
	Riesgos           []string `json:"riesgos"`
	Verificacion      []string `json:"verificacion"`
	Preguntas         []string `json:"preguntas,omitempty"`
}

// regla asocia palabras o frases (ya normalizadas: minúsculas, sin
// acentos) con un tipo y un peso. Las frases inequívocas pesan más
// que las palabras sueltas, para que "busca en internet el precio del
// fertilizante" sea web y no finca, y "tabla de costos del abono"
// sea datos y no finca.
type regla struct {
	tipo     Tipo
	peso     int
	terminos []string
}

var reglas = []regla{
	// Frases fuertes: dicen la acción, no solo el tema.
	{TipoWeb, 4, []string{"en internet", "en la web", "busca en linea", "buscar en linea", "pagina web", "sitio web", "en google", "precio actual", "noticias de hoy", "clima de hoy", "tasa de cambio", "precio del dolar"}},
	{TipoCodigo, 4, []string{"codigo fuente", "error de compilacion", "no compila", "pruebas automaticas", "corre los tests", "corre las pruebas", "repositorio de github", "en github"}},
	{TipoDatos, 4, []string{"hoja de calculo", "tabla de datos", "base de datos", "promedio de", "suma de", "total de la columna"}},
	{TipoDocumento, 4, []string{"documento pdf", "informe escrito", "carta de", "acta de", "capitulo del libro", "busca en mis notas", "busca el archivo", "busca en el documento"}},
	{TipoDatos, 4, []string{"busca en la tabla", "busca en el excel"}},
	{TipoFinca, 4, []string{"en la finca", "del lote", "de cafe", "de platano", "por hectarea", "por mata", "por planta"}},

	// Palabras de acción o de herramienta: pesan 2.
	{TipoDatos, 2, []string{"excel", "csv", "tabla", "columna", "fila", "promedio", "suma", "sumar", "calcula", "calcular", "cuenta", "cuentas", "grafica", "grafico", "porcentaje", "inventario", "listado", "datos", "numeros", "estadistica", "total"}},
	{TipoDocumento, 2, []string{"pdf", "documento", "informe", "carta", "libro", "capitulo", "redacta", "redactar", "escribe", "escribir", "resume", "resumir", "resumen", "acta", "contrato", "presentacion", "parrafo", "texto", "oficio", "memorial", "certificado"}},
	{TipoWeb, 2, []string{"internet", "web", "enlace", "link", "url", "noticia", "noticias", "youtube", "google", "navega", "navegar", "pagina", "clima", "pronostico", "busca", "buscar", "investiga en linea"}},
	{TipoCodigo, 2, []string{"codigo", "programa", "programar", "app", "aplicacion", "bug", "compila", "compilar", "funcion", "script", "github", "repo", "repositorio", "instala", "instalar", "golang", "python", "javascript", "software", "error"}},
	{TipoFinca, 2, []string{"finca", "cafe", "platano", "lote", "broca", "roya", "fertilizante", "fertilizacion", "abono", "abonamiento", "suelo", "cultivo", "cosecha", "vereda", "hectarea", "hectareas", "poda", "siembra", "riego", "plaga", "plagas", "ganado", "semilla", "semillas", "deshierba", "jornal", "jornales", "mata", "matas", "chapola", "almacigo", "beneficio", "despulpado"}},

	// Palabras de tema, más débiles: pesan 1.
	{TipoDatos, 1, []string{"precio", "precios", "costo", "costos", "kilos", "litros", "cantidad", "cantidades", "lista"}},
	{TipoDocumento, 1, []string{"titulo", "autor", "editorial", "bibliografia", "cita", "citas"}},
	{TipoCodigo, 1, []string{"computador", "celular", "archivo de configuracion", "terminal", "servidor"}},
	{TipoFinca, 1, []string{"campo", "tierra", "lluvia", "sequia", "cacao", "aguacate", "citricos", "pollo", "gallina", "vaca"}},
}

// ordenDesempate decide los empates de puntaje: la acción o
// herramienta manda sobre el tema (un informe sobre roya es
// documento; una tabla de abonos es datos).
var ordenDesempate = []Tipo{TipoCodigo, TipoWeb, TipoDatos, TipoDocumento, TipoFinca}

// Build planifica un pedido. Un pedido vacío produce un plan general
// cuyo único paso es pedir el objetivo: nunca inventa una tarea.
func Build(request string) Plan {
	objetivo := strings.TrimSpace(request)
	if objetivo == "" {
		return Plan{
			Objetivo:          "",
			Tipo:              TipoGeneral,
			Pasos:             []string{"Pedir el objetivo concreto antes de ejecutar nada"},
			Herramientas:      []string{"ninguna todavía"},
			PresupuestoTokens: 0,
			Riesgos:           []string{"Ejecutar sin objetivo gasta tiempo y tokens en lo que no era"},
			Verificacion:      []string{"El objetivo quedó escrito en una frase comprobable"},
			Preguntas:         []string{"¿Qué quieres lograr exactamente?"},
		}
	}

	norm := Normalize(objetivo)
	tipo := clasificar(norm)
	p := Plan{
		Objetivo:     objetivo,
		Tipo:         tipo,
		Pasos:        pasosDe(tipo),
		Herramientas: herramientasDe(tipo),
		Riesgos:      riesgosDe(tipo),
		Verificacion: verificacionDe(tipo),
		Preguntas:    preguntasDe(tipo, norm, objetivo),
	}
	p.PresupuestoTokens = presupuestoDe(tipo, norm, objetivo)
	return p
}

// clasificar suma los pesos de los términos presentes y devuelve el
// tipo ganador; sin ninguna señal, general.
func clasificar(norm string) Tipo {
	palabras := map[string]bool{}
	for _, w := range strings.Fields(norm) {
		palabras[w] = true
	}
	puntaje := map[Tipo]int{}
	for _, r := range reglas {
		for _, termino := range r.terminos {
			if strings.Contains(termino, " ") {
				if strings.Contains(" "+norm+" ", " "+termino+" ") {
					puntaje[r.tipo] += r.peso
				}
			} else if palabras[termino] {
				puntaje[r.tipo] += r.peso
			}
		}
	}
	mejor := TipoGeneral
	mejorPuntaje := 0
	for _, tipo := range ordenDesempate {
		if puntaje[tipo] > mejorPuntaje {
			mejor, mejorPuntaje = tipo, puntaje[tipo]
		}
	}
	return mejor
}

func pasosDe(tipo Tipo) []string {
	switch tipo {
	case TipoDatos:
		return []string{
			"Identificar la fuente de los datos (archivo, tabla o cifras dictadas) y sus columnas y unidades",
			"Revisar los datos: filas vacías, duplicados y valores que no cuadran, sin borrar nada todavía",
			"Hacer el cálculo o la tabla pedida con la herramienta local",
			"Presentar el resultado con unidades y el total, no solo la cifra suelta",
		}
	case TipoDocumento:
		return []string{
			"Ubicar el documento o reunir el material de partida (tema, datos y destinatario si aplica)",
			"Extraer o redactar el contenido siguiendo el orden pedido, sin inventar datos que no estén en la fuente",
			"Dar el formato final (título, secciones y autoría si es un texto propio)",
			"Entregar el archivo o el texto y decir dónde quedó guardado",
		}
	case TipoWeb:
		return []string{
			"Buscar en la web con las palabras clave del pedido",
			"Abrir las fuentes más confiables y quedarse con el dato y su fecha, no solo con el titular",
			"Contrastar el dato en al menos dos fuentes cuando sea un precio, una cifra o una noticia",
			"Responder con el dato, la fuente y la fecha de consulta",
		}
	case TipoCodigo:
		return []string{
			"Leer el código o el error tal como está, antes de tocar nada",
			"Reproducir el problema o confirmar el comportamiento actual con una prueba",
			"Hacer el cambio más pequeño que resuelve el pedido",
			"Compilar y correr las pruebas del paquete tocado",
			"Reportar qué cambió, en qué archivos y qué pruebas pasaron",
		}
	case TipoFinca:
		return []string{
			"Confirmar los datos del lote o cultivo: área o número de matas, edad y última labor",
			"Hacer la cuenta o la recomendación con unidades de la finca (por mata, por hectárea, bultos, jornales)",
			"Marcar qué parte es dato medido y qué parte es estimación",
			"Dejar anotado qué revisar en la próxima visita para comprobar si funcionó",
		}
	default:
		return []string{
			"Entender el pedido y decir en una frase qué se va a entregar",
			"Revisar si una herramienta local lo resuelve sin gastar tokens",
			"Ejecutar el paso principal y mostrar el resultado",
			"Confirmar con el dueño que era eso lo que quería",
		}
	}
}

func herramientasDe(tipo Tipo) []string {
	switch tipo {
	case TipoDatos:
		return []string{"hoja de cálculo local", "calculadora local"}
	case TipoDocumento:
		return []string{"lector de documentos local", "editor de texto local"}
	case TipoWeb:
		return []string{"búsqueda web", "lector de páginas web"}
	case TipoCodigo:
		return []string{"editor de código local", "compilador y pruebas locales"}
	case TipoFinca:
		return []string{"notas de finca locales", "calculadora local"}
	default:
		return []string{"herramientas locales de Chase"}
	}
}

func riesgosDe(tipo Tipo) []string {
	switch tipo {
	case TipoDatos:
		return []string{
			"Unidades mezcladas (kilos con arrobas, por mata con por hectárea) dan un total creíble pero falso",
			"Filas duplicadas o vacías inflan o bajan el resultado sin que se note",
		}
	case TipoDocumento:
		return []string{
			"Inventar un dato que no estaba en la fuente y presentarlo como si estuviera",
			"Entregar un borrador sin revisar como si fuera la versión final",
		}
	case TipoWeb:
		return []string{
			"Páginas viejas o de otro país con precios y normas que no aplican aquí",
			"Tomar el titular sin abrir la fuente y repetir un dato recortado",
		}
	case TipoCodigo:
		return []string{
			"Arreglar el síntoma y romper otra parte que sí funcionaba",
			"Cambiar archivos de más y perder la pista de qué causó qué",
		}
	case TipoFinca:
		return []string{
			"Recomendar una dosis sin conocer área, edad del cultivo ni análisis de suelo",
			"Confundir una estimación de campo con un dato medido",
		}
	default:
		return []string{
			"Entender otra cosa distinta de la que se pidió y entregar algo que no sirve",
		}
	}
}

func verificacionDe(tipo Tipo) []string {
	switch tipo {
	case TipoDatos:
		return []string{
			"El total cuadra con una suma manual de una muestra de filas",
			"Las unidades del resultado son las mismas que se pidieron",
		}
	case TipoDocumento:
		return []string{
			"Cada cifra o afirmación del texto se puede señalar en la fuente",
			"El archivo final abre y se ve completo, sin secciones vacías",
		}
	case TipoWeb:
		return []string{
			"El dato aparece en la fuente abierta, con su fecha, no solo en el buscador",
			"Un segundo sitio confiable dice lo mismo o se explica la diferencia",
		}
	case TipoCodigo:
		return []string{
			"El código compila sin errores",
			"Las pruebas del paquete tocado pasan y la prueba del problema original ya no falla",
		}
	case TipoFinca:
		return []string{
			"La cuenta se puede rehacer a mano con los datos del lote",
			"Quedó anotado qué medir en la próxima visita para confirmar el efecto",
		}
	default:
		return []string{
			"El resultado entregado es lo que el pedido decía, ni más ni menos",
		}
	}
}

// verbosDeModelo piden crear, analizar o explicar: eso sí necesita
// modelo. Los verbos mecánicos (calcular, listar, convertir, abrir,
// marcar, recordar) los resuelve una herramienta local con 0 tokens.
var verbosDeModelo = []string{
	"redacta", "redactar", "escribe", "escribir", "resume", "resumir",
	"explica", "explicar", "analiza", "analizar", "recomienda", "recomendar",
	"diagnostica", "diagnosticar", "compara", "comparar", "evalua", "evaluar",
	"crea", "crear", "disena", "disenar", "inventa", "traduce", "traducir",
	"corrige", "corregir", "arregla", "arreglar", "mejora", "mejorar",
	"investiga", "investigar", "planifica", "planificar", "aconseja",
	"que opinas", "que hago", "como hago", "por que",
}

var verbosLocales = []string{
	"calcula", "calcular", "suma", "sumar", "cuenta", "cuentas",
	"convierte", "convertir", "lista", "listar", "muestra", "mostrar",
	"abre", "abrir", "marca", "marcar", "recuerda", "recordar",
	"agenda", "agendar", "compila", "compilar", "corre las pruebas",
	"corre los tests", "extrae", "extraer", "descarga", "descargar",
	"renombra", "mueve", "copia", "busca el archivo",
}

// presupuestoDe aplica la regla de la casa: 0 si una herramienta
// local basta; si hace falta modelo, un techo según el tipo y el
// tamaño del pedido, nunca por encima de MaxPresupuestoTokens.
func presupuestoDe(tipo Tipo, norm, objetivo string) int {
	pideModelo := contieneAlguno(norm, verbosDeModelo)
	soloLocal := contieneAlguno(norm, verbosLocales) && !pideModelo
	if soloLocal {
		return 0
	}
	base := 0
	switch tipo {
	case TipoDatos:
		base = 0 // calcular y tabular es local; solo sube si piden analizar
		if pideModelo {
			base = 800
		}
	case TipoDocumento:
		if pideModelo {
			base = 1200
		}
	case TipoWeb:
		if pideModelo {
			base = 1000
		} else {
			base = 0 // buscar y traer el dato con su fuente no gasta modelo
		}
	case TipoCodigo:
		if pideModelo {
			base = 1500
		}
	case TipoFinca:
		if pideModelo {
			base = 800
		}
	default:
		if pideModelo || strings.Contains(objetivo, "?") {
			base = 800
		} else {
			base = 500
		}
	}
	// Pedidos largos traen más contexto que leer: un recargo fijo,
	// sin pasar el techo.
	if base > 0 && utf8.RuneCountInString(objetivo) > 400 {
		base += 500
	}
	if base > MaxPresupuestoTokens {
		base = MaxPresupuestoTokens
	}
	return base
}

func contieneAlguno(norm string, terminos []string) bool {
	palabras := map[string]bool{}
	for _, w := range strings.Fields(norm) {
		palabras[w] = true
	}
	for _, t := range terminos {
		if strings.Contains(t, " ") {
			if strings.Contains(" "+norm+" ", " "+t+" ") {
				return true
			}
		} else if palabras[t] {
			return true
		}
	}
	return false
}

// preguntasDe detecta ambigüedad y datos clave que faltan. Preguntar
// una vez, antes de ejecutar, es más barato que rehacer el trabajo.
func preguntasDe(tipo Tipo, norm, objetivo string) []string {
	var preguntas []string
	agregar := func(p string) {
		for _, q := range preguntas {
			if q == p {
				return
			}
		}
		if len(preguntas) < 3 {
			preguntas = append(preguntas, p)
		}
	}

	if contieneAlguno(norm, []string{"eso", "lo otro", "la otra cosa", "lo mismo", "igual que antes", "como siempre", "ya sabes"}) {
		agregar("¿A qué te refieres exactamente con eso? Dime el nombre o el archivo para no adivinar.")
	}
	tieneNumero := strings.ContainsAny(objetivo, "0123456789")
	if !tieneNumero && contieneAlguno(norm, []string{"grande", "pequeno", "mucho", "poco", "varios", "algunos", "rapido", "barato", "caro"}) {
		agregar("¿Cuánto es eso en números? Sin una medida (cantidad, tamaño o precio) el plan queda a ojo.")
	}
	if contieneAlguno(norm, []string{"pronto", "urgente", "luego", "despues"}) && !tieneNumero &&
		!contieneAlguno(norm, []string{"hoy", "manana", "lunes", "martes", "miercoles", "jueves", "viernes", "sabado", "domingo"}) {
		agregar("¿Para cuándo lo necesitas? Dame el día o la hora para priorizarlo bien.")
	}

	switch tipo {
	case TipoDatos:
		if !contieneAlguno(norm, []string{"excel", "csv", "tabla", "archivo", "columna", "hoja de calculo"}) && !tieneNumero {
			agregar("¿De dónde salen los datos: un archivo, una tabla o me dictas las cifras?")
		}
	case TipoDocumento:
		if contieneAlguno(norm, []string{"resume", "resumir", "resumen"}) &&
			!contieneAlguno(norm, []string{"pdf", "documento", "archivo", "libro", "texto"}) {
			agregar("¿Qué documento o texto quieres que resuma?")
		}
	case TipoCodigo:
		if contieneAlguno(norm, []string{"error", "bug", "no compila", "falla"}) &&
			!contieneAlguno(norm, []string{"go", "golang", "python", "javascript", "app", "aplicacion", "programa", "script"}) {
			agregar("¿En qué programa o archivo sale ese error?")
		}
	case TipoFinca:
		if contieneAlguno(norm, []string{"fertilizante", "abono", "fertilizacion", "abonamiento"}) &&
			!tieneNumero && !contieneAlguno(norm, []string{"hectarea", "hectareas", "mata", "matas", "lote"}) {
			agregar("¿Para qué lote y de qué tamaño (hectáreas o número de matas) es la cuenta del abono?")
		}
	}
	return preguntas
}

// Format devuelve el plan en texto en español, listo para mostrar en
// el chat tal cual.
func (p Plan) Format() string {
	var b strings.Builder
	if strings.TrimSpace(p.Objetivo) == "" {
		b.WriteString("Plan: todavía no hay objetivo\n")
	} else {
		fmt.Fprintf(&b, "Objetivo: %s\n", p.Objetivo)
	}
	fmt.Fprintf(&b, "Tipo: %s\n", p.Tipo)
	if p.PresupuestoTokens == 0 {
		b.WriteString("Presupuesto: 0 tokens (lo resuelve una herramienta local)\n")
	} else {
		fmt.Fprintf(&b, "Presupuesto: hasta %d tokens\n", p.PresupuestoTokens)
	}
	if len(p.Herramientas) > 0 {
		fmt.Fprintf(&b, "Herramientas: %s\n", strings.Join(p.Herramientas, ", "))
	}
	if len(p.Pasos) > 0 {
		b.WriteString("Pasos:\n")
		for i, paso := range p.Pasos {
			fmt.Fprintf(&b, "%d. %s\n", i+1, paso)
		}
	}
	escribirLista(&b, "Riesgos", p.Riesgos)
	escribirLista(&b, "Verificación", p.Verificacion)
	escribirLista(&b, "Preguntas antes de empezar", p.Preguntas)
	return strings.TrimRight(b.String(), "\n")
}

// String es Format, para que imprimir el plan dé el texto en español.
func (p Plan) String() string { return p.Format() }

func escribirLista(b *strings.Builder, titulo string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "%s:\n", titulo)
	for _, item := range items {
		fmt.Fprintf(b, "- %s\n", item)
	}
}

var accentFold = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'ç': 'c',
}

// Normalize pliega un texto para comparar: minúsculas, sin acentos,
// puntuación como espacios y espacios colapsados. Es la misma
// comparación que usa la clasificación, exportada para que otros
// paquetes de Chase comparen igual.
func Normalize(s string) string {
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

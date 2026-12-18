// Package precios extrae precios en pesos colombianos (COP, formato es-CO)
// desde textos de ofertas (snippets de tienda, marketplace, foro o fuente
// oficial) sin inventar cifras: cada oferta exige fecha de consulta,
// disponibilidad conocida y URL válida, y cualquier duda hace fallar la
// extracción completa (falla cerrada, sin resultados parciales).
//
// Reglas del formato es-CO que aplica este paquete:
//
//   - El punto separa miles en grupos de exactamente tres dígitos:
//     "9.500" son 9500 pesos y "1.234.567" son 1234567 pesos.
//   - La coma separa los centavos: "9.500,50" son 9500 pesos con 50 centavos.
//   - "9.5" o "9.50" se rechazan como ambiguos: en es-CO el punto no es
//     decimal y un grupo tras el punto que no tenga tres dígitos no puede
//     ser de miles; podría ser un decimal en formato en-US y no se adivina.
//   - "9,500" también se rechaza como ambiguo (¿9,5 pesos o 9500 en en-US?).
//
// Reglas de extracción sobre el texto de una oferta:
//
//   - El precio tachado (HTML <s>/<del>/<strike>, line-through, markdown
//     ~~...~~ o rotulado "antes"/"precio anterior"/"precio de lista") y el
//     monto de las cuotas ("12 cuotas de $792", "$792 x 12 cuotas",
//     "$792/mes") quedan excluidos: nunca son el precio del producto.
//   - El envío se reporta aparte: "envío gratis" es 0 conocido; si el texto
//     no dice nada del envío, o dice que va por calcular, el envío no consta
//     y no se asume 0. Un monto de envío ("envío $5.000") no es el precio.
//   - Una oferta tiene un solo precio de producto: si aparecen dos precios
//     distintos sin rótulo que los explique, la extracción falla en vez de
//     elegir uno al azar.
//   - El mínimo y el máximo se calculan solo sobre ofertas disponibles; una
//     oferta agotada se conserva rotulada pero no entra en el rango.
//   - Las fuentes se ordenan por confianza: oficial > tienda > marketplace >
//     foro. La oferta preferida es la disponible más barata de la fuente de
//     mayor confianza presente.
//
// Todo monto se maneja en centavos (int64) para no perder exactitud con
// floats. Solo stdlib; las funciones son puras y seguras para uso concurrente.
package precios

import (
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Errores centinela: se pueden comparar con errors.Is.
var (
	ErrAmbiguo                   = errors.New("monto ambiguo en formato es-CO")
	ErrMontoInvalido             = errors.New("monto inválido")
	ErrSinPrecio                 = errors.New("sin precio de producto en el texto")
	ErrMultiplesPrecios          = errors.New("varios precios de producto distintos sin rótulo que los explique")
	ErrFaltaFecha                = errors.New("falta la fecha de consulta")
	ErrFaltaURL                  = errors.New("falta una URL válida")
	ErrFaltaDisponibilidad       = errors.New("falta la disponibilidad")
	ErrFuenteDesconocida         = errors.New("fuente desconocida")
	ErrEnvioConflictivo          = errors.New("envío conflictivo en el texto")
	ErrDisponibilidadConflictiva = errors.New("disponibilidad conflictiva en el texto")
)

// Fuente es el origen de una oferta, ordenado por confianza.
type Fuente int

const (
	FuenteDesconocida Fuente = iota
	FuenteForo
	FuenteMarketplace
	FuenteTienda
	FuenteOficial
)

// Prioridad devuelve el rango de confianza: mayor es más confiable.
// Oficial (4) > tienda (3) > marketplace (2) > foro (1) > desconocida (0).
func (f Fuente) Prioridad() int {
	switch f {
	case FuenteOficial, FuenteTienda, FuenteMarketplace, FuenteForo:
		return int(f)
	default:
		return 0
	}
}

func (f Fuente) String() string {
	switch f {
	case FuenteOficial:
		return "oficial"
	case FuenteTienda:
		return "tienda"
	case FuenteMarketplace:
		return "marketplace"
	case FuenteForo:
		return "foro"
	default:
		return "desconocida"
	}
}

// ParseFuente convierte un rótulo ("oficial", "tienda", "marketplace",
// "foro") en Fuente. Cualquier otro valor es error: no se adivina la fuente.
func ParseFuente(s string) (Fuente, error) {
	switch normalizar(s) {
	case "oficial":
		return FuenteOficial, nil
	case "tienda":
		return FuenteTienda, nil
	case "marketplace":
		return FuenteMarketplace, nil
	case "foro":
		return FuenteForo, nil
	default:
		return FuenteDesconocida, fmt.Errorf("%w: %q", ErrFuenteDesconocida, s)
	}
}

// Disponibilidad es el estado de stock conocido de una oferta.
type Disponibilidad int

const (
	DisponibilidadDesconocida Disponibilidad = iota
	Disponible
	Agotado
)

func (d Disponibilidad) String() string {
	switch d {
	case Disponible:
		return "disponible"
	case Agotado:
		return "agotado"
	default:
		return "desconocida"
	}
}

// ParseDisponibilidad convierte un rótulo en Disponibilidad.
func ParseDisponibilidad(s string) (Disponibilidad, error) {
	switch normalizar(s) {
	case "disponible", "en stock", "hay existencias":
		return Disponible, nil
	case "agotado", "sin stock", "no disponible", "fuera de stock":
		return Agotado, nil
	default:
		return DisponibilidadDesconocida, fmt.Errorf("%w: %q", ErrFaltaDisponibilidad, s)
	}
}

// EnvioEstado distingue el envío gratis (0 conocido) del envío que no
// consta: son cosas distintas y nunca se mezclan.
type EnvioEstado int

const (
	// EnvioNoConsta: el texto no dice cuánto cuesta el envío (o dice que va
	// por calcular). EnvioCentavos no tiene significado en este estado.
	EnvioNoConsta EnvioEstado = iota
	// EnvioGratis: envío gratis o incluido; EnvioCentavos es 0 conocido.
	EnvioGratis
	// EnvioConCosto: hay un monto de envío explícito en EnvioCentavos.
	EnvioConCosto
)

func (e EnvioEstado) String() string {
	switch e {
	case EnvioGratis:
		return "envío gratis"
	case EnvioConCosto:
		return "envío con costo"
	default:
		return "envío no consta"
	}
}

// Entrada es una oferta cruda por extraer. Texto es el snippet tal como se
// leyó (puede traer HTML); Fecha es cuándo se consultó; URL es de dónde salió;
// Fuente y Disponibilidad pueden venir declaradas por quien consultó. Si
// Disponibilidad viene en DisponibilidadDesconocida se intenta inferir del
// texto y, si el texto tampoco la dice, la extracción falla.
type Entrada struct {
	Texto          string
	Fuente         Fuente
	Fecha          time.Time
	URL            string
	Disponibilidad Disponibilidad
}

// Oferta es una cifra ya extraída y validada: precio, envío, fuente, fecha,
// disponibilidad y URL siempre presentes y consistentes.
type Oferta struct {
	PrecioCentavos int64
	EnvioCentavos  int64 // válido solo si EnvioEstado != EnvioNoConsta
	EnvioEstado    EnvioEstado
	Fuente         Fuente
	Fecha          time.Time
	URL            string
	Disponibilidad Disponibilidad
	TextoOriginal  string
}

// Total devuelve precio + envío. El segundo valor es false cuando el envío
// no consta: en ese caso no hay total conocido y no se inventa.
func (o Oferta) Total() (int64, bool) {
	if o.EnvioEstado == EnvioNoConsta {
		return 0, false
	}
	return o.PrecioCentavos + o.EnvioCentavos, true
}

// Resultado agrupa las ofertas extraídas. Ofertas viene ordenada por
// confianza de fuente (oficial primero), luego disponibles antes que
// agotadas y luego por precio ascendente. MinPrecioCentavos y
// MaxPrecioCentavos se calculan solo sobre ofertas disponibles y solo son
// válidos si HayDisponibles es true.
type Resultado struct {
	Ofertas           []Oferta
	HayDisponibles    bool
	MinPrecioCentavos int64
	MaxPrecioCentavos int64
}

// Preferida devuelve la oferta disponible más barata de la fuente de mayor
// confianza presente (oficial > tienda > marketplace > foro). El segundo
// valor es false si no hay ninguna oferta disponible.
func (r Resultado) Preferida() (Oferta, bool) {
	for _, o := range r.Ofertas {
		if o.Disponibilidad == Disponible {
			return o, true
		}
	}
	return Oferta{}, false
}

// --- Parseo estricto de un monto COP es-CO ---

var (
	// 9500 | 9.500 | 1.234.567, con centavos opcionales tras coma.
	reMontoES = regexp.MustCompile(`^(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d{1,2}))?$`)
	// 9.5 | 9.50 | 95.0 : punto con grupo que no es de miles.
	rePuntoAmbiguo = regexp.MustCompile(`^\d+\.\d{1,2}$`)
	// 9,500 : coma con tres dígitos.
	reComaAmbigua = regexp.MustCompile(`^\d+,\d{3}$`)
)

// ParseCOP parsea un único monto en pesos colombianos con formato es-CO y
// devuelve centavos. Acepta un marcador de moneda opcional ("$", "COP" o
// "pesos") antes o después. Ejemplos: "9.500" -> 950000, "$9.500,50" ->
// 950050, "9500" -> 950000. Rechaza como ambiguos "9.5", "9.50" y "9,500",
// y como inválidos negativos, agrupaciones rotas ("9.50.0") y texto extra.
func ParseCOP(s string) (int64, error) {
	original := s
	s = strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " "))
	// Marcador de moneda opcional, una sola vez, antes o después.
	bajo := normalizar(s)
	for _, marca := range []string{"cop", "pesos", "peso", "$"} {
		if strings.HasPrefix(bajo, marca) {
			s = strings.TrimSpace(s[len(marca):])
			break
		}
		if strings.HasSuffix(bajo, marca) {
			s = strings.TrimSpace(s[:len(s)-len(marca)])
			break
		}
	}
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, fmt.Errorf("%w: %q", ErrMontoInvalido, original)
	}
	if rePuntoAmbiguo.MatchString(s) || reComaAmbigua.MatchString(s) {
		return 0, fmt.Errorf("%w: %q (en es-CO el punto separa miles en grupos de tres y la coma los centavos)", ErrAmbiguo, original)
	}
	m := reMontoES.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("%w: %q", ErrMontoInvalido, original)
	}
	pesos, err := strconv.ParseInt(strings.ReplaceAll(m[1], ".", ""), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrMontoInvalido, original)
	}
	centavos := int64(0)
	if m[2] != "" {
		centavos, _ = strconv.ParseInt(m[2], 10, 64)
		if len(m[2]) == 1 {
			centavos *= 10
		}
	}
	if pesos > (1<<63-1-centavos)/100 {
		return 0, fmt.Errorf("%w: %q desborda int64", ErrMontoInvalido, original)
	}
	return pesos*100 + centavos, nil
}

// FormatoCOP formatea centavos como monto es-CO: 950000 -> "$9.500",
// 950050 -> "$9.500,50".
func FormatoCOP(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	pesos := strconv.FormatInt(centavos/100, 10)
	var b strings.Builder
	b.WriteString(signo)
	b.WriteString("$")
	for i, r := range pesos {
		if i > 0 && (len(pesos)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if c := centavos % 100; c != 0 {
		fmt.Fprintf(&b, ",%02d", c)
	}
	return b.String()
}

// --- Extracción desde texto ---

var (
	// Precio tachado en HTML: <s>, <del>, <strike>...</...>
	reTachadoTag = regexp.MustCompile(`(?is)<(s|del|strike)\b[^>]*>.*?</(s|del|strike)>`)
	// Elemento con line-through o clase de precio anterior/tachado.
	reTachadoEstilo = regexp.MustCompile(`(?is)<([a-z][a-z0-9]*)\b[^>]*(?:line-through|tachado|precio-anterior|old-price|list-price|was-price|precio-lista)[^>]*>.*?</[a-z][a-z0-9]*>`)
	// Tachado markdown ~~$12.000~~
	reTachadoMD = regexp.MustCompile(`~~[^~]*~~`)
	reTag       = regexp.MustCompile(`(?s)<[^>]*>`)

	// Candidato a monto: con marcador de moneda, o rotulado como precio.
	// El token numérico se captura maximal ([0-9][0-9.,]*[0-9]) para que
	// "$9.5" se valide entero y se rechace, en vez de extraer "$9".
	reCandidato = regexp.MustCompile(`(?i)(?:\$|cop|pesos?)\s*([0-9][0-9.,]*[0-9]|[0-9])|([0-9][0-9.,]*[0-9]|[0-9])\s*(?:cop|pesos?)\b|(?:precio|vale|cuesta|ahora|oferta|total)\s*:?\s*\$?\s*([0-9][0-9.,]*[0-9]|[0-9])`)

	reCuotaPrefijo  = regexp.MustCompile(`\b(cuotas?|pagos?|mensualidad|mensual)\b[^.;|]{0,30}\bde\s*$|\b(cuotas?|mensualidad)\s*:?\s*$|\d+\s*x\s*$`)
	reCuotaSufijo   = regexp.MustCompile(`^\s*(x|×)\s*\d+\s*(cuotas?|pagos?|meses)?\b|^\s*/\s*mes\b|^\s*(mensual|mensuales|al mes|por mes|cada mes)\b`)
	reEnvioSufijo   = regexp.MustCompile(`^\s*de\s+(envio|domicilio|flete)\b`)
	reEnvioGratis   = regexp.MustCompile(`\b(envio|domicilio|flete)\s+(gratis|gratuito|sin costo|incluido)\b|\b(gratis|gratuito)\s+(el\s+)?(envio|domicilio)\b|\bincluye\s+(el\s+)?(envio|domicilio)\b|free shipping`)
	reNoIncluye     = regexp.MustCompile(`\bno\s+incluye\s+(el\s+)?(envio|domicilio)\b|\b(envio|domicilio)\s+no\s+incluido\b`)
	reAgotado       = regexp.MustCompile(`\b(agotado|sin stock|no disponible|fuera de stock|sold out|sin existencias|no hay existencias)\b`)
	reDisponible    = regexp.MustCompile(`\b(disponible|en stock|hay existencias|en existencia|ultimas unidades)\b`)
	reDesdeUmbral   = regexp.MustCompile(`\b(desde|superiores a|mayores a|a partir de)\s*$`)
	reSeparador     = regexp.MustCompile(`[;|\n]|\.\s|•|·`)
	reEspacios      = regexp.MustCompile(`\s+`)
	palabrasTachado = []string{"antes", "anterior", "precio de lista", "precio regular", "valor comercial", "tachado"}
	palabrasAhorro  = []string{"ahorra", "ahorro", "descuento de", "rebaja de"}
	palabrasEnvio   = []string{"envio", "domicilio", "flete"}
	palabrasPrecio  = []string{"precio", "total", "producto", "vale", "cuesta", "ahora", "oferta"}
)

type candidato struct {
	token  string
	inicio int // inicio del match completo en el texto normalizado
	fin    int
	clase  string // "producto", "envio" o "excluido"
}

// ExtraerUna extrae y valida una sola oferta. Falla cerrada: sin fecha, sin
// URL válida, sin fuente conocida, sin disponibilidad conocida o sin un
// único precio de producto válido, devuelve error y ninguna cifra.
func ExtraerUna(e Entrada) (Oferta, error) {
	if e.Fecha.IsZero() {
		return Oferta{}, ErrFaltaFecha
	}
	if err := validarURL(e.URL); err != nil {
		return Oferta{}, err
	}
	if e.Fuente.Prioridad() == 0 {
		return Oferta{}, fmt.Errorf("%w: hay que declarar oficial, tienda, marketplace o foro", ErrFuenteDesconocida)
	}
	texto := prepararTexto(e.Texto)
	if texto == "" {
		return Oferta{}, ErrSinPrecio
	}
	disp, err := resolverDisponibilidad(e.Disponibilidad, texto)
	if err != nil {
		return Oferta{}, err
	}

	cands := clasificar(texto)
	var preciosProducto []int64
	var montosEnvio []int64
	for _, c := range cands {
		if c.clase == "excluido" {
			continue // tachado, cuota, ahorro o umbral: no es cifra de la oferta
		}
		centavos, err := ParseCOP(c.token)
		if err != nil {
			return Oferta{}, err
		}
		if c.clase == "envio" {
			montosEnvio = append(montosEnvio, centavos)
		} else {
			preciosProducto = append(preciosProducto, centavos)
		}
	}
	precio, err := unicoPositivo(preciosProducto)
	if err != nil {
		return Oferta{}, err
	}
	envioCentavos, envioEstado, err := resolverEnvio(texto, montosEnvio)
	if err != nil {
		return Oferta{}, err
	}
	return Oferta{
		PrecioCentavos: precio,
		EnvioCentavos:  envioCentavos,
		EnvioEstado:    envioEstado,
		Fuente:         e.Fuente,
		Fecha:          e.Fecha,
		URL:            strings.TrimSpace(e.URL),
		Disponibilidad: disp,
		TextoOriginal:  e.Texto,
	}, nil
}

// Extraer extrae todas las entradas. Si alguna falla, falla todo: no se
// devuelve un rango calculado sobre un subconjunto silencioso. El mínimo y
// el máximo salen solo de las ofertas disponibles.
func Extraer(entradas []Entrada) (Resultado, error) {
	if len(entradas) == 0 {
		return Resultado{}, ErrSinPrecio
	}
	ofertas := make([]Oferta, 0, len(entradas))
	for i, e := range entradas {
		o, err := ExtraerUna(e)
		if err != nil {
			return Resultado{}, fmt.Errorf("entrada %d (%s): %w", i, strings.TrimSpace(e.URL), err)
		}
		ofertas = append(ofertas, o)
	}
	sort.SliceStable(ofertas, func(i, j int) bool {
		a, b := ofertas[i], ofertas[j]
		if a.Fuente.Prioridad() != b.Fuente.Prioridad() {
			return a.Fuente.Prioridad() > b.Fuente.Prioridad()
		}
		if (a.Disponibilidad == Disponible) != (b.Disponibilidad == Disponible) {
			return a.Disponibilidad == Disponible
		}
		if a.PrecioCentavos != b.PrecioCentavos {
			return a.PrecioCentavos < b.PrecioCentavos
		}
		if (a.EnvioEstado == EnvioNoConsta) != (b.EnvioEstado == EnvioNoConsta) {
			return b.EnvioEstado == EnvioNoConsta // envío conocido primero
		}
		if a.EnvioCentavos != b.EnvioCentavos {
			return a.EnvioCentavos < b.EnvioCentavos
		}
		return a.URL < b.URL
	})
	res := Resultado{Ofertas: ofertas}
	for _, o := range ofertas {
		if o.Disponibilidad != Disponible {
			continue // agotadas fuera del rango, siempre
		}
		if !res.HayDisponibles || o.PrecioCentavos < res.MinPrecioCentavos {
			res.MinPrecioCentavos = o.PrecioCentavos
		}
		if !res.HayDisponibles || o.PrecioCentavos > res.MaxPrecioCentavos {
			res.MaxPrecioCentavos = o.PrecioCentavos
		}
		res.HayDisponibles = true
	}
	return res, nil
}

func validarURL(s string) error {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, " \t\n") {
		return fmt.Errorf("%w: %q", ErrFaltaURL, s)
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%w: %q", ErrFaltaURL, s)
	}
	return nil
}

func resolverDisponibilidad(declarada Disponibilidad, texto string) (Disponibilidad, error) {
	if declarada == Disponible || declarada == Agotado {
		return declarada, nil
	}
	agotado := reAgotado.MatchString(texto)
	// "no disponible" también contiene "disponible": se descuenta.
	sinNoDisp := strings.ReplaceAll(texto, "no disponible", "")
	disponible := reDisponible.MatchString(sinNoDisp)
	switch {
	case agotado && disponible:
		return DisponibilidadDesconocida, ErrDisponibilidadConflictiva
	case agotado:
		return Agotado, nil
	case disponible:
		return Disponible, nil
	default:
		return DisponibilidadDesconocida, ErrFaltaDisponibilidad
	}
}

// prepararTexto quita el precio tachado, las etiquetas HTML y normaliza
// (minúsculas, sin acentos) para clasificar por contexto. Los montos son
// ASCII y no se alteran.
func prepararTexto(s string) string {
	s = reTachadoTag.ReplaceAllString(s, " | ")
	s = reTachadoEstilo.ReplaceAllString(s, " | ")
	s = reTachadoMD.ReplaceAllString(s, " | ")
	s = reTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reEspacios.ReplaceAllString(normalizar(s), " "))
}

// normalizar pasa a minúsculas y pliega acentos (envío -> envio).
func normalizar(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case '\u00a0':
			r = ' '
		}
		b.WriteRune(r)
	}
	return b.String()
}

// clasificar encuentra los montos candidatos y los rotula según su contexto
// inmediato: producto, envío o excluido (tachado, cuota, ahorro, umbral de
// envío gratis).
func clasificar(texto string) []candidato {
	matches := reCandidato.FindAllStringSubmatchIndex(texto, -1)
	cands := make([]candidato, 0, len(matches))
	for _, m := range matches {
		token := ""
		for g := 1; g <= 3; g++ {
			if m[2*g] >= 0 {
				token = texto[m[2*g]:m[2*g+1]]
			}
		}
		cands = append(cands, candidato{token: token, inicio: m[0], fin: m[1], clase: "producto"})
	}
	for i := range cands {
		antes := segmentoAntes(texto, cands, i)
		despues := segmentoDespues(texto, cands, i)
		cands[i].clase = claseDe(antes, despues)
	}
	return cands
}

// segmentoAntes es el contexto previo al candidato, cortado en el candidato
// anterior o en el último separador de cláusula, para que el rótulo de un
// monto ("antes $12.000") no contamine al siguiente ("ahora $9.500").
func segmentoAntes(texto string, cands []candidato, i int) string {
	desde := 0
	if i > 0 {
		desde = cands[i-1].fin
	}
	seg := texto[desde:cands[i].inicio]
	if locs := reSeparador.FindAllStringIndex(seg, -1); len(locs) > 0 {
		seg = seg[locs[len(locs)-1][1]:]
	}
	if len(seg) > 80 {
		seg = seg[len(seg)-80:]
	}
	return seg
}

func segmentoDespues(texto string, cands []candidato, i int) string {
	hasta := len(texto)
	if i+1 < len(cands) {
		hasta = cands[i+1].inicio
	}
	seg := texto[cands[i].fin:hasta]
	if loc := reSeparador.FindStringIndex(seg); loc != nil {
		seg = seg[:loc[0]]
	}
	if len(seg) > 48 {
		seg = seg[:48]
	}
	return seg
}

func claseDe(antes, despues string) string {
	// Umbral de envío gratis: "envío gratis en compras desde $50.000".
	if reDesdeUmbral.MatchString(strings.TrimSpace(antes)) &&
		(contieneAlguna(antes, palabrasEnvio) || strings.Contains(antes, "gratis")) {
		return "excluido"
	}
	// Tachado rotulado, salvo que un "ahora" posterior lo revoque.
	if idx := ultimoIndiceDeAlguna(antes, palabrasTachado); idx >= 0 &&
		!strings.Contains(antes[idx:], "ahora") {
		return "excluido"
	}
	if contieneAlguna(antes, palabrasAhorro) {
		return "excluido"
	}
	// Cuotas: rótulo antes ("12 cuotas de $792") o sufijo inmediato
	// ("$792 x 12 cuotas", "$792/mes"). "$9.500 en 12 cuotas" es el total
	// pagable en cuotas, no el monto de la cuota, y no se excluye.
	if reCuotaPrefijo.MatchString(antes) || reCuotaSufijo.MatchString(despues) {
		return "excluido"
	}
	// Envío: rótulo de envío más cercano que cualquier rótulo de precio,
	// o sufijo "de envío". "Precio con envío incluido $9.500" es producto.
	if reEnvioSufijo.MatchString(despues) {
		return "envio"
	}
	idxEnvio := ultimoIndiceDeAlguna(antes, palabrasEnvio)
	if idxEnvio >= 0 && idxEnvio > ultimoIndiceDeAlguna(antes, palabrasPrecio) &&
		!strings.Contains(antes[idxEnvio:], "incluido") && !strings.Contains(antes[idxEnvio:], "gratis") {
		return "envio"
	}
	return "producto"
}

func contieneAlguna(s string, palabras []string) bool {
	return ultimoIndiceDeAlguna(s, palabras) >= 0
}

func ultimoIndiceDeAlguna(s string, palabras []string) int {
	ultimo := -1
	for _, p := range palabras {
		if idx := strings.LastIndex(s, p); idx > ultimo {
			ultimo = idx
		}
	}
	return ultimo
}

// unicoPositivo exige exactamente un precio de producto distinto y > 0.
// Repetir el mismo precio ("$9.500 ... precio $9.500") es la misma cifra.
func unicoPositivo(montos []int64) (int64, error) {
	if len(montos) == 0 {
		return 0, ErrSinPrecio
	}
	for _, m := range montos[1:] {
		if m != montos[0] {
			return 0, fmt.Errorf("%w: %s y %s", ErrMultiplesPrecios, FormatoCOP(montos[0]), FormatoCOP(m))
		}
	}
	if montos[0] <= 0 {
		return 0, fmt.Errorf("%w: precio %s no es positivo", ErrMontoInvalido, FormatoCOP(montos[0]))
	}
	return montos[0], nil
}

func resolverEnvio(texto string, montos []int64) (int64, EnvioEstado, error) {
	gratis := reEnvioGratis.MatchString(texto) && !reNoIncluye.MatchString(texto)
	var monto *int64
	for _, m := range montos {
		if monto != nil && *monto != m {
			return 0, EnvioNoConsta, fmt.Errorf("%w: %s y %s", ErrEnvioConflictivo, FormatoCOP(*monto), FormatoCOP(m))
		}
		copia := m
		monto = &copia
	}
	switch {
	case monto != nil && *monto > 0 && gratis:
		return 0, EnvioNoConsta, fmt.Errorf("%w: dice envío gratis y también %s de envío", ErrEnvioConflictivo, FormatoCOP(*monto))
	case monto != nil && *monto > 0:
		return *monto, EnvioConCosto, nil
	case monto != nil || gratis:
		return 0, EnvioGratis, nil // monto $0 explícito o envío gratis: 0 conocido
	default:
		return 0, EnvioNoConsta, nil // no consta: no se asume 0
	}
}

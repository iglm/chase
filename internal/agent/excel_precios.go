package agent

// Excel de precios de raíz (fallo vivo Lucas, 2026-12-20):
// «crea un Excel sobre precios de repuestos de la moto vstrong
// 250 y mandamelo» devolvió la tarea («envíame los ítems o una
// fuente») tras mirar solo fragmentos de catálogos sin precios.
//
// Es una orden cerrada de ejecución —crear archivo + precios
// actuales + enviarlo— y la ejecuta Go local primero, sin
// depender de que el modelo (débil o caído) encadene buscar_web
// y crear_excel: busca con reformulaciones por familia, lee las
// páginas de resultados que no traen precio en el fragmento,
// extrae precios reales con fuente y enlace, arma el .xlsx con
// huecos declarados y lo adjunta al canal. Nunca devuelve la
// tarea: si una fuente no da precios unitarios sigue con otra, y
// si al final no hay precios verificables el Excel igual sale con
// las fuentes encontradas y los huecos nombrados.

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/web"
)

var (
	excelPreciosVerboRe = regexp.MustCompile(`\b(crea|creame|haz|hazme|genera|generame|arma|armame|prepara|preparame|monta|quiero|necesito|dame|pasame|mandame|enviame)\b`)
	excelPreciosEnvioRe = regexp.MustCompile(`\b(mandamelo|mandame|enviamelo|enviame|pasamelo|pasame|adjuntalo|adjuntame)\b`)
	// Buscar EN un Excel existente no es crear uno de precios.
	excelPreciosExistenteRe = regexp.MustCompile(`\b(en|del|de|segun|revisa|lee|analiza|abre)\b[^?]*\b(ese|este|el|mi|un) excel\b|\bexcel que te (pase|subi|mande|envie)\b`)
	// No secuestrar: tarea programada, capacidad sin envío,
	// datos propios del usuario ni negación.
	excelPreciosNoRe = regexp.MustCompile(`\b(cada dia|todos los dias|diariamente|cada semana|programa|agenda|recuerdame)\b|\b(no quiero|no me crees|no crees|no hagas|no generes)\b[^?]*\bexcel\b|\bprecios de mi\b|\bcon estos datos\b|\bmi inventario\b|\bmis precios\b`)
)

// esOrdenExcelPrecios reconoce la orden cerrada: verbo de crear +
// Excel + precios (o Excel + precios + mándamelo). Charla sobre
// precios sin Excel, y Excel sin precios, siguen su ruta normal.
func esOrdenExcelPrecios(msg string) bool {
	n := normalizeChatTokens(nucleoSinEnvoltorio(msg))
	if noBuscarRe.MatchString(n) || excelPreciosExistenteRe.MatchString(n) || excelPreciosNoRe.MatchString(n) {
		return false
	}
	// Pregunta de capacidad sin pedir envío no ejecuta.
	if regexp.MustCompile(`^(puedes|podrias|sabes|eres capaz de)\b`).MatchString(n) && !excelPreciosEnvioRe.MatchString(n) {
		return false
	}
	if !strings.Contains(n, "excel") || !precioRe.MatchString(n) {
		return false
	}
	return excelPreciosVerboRe.MatchString(n) || excelPreciosEnvioRe.MatchString(n)
}

// temaExcelPrecios limpia la orden hasta dejar el tema buscable y
// corrige el nombre que Lucas escribió con typo: «vstrong 250» es
// la Suzuki V-Strom 250; buscar el typo devuelve catálogos vacíos.
func temaExcelPrecios(msg string) string {
	n := normalizeChatTokens(msg)
	n = strings.ReplaceAll(n, "vstrong", "v-strom")
	n = strings.ReplaceAll(n, "v strom", "v-strom")
	quitar := map[string]bool{
		"crea": true, "creame": true, "haz": true, "hazme": true,
		"genera": true, "generame": true, "arma": true, "armame": true,
		"prepara": true, "preparame": true, "monta": true, "quiero": true,
		"necesito": true, "dame": true, "un": true, "una": true, "el": true,
		"la": true, "los": true, "las": true, "excel": true, "sobre": true,
		"con": true, "y": true, "mandamelo": true, "mandame": true,
		"enviamelo": true, "enviame": true, "pasamelo": true, "pasame": true,
		"adjuntalo": true, "adjuntame": true, "por": true, "favor": true,
		"de": true, "del": true, "para": true, "en": true,
	}
	var out []string
	for _, w := range strings.Fields(n) {
		if !quitar[w] {
			out = append(out, w)
		}
	}
	tema := strings.Join(out, " ")
	// «precios repuestos moto v-strom 250» busca mejor con la
	// marca que el typo escondía.
	if strings.Contains(tema, "v-strom") && !strings.Contains(tema, "suzuki") {
		tema = strings.Replace(tema, "v-strom", "suzuki v-strom", 1)
	}
	if tema == "" {
		tema = "precios"
	}
	return tema
}

// consultasExcelPrecios: reformulaciones acotadas. Primero el tema
// tal cual, luego por familia cuando es repuestos (un catálogo
// general no trae precios unitarios; la pieza concreta sí), y al
// final tiendas/marketplace. Nunca un bucle abierto.
func consultasExcelPrecios(tema string) []string {
	base := strings.TrimSpace(strings.ReplaceAll(tema, "precios", ""))
	base = strings.Join(strings.Fields(base), " ")
	if base == "" {
		base = tema
	}
	qs := []string{tema + " colombia", base + " precio comprar colombia"}
	if strings.Contains(tema, "repuesto") {
		vehiculo := strings.TrimSpace(strings.ReplaceAll(base, "repuestos", ""))
		vehiculo = strings.TrimSpace(strings.ReplaceAll(vehiculo, "moto", ""))
		for _, pieza := range []string{
			"filtro de aceite", "pastillas de freno", "kit de arrastre",
			"bujia", "llanta", "amortiguador", "bateria",
		} {
			qs = append(qs, pieza+" "+vehiculo+" precio colombia")
		}
	}
	qs = append(qs, base+" mercadolibre precio", base+" tienda precio")
	seen := map[string]bool{}
	var out []string
	for _, q := range qs {
		q = strings.Join(strings.Fields(q), " ")
		if q != "" && !seen[q] {
			seen[q] = true
			out = append(out, q)
		}
	}
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

type filaPrecio struct {
	producto string
	precio   float64 // 0 = no consta
	fuente   string
	enlace   string
	evidencia string
}

func fuenteDeEnlace(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "web"
	}
	return strings.TrimPrefix(u.Host, "www.")
}

// precioEnTexto extrae el primer precio plausible de un fragmento
// o página leída, con su contexto como evidencia. Montos
// ridículos (años, cilindradas con $ pegado por error) no entran.
func precioEnTexto(texto string) (float64, string, bool) {
	for _, loc := range precioVisibleRe.FindAllStringIndex(texto, -1) {
		v, ok := parsePrecioVisible(texto[loc[0]:loc[1]])
		if !ok || v < 1000 || v > 5e8 {
			continue
		}
		ini := loc[0] - 90
		if ini < 0 {
			ini = 0
		}
		fin := loc[1] + 90
		if fin > len(texto) {
			fin = len(texto)
		}
		return v, strings.Join(strings.Fields(texto[ini:fin]), " "), true
	}
	return 0, "", false
}

func celdaExcel(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", "/")
	if r := []rune(s); len(r) > maxRunes {
		s = string(r[:maxRunes]) + "…"
	}
	if s == "" {
		return "no consta"
	}
	return s
}

// excelPreciosAnswer ejecuta la orden completa a 0 tokens de
// modelo y adjunta el .xlsx. Devuelve siempre respuesta cuando la
// orden se reconoció: el hueco se declara, la tarea no se devuelve.
func (a *Agent) excelPreciosAnswer(msg string) (Reply, bool) {
	if !esOrdenExcelPrecios(msg) {
		return Reply{}, false
	}
	tema := temaExcelPrecios(msg)
	consultas := consultasExcelPrecios(tema)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	var filas []filaPrecio
	var huecos []string
	var intentos []web.SearchAttempt
	seenURL := map[string]bool{}
	precios := 0
	// Páginas sin precio en el fragmento se leen de verdad,
	// acotadas: leer es lo que el fallo no hizo.
	var porLeer []web.Result

	for _, q := range consultas {
		if precios >= 12 || ctx.Err() != nil {
			break
		}
		res, _, att, err := a.webClient().SearchWithAttempts(ctx, q)
		intentos = append(intentos, att...)
		if err != nil || len(res) == 0 {
			huecos = append(huecos, "Sin resultados verificables para «"+q+"»")
			continue
		}
		conPrecio := 0
		for _, r := range res {
			if r.URL == "" || seenURL[r.URL] {
				continue
			}
			seenURL[r.URL] = true
			if v, ev, ok := precioEnTexto(r.Title + " " + r.Snippet); ok && precioRelevante(tema, r.Title+" "+r.Snippet) {
				filas = append(filas, filaPrecio{r.Title, v, fuenteDeEnlace(r.URL), r.URL, ev})
				precios++
				conPrecio++
			} else if len(porLeer) < 10 {
				porLeer = append(porLeer, r)
			}
		}
		if conPrecio == 0 {
			huecos = append(huecos, "«"+q+"» devolvió catálogos sin precios unitarios en el fragmento; se leyeron las páginas")
		}
	}

	// Lectura de páginas: el precio unitario suele vivir en la
	// ficha, no en el fragmento del buscador.
	if precios < 12 && len(porLeer) > 0 && ctx.Err() == nil {
		urls := make([]string, len(porLeer))
		for i, r := range porLeer {
			urls[i] = r.URL
		}
		for i, out := range a.webClient().FetchMany(ctx, urls, 10) {
			r := porLeer[i]
			if out.Err != nil {
				huecos = append(huecos, "No pude leer "+r.URL+" ("+sanearRegistro(out.Err.Error())+")")
				continue
			}
			texto := out.Page.Title + " " + out.Page.Description + " " + out.Page.Text
			if v, ev, ok := precioEnTexto(texto); ok && precioRelevante(tema, texto) {
				titulo := out.Page.Title
				if titulo == "" {
					titulo = r.Title
				}
				filas = append(filas, filaPrecio{titulo, v, fuenteDeEnlace(r.URL), r.URL, ev})
				precios++
			} else {
				filas = append(filas, filaPrecio{r.Title, 0, fuenteDeEnlace(r.URL), r.URL, celdaExcel(r.Snippet, 180)})
				huecos = append(huecos, "Sin precio unitario visible en "+r.URL)
			}
			if precios >= 12 {
				break
			}
		}
	}

	sort.SliceStable(filas, func(i, j int) bool {
		if (filas[i].precio > 0) != (filas[j].precio > 0) {
			return filas[i].precio > 0
		}
		return filas[i].precio < filas[j].precio
	})
	if len(filas) == 0 {
		filas = append(filas, filaPrecio{"Sin fuentes con precio verificable esta vez", 0, "—", "—", "Se buscaron " + strconv.Itoa(len(consultas)) + " consultas; ver hoja Huecos"})
	}

	fecha := time.Now().Format("2006-01-02")
	var spec strings.Builder
	nombre := "precios-" + strings.ReplaceAll(strings.Join(strings.Fields(tema), "-"), "/", "-")
	fmt.Fprintf(&spec, "ARCHIVO: %s.xlsx\nTITULO: Precios de %s (%s)\nHOJA: Precios\n", nombre, tema, fecha)
	spec.WriteString("Producto o repuesto|Precio COP|Fuente|Enlace|Evidencia visible|Fecha de consulta\n")
	for _, f := range filas {
		precio := "no consta"
		if f.precio > 0 {
			precio = strconv.FormatFloat(f.precio, 'f', 0, 64)
		}
		fmt.Fprintf(&spec, "%s|%s|%s|%s|%s|%s\n",
			celdaExcel(f.producto, 120), precio, celdaExcel(f.fuente, 60),
			celdaExcel(f.enlace, 300), celdaExcel(f.evidencia, 220), fecha)
	}
	spec.WriteString("HOJA: Huecos\nHueco declarado\n")
	if len(huecos) == 0 {
		spec.WriteString("Ninguno: toda consulta trajo precio verificable\n")
	}
	for _, h := range huecos {
		spec.WriteString(celdaExcel(h, 300) + "\n")
	}
	spec.WriteString("HOJA: Notas\nNota\n")
	fmt.Fprintf(&spec, "Precios reales extraídos de las fuentes enlazadas el %s; verifica vigencia, presentación y envío antes de comprar\n", fecha)
	spec.WriteString("Donde dice no consta, la fuente no mostró precio unitario; no se inventó ningún valor\n")
	for _, q := range consultas {
		spec.WriteString("Consulta buscada: " + celdaExcel(q, 200) + "\n")
	}

	out, code := a.crearExcelAnswer(spec.String())
	if code != "" {
		return Reply{Text: "Busqué los precios de " + tema + " con " + strconv.Itoa(len(consultas)) +
			" consultas y encontré " + strconv.Itoa(precios) + " precios verificables, pero el Excel no se pudo guardar (" + code + "). No te devuelvo la tarea: el fallo es de guardado, no de búsqueda." + registroRuta(intentos), Route: "excel-precios"}, true
	}
	_ = out
	ruta := ""
	if len(a.pendingFiles) > 0 {
		ruta = " Quedó guardado en " + a.pendingFiles[len(a.pendingFiles)-1].Path + "."
	}
	texto := fmt.Sprintf("🐶 Listo, Lucas: te adjunto el Excel de precios de %s.%s Busqué con %d consultas (tema y por familia), leí las páginas que no traían precio en el fragmento y saqué %d precios reales con fuente y enlace; lo que no mostró precio unitario quedó declarado como hueco en el archivo, sin inventar valores.",
		tema, ruta, len(consultas), precios)
	return Reply{Text: texto + registroRuta(intentos), Route: "excel-precios", Origin: origenSistema, Files: a.pendingFiles}, true
}

// precioRelevante descarta precios de otro tema que el buscador
// mezcla («batería» de carro o musical en repuestos de moto):
// el texto debe nombrar el modelo/marca del tema o ser del
// dominio (moto) con una familia de repuesto.
func precioRelevante(tema, texto string) bool {
	n := normLow(texto)
	for _, malo := range []string{"bateria acustica", "percusion", "instrumentos musicales", "baterias de carros", "bateria para carro", "para carro"} {
		if strings.Contains(n, malo) {
			return false
		}
	}
	temaN := normLow(tema)
	for _, tok := range strings.Fields(temaN) {
		if len(tok) >= 4 && tok != "moto" && tok != "precios" && tok != "repuestos" && strings.Contains(n, tok) {
			return true
		}
	}
	if strings.Contains(temaN, "moto") && strings.Contains(n, "moto") {
		for _, fam := range []string{"filtro", "pastilla", "arrastre", "bujia", "llanta", "amortiguador", "bateria", "repuesto"} {
			if strings.Contains(n, fam) {
				return true
			}
		}
	}
	return false
}

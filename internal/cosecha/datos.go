// Package cosecha reúne piezas cosechadas y adaptadas para Chase.
//
// Este archivo (chunk DATOS) cubre tres familias, todas con prefijo en su
// API pública para no chocar con otros chunks del paquete:
//
//   - Serie*: series de campo etiquetadas (lote/sensor/variable/unidad/
//     fuente) donde un hueco (sin dato) NUNCA es cero: se marca con
//     Presente=false y toda estadística lo ignora en vez de promediarlo.
//   - Nota*: notas Markdown tipo zettelkasten (plantilla de visita,
//     etiquetas #..., enlaces [[...]]) con índice de búsqueda
//     reconstruible desde cero a partir de las notas.
//   - Excel*: tabla dinámica (pivot) suma/promedio/conteo por grupo desde
//     filas [][]string en modo streaming (solo se guardan agregados por
//     grupo, nunca las filas) y gráfico de barras SVG sencillo.
//
// Solo biblioteca estándar de Go 1.23. Sin red, sin disco, sin estado global
// mutable: todo es determinista y testeable en memoria.
package cosecha

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ---------------------------------------------------------------------------
// Serie*: series de campo etiquetadas, con huecos explícitos
// ---------------------------------------------------------------------------

// SerieEtiquetas identifica de dónde salió una serie. Una lectura sin lote,
// sensor, variable, unidad ni fuente no se puede comparar con otra: por eso
// SerieNueva exige las cinco etiquetas no vacías.
type SerieEtiquetas struct {
	Lote     string // p. ej. "Lote 3 - Café"
	Sensor   string // p. ej. "pluviómetro-01" o "manual"
	Variable string // p. ej. "lluvia", "humedad_suelo", "temperatura"
	Unidad   string // p. ej. "mm", "%", "°C"
	Fuente   string // p. ej. "visita", "sensor", "planilla"
}

// SeriePunto es una lectura en un instante. Presente=false significa hueco:
// no hubo dato. El Valor de un hueco se ignora siempre (no es cero); un cero
// real se representa con Presente=true y Valor=0.
type SeriePunto struct {
	Tiempo   time.Time
	Valor    float64
	Presente bool
}

// SerieCampo es una serie ordenada por tiempo, sin tiempos duplicados.
type SerieCampo struct {
	Etiquetas SerieEtiquetas
	Puntos    []SeriePunto
}

func serieValidarEtiquetas(et SerieEtiquetas) error {
	campos := []struct{ nombre, valor string }{
		{"lote", et.Lote}, {"sensor", et.Sensor}, {"variable", et.Variable},
		{"unidad", et.Unidad}, {"fuente", et.Fuente},
	}
	for _, c := range campos {
		if strings.TrimSpace(c.valor) == "" {
			return fmt.Errorf("serie: falta la etiqueta %q", c.nombre)
		}
	}
	return nil
}

func serieValidarPunto(p SeriePunto) error {
	if p.Tiempo.IsZero() {
		return fmt.Errorf("serie: punto sin tiempo")
	}
	if p.Presente && (math.IsNaN(p.Valor) || math.IsInf(p.Valor, 0)) {
		return fmt.Errorf("serie: valor no finito en %s", p.Tiempo.Format(time.RFC3339))
	}
	return nil
}

// SerieNueva valida etiquetas y puntos, copia y ordena por tiempo. Los
// huecos se normalizan a Valor=0 con Presente=false para que nadie lea el
// número por accidente creyendo que es una medición. Tiempo duplicado es
// error: dos lecturas en el mismo instante deben resolverse antes, no
// esconderse promediando en silencio.
func SerieNueva(et SerieEtiquetas, puntos []SeriePunto) (SerieCampo, error) {
	if err := serieValidarEtiquetas(et); err != nil {
		return SerieCampo{}, err
	}
	copia := make([]SeriePunto, len(puntos))
	for i, p := range puntos {
		if err := serieValidarPunto(p); err != nil {
			return SerieCampo{}, err
		}
		if !p.Presente {
			p.Valor = 0
		}
		copia[i] = p
	}
	sort.Slice(copia, func(i, j int) bool { return copia[i].Tiempo.Before(copia[j].Tiempo) })
	for i := 1; i < len(copia); i++ {
		if copia[i].Tiempo.Equal(copia[i-1].Tiempo) {
			return SerieCampo{}, fmt.Errorf("serie: tiempo duplicado %s",
				copia[i].Tiempo.Format(time.RFC3339))
		}
	}
	return SerieCampo{Etiquetas: et, Puntos: copia}, nil
}

// SerieAgregar inserta un punto manteniendo el orden. Si el tiempo ya
// existe devuelve error y no toca la serie.
func SerieAgregar(s *SerieCampo, p SeriePunto) error {
	if s == nil {
		return fmt.Errorf("serie: serie nula")
	}
	if err := serieValidarPunto(p); err != nil {
		return err
	}
	if !p.Presente {
		p.Valor = 0
	}
	i := sort.Search(len(s.Puntos), func(i int) bool {
		return !s.Puntos[i].Tiempo.Before(p.Tiempo)
	})
	if i < len(s.Puntos) && s.Puntos[i].Tiempo.Equal(p.Tiempo) {
		return fmt.Errorf("serie: tiempo duplicado %s", p.Tiempo.Format(time.RFC3339))
	}
	s.Puntos = append(s.Puntos, SeriePunto{})
	copy(s.Puntos[i+1:], s.Puntos[i:])
	s.Puntos[i] = p
	return nil
}

// SerieCobertura cuenta lecturas buenas (presentes) sobre el total de
// puntos, huecos incluidos. La fracción es 0 si no hay puntos.
func SerieCobertura(s SerieCampo) (buenas, total int, fraccion float64) {
	total = len(s.Puntos)
	for _, p := range s.Puntos {
		if p.Presente {
			buenas++
		}
	}
	if total > 0 {
		fraccion = float64(buenas) / float64(total)
	}
	return buenas, total, fraccion
}

// SerieHuecos devuelve los instantes sin dato, en orden.
func SerieHuecos(s SerieCampo) []time.Time {
	var huecos []time.Time
	for _, p := range s.Puntos {
		if !p.Presente {
			huecos = append(huecos, p.Tiempo)
		}
	}
	return huecos
}

// SerieValorEn busca el instante exacto. El segundo retorno es false tanto
// si el instante es un hueco como si no existe en la serie: en ambos casos
// no hay dato, y eso no es un cero.
func SerieValorEn(s SerieCampo, t time.Time) (float64, bool) {
	i := sort.Search(len(s.Puntos), func(i int) bool {
		return !s.Puntos[i].Tiempo.Before(t)
	})
	if i < len(s.Puntos) && s.Puntos[i].Tiempo.Equal(t) && s.Puntos[i].Presente {
		return s.Puntos[i].Valor, true
	}
	return 0, false
}

// SerieCompactar devuelve la serie solo con los puntos existentes (sparse
// en forma de lista): los huecos desaparecen de la representación. Ojo: al
// compactar se pierde la información de cobertura; para conservarla junto
// al ahorro de espacio está SerieDispersa más abajo, y SerieCobertura
// antes de compactar.
func SerieCompactar(s SerieCampo) SerieCampo {
	out := SerieCampo{Etiquetas: s.Etiquetas}
	for _, p := range s.Puntos {
		if p.Presente {
			out.Puntos = append(out.Puntos, p)
		}
	}
	return out
}

// SeriePar es una fila de dos series alineadas por tiempo. APresente /
// BPresente en false = esa serie no tenía dato ahí (hueco o sin punto).
type SeriePar struct {
	Tiempo    time.Time
	A, B      float64
	APresente bool
	BPresente bool
}

// SerieAlinear alinea dos series por tiempo.
//
// Con tolerancia <= 0 la alineación es exacta: la unión de los instantes de
// ambas, cada fila marca qué serie tenía dato. Con tolerancia > 0 cada
// punto de A se empareja con el punto de B aún libre más cercano dentro de
// la tolerancia (empate: el más temprano); los puntos sin pareja salen
// solos. Nunca se interpola ni se rellena con cero: lo que no se midió,
// queda marcado ausente. La salida va ordenada por tiempo.
func SerieAlinear(a, b SerieCampo, tolerancia time.Duration) []SeriePar {
	if tolerancia <= 0 {
		var out []SeriePar
		i, j := 0, 0
		for i < len(a.Puntos) && j < len(b.Puntos) {
			pa, pb := a.Puntos[i], b.Puntos[j]
			switch {
			case pa.Tiempo.Equal(pb.Tiempo):
				out = append(out, SeriePar{Tiempo: pa.Tiempo, A: pa.Valor, B: pb.Valor,
					APresente: pa.Presente, BPresente: pb.Presente})
				i++
				j++
			case pa.Tiempo.Before(pb.Tiempo):
				out = append(out, SeriePar{Tiempo: pa.Tiempo, A: pa.Valor, APresente: pa.Presente})
				i++
			default:
				out = append(out, SeriePar{Tiempo: pb.Tiempo, B: pb.Valor, BPresente: pb.Presente})
				j++
			}
		}
		for ; i < len(a.Puntos); i++ {
			out = append(out, SeriePar{Tiempo: a.Puntos[i].Tiempo, A: a.Puntos[i].Valor,
				APresente: a.Puntos[i].Presente})
		}
		for ; j < len(b.Puntos); j++ {
			out = append(out, SeriePar{Tiempo: b.Puntos[j].Tiempo, B: b.Puntos[j].Valor,
				BPresente: b.Puntos[j].Presente})
		}
		return out
	}

	usado := make([]bool, len(b.Puntos))
	out := make([]SeriePar, 0, len(a.Puntos)+len(b.Puntos))
	for _, pa := range a.Puntos {
		// Candidatos de B alrededor del punto de inserción de pa.Tiempo.
		ins := sort.Search(len(b.Puntos), func(i int) bool {
			return !b.Puntos[i].Tiempo.Before(pa.Tiempo)
		})
		mejor := -1
		var mejorDist time.Duration
		for _, cand := range []int{ins - 1, ins} {
			// Expandir desde el vecino saltando los ya usados.
			for k := cand; k >= 0 && k < len(b.Puntos); {
				d := b.Puntos[k].Tiempo.Sub(pa.Tiempo)
				if d < 0 {
					d = -d
				}
				if d > tolerancia {
					break
				}
				if !usado[k] {
					if mejor < 0 || d < mejorDist ||
						(d == mejorDist && b.Puntos[k].Tiempo.Before(b.Puntos[mejor].Tiempo)) {
						mejor, mejorDist = k, d
					}
					break
				}
				if cand < ins {
					k--
				} else {
					k++
				}
			}
		}
		par := SeriePar{Tiempo: pa.Tiempo, A: pa.Valor, APresente: pa.Presente}
		if mejor >= 0 {
			usado[mejor] = true
			par.B, par.BPresente = b.Puntos[mejor].Valor, b.Puntos[mejor].Presente
		}
		out = append(out, par)
	}
	for j, pb := range b.Puntos {
		if !usado[j] {
			out = append(out, SeriePar{Tiempo: pb.Tiempo, B: pb.Valor, BPresente: pb.Presente})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Tiempo.Before(out[j].Tiempo) })
	return out
}

// SerieEstadistica resume un conjunto de lecturas ignorando huecos.
// Buenas/Total dice sobre cuántos datos reales se calculó. Si Buenas es
// menor que el mínimo pedido (o cero), Suficiente=false y los valores van
// en NaN a propósito: un promedio con 1 lectura de 30 no debe poder usarse
// como si fuera sólido sin que se note.
type SerieEstadistica struct {
	Promedio   float64
	Mediana    float64
	Minimo     float64
	Maximo     float64
	Buenas     int
	Total      int
	Suficiente bool
}

func serieEstadisticaDe(valores []float64, total, minimo int) SerieEstadistica {
	est := SerieEstadistica{Buenas: len(valores), Total: total,
		Promedio: math.NaN(), Mediana: math.NaN(), Minimo: math.NaN(), Maximo: math.NaN()}
	if minimo < 1 {
		minimo = 1
	}
	if len(valores) < minimo {
		return est
	}
	ordenados := make([]float64, len(valores))
	copy(ordenados, valores)
	sort.Float64s(ordenados)
	suma := 0.0
	for _, v := range ordenados {
		suma += v
	}
	est.Promedio = suma / float64(len(ordenados))
	est.Minimo = ordenados[0]
	est.Maximo = ordenados[len(ordenados)-1]
	mid := len(ordenados) / 2
	if len(ordenados)%2 == 1 {
		est.Mediana = ordenados[mid]
	} else {
		est.Mediana = (ordenados[mid-1] + ordenados[mid]) / 2
	}
	est.Suficiente = true
	return est
}

func serieValores(s SerieCampo) []float64 {
	valores := make([]float64, 0, len(s.Puntos))
	for _, p := range s.Puntos {
		if p.Presente {
			valores = append(valores, p.Valor)
		}
	}
	return valores
}

// SerieEstadisticas calcula promedio/mediana/mínimo/máximo de toda la
// serie ignorando huecos, exigiendo al menos minimo lecturas buenas.
func SerieEstadisticas(s SerieCampo, minimo int) SerieEstadistica {
	return serieEstadisticaDe(serieValores(s), len(s.Puntos), minimo)
}

// SeriePromedio, SerieMediana, SerieMinimo y SerieMaximo son atajos de un
// solo número; el bool es false si no hay ninguna lectura buena.
func SeriePromedio(s SerieCampo) (float64, bool) {
	e := SerieEstadisticas(s, 1)
	return e.Promedio, e.Suficiente
}

func SerieMediana(s SerieCampo) (float64, bool) {
	e := SerieEstadisticas(s, 1)
	return e.Mediana, e.Suficiente
}

func SerieMinimo(s SerieCampo) (float64, bool) {
	e := SerieEstadisticas(s, 1)
	return e.Minimo, e.Suficiente
}

func SerieMaximo(s SerieCampo) (float64, bool) {
	e := SerieEstadisticas(s, 1)
	return e.Maximo, e.Suficiente
}

// SerieVentana es la estadística móvil que termina en un instante.
type SerieVentana struct {
	Tiempo      time.Time
	Estadistica SerieEstadistica
}

// SerieMovil calcula, para cada punto, la estadística de la ventana
// trailing de los últimos ventana puntos (huecos incluidos en el Total,
// ignorados en el cálculo). Si en la ventana hay menos de minimo lecturas
// buenas, esa ventana sale Suficiente=false con valores NaN.
//
// Cuello de botella honesto: la mediana obliga a ordenar cada ventana, así
// que el costo es O(n · ventana·log ventana). Promedio/mín/máx podrían ir
// con deque deslizante en O(n), pero como la mediana manda, se hace el
// cálculo directo reutilizando un solo buffer; para series de campo
// (miles de puntos) sobra. ventana <= 0 devuelve nil.
func SerieMovil(s SerieCampo, ventana, minimo int) []SerieVentana {
	if ventana <= 0 || len(s.Puntos) == 0 {
		return nil
	}
	out := make([]SerieVentana, 0, len(s.Puntos))
	buf := make([]float64, 0, ventana)
	for i, p := range s.Puntos {
		desde := i - ventana + 1
		if desde < 0 {
			desde = 0
		}
		buf = buf[:0]
		for _, q := range s.Puntos[desde : i+1] {
			if q.Presente {
				buf = append(buf, q.Valor)
			}
		}
		out = append(out, SerieVentana{
			Tiempo:      p.Tiempo,
			Estadistica: serieEstadisticaDe(buf, i+1-desde, minimo),
		})
	}
	return out
}

// SerieDispersa guarda SOLO los valores existentes (sparse): un mapa
// instante→valor sin huecos. Es la representación barata para series con
// muchos faltantes (p. ej. lluvia registrada solo cuando llueve). La
// ausencia de una clave significa "sin dato", jamás cero.
type SerieDispersa struct {
	Etiquetas SerieEtiquetas
	Valores   map[time.Time]float64
}

func serieClaveTiempo(t time.Time) time.Time {
	// UTC + Round(0): quita reloj monotónico y zona, para que el mismo
	// instante sea siempre la misma clave del mapa.
	return t.UTC().Round(0)
}

// SerieDispersaNueva crea una dispersa vacía con etiquetas validadas.
func SerieDispersaNueva(et SerieEtiquetas) (SerieDispersa, error) {
	if err := serieValidarEtiquetas(et); err != nil {
		return SerieDispersa{}, err
	}
	return SerieDispersa{Etiquetas: et, Valores: map[time.Time]float64{}}, nil
}

// SerieDispersaPoner guarda o reemplaza el valor de un instante.
func SerieDispersaPoner(d *SerieDispersa, t time.Time, valor float64) error {
	if d == nil {
		return fmt.Errorf("serie: dispersa nula")
	}
	if t.IsZero() {
		return fmt.Errorf("serie: punto sin tiempo")
	}
	if math.IsNaN(valor) || math.IsInf(valor, 0) {
		return fmt.Errorf("serie: valor no finito")
	}
	if d.Valores == nil {
		d.Valores = map[time.Time]float64{}
	}
	d.Valores[serieClaveTiempo(t)] = valor
	return nil
}

// SerieDispersaBorrar quita un instante (vuelve a ser hueco). Devuelve si
// existía.
func SerieDispersaBorrar(d *SerieDispersa, t time.Time) bool {
	if d == nil {
		return false
	}
	clave := serieClaveTiempo(t)
	_, existia := d.Valores[clave]
	delete(d.Valores, clave)
	return existia
}

// SerieDispersaObtener devuelve el valor y si existe. Sin clave = sin dato.
func SerieDispersaObtener(d SerieDispersa, t time.Time) (float64, bool) {
	v, ok := d.Valores[serieClaveTiempo(t)]
	return v, ok
}

// SerieDispersaDesdeSerie convierte guardando solo los puntos presentes.
func SerieDispersaDesdeSerie(s SerieCampo) SerieDispersa {
	d := SerieDispersa{Etiquetas: s.Etiquetas, Valores: map[time.Time]float64{}}
	for _, p := range s.Puntos {
		if p.Presente {
			d.Valores[serieClaveTiempo(p.Tiempo)] = p.Valor
		}
	}
	return d
}

// SerieDispersaASerie materializa la dispersa como serie ordenada; solo
// aparecen los instantes existentes, todos Presente=true.
func SerieDispersaASerie(d SerieDispersa) SerieCampo {
	tiempos := make([]time.Time, 0, len(d.Valores))
	for t := range d.Valores {
		tiempos = append(tiempos, t)
	}
	sort.Slice(tiempos, func(i, j int) bool { return tiempos[i].Before(tiempos[j]) })
	s := SerieCampo{Etiquetas: d.Etiquetas, Puntos: make([]SeriePunto, 0, len(tiempos))}
	for _, t := range tiempos {
		s.Puntos = append(s.Puntos, SeriePunto{Tiempo: t, Valor: d.Valores[t], Presente: true})
	}
	return s
}

// ---------------------------------------------------------------------------
// Nota*: notas Markdown zettelkasten e índice reconstruible
// ---------------------------------------------------------------------------

// Nota es una nota Markdown ya parseada. Etiquetas van sin '#', en
// minúscula, sin duplicados y ordenadas; Enlaces son destinos internos
// ([[destino]] o [texto](destino.md)) sin duplicados y ordenados.
type Nota struct {
	ID        string
	Titulo    string
	Cuerpo    string
	Etiquetas []string
	Enlaces   []string
	Fecha     time.Time
}

// NotaVisita son los datos para plantar la plantilla de visita a finca.
type NotaVisita struct {
	ID        string
	Lote      string
	Finca     string
	Productor string
	Fecha     time.Time
	Etiquetas []string
}

// NotaPlantillaVisita genera el Markdown de una visita: frontmatter simple
// (id/fecha/lote/etiquetas), título y secciones de campo con checklist.
// Lo que no se sepa queda como "por completar", nunca inventado. La salida
// se puede volver a parsear con NotaParsear sin perder id, fecha ni
// etiquetas.
func NotaPlantillaVisita(v NotaVisita) string {
	fecha := "por completar"
	if !v.Fecha.IsZero() {
		fecha = v.Fecha.Format("2006-01-02")
	}
	lote := strings.TrimSpace(v.Lote)
	if lote == "" {
		lote = "por completar"
	}
	finca := strings.TrimSpace(v.Finca)
	if finca == "" {
		finca = "por completar"
	}
	productor := strings.TrimSpace(v.Productor)
	if productor == "" {
		productor = "por completar"
	}
	etiquetas := notaNormalizarEtiquetas(append([]string{"visita"}, v.Etiquetas...))

	var b strings.Builder
	b.WriteString("---\n")
	if id := strings.TrimSpace(v.ID); id != "" {
		fmt.Fprintf(&b, "id: %s\n", id)
	}
	fmt.Fprintf(&b, "fecha: %s\n", fecha)
	fmt.Fprintf(&b, "lote: %s\n", lote)
	fmt.Fprintf(&b, "etiquetas: [%s]\n", strings.Join(etiquetas, ", "))
	b.WriteString("---\n\n")
	fmt.Fprintf(&b, "# Visita a %s — %s\n\n", finca, fecha)
	fmt.Fprintf(&b, "- **Productor:** %s\n", productor)
	fmt.Fprintf(&b, "- **Finca:** %s\n", finca)
	fmt.Fprintf(&b, "- **Lote:** %s\n\n", lote)
	b.WriteString("## Observaciones\n\n- \n\n")
	b.WriteString("## Hallazgos\n\n- \n\n")
	b.WriteString("## Acuerdos\n\n- [ ] \n\n")
	b.WriteString("## Seguimiento\n\n- [ ] \n\n")
	b.WriteString("## Enlaces\n\n")
	for _, e := range etiquetas {
		fmt.Fprintf(&b, "#%s ", e)
	}
	b.WriteString("\n")
	return b.String()
}

var (
	notaReEtiqueta = regexp.MustCompile(`(?:^|\s)#([A-Za-z0-9_][A-Za-z0-9_/-]*)`)
	notaReWiki     = regexp.MustCompile(`\[\[([^\]|#]+)(?:[|#][^\]]*)?\]\]`)
	notaReMdLink   = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
)

func notaNormalizarEtiquetas(in []string) []string {
	vistas := map[string]bool{}
	var out []string
	for _, e := range in {
		e = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(e), "#")))
		e = strings.Trim(e, `"'[]`)
		if e == "" || vistas[e] {
			continue
		}
		vistas[e] = true
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

func notaSinDuplicadosOrdenado(in []string) []string {
	vistos := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || vistos[s] {
			continue
		}
		vistos[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// NotaEtiquetas extrae las etiquetas #... del texto (sin contar encabezados
// "# Título", porque exigen el # pegado a la palabra y precedido de espacio
// o inicio de línea).
func NotaEtiquetas(texto string) []string {
	var out []string
	for _, m := range notaReEtiqueta.FindAllStringSubmatch(texto, -1) {
		out = append(out, m[1])
	}
	return notaNormalizarEtiquetas(out)
}

// NotaEnlaces extrae destinos internos: [[destino]], [[destino|alias]],
// [[destino#sección]] y [texto](destino.md). Los enlaces externos
// (http/https/mailto) y anclas puras no son enlaces zettelkasten y se
// descartan. La extensión .md se quita para que [[nota]] y
// [x](nota.md) apunten al mismo ID.
func NotaEnlaces(texto string) []string {
	var out []string
	for _, m := range notaReWiki.FindAllStringSubmatch(texto, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	for _, m := range notaReMdLink.FindAllStringSubmatch(texto, -1) {
		destino := strings.Trim(strings.TrimSpace(m[1]), "<>")
		low := strings.ToLower(destino)
		if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") ||
			strings.HasPrefix(low, "mailto:") || strings.HasPrefix(destino, "#") {
			continue
		}
		destino = strings.TrimSuffix(destino, ".md")
		out = append(out, destino)
	}
	return notaSinDuplicadosOrdenado(out)
}

// NotaParsear lee una nota Markdown con frontmatter simple opcional:
//
//	---
//	id: 2026-12-17-visita-lote3
//	fecha: 2026-12-17
//	etiquetas: [visita, cafe]
//	---
//	# Título
//	cuerpo con #etiquetas y [[enlaces]]
//
// También acepta etiquetas como lista con guiones bajo la clave. El título
// sale del frontmatter (titulo/title) o del primer "# ...". Si no hay id,
// se deriva del título (slug); NotaParsearRuta permite usar el nombre de
// archivo, que es lo habitual en un zettelkasten.
func NotaParsear(contenido string) Nota {
	return NotaParsearRuta("", contenido)
}

// NotaParsearRuta es NotaParsear usando la ruta (p. ej. "notas/visita-1.md")
// como ID de respaldo cuando el frontmatter no trae id.
func NotaParsearRuta(ruta, contenido string) Nota {
	nota := Nota{}
	cuerpo := contenido

	if strings.HasPrefix(contenido, "---\n") || strings.HasPrefix(contenido, "---\r\n") {
		restante := strings.TrimPrefix(strings.ReplaceAll(contenido, "\r\n", "\n"), "---\n")
		if fin := strings.Index(restante, "\n---\n"); fin >= 0 {
			front, despues := restante[:fin], restante[fin+len("\n---\n"):]
			cuerpo = despues
			claveLista := ""
			for _, linea := range strings.Split(front, "\n") {
				recortada := strings.TrimSpace(linea)
				if strings.HasPrefix(recortada, "- ") && claveLista != "" {
					if claveLista == "etiquetas" || claveLista == "tags" {
						nota.Etiquetas = append(nota.Etiquetas, strings.TrimSpace(recortada[2:]))
					}
					continue
				}
				clave, valor, ok := strings.Cut(linea, ":")
				if !ok {
					claveLista = ""
					continue
				}
				clave = strings.ToLower(strings.TrimSpace(clave))
				valor = strings.Trim(strings.TrimSpace(valor), `"'`)
				claveLista = clave
				switch clave {
				case "id":
					nota.ID = valor
				case "titulo", "title":
					nota.Titulo = valor
				case "fecha", "date":
					if f, err := time.Parse("2006-01-02", valor); err == nil {
						nota.Fecha = f
					} else if f, err := time.Parse(time.RFC3339, valor); err == nil {
						nota.Fecha = f
					}
				case "etiquetas", "tags":
					valor = strings.Trim(valor, "[]")
					if valor != "" {
						nota.Etiquetas = append(nota.Etiquetas, strings.Split(valor, ",")...)
					}
				}
			}
		}
	}

	nota.Cuerpo = strings.TrimSpace(cuerpo)
	if nota.Titulo == "" {
		for _, linea := range strings.Split(nota.Cuerpo, "\n") {
			if strings.HasPrefix(linea, "# ") {
				nota.Titulo = strings.TrimSpace(linea[2:])
				break
			}
		}
	}
	nota.Etiquetas = notaNormalizarEtiquetas(append(nota.Etiquetas, NotaEtiquetas(nota.Cuerpo)...))
	nota.Enlaces = NotaEnlaces(nota.Cuerpo)
	if nota.ID == "" && ruta != "" {
		base := ruta
		if i := strings.LastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		nota.ID = strings.TrimSuffix(base, ".md")
	}
	if nota.ID == "" {
		nota.ID = notaSlug(nota.Titulo)
	}
	return nota
}

func notaSlug(titulo string) string {
	var b strings.Builder
	ultimoGuion := true
	for _, r := range strings.ToLower(titulo) {
		r = notaPlegarRuna(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			ultimoGuion = false
		} else if !ultimoGuion {
			b.WriteByte('-')
			ultimoGuion = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// NotaRenderizar escribe la nota como Markdown con frontmatter. Parsear lo
// renderizado conserva id, título, fecha, etiquetas y enlaces.
func NotaRenderizar(n Nota) string {
	var b strings.Builder
	b.WriteString("---\n")
	if n.ID != "" {
		fmt.Fprintf(&b, "id: %s\n", n.ID)
	}
	if !n.Fecha.IsZero() {
		fmt.Fprintf(&b, "fecha: %s\n", n.Fecha.Format("2006-01-02"))
	}
	if len(n.Etiquetas) > 0 {
		fmt.Fprintf(&b, "etiquetas: [%s]\n", strings.Join(notaNormalizarEtiquetas(n.Etiquetas), ", "))
	}
	b.WriteString("---\n\n")
	if n.Titulo != "" {
		fmt.Fprintf(&b, "# %s\n\n", n.Titulo)
	}
	cuerpo := strings.TrimSpace(n.Cuerpo)
	// Si el cuerpo ya trae el H1, no duplicarlo.
	if n.Titulo != "" && strings.HasPrefix(cuerpo, "# "+n.Titulo) {
		cuerpo = strings.TrimSpace(strings.TrimPrefix(cuerpo, "# "+n.Titulo))
	}
	if cuerpo != "" {
		b.WriteString(cuerpo)
		b.WriteString("\n")
	}
	return b.String()
}

// notaPlegarRuna quita tildes para buscar "cafe" y encontrar "café".
func notaPlegarRuna(r rune) rune {
	switch r {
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
	return r
}

func notaTokenizar(texto string) []string {
	var tokens []string
	var actual strings.Builder
	flush := func() {
		if actual.Len() >= 2 {
			tokens = append(tokens, actual.String())
		}
		actual.Reset()
	}
	for _, r := range strings.ToLower(texto) {
		r = notaPlegarRuna(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			actual.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

// NotaIndice es un índice invertido en memoria. Es RECONSTRUIBLE: las notas
// Markdown son la verdad y el índice se puede botar y rehacer desde cero
// con NotaIndiceReconstruir sin perder nada. No se persiste.
type NotaIndice struct {
	notas     map[string]Nota
	terminos  map[string]map[string]int // término -> id -> puntaje
	etiquetas map[string]map[string]bool
	entrantes map[string]map[string]bool // destino -> ids que lo enlazan
}

// NotaIndiceNuevo crea un índice vacío.
func NotaIndiceNuevo() *NotaIndice {
	return &NotaIndice{
		notas:     map[string]Nota{},
		terminos:  map[string]map[string]int{},
		etiquetas: map[string]map[string]bool{},
		entrantes: map[string]map[string]bool{},
	}
}

// NotaIndiceReconstruir rehace el índice desde cero con estas notas. Si dos
// notas comparten ID gana la última. Reconstruir dos veces con las mismas
// notas da el mismo índice (idempotente).
func NotaIndiceReconstruir(notas []Nota) *NotaIndice {
	idx := NotaIndiceNuevo()
	for _, n := range notas {
		NotaIndiceAgregar(idx, n)
	}
	return idx
}

// NotaIndiceReconstruirDesdeTextos rehace el índice desde textos Markdown
// crudos, clave = ruta o id (p. ej. lo leído de una carpeta de notas).
func NotaIndiceReconstruirDesdeTextos(textos map[string]string) *NotaIndice {
	rutas := make([]string, 0, len(textos))
	for ruta := range textos {
		rutas = append(rutas, ruta)
	}
	sort.Strings(rutas) // orden estable: mismo resultado siempre
	idx := NotaIndiceNuevo()
	for _, ruta := range rutas {
		NotaIndiceAgregar(idx, NotaParsearRuta(ruta, textos[ruta]))
	}
	return idx
}

// NotaIndiceAgregar mete una nota; si el ID ya existía, reemplaza la
// versión anterior por completo (sus términos viejos dejan de buscarse).
// Devuelve false si la nota no tiene ID utilizable.
func NotaIndiceAgregar(idx *NotaIndice, n Nota) bool {
	if idx == nil {
		return false
	}
	if n.ID == "" {
		n.ID = notaSlug(n.Titulo)
	}
	if n.ID == "" {
		return false
	}
	NotaIndiceQuitar(idx, n.ID)
	n.Etiquetas = notaNormalizarEtiquetas(n.Etiquetas)
	n.Enlaces = notaSinDuplicadosOrdenado(n.Enlaces)
	idx.notas[n.ID] = n

	agregar := func(texto string, peso int) {
		for _, tok := range notaTokenizar(texto) {
			porID := idx.terminos[tok]
			if porID == nil {
				porID = map[string]int{}
				idx.terminos[tok] = porID
			}
			porID[n.ID] += peso
		}
	}
	agregar(n.Titulo, 3) // el título pesa más que el cuerpo
	agregar(n.Cuerpo, 1)
	for _, e := range n.Etiquetas {
		agregar(e, 2)
		porID := idx.etiquetas[e]
		if porID == nil {
			porID = map[string]bool{}
			idx.etiquetas[e] = porID
		}
		porID[n.ID] = true
	}
	for _, destino := range n.Enlaces {
		porID := idx.entrantes[destino]
		if porID == nil {
			porID = map[string]bool{}
			idx.entrantes[destino] = porID
		}
		porID[n.ID] = true
	}
	return true
}

// NotaIndiceQuitar saca una nota del índice. Devuelve si existía.
func NotaIndiceQuitar(idx *NotaIndice, id string) bool {
	if idx == nil {
		return false
	}
	n, existia := idx.notas[id]
	if !existia {
		return false
	}
	delete(idx.notas, id)
	for tok, porID := range idx.terminos {
		delete(porID, id)
		if len(porID) == 0 {
			delete(idx.terminos, tok)
		}
	}
	for _, e := range n.Etiquetas {
		delete(idx.etiquetas[e], id)
		if len(idx.etiquetas[e]) == 0 {
			delete(idx.etiquetas, e)
		}
	}
	for _, destino := range n.Enlaces {
		delete(idx.entrantes[destino], id)
		if len(idx.entrantes[destino]) == 0 {
			delete(idx.entrantes, destino)
		}
	}
	return true
}

// NotaIndiceTotal dice cuántas notas hay indexadas.
func NotaIndiceTotal(idx *NotaIndice) int {
	if idx == nil {
		return 0
	}
	return len(idx.notas)
}

// NotaResultado es un acierto de búsqueda, ordenado por puntaje.
type NotaResultado struct {
	ID        string
	Titulo    string
	Puntaje   int
	Etiquetas []string
}

// NotaIndiceBuscar busca con semántica AND: todos los términos deben estar.
// "#etiqueta" filtra por etiqueta exacta; los demás términos buscan en
// título (peso 3), etiquetas (peso 2) y cuerpo (peso 1), sin distinguir
// tildes ni mayúsculas ("cafe" encuentra "café"). Consulta vacía devuelve
// todas las notas. Orden: puntaje descendente, desempate por ID.
func NotaIndiceBuscar(idx *NotaIndice, consulta string) []NotaResultado {
	if idx == nil {
		return nil
	}
	var filtrosEtiqueta []string
	var terminos []string
	for _, campo := range strings.Fields(consulta) {
		if strings.HasPrefix(campo, "#") {
			filtrosEtiqueta = append(filtrosEtiqueta,
				notaNormalizarEtiquetas([]string{campo})...)
		} else {
			terminos = append(terminos, notaTokenizar(campo)...)
		}
	}

	var out []NotaResultado
	for id, n := range idx.notas {
		ok := true
		for _, e := range filtrosEtiqueta {
			if !idx.etiquetas[e][id] {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		puntaje := 0
		for _, tok := range terminos {
			p, presente := idx.terminos[tok][id]
			if !presente {
				ok = false
				break
			}
			puntaje += p
		}
		if !ok {
			continue
		}
		out = append(out, NotaResultado{ID: id, Titulo: n.Titulo, Puntaje: puntaje,
			Etiquetas: append([]string(nil), n.Etiquetas...)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Puntaje != out[j].Puntaje {
			return out[i].Puntaje > out[j].Puntaje
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// NotaIndicePorEtiqueta devuelve los IDs con esa etiqueta, ordenados.
func NotaIndicePorEtiqueta(idx *NotaIndice, etiqueta string) []string {
	if idx == nil {
		return nil
	}
	normalizadas := notaNormalizarEtiquetas([]string{etiqueta})
	if len(normalizadas) == 0 {
		return nil
	}
	var out []string
	for id := range idx.etiquetas[normalizadas[0]] {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// NotaIndiceEnlacesEntrantes devuelve qué notas enlazan a este ID
// (backlinks), ordenados. Sirve aunque el destino aún no exista como nota.
func NotaIndiceEnlacesEntrantes(idx *NotaIndice, id string) []string {
	if idx == nil {
		return nil
	}
	var out []string
	for origen := range idx.entrantes[id] {
		out = append(out, origen)
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------------------
// Excel*: pivot streaming desde [][]string y gráfico de barras SVG
// ---------------------------------------------------------------------------

// ExcelNumero parsea un número tal como viene de una planilla colombiana:
// "1.234.567,89", "1234,5", "1234.5", "$ 1.200", "(1.200)" negativo
// contable y "12%" (= 0,12). Con solo punto, el patrón de miles
// 1.234 / 12.345.678 se lee como miles (convención local); "0.5" o "12.34"
// se leen como decimal. Vacío o texto no numérico devuelve ok=false: una
// celda vacía es sin dato, no cero.
func ExcelNumero(texto string) (float64, bool) {
	s := strings.TrimSpace(texto)
	if s == "" {
		return 0, false
	}
	negativo := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		negativo = true
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	porcentaje := false
	if strings.HasSuffix(s, "%") {
		porcentaje = true
		s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	}
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, false
	}
	if strings.HasPrefix(s, "-") {
		negativo = !negativo
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) && r != '.' && r != ',' {
			return 0, false
		}
	}

	tienePunto := strings.Contains(s, ".")
	tieneComa := strings.Contains(s, ",")
	switch {
	case tienePunto && tieneComa:
		// El último separador es el decimal; el otro es de miles.
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(s, ".", "")
			s = strings.Replace(s, ",", ".", 1)
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case tieneComa:
		if strings.Count(s, ",") > 1 {
			return 0, false
		}
		s = strings.Replace(s, ",", ".", 1)
	case tienePunto:
		if excelEsMilesConPunto(s) {
			s = strings.ReplaceAll(s, ".", "")
		} else if strings.Count(s, ".") > 1 {
			return 0, false
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	if porcentaje {
		v /= 100
	}
	if negativo {
		v = -v
	}
	return v, true
}

// excelEsMilesConPunto reconoce 1.234, 12.345.678 (grupos de 3 tras el
// primer grupo de 1 a 3 dígitos). "1234.567" no califica: primer grupo
// demasiado largo, se lee decimal.
func excelEsMilesConPunto(s string) bool {
	partes := strings.Split(s, ".")
	if len(partes) < 2 || len(partes[0]) == 0 || len(partes[0]) > 3 {
		return false
	}
	for _, p := range partes[1:] {
		if len(p) != 3 {
			return false
		}
	}
	return true
}

// ExcelGrupo es una fila del pivot: agregados de un grupo. Conteo cuenta
// solo filas con valor numérico válido; Invalidas cuenta filas del grupo
// cuyo valor venía vacío o no numérico (excluidas de suma y promedio, no
// contadas como cero). Promedio es NaN si Conteo es 0.
type ExcelGrupo struct {
	Grupo     string
	Suma      float64
	Promedio  float64
	Conteo    int
	Invalidas int
}

type excelAcumulado struct {
	suma      float64
	conteo    int
	invalidas int
}

// ExcelPivot acumula una tabla dinámica en streaming: se le pasan filas de
// a una (o en tandas) y solo guarda un acumulado por grupo, nunca las
// filas. Sirve para planillas grandes sin cargarlas enteras en memoria.
type ExcelPivot struct {
	colsGrupo []int
	colValor  int
	grupos    map[string]*excelAcumulado
	filas     int
}

// ExcelPivotNuevo crea el acumulador. colsGrupo son los índices de columna
// que forman la clave de grupo (una o varias; se unen con " | ") y
// colValor el índice de la columna numérica a agregar.
func ExcelPivotNuevo(colsGrupo []int, colValor int) (*ExcelPivot, error) {
	if len(colsGrupo) == 0 {
		return nil, fmt.Errorf("excel: pivot sin columna de grupo")
	}
	for _, c := range colsGrupo {
		if c < 0 {
			return nil, fmt.Errorf("excel: columna de grupo negativa %d", c)
		}
		if c == colValor {
			return nil, fmt.Errorf("excel: la columna %d no puede ser grupo y valor a la vez", c)
		}
	}
	if colValor < 0 {
		return nil, fmt.Errorf("excel: columna de valor negativa %d", colValor)
	}
	return &ExcelPivot{
		colsGrupo: append([]int(nil), colsGrupo...),
		colValor:  colValor,
		grupos:    map[string]*excelAcumulado{},
	}, nil
}

func excelCelda(fila []string, col int) string {
	if col < 0 || col >= len(fila) {
		return ""
	}
	return strings.TrimSpace(fila[col])
}

// ExcelPivotAgregar procesa UNA fila. Grupo vacío se agrupa como
// "(sin grupo)" para que los totales reconcilien en vez de perder filas en
// silencio. Filas totalmente vacías se ignoran.
func ExcelPivotAgregar(p *ExcelPivot, fila []string) {
	if p == nil {
		return
	}
	vacia := true
	for _, celda := range fila {
		if strings.TrimSpace(celda) != "" {
			vacia = false
			break
		}
	}
	if vacia {
		return
	}
	partes := make([]string, len(p.colsGrupo))
	for i, col := range p.colsGrupo {
		partes[i] = excelCelda(fila, col)
		if partes[i] == "" {
			partes[i] = "(sin grupo)"
		}
	}
	clave := strings.Join(partes, " | ")
	ac := p.grupos[clave]
	if ac == nil {
		ac = &excelAcumulado{}
		p.grupos[clave] = ac
	}
	p.filas++
	if v, ok := ExcelNumero(excelCelda(fila, p.colValor)); ok {
		ac.suma += v
		ac.conteo++
	} else {
		ac.invalidas++
	}
}

// ExcelPivotAgregarFilas procesa una tanda; equivale a agregar de a una.
func ExcelPivotAgregarFilas(p *ExcelPivot, filas [][]string) {
	for _, fila := range filas {
		ExcelPivotAgregar(p, fila)
	}
}

// ExcelPivotFilas dice cuántas filas no vacías se han procesado.
func ExcelPivotFilas(p *ExcelPivot) int {
	if p == nil {
		return 0
	}
	return p.filas
}

// ExcelPivotResultado materializa los grupos ordenados por nombre, con
// suma, promedio y conteo. Se puede seguir agregando filas después.
func ExcelPivotResultado(p *ExcelPivot) []ExcelGrupo {
	if p == nil {
		return nil
	}
	out := make([]ExcelGrupo, 0, len(p.grupos))
	for nombre, ac := range p.grupos {
		g := ExcelGrupo{Grupo: nombre, Suma: ac.suma, Conteo: ac.conteo,
			Invalidas: ac.invalidas, Promedio: math.NaN()}
		if ac.conteo > 0 {
			g.Promedio = ac.suma / float64(ac.conteo)
		}
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Grupo < out[j].Grupo })
	return out
}

// ExcelPivotDesdeFilas es el atajo no-streaming: pivot completo desde filas
// ya cargadas. Con tieneEncabezado=true se salta la primera fila.
func ExcelPivotDesdeFilas(filas [][]string, colsGrupo []int, colValor int, tieneEncabezado bool) ([]ExcelGrupo, error) {
	p, err := ExcelPivotNuevo(colsGrupo, colValor)
	if err != nil {
		return nil, err
	}
	if tieneEncabezado && len(filas) > 0 {
		filas = filas[1:]
	}
	ExcelPivotAgregarFilas(p, filas)
	return ExcelPivotResultado(p), nil
}

// ExcelBarra es un dato del gráfico de barras.
type ExcelBarra struct {
	Etiqueta string
	Valor    float64
}

// ExcelBarrasDesdePivot convierte grupos del pivot en barras según la
// métrica: "suma", "promedio" o "conteo". Los grupos con promedio NaN (sin
// datos válidos) se omiten en esa métrica en vez de dibujarse como cero.
func ExcelBarrasDesdePivot(grupos []ExcelGrupo, metrica string) ([]ExcelBarra, error) {
	var out []ExcelBarra
	for _, g := range grupos {
		var v float64
		switch strings.ToLower(strings.TrimSpace(metrica)) {
		case "suma":
			v = g.Suma
		case "promedio":
			if math.IsNaN(g.Promedio) {
				continue
			}
			v = g.Promedio
		case "conteo":
			v = float64(g.Conteo)
		default:
			return nil, fmt.Errorf("excel: métrica desconocida %q (suma, promedio o conteo)", metrica)
		}
		out = append(out, ExcelBarra{Etiqueta: g.Grupo, Valor: v})
	}
	return out, nil
}

func excelFormatoNumero(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" || s == "" {
		s = "0"
	}
	return s
}

var excelPaleta = []string{
	"#2e7d32", "#1565c0", "#ef6c00", "#6a1b9a",
	"#00838f", "#c62828", "#558b2f", "#4527a0",
}

// ExcelGraficoBarrasSVG dibuja un gráfico de barras vertical sencillo como
// SVG autocontenido (sin fuentes ni scripts externos). Soporta valores
// negativos (la línea base se mueve), escapa el texto y con cero barras
// devuelve un SVG que dice "Sin datos". ancho/alto <= 0 usan 640×360.
func ExcelGraficoBarrasSVG(barras []ExcelBarra, ancho, alto int, titulo string) string {
	if ancho <= 0 {
		ancho = 640
	}
	if alto <= 0 {
		alto = 360
	}
	if ancho < 200 {
		ancho = 200
	}
	if alto < 160 {
		alto = 160
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img">`,
		ancho, alto, ancho, alto)
	b.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	arriba := 16.0
	if strings.TrimSpace(titulo) != "" {
		fmt.Fprintf(&b, `<text x="%d" y="24" text-anchor="middle" font-family="sans-serif" font-size="16" font-weight="bold" fill="#212121">%s</text>`,
			ancho/2, html.EscapeString(titulo))
		arriba = 40
	}
	if len(barras) == 0 {
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="sans-serif" font-size="14" fill="#616161">Sin datos</text></svg>`,
			ancho/2, alto/2)
		return b.String()
	}

	minimo, maximo := 0.0, 0.0
	for _, barra := range barras {
		if math.IsNaN(barra.Valor) || math.IsInf(barra.Valor, 0) {
			continue
		}
		minimo = math.Min(minimo, barra.Valor)
		maximo = math.Max(maximo, barra.Valor)
	}
	if maximo == minimo {
		maximo = minimo + 1
	}

	const izquierda, derecha, abajo = 52.0, 16.0, 44.0
	anchoUtil := float64(ancho) - izquierda - derecha
	altoUtil := float64(alto) - arriba - abajo
	yDe := func(v float64) float64 {
		return arriba + (maximo-v)/(maximo-minimo)*altoUtil
	}
	yBase := yDe(0)

	// Eje y etiquetas de mínimo/máximo.
	fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#9e9e9e"/>`,
		izquierda, arriba, izquierda, arriba+altoUtil)
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="end" font-family="sans-serif" font-size="11" fill="#616161">%s</text>`,
		izquierda-6, arriba+4, excelFormatoNumero(maximo))
	if minimo < 0 {
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="end" font-family="sans-serif" font-size="11" fill="#616161">%s</text>`,
			izquierda-6, arriba+altoUtil, excelFormatoNumero(minimo))
	}

	slot := anchoUtil / float64(len(barras))
	anchoBarra := slot * 0.62
	for i, barra := range barras {
		valor := barra.Valor
		if math.IsNaN(valor) || math.IsInf(valor, 0) {
			valor = 0
		}
		x := izquierda + slot*float64(i) + (slot-anchoBarra)/2
		yValor := yDe(valor)
		yTop := math.Min(yValor, yBase)
		altoBarra := math.Abs(yBase - yValor)
		if altoBarra < 1 && valor != 0 {
			altoBarra = 1
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			x, yTop, anchoBarra, altoBarra, excelPaleta[i%len(excelPaleta)])

		// Valor encima de la barra positiva, debajo de la negativa.
		yEtiquetaValor := yTop - 5
		if valor < 0 {
			yEtiquetaValor = yTop + altoBarra + 14
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#212121">%s</text>`,
			x+anchoBarra/2, yEtiquetaValor, excelFormatoNumero(valor))

		etiqueta := barra.Etiqueta
		if runas := []rune(etiqueta); len(runas) > 18 {
			etiqueta = string(runas[:17]) + "…"
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="sans-serif" font-size="11" fill="#424242">%s</text>`,
			x+anchoBarra/2, float64(alto)-abajo+18, html.EscapeString(etiqueta))
	}

	// Línea base en cero, encima de las barras.
	fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#616161"/>`,
		izquierda, yBase, float64(ancho)-derecha, yBase)
	b.WriteString(`</svg>`)
	return b.String()
}

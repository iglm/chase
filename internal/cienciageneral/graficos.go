package cienciageneral

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Gramática de gráficos por capas (idea de ggplot2, código propio):
// datos + estética (x, y, color, faceta) + capas (puntos, línea, barras,
// histograma, suavizado lineal, caja) + escalas automáticas + facetas,
// renderizado a SVG determinista sin dependencias.

// CapaGrafico es una capa geométrica.
type CapaGrafico string

const (
	CapaPuntos     CapaGrafico = "puntos"
	CapaLinea      CapaGrafico = "linea"
	CapaBarras     CapaGrafico = "barras"     // y por x categórica (media) o conteo si Y nil
	CapaHistograma CapaGrafico = "histograma" // distribución de x
	CapaSuavizado  CapaGrafico = "suavizado"  // ajuste lineal y~x por color
	CapaCaja       CapaGrafico = "caja"       // caja y bigotes de y por x categórica
)

// Grafico describe un gráfico por capas.
type Grafico struct {
	Titulo    string
	EtiquetaX string
	EtiquetaY string
	X         []float64
	Y         []float64 // puede ser nil para histograma/conteo
	// Color categórico por fila (opcional).
	Color []string
	// Faceta categórica por fila (opcional): un panel por nivel.
	Faceta []string
	Capas  []CapaGrafico
	Ancho  int // defecto 720
	Alto   int // defecto 460
	// Bins del histograma (defecto 20).
	Bins int
}

// RenderSVG dibuja el gráfico. Las x de barras/caja se tratan como
// categorías por valor único ordenado.
func (g *Grafico) RenderSVG() (string, error) {
	n := len(g.X)
	if n == 0 {
		return "", errf("gráfico sin datos")
	}
	if len(g.Capas) == 0 {
		return "", errf("gráfico sin capas")
	}
	necesitaY := false
	for _, c := range g.Capas {
		if c == CapaPuntos || c == CapaLinea || c == CapaSuavizado || c == CapaCaja {
			necesitaY = true
		}
	}
	if necesitaY && len(g.Y) != n {
		return "", errf("Y debe coincidir con X para estas capas")
	}
	if len(g.Color) != 0 && len(g.Color) != n {
		return "", errf("Color no coincide con X")
	}
	if len(g.Faceta) != 0 && len(g.Faceta) != n {
		return "", errf("Faceta no coincide con X")
	}
	ancho, alto := g.Ancho, g.Alto
	if ancho <= 0 {
		ancho = 720
	}
	if alto <= 0 {
		alto = 460
	}
	// Niveles de faceta y color en orden de aparición ordenado.
	nivelesFaceta := []string{""}
	if len(g.Faceta) > 0 {
		nivelesFaceta = nivelesOrdenados(g.Faceta)
	}
	nivelesColor := []string{""}
	if len(g.Color) > 0 {
		nivelesColor = nivelesOrdenados(g.Color)
	}
	paleta := paletaCategorica()
	colorDe := func(nivel string) string {
		for i, nv := range nivelesColor {
			if nv == nivel {
				return paleta[i%len(paleta)]
			}
		}
		return paleta[0]
	}
	// Disposición de paneles.
	cols := int(math.Ceil(math.Sqrt(float64(len(nivelesFaceta)))))
	filas := (len(nivelesFaceta) + cols - 1) / cols
	tituloAlto := 0.0
	if g.Titulo != "" {
		tituloAlto = 28
	}
	leyendaAlto := 0.0
	if len(g.Color) > 0 {
		leyendaAlto = 22
	}
	anchoPanel := float64(ancho) / float64(cols)
	altoPanel := (float64(alto) - tituloAlto - leyendaAlto) / float64(filas)

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, ancho, alto, ancho, alto)
	sb.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	if g.Titulo != "" {
		fmt.Fprintf(&sb, `<text x="%d" y="20" font-family="sans-serif" font-size="16" font-weight="bold" text-anchor="middle">%s</text>`,
			ancho/2, escaparXML(g.Titulo))
	}
	for fi, faceta := range nivelesFaceta {
		px := float64(fi%cols) * anchoPanel
		py := tituloAlto + float64(fi/cols)*altoPanel
		var idx []int
		for i := 0; i < n; i++ {
			if len(g.Faceta) == 0 || g.Faceta[i] == faceta {
				idx = append(idx, i)
			}
		}
		g.dibujarPanel(&sb, idx, px, py, anchoPanel, altoPanel, faceta, colorDe)
	}
	if len(g.Color) > 0 {
		x := 10.0
		y := float64(alto) - 8
		for _, nivel := range nivelesColor {
			fmt.Fprintf(&sb, `<rect x="%.0f" y="%.0f" width="12" height="12" fill="%s"/>`, x, y-11, colorDe(nivel))
			fmt.Fprintf(&sb, `<text x="%.0f" y="%.0f" font-family="sans-serif" font-size="12">%s</text>`, x+16, y, escaparXML(nivel))
			x += 28 + 7*float64(len([]rune(nivel)))
		}
	}
	sb.WriteString("</svg>")
	return sb.String(), nil
}

func nivelesOrdenados(v []string) []string {
	vistos := map[string]bool{}
	var niveles []string
	for _, s := range v {
		if !vistos[s] {
			vistos[s] = true
			niveles = append(niveles, s)
		}
	}
	sort.Strings(niveles)
	return niveles
}

func (g *Grafico) dibujarPanel(sb *strings.Builder, idx []int, px, py, anchoPanel, altoPanel float64, faceta string, colorDe func(string) string) {
	margenIzq, margenDer, margenSup, margenInf := 52.0, 12.0, 22.0, 36.0
	x0, x1 := px+margenIzq, px+anchoPanel-margenDer
	y0, y1 := py+margenSup, py+altoPanel-margenInf // y0 arriba, y1 abajo
	if faceta != "" {
		fmt.Fprintf(sb, `<text x="%.0f" y="%.0f" font-family="sans-serif" font-size="13" font-weight="bold" text-anchor="middle">%s</text>`,
			(px + anchoPanel/2), py+14, escaparXML(faceta))
	}
	// Rangos.
	categorica := false
	for _, c := range g.Capas {
		if c == CapaBarras || c == CapaCaja {
			categorica = true
		}
	}
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	var categorias []float64
	if categorica {
		vistos := map[float64]bool{}
		for _, i := range idx {
			if !vistos[g.X[i]] {
				vistos[g.X[i]] = true
				categorias = append(categorias, g.X[i])
			}
		}
		sort.Float64s(categorias)
		minX, maxX = -0.5, float64(len(categorias))-0.5
	} else {
		for _, i := range idx {
			minX = math.Min(minX, g.X[i])
			maxX = math.Max(maxX, g.X[i])
		}
		if minX == maxX {
			minX, maxX = minX-1, maxX+1
		}
		pad := 0.05 * (maxX - minX)
		minX, maxX = minX-pad, maxX+pad
	}
	// Y según capas (histograma/barras cuentan).
	bins := g.Bins
	if bins <= 0 {
		bins = 20
	}
	var conteosHist []int
	var bordesHist []float64
	for _, c := range g.Capas {
		switch c {
		case CapaHistograma:
			conteosHist, bordesHist = histograma(valoresEn(g.X, idx), bins)
			for _, ct := range conteosHist {
				maxY = math.Max(maxY, float64(ct))
			}
			minY = math.Min(minY, 0)
		case CapaBarras:
			if len(g.Y) == len(g.X) {
				for _, cat := range categorias {
					suma, cuenta := 0.0, 0
					for _, i := range idx {
						if g.X[i] == cat {
							suma += g.Y[i]
							cuenta++
						}
					}
					if cuenta > 0 {
						maxY = math.Max(maxY, suma/float64(cuenta))
						minY = math.Min(minY, suma/float64(cuenta))
					}
				}
			} else {
				for _, cat := range categorias {
					cuenta := 0
					for _, i := range idx {
						if g.X[i] == cat {
							cuenta++
						}
					}
					maxY = math.Max(maxY, float64(cuenta))
				}
			}
			minY = math.Min(minY, 0)
		default:
			for _, i := range idx {
				if i < len(g.Y) {
					minY = math.Min(minY, g.Y[i])
					maxY = math.Max(maxY, g.Y[i])
				}
			}
		}
	}
	if math.IsInf(minY, 1) {
		minY, maxY = 0, 1
	}
	if minY == maxY {
		minY, maxY = minY-1, maxY+1
	}
	padY := 0.06 * (maxY - minY)
	minY, maxY = minY-padY, maxY+padY
	escX := func(v float64) float64 { return x0 + (v-minX)/(maxX-minX)*(x1-x0) }
	escY := func(v float64) float64 { return y1 - (v-minY)/(maxY-minY)*(y1-y0) }

	// Ejes y rejilla con 5 marcas.
	for t := 0; t <= 4; t++ {
		vx := minX + (maxX-minX)*float64(t)/4
		vy := minY + (maxY-minY)*float64(t)/4
		fmt.Fprintf(sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e0e0e0"/>`, x0, escY(vy), x1, escY(vy))
		if !categorica {
			fmt.Fprintf(sb, `<text x="%.1f" y="%.1f" font-family="sans-serif" font-size="10" text-anchor="middle">%s</text>`,
				escX(vx), y1+14, formatoNumero(vx))
		}
		fmt.Fprintf(sb, `<text x="%.1f" y="%.1f" font-family="sans-serif" font-size="10" text-anchor="end">%s</text>`,
			x0-4, escY(vy)+3, formatoNumero(vy))
	}
	if categorica {
		for ci, cat := range categorias {
			fmt.Fprintf(sb, `<text x="%.1f" y="%.1f" font-family="sans-serif" font-size="10" text-anchor="middle">%s</text>`,
				escX(float64(ci)), y1+14, formatoNumero(cat))
		}
	}
	fmt.Fprintf(sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#666"/>`, x0, y1, x1, y1)
	fmt.Fprintf(sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#666"/>`, x0, y0, x0, y1)
	if g.EtiquetaX != "" {
		fmt.Fprintf(sb, `<text x="%.0f" y="%.0f" font-family="sans-serif" font-size="12" text-anchor="middle">%s</text>`,
			(x0+x1)/2, py+altoPanel-4, escaparXML(g.EtiquetaX))
	}
	if g.EtiquetaY != "" {
		fmt.Fprintf(sb, `<text x="%.0f" y="%.0f" font-family="sans-serif" font-size="12" text-anchor="middle" transform="rotate(-90 %.0f %.0f)">%s</text>`,
			px+14, (y0+y1)/2, px+14, (y0+y1)/2, escaparXML(g.EtiquetaY))
	}

	colorFila := func(i int) string {
		if len(g.Color) > 0 {
			return colorDe(g.Color[i])
		}
		return colorDe("")
	}
	for _, capa := range g.Capas {
		switch capa {
		case CapaHistograma:
			for b, ct := range conteosHist {
				bx0, bx1 := escX(bordesHist[b]), escX(bordesHist[b+1])
				by := escY(float64(ct))
				fmt.Fprintf(sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="0.75" stroke="white"/>`,
					bx0, by, math.Max(bx1-bx0-1, 1), escY(0)-by, colorDe(""))
			}
		case CapaBarras:
			anchoBarra := (x1 - x0) / float64(len(categorias)) * 0.65
			for ci, cat := range categorias {
				var valor float64
				if len(g.Y) == len(g.X) {
					suma, cuenta := 0.0, 0
					for _, i := range idx {
						if g.X[i] == cat {
							suma += g.Y[i]
							cuenta++
						}
					}
					if cuenta > 0 {
						valor = suma / float64(cuenta)
					}
				} else {
					cuenta := 0
					for _, i := range idx {
						if g.X[i] == cat {
							cuenta++
						}
					}
					valor = float64(cuenta)
				}
				cx := escX(float64(ci))
				fmt.Fprintf(sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
					cx-anchoBarra/2, escY(math.Max(valor, 0)), anchoBarra,
					math.Abs(escY(valor)-escY(0)), paletaCategorica()[ci%len(paletaCategorica())])
			}
		case CapaCaja:
			anchoCaja := (x1 - x0) / float64(len(categorias)) * 0.5
			for ci, cat := range categorias {
				var vals []float64
				for _, i := range idx {
					if g.X[i] == cat {
						vals = append(vals, g.Y[i])
					}
				}
				if len(vals) == 0 {
					continue
				}
				sort.Float64s(vals)
				q1, med, q3 := cuantilOrdenado(vals, 0.25), cuantilOrdenado(vals, 0.5), cuantilOrdenado(vals, 0.75)
				iqr := q3 - q1
				lo, hi := vals[0], vals[len(vals)-1]
				for _, v := range vals {
					if v >= q1-1.5*iqr {
						lo = v
						break
					}
				}
				for k := len(vals) - 1; k >= 0; k-- {
					if vals[k] <= q3+1.5*iqr {
						hi = vals[k]
						break
					}
				}
				cx := escX(float64(ci))
				color := paletaCategorica()[ci%len(paletaCategorica())]
				fmt.Fprintf(sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s"/>`, cx, escY(lo), cx, escY(hi), color)
				fmt.Fprintf(sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="0.35" stroke="%s"/>`,
					cx-anchoCaja/2, escY(q3), anchoCaja, escY(q1)-escY(q3), color, color)
				fmt.Fprintf(sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2"/>`,
					cx-anchoCaja/2, escY(med), cx+anchoCaja/2, escY(med), color)
			}
		case CapaLinea:
			// Una línea por nivel de color, ordenada por x.
			niveles := []string{""}
			if len(g.Color) > 0 {
				niveles = nivelesOrdenados(valoresTextoEn(g.Color, idx))
			}
			for _, nivel := range niveles {
				var puntos []int
				for _, i := range idx {
					if len(g.Color) == 0 || g.Color[i] == nivel {
						puntos = append(puntos, i)
					}
				}
				sort.Slice(puntos, func(a, b int) bool { return g.X[puntos[a]] < g.X[puntos[b]] })
				var pts strings.Builder
				for _, i := range puntos {
					fmt.Fprintf(&pts, "%.1f,%.1f ", escX(g.X[i]), escY(g.Y[i]))
				}
				fmt.Fprintf(sb, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2"/>`, pts.String(), colorDe(nivel))
			}
		case CapaSuavizado:
			niveles := []string{""}
			if len(g.Color) > 0 {
				niveles = nivelesOrdenados(valoresTextoEn(g.Color, idx))
			}
			for _, nivel := range niveles {
				var xs, ys []float64
				for _, i := range idx {
					if len(g.Color) == 0 || g.Color[i] == nivel {
						xs = append(xs, g.X[i])
						ys = append(ys, g.Y[i])
					}
				}
				if len(xs) < 2 {
					continue
				}
				intercepto, pendiente, _ := regresionSimple(xs, ys)
				xa, xb := minX, maxX
				fmt.Fprintf(sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="2" stroke-dasharray="6 3"/>`,
					escX(xa), escY(intercepto+pendiente*xa), escX(xb), escY(intercepto+pendiente*xb), colorDe(nivel))
			}
		case CapaPuntos:
			for _, i := range idx {
				fmt.Fprintf(sb, `<circle cx="%.1f" cy="%.1f" r="3.2" fill="%s" fill-opacity="0.8"/>`,
					escX(g.X[i]), escY(g.Y[i]), colorFila(i))
			}
		}
	}
}

func valoresEn(v []float64, idx []int) []float64 {
	out := make([]float64, len(idx))
	for k, i := range idx {
		out[k] = v[i]
	}
	return out
}

func valoresTextoEn(v []string, idx []int) []string {
	out := make([]string, len(idx))
	for k, i := range idx {
		out[k] = v[i]
	}
	return out
}

func histograma(valores []float64, bins int) (conteos []int, bordes []float64) {
	minV, maxV := math.Inf(1), math.Inf(-1)
	for _, v := range valores {
		minV = math.Min(minV, v)
		maxV = math.Max(maxV, v)
	}
	if minV == maxV {
		minV, maxV = minV-0.5, maxV+0.5
	}
	ancho := (maxV - minV) / float64(bins)
	bordes = make([]float64, bins+1)
	for b := range bordes {
		bordes[b] = minV + float64(b)*ancho
	}
	conteos = make([]int, bins)
	for _, v := range valores {
		b := int((v - minV) / ancho)
		if b >= bins {
			b = bins - 1
		}
		if b < 0 {
			b = 0
		}
		conteos[b]++
	}
	return conteos, bordes
}

func formatoNumero(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e6 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.3g", v)
}

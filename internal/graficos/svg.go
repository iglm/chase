package graficos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// lienzo: geometría común (márgenes, área de trazado, leyenda).
type lienzo struct {
	w, h          int
	izq, der      float64
	arriba, abajo float64 // bordes del área de trazado
	leyenda       []string
	filasLeyenda  int
}

func nuevoLienzo(op Opciones, nombres []string) (lienzo, error) {
	w, h, err := op.dims()
	if err != nil {
		return lienzo{}, err
	}
	l := lienzo{w: w, h: h, izq: 72, der: float64(w) - 24, abajo: float64(h) - 56}
	arriba := 44.0 // título
	if len(nombres) > 1 || (op.Leyenda && len(nombres) == 1) {
		l.leyenda = nombres
		// filas de leyenda según ancho estimado del texto (7 px/carácter)
		x := l.izq
		l.filasLeyenda = 1
		for _, n := range nombres {
			anchoItem := 26 + float64(len([]rune(n)))*7 + 18
			if x+anchoItem > l.der && x > l.izq {
				l.filasLeyenda++
				x = l.izq
			}
			x += anchoItem
		}
		arriba += float64(l.filasLeyenda) * 20
	}
	l.arriba = arriba + 8
	if l.der-l.izq < 50 || l.abajo-l.arriba < 50 {
		return lienzo{}, errors.New("graficos: área de trazado demasiado pequeña")
	}
	return l, nil
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// cabeceraSVG abre el documento con fondo, título accesible y leyenda.
func (l lienzo) cabeceraSVG(b *strings.Builder, op Opciones, descripcion string) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="sans-serif">`+"\n", l.w, l.h, l.w, l.h)
	fmt.Fprintf(b, "<title>%s</title>\n<desc>%s</desc>\n", esc(op.Titulo), esc(descripcion))
	fmt.Fprintf(b, `<rect class="fondo" x="0" y="0" width="%d" height="%d" fill="%s"/>`+"\n", l.w, l.h, colorFondo)
	if op.Titulo != "" {
		fmt.Fprintf(b, `<text class="titulo" x="%s" y="28" text-anchor="middle" font-size="17" font-weight="bold" fill="%s">%s</text>`+"\n",
			fmtCoord(float64(l.w)/2), colorTexto, esc(op.Titulo))
	}
	// leyenda en filas, orden fijo de series
	x, fila := l.izq, 0
	for i, n := range l.leyenda {
		anchoItem := 26 + float64(len([]rune(n)))*7 + 18
		if x+anchoItem > l.der && x > l.izq {
			fila++
			x = l.izq
		}
		y := 44 + float64(fila)*20
		fmt.Fprintf(b, `<rect class="leyenda-marca" x="%s" y="%s" width="14" height="10" fill="%s"/>`+"\n",
			fmtCoord(x), fmtCoord(y), colorSerie(i))
		fmt.Fprintf(b, `<text class="leyenda-texto" x="%s" y="%s" font-size="12" fill="%s">%s</text>`+"\n",
			fmtCoord(x+19), fmtCoord(y+10), colorTexto, esc(n))
		x += anchoItem
	}
}

// ejesSVG dibuja rejilla horizontal, marcas Y, ejes y etiquetas de ejes.
func (l lienzo) ejesSVG(b *strings.Builder, op Opciones, ticksY []float64, escY EscalaLineal) {
	for _, t := range ticksY {
		y := escY.Mapear(t)
		fmt.Fprintf(b, `<line class="rejilla" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(l.izq), fmtCoord(y), fmtCoord(l.der), fmtCoord(y), colorRejilla)
		fmt.Fprintf(b, `<text class="marca-y" x="%s" y="%s" text-anchor="end" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(l.izq-6), fmtCoord(y+4), colorTexto, esc(fmtNum(t)))
	}
	fmt.Fprintf(b, `<line class="eje-y" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
		fmtCoord(l.izq), fmtCoord(l.arriba), fmtCoord(l.izq), fmtCoord(l.abajo), colorEje)
	fmt.Fprintf(b, `<line class="eje-x" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
		fmtCoord(l.izq), fmtCoord(l.abajo), fmtCoord(l.der), fmtCoord(l.abajo), colorEje)
	if op.EjeY != "" {
		fmt.Fprintf(b, `<text class="etiqueta-y" x="18" y="%s" text-anchor="middle" font-size="13" fill="%s" transform="rotate(-90 18 %s)">%s</text>`+"\n",
			fmtCoord((l.arriba+l.abajo)/2), colorTexto, fmtCoord((l.arriba+l.abajo)/2), esc(op.EjeY))
	}
	if op.EjeX != "" {
		fmt.Fprintf(b, `<text class="etiqueta-x" x="%s" y="%s" text-anchor="middle" font-size="13" fill="%s">%s</text>`+"\n",
			fmtCoord((l.izq+l.der)/2), fmtCoord(float64(l.h)-10), colorTexto, esc(op.EjeX))
	}
}

func (l lienzo) marcasXSVG(b *strings.Builder, ticks []float64, escX EscalaLineal) {
	for _, t := range ticks {
		x := escX.Mapear(t)
		fmt.Fprintf(b, `<line class="marca-x-linea" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(x), fmtCoord(l.abajo), fmtCoord(x), fmtCoord(l.abajo+5), colorEje)
		fmt.Fprintf(b, `<text class="marca-x" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(x), fmtCoord(l.abajo+18), colorTexto, esc(fmtNum(t)))
	}
}

func nombresSeries(series []Serie) []string {
	n := make([]string, len(series))
	for i, s := range series {
		n[i] = s.Nombre
	}
	return n
}
func nombresSeriesXY(series []SerieXY) []string {
	n := make([]string, len(series))
	for i, s := range series {
		n[i] = s.Nombre
	}
	return n
}

// escalaYDesdeTicks: dominio Y = extremos de las marcas bonitas.
func escalaY(l lienzo, min, max float64, cero bool) ([]float64, EscalaLineal) {
	d0, d1 := dominio(min, max, cero)
	ticks := TicksBonitos(d0, d1, 5)
	return ticks, EscalaLineal{D0: ticks[0], D1: ticks[len(ticks)-1], R0: l.abajo, R1: l.arriba}
}

// BarrasSVG dibuja barras agrupadas por categoría.
func BarrasSVG(etiquetas []string, series []Serie, op Opciones) ([]byte, error) {
	if len(etiquetas) == 0 || len(series) == 0 {
		return nil, errors.New("graficos: barras necesitan categorías y series")
	}
	if err := validarBarras(etiquetas, series); err != nil {
		return nil, err
	}
	min, max := math.Inf(1), math.Inf(-1)
	for _, s := range series {
		if len(s.Valores) != len(etiquetas) {
			return nil, fmt.Errorf("graficos: serie %q tiene %d valores para %d categorías", s.Nombre, len(s.Valores), len(etiquetas))
		}
		if err := validarValores("serie "+s.Nombre, s.Valores); err != nil {
			return nil, err
		}
		for _, v := range s.Valores {
			min, max = math.Min(min, v), math.Max(max, v)
		}
	}
	l, err := nuevoLienzo(op, nombresSeries(series))
	if err != nil {
		return nil, err
	}
	ticksY, escY := escalaY(l, min, max, true)
	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Gráfico de barras: %d categorías, %d series", len(etiquetas), len(series)))
	l.ejesSVG(&b, op, ticksY, escY)
	anchoGrupo := (l.der - l.izq) / float64(len(etiquetas))
	anchoBarra := anchoGrupo * 0.8 / float64(len(series))
	y0 := escY.Mapear(0)
	for i, et := range etiquetas {
		xGrupo := l.izq + float64(i)*anchoGrupo + anchoGrupo*0.1
		for j, s := range series {
			y := escY.Mapear(s.Valores[i])
			alto := math.Abs(y0 - y)
			tope := math.Min(y, y0)
			fmt.Fprintf(&b, `<rect class="barra" x="%s" y="%s" width="%s" height="%s" fill="%s"><title>%s %s: %s</title></rect>`+"\n",
				fmtCoord(xGrupo+float64(j)*anchoBarra), fmtCoord(tope), fmtCoord(anchoBarra*0.92), fmtCoord(alto),
				colorSerie(j), esc(et), esc(s.Nombre), esc(fmtNum(s.Valores[i])))
		}
		fmt.Fprintf(&b, `<text class="categoria" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(l.izq+(float64(i)+0.5)*anchoGrupo), fmtCoord(l.abajo+18), colorTexto, esc(et))
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

func limitesXY(series []SerieXY) (minX, maxX, minY, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	for _, s := range series {
		for _, p := range s.Puntos {
			minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
			minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
		}
	}
	return
}

// LineasSVG dibuja una polilínea con marcadores por serie.
func LineasSVG(series []SerieXY, op Opciones) ([]byte, error) {
	if err := validarSeriesXY(series); err != nil {
		return nil, err
	}
	l, err := nuevoLienzo(op, nombresSeriesXY(series))
	if err != nil {
		return nil, err
	}
	minX, maxX, minY, maxY := limitesXY(series)
	ticksY, escY := escalaY(l, minY, maxY, false)
	dx0, dx1 := dominio(minX, maxX, false)
	ticksX := TicksBonitos(dx0, dx1, 6)
	escX := EscalaLineal{D0: ticksX[0], D1: ticksX[len(ticksX)-1], R0: l.izq, R1: l.der}
	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Gráfico de líneas: %d series", len(series)))
	l.ejesSVG(&b, op, ticksY, escY)
	l.marcasXSVG(&b, ticksX, escX)
	for j, s := range series {
		var pts strings.Builder
		for _, p := range s.Puntos {
			fmt.Fprintf(&pts, "%s,%s ", fmtCoord(escX.Mapear(p.X)), fmtCoord(escY.Mapear(p.Y)))
		}
		fmt.Fprintf(&b, `<polyline class="linea-serie" points="%s" fill="none" stroke="%s" stroke-width="2.5"/>`+"\n",
			strings.TrimSpace(pts.String()), colorSerie(j))
		for _, p := range s.Puntos {
			fmt.Fprintf(&b, `<circle class="punto" cx="%s" cy="%s" r="3.5" fill="%s"><title>%s (%s, %s)</title></circle>`+"\n",
				fmtCoord(escX.Mapear(p.X)), fmtCoord(escY.Mapear(p.Y)), colorSerie(j),
				esc(s.Nombre), esc(fmtNum(p.X)), esc(fmtNum(p.Y)))
		}
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

// DispersionSVG dibuja puntos por serie y, si regresion es true, la
// recta de mínimos cuadrados de cada serie recortada al dominio X.
func DispersionSVG(series []SerieXY, regresion bool, op Opciones) ([]byte, error) {
	if err := validarSeriesXY(series); err != nil {
		return nil, err
	}
	l, err := nuevoLienzo(op, nombresSeriesXY(series))
	if err != nil {
		return nil, err
	}
	minX, maxX, minY, maxY := limitesXY(series)
	ticksY, escY := escalaY(l, minY, maxY, false)
	dx0, dx1 := dominio(minX, maxX, false)
	ticksX := TicksBonitos(dx0, dx1, 6)
	escX := EscalaLineal{D0: ticksX[0], D1: ticksX[len(ticksX)-1], R0: l.izq, R1: l.der}
	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Gráfico de dispersión: %d series", len(series)))
	l.ejesSVG(&b, op, ticksY, escY)
	l.marcasXSVG(&b, ticksX, escX)
	for j, s := range series {
		if regresion && len(s.Puntos) >= 2 {
			if pend, inter, _, err := RegresionLineal(s.Puntos); err == nil {
				xa, xb := ticksX[0], ticksX[len(ticksX)-1]
				fmt.Fprintf(&b, `<line class="regresion" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="2" stroke-dasharray="6 3"/>`+"\n",
					fmtCoord(escX.Mapear(xa)), fmtCoord(escY.Mapear(pend*xa+inter)),
					fmtCoord(escX.Mapear(xb)), fmtCoord(escY.Mapear(pend*xb+inter)), colorSerie(j))
			}
		}
		for _, p := range s.Puntos {
			fmt.Fprintf(&b, `<circle class="punto" cx="%s" cy="%s" r="4" fill="%s" fill-opacity="0.85"><title>%s (%s, %s)</title></circle>`+"\n",
				fmtCoord(escX.Mapear(p.X)), fmtCoord(escY.Mapear(p.Y)), colorSerie(j),
				esc(s.Nombre), esc(fmtNum(p.X)), esc(fmtNum(p.Y)))
		}
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

// HistogramaSVG dibuja el histograma de valores (nBins<=0: Sturges).
func HistogramaSVG(valores []float64, nBins int, op Opciones) ([]byte, error) {
	bordes, conteos, err := BinsHistograma(valores, nBins)
	if err != nil {
		return nil, err
	}
	l, err := nuevoLienzo(op, nil)
	if err != nil {
		return nil, err
	}
	maxC := 0
	for _, c := range conteos {
		maxC = int(math.Max(float64(maxC), float64(c)))
	}
	ticksY, escY := escalaY(l, 0, float64(maxC), true)
	escX := EscalaLineal{D0: bordes[0], D1: bordes[len(bordes)-1], R0: l.izq, R1: l.der}
	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Histograma: %d valores, %d bins", len(valores), len(conteos)))
	l.ejesSVG(&b, op, ticksY, escY)
	l.marcasXSVG(&b, TicksBonitos(bordes[0], bordes[len(bordes)-1], 6), escX)
	y0 := escY.Mapear(0)
	for i, c := range conteos {
		x1, x2 := escX.Mapear(bordes[i]), escX.Mapear(bordes[i+1])
		y := escY.Mapear(float64(c))
		fmt.Fprintf(&b, `<rect class="bin" x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s" stroke-width="1"><title>[%s, %s): %d</title></rect>`+"\n",
			fmtCoord(x1), fmtCoord(y), fmtCoord(math.Max(1, x2-x1-1)), fmtCoord(y0-y),
			colorSerie(0), colorFondo, esc(fmtNum(bordes[i])), esc(fmtNum(bordes[i+1])), c)
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

// CajaSVG dibuja un diagrama de caja de Tukey por grupo.
func CajaSVG(grupos []Grupo, op Opciones) ([]byte, error) {
	if len(grupos) == 0 {
		return nil, errors.New("graficos: caja necesita al menos un grupo")
	}
	if len(grupos) > MaxGrupos {
		return nil, fmt.Errorf("graficos: %d grupos (máximo %d)", len(grupos), MaxGrupos)
	}
	resumenes := make([]Resumen, len(grupos))
	min, max := math.Inf(1), math.Inf(-1)
	for i, g := range grupos {
		r, err := ResumenCaja(g.Valores)
		if err != nil {
			return nil, fmt.Errorf("graficos: grupo %q: %w", g.Nombre, err)
		}
		resumenes[i] = r
		for _, v := range g.Valores {
			min, max = math.Min(min, v), math.Max(max, v)
		}
	}
	l, err := nuevoLienzo(op, nil)
	if err != nil {
		return nil, err
	}
	ticksY, escY := escalaY(l, min, max, false)
	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Diagrama de caja: %d grupos", len(grupos)))
	l.ejesSVG(&b, op, ticksY, escY)
	anchoGrupo := (l.der - l.izq) / float64(len(grupos))
	anchoCaja := math.Min(90, anchoGrupo*0.5)
	for i, g := range grupos {
		r := resumenes[i]
		cx := l.izq + (float64(i)+0.5)*anchoGrupo
		x1 := cx - anchoCaja/2
		fmt.Fprintf(&b, `<line class="bigote" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
			fmtCoord(cx), fmtCoord(escY.Mapear(r.BigoteSup)), fmtCoord(cx), fmtCoord(escY.Mapear(r.BigoteInf)), colorEje)
		for _, yv := range []float64{r.BigoteSup, r.BigoteInf} {
			fmt.Fprintf(&b, `<line class="bigote-tope" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
				fmtCoord(cx-anchoCaja/4), fmtCoord(escY.Mapear(yv)), fmtCoord(cx+anchoCaja/4), fmtCoord(escY.Mapear(yv)), colorEje)
		}
		fmt.Fprintf(&b, `<rect class="caja" x="%s" y="%s" width="%s" height="%s" fill="%s" fill-opacity="0.55" stroke="%s" stroke-width="1.5"><title>%s Q1=%s mediana=%s Q3=%s</title></rect>`+"\n",
			fmtCoord(x1), fmtCoord(escY.Mapear(r.Q3)), fmtCoord(anchoCaja),
			fmtCoord(math.Abs(escY.Mapear(r.Q1)-escY.Mapear(r.Q3))),
			colorSerie(i), colorSerie(i), esc(g.Nombre), esc(fmtNum(r.Q1)), esc(fmtNum(r.Mediana)), esc(fmtNum(r.Q3)))
		fmt.Fprintf(&b, `<line class="mediana" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="2.5"/>`+"\n",
			fmtCoord(x1), fmtCoord(escY.Mapear(r.Mediana)), fmtCoord(x1+anchoCaja), fmtCoord(escY.Mapear(r.Mediana)), colorTexto)
		for _, v := range r.Atipicos {
			fmt.Fprintf(&b, `<circle class="atipico" cx="%s" cy="%s" r="3.5" fill="none" stroke="%s" stroke-width="1.5"/>`+"\n",
				fmtCoord(cx), fmtCoord(escY.Mapear(v)), colorSerie(i))
		}
		fmt.Fprintf(&b, `<text class="categoria" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(cx), fmtCoord(l.abajo+18), colorTexto, esc(g.Nombre))
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

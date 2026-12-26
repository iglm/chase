package graficos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// BarrasApiladasSVG dibuja barras apiladas por categoría.
// Los valores positivos se apilan hacia arriba desde cero y los negativos
// hacia abajo, manteniendo un rango válido en ambos casos.
func BarrasApiladasSVG(etiquetas []string, series []Serie, op Opciones) (string, error) {
	if len(etiquetas) == 0 || len(series) == 0 {
		return "", errors.New("graficos: barras apiladas necesitan categorías y series")
	}
	if err := validarBarras(etiquetas, series); err != nil {
		return "", err
	}
	for _, s := range series {
		if len(s.Valores) != len(etiquetas) {
			return "", fmt.Errorf("graficos: serie %q tiene %d valores para %d categorías", s.Nombre, len(s.Valores), len(etiquetas))
		}
		if err := validarValores("serie "+s.Nombre, s.Valores); err != nil {
			return "", err
		}
	}

	acumPos := make([]float64, len(etiquetas))
	acumNeg := make([]float64, len(etiquetas))
	min, max := 0.0, 0.0
	for i := range etiquetas {
		for _, s := range series {
			v := s.Valores[i]
			if v >= 0 {
				acumPos[i] += v
				max = math.Max(max, acumPos[i])
			} else {
				acumNeg[i] += v
				min = math.Min(min, acumNeg[i])
			}
		}
	}

	l, err := nuevoLienzo(op, nombresSeries(series))
	if err != nil {
		return "", err
	}
	ticksY, escY := escalaY(l, min, max, true)

	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Gráfico de barras apiladas: %d categorías, %d series", len(etiquetas), len(series)))
	l.ejesSVG(&b, op, ticksY, escY)

	y0 := escY.Mapear(0)
	if min < 0 {
		fmt.Fprintf(&b, `<line class="eje-cero" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(l.izq), fmtCoord(y0), fmtCoord(l.der), fmtCoord(y0), colorEje)
	}

	anchoGrupo := (l.der - l.izq) / float64(len(etiquetas))
	anchoBarra := anchoGrupo * 0.7

	for i, et := range etiquetas {
		x := l.izq + (float64(i)+0.5)*anchoGrupo - anchoBarra/2
		pos, neg := 0.0, 0.0
		for j, s := range series {
			v := s.Valores[i]
			var base, tope float64
			if v >= 0 {
				base = pos
				pos += v
				tope = pos
			} else {
				tope = neg
				neg += v
				base = neg
			}
			yBase := escY.Mapear(base)
			yTope := escY.Mapear(tope)
			y := math.Min(yBase, yTope)
			alto := math.Abs(yBase - yTope)
			fmt.Fprintf(&b, `<rect class="barra-apilada" x="%s" y="%s" width="%s" height="%s" fill="%s"><title>%s %s: %s</title></rect>`+"\n",
				fmtCoord(x), fmtCoord(y), fmtCoord(anchoBarra), fmtCoord(alto),
				colorSerie(j), esc(et), esc(s.Nombre), esc(fmtNum(v)))
		}
		fmt.Fprintf(&b, `<text class="categoria" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(l.izq+(float64(i)+0.5)*anchoGrupo), fmtCoord(l.abajo+18), colorTexto, esc(et))
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}

// AreaSVG dibuja un gráfico de área con relleno semitransparente desde el eje cero,
// polilínea superior y marcadores por serie.
func AreaSVG(series []SerieXY, op Opciones) (string, error) {
	if err := validarSeriesXY(series); err != nil {
		return "", err
	}
	l, err := nuevoLienzo(op, nombresSeriesXY(series))
	if err != nil {
		return "", err
	}
	minX, maxX, minY, maxY := limitesXY(series)
	ticksY, escY := escalaY(l, minY, maxY, true)
	dx0, dx1 := dominio(minX, maxX, false)
	ticksX := TicksBonitos(dx0, dx1, 6)
	escX := EscalaLineal{D0: ticksX[0], D1: ticksX[len(ticksX)-1], R0: l.izq, R1: l.der}

	var b strings.Builder
	l.cabeceraSVG(&b, op, fmt.Sprintf("Gráfico de área: %d series", len(series)))
	l.ejesSVG(&b, op, ticksY, escY)
	l.marcasXSVG(&b, ticksX, escX)

	y0 := escY.Mapear(0)
	if minY < 0 {
		fmt.Fprintf(&b, `<line class="eje-cero" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(l.izq), fmtCoord(y0), fmtCoord(l.der), fmtCoord(y0), colorEje)
	}

	for j, s := range series {
		var pts strings.Builder
		var d strings.Builder
		primero := s.Puntos[0]
		ultimo := s.Puntos[len(s.Puntos)-1]
		fmt.Fprintf(&d, "M %s %s", fmtCoord(escX.Mapear(primero.X)), fmtCoord(y0))
		for _, p := range s.Puntos {
			px, py := fmtCoord(escX.Mapear(p.X)), fmtCoord(escY.Mapear(p.Y))
			fmt.Fprintf(&d, " L %s %s", px, py)
			fmt.Fprintf(&pts, "%s,%s ", px, py)
		}
		fmt.Fprintf(&d, " L %s %s Z", fmtCoord(escX.Mapear(ultimo.X)), fmtCoord(y0))

		color := colorSerie(j)
		fmt.Fprintf(&b, `<path class="area-serie" d="%s" fill="%s" fill-opacity="0.25"/>`+"\n",
			d.String(), color)
		fmt.Fprintf(&b, `<polyline class="linea-serie" points="%s" fill="none" stroke="%s" stroke-width="2.5"/>`+"\n",
			strings.TrimSpace(pts.String()), color)
		for _, p := range s.Puntos {
			fmt.Fprintf(&b, `<circle class="punto" cx="%s" cy="%s" r="3.5" fill="%s"><title>%s (%s, %s)</title></circle>`+"\n",
				fmtCoord(escX.Mapear(p.X)), fmtCoord(escY.Mapear(p.Y)), color,
				esc(s.Nombre), esc(fmtNum(p.X)), esc(fmtNum(p.Y)))
		}
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}

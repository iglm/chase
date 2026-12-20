package graficos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// TortaSVG dibuja una torta (pie) con leyenda de participaciones.
// Migrada desde el retirado internal/chartsvg en la 0.28: era el
// único tipo que graficos no traía, y chartAnswer ahora usa este
// motor para todo. Valores negativos y total cero se rechazan.
func TortaSVG(etiquetas []string, valores []float64, op Opciones) ([]byte, error) {
	if len(valores) == 0 {
		return nil, errors.New("graficos: torta sin valores")
	}
	if len(etiquetas) != len(valores) {
		return nil, fmt.Errorf("graficos: %d etiquetas y %d valores", len(etiquetas), len(valores))
	}
	if len(valores) > MaxPorciones {
		return nil, fmt.Errorf("graficos: %d porciones (máximo %d)", len(valores), MaxPorciones)
	}
	if err := validarValores("torta", valores); err != nil {
		return nil, err
	}
	total := 0.0
	nonzero := 0
	for _, v := range valores {
		if v < 0 {
			return nil, fmt.Errorf("graficos: porción negativa %s", fmtNum(v))
		}
		if v > 0 {
			nonzero++
		}
		total += v
	}
	if total == 0 {
		return nil, errors.New("graficos: torta con total cero")
	}
	w, h, err := op.dims()
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="sans-serif">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, "<title>%s</title>\n<desc>%s</desc>\n", esc(op.Titulo),
		esc(fmt.Sprintf("Gráfico de torta: %d porciones", len(valores))))
	fmt.Fprintf(&b, `<rect class="fondo" x="0" y="0" width="%d" height="%d" fill="%s"/>`+"\n", w, h, colorFondo)
	top := 24.0
	if op.Titulo != "" {
		top = 48
		fmt.Fprintf(&b, `<text class="titulo" x="%s" y="28" text-anchor="middle" font-size="17" font-weight="bold" fill="%s">%s</text>`+"\n",
			fmtCoord(float64(w)/2), colorTexto, esc(op.Titulo))
	}
	cx, cy := float64(w)*0.30, top+(float64(h)-top-16)/2
	r := math.Min(float64(w)*0.26, (float64(h)-top-32)/2)
	if r < 30 {
		r = 30
	}
	angle := -math.Pi / 2
	for i, v := range valores {
		color := colorSerie(i)
		pct := v / total * 100
		if v > 0 {
			if nonzero == 1 {
				fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="%s"><title>%s: %s (%s%%)</title></circle>`+"\n",
					fmtCoord(cx), fmtCoord(cy), fmtCoord(r), color, esc(etiquetas[i]), esc(fmtNum(v)), esc(fmtNum(pct)))
			} else {
				a0 := angle
				angle += v / total * 2 * math.Pi
				x0, y0 := cx+r*math.Cos(a0), cy+r*math.Sin(a0)
				x1, y1 := cx+r*math.Cos(angle), cy+r*math.Sin(angle)
				large := 0
				if v/total > 0.5 {
					large = 1
				}
				fmt.Fprintf(&b, `<path d="M %s %s L %s %s A %s %s 0 %d 1 %s %s Z" fill="%s" stroke="#FFFFFF" stroke-width="1.5"><title>%s: %s (%s%%)</title></path>`+"\n",
					fmtCoord(cx), fmtCoord(cy), fmtCoord(x0), fmtCoord(y0), fmtCoord(r), fmtCoord(r), large,
					fmtCoord(x1), fmtCoord(y1), color, esc(etiquetas[i]), esc(fmtNum(v)), esc(fmtNum(pct)))
			}
		}
		ly := top + 14 + float64(i)*22
		if ly < float64(h)-6 {
			lx := cx + r + 28
			fmt.Fprintf(&b, `<rect class="leyenda-marca" x="%s" y="%s" width="12" height="12" fill="%s"/>`+"\n", fmtCoord(lx), fmtCoord(ly-10), color)
			fmt.Fprintf(&b, `<text class="leyenda-texto" x="%s" y="%s" font-size="12" fill="%s">%s: %s (%s%%)</text>`+"\n",
				fmtCoord(lx+18), fmtCoord(ly), colorTexto, esc(etiquetas[i]), esc(fmtNum(v)), esc(fmtNum(pct)))
		}
	}
	b.WriteString("</svg>\n")
	return []byte(b.String()), nil
}

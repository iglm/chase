package graficos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	// MaxVelas acota la cantidad de velas OHLC renderizadas en un SVG.
	MaxVelas = 500

	// Colores accesibles (paleta Okabe-Ito) distinguibles con daltonismo.
	colorVelaAlcista = "#009E73"
	colorVelaBajista = "#D55E00"
)

// Vela representa una barra OHLC opcionalmente acompañada de volumen.
type Vela struct {
	Etiqueta string
	Apertura float64
	Maximo   float64
	Minimo   float64
	Cierre   float64
	Volumen  float64
}

func validarVelas(velas []Vela) (minPrecio, maxPrecio, maxVol float64, err error) {
	if len(velas) == 0 {
		return 0, 0, 0, errors.New("graficos: velas sin datos")
	}
	if len(velas) > MaxVelas {
		return 0, 0, 0, fmt.Errorf("graficos: %d velas (máximo %d)", len(velas), MaxVelas)
	}
	minPrecio, maxPrecio = math.Inf(1), math.Inf(-1)
	for i, v := range velas {
		if !finito(v.Apertura) || !finito(v.Maximo) || !finito(v.Minimo) || !finito(v.Cierre) || !finito(v.Volumen) {
			return 0, 0, 0, fmt.Errorf("graficos: vela %d contiene un valor no finito", i)
		}
		if v.Maximo < v.Minimo {
			return 0, 0, 0, fmt.Errorf("graficos: vela %d tiene máximo (%s) menor que mínimo (%s)", i, fmtNum(v.Maximo), fmtNum(v.Minimo))
		}
		if v.Maximo < math.Max(v.Apertura, v.Cierre) {
			return 0, 0, 0, fmt.Errorf("graficos: vela %d tiene máximo menor que apertura/cierre", i)
		}
		if v.Minimo > math.Min(v.Apertura, v.Cierre) {
			return 0, 0, 0, fmt.Errorf("graficos: vela %d tiene mínimo mayor que apertura/cierre", i)
		}
		if v.Volumen < 0 {
			return 0, 0, 0, fmt.Errorf("graficos: vela %d tiene volumen negativo (%s)", i, fmtNum(v.Volumen))
		}
		minPrecio = math.Min(minPrecio, v.Minimo)
		maxPrecio = math.Max(maxPrecio, v.Maximo)
		maxVol = math.Max(maxVol, v.Volumen)
	}
	return minPrecio, maxPrecio, maxVol, nil
}

// VelasSVG renderiza un gráfico de velas OHLC en SVG con colores aptos para
// daltonismo (#009E73 alcista, #D55E00 bajista), subpanel opcional de volumen
// (cuando alguna vela tiene Volumen > 0) y un tooltip <title> por vela.
func VelasSVG(velas []Vela, opts Opciones) (string, error) {
	minPrecio, maxPrecio, maxVol, err := validarVelas(velas)
	if err != nil {
		return "", err
	}
	l, err := nuevoLienzo(opts, nil)
	if err != nil {
		return "", err
	}
	hayVolumen := maxVol > 0

	lPrecio := l
	var volArriba float64
	if hayVolumen {
		altoTotal := l.abajo - l.arriba
		separacion := 10.0
		if altoTotal < 80 {
			separacion = 6.0
		}
		altoPrecio := (altoTotal - separacion) * 0.72
		lPrecio.abajo = l.arriba + altoPrecio
		volArriba = lPrecio.abajo + separacion
	}

	ticksY, escY := escalaY(lPrecio, minPrecio, maxPrecio, false)

	var b strings.Builder
	desc := fmt.Sprintf("Gráfico de velas: %d velas", len(velas))
	if hayVolumen {
		desc = fmt.Sprintf("Gráfico de velas con volumen: %d velas", len(velas))
	}
	l.cabeceraSVG(&b, opts, desc)
	lPrecio.ejesSVG(&b, opts, ticksY, escY)

	anchoPaso := (l.der - l.izq) / float64(len(velas))
	anchoCuerpo := math.Min(28, math.Max(1.5, anchoPaso*0.65))

	var escVol EscalaLineal
	if hayVolumen {
		ticksVol := TicksBonitos(0, maxVol, 2)
		maxTickVol := ticksVol[len(ticksVol)-1]
		if maxTickVol <= 0 {
			maxTickVol = maxVol
		}
		escVol = EscalaLineal{D0: 0, D1: maxTickVol, R0: l.abajo, R1: volArriba}
		fmt.Fprintf(&b, `<line class="eje-volumen-y" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(l.izq), fmtCoord(volArriba), fmtCoord(l.izq), fmtCoord(l.abajo), colorEje)
		fmt.Fprintf(&b, `<line class="eje-volumen-x" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(l.izq), fmtCoord(l.abajo), fmtCoord(l.der), fmtCoord(l.abajo), colorEje)
		fmt.Fprintf(&b, `<text class="marca-volumen" x="%s" y="%s" text-anchor="end" font-size="10" fill="%s">%s</text>`+"\n",
			fmtCoord(l.izq-6), fmtCoord(volArriba+4), colorTexto, esc(fmtNum(maxTickVol)))
	}

	maxEtiquetas := math.Max(1, math.Floor((l.der-l.izq)/65))
	pasoEtiqueta := int(math.Ceil(float64(len(velas)) / maxEtiquetas))
	if pasoEtiqueta < 1 {
		pasoEtiqueta = 1
	}

	for i, v := range velas {
		cx := l.izq + (float64(i)+0.5)*anchoPaso
		x1 := cx - anchoCuerpo/2
		color := colorVelaAlcista
		if v.Cierre < v.Apertura {
			color = colorVelaBajista
		}

		yMax := escY.Mapear(v.Maximo)
		yMin := escY.Mapear(v.Minimo)
		ySup := escY.Mapear(math.Max(v.Apertura, v.Cierre))
		yInf := escY.Mapear(math.Min(v.Apertura, v.Cierre))
		altoCuerpo := math.Max(1, yInf-ySup)

		tooltip := fmt.Sprintf("O=%s H=%s L=%s C=%s V=%s",
			fmtNum(v.Apertura), fmtNum(v.Maximo), fmtNum(v.Minimo), fmtNum(v.Cierre), fmtNum(v.Volumen))
		if v.Etiqueta != "" {
			tooltip = v.Etiqueta + " " + tooltip
		}

		fmt.Fprintf(&b, `<g class="vela"><title>%s</title>`, esc(tooltip))
		fmt.Fprintf(&b, `<line class="mecha" x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.5"/>`,
			fmtCoord(cx), fmtCoord(yMax), fmtCoord(cx), fmtCoord(yMin), color)
		fmt.Fprintf(&b, `<rect class="cuerpo" x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			fmtCoord(x1), fmtCoord(ySup), fmtCoord(anchoCuerpo), fmtCoord(altoCuerpo), color)
		b.WriteString("</g>\n")

		if hayVolumen && v.Volumen > 0 {
			yVol := escVol.Mapear(v.Volumen)
			altoVol := math.Max(0.5, l.abajo-yVol)
			fmt.Fprintf(&b, `<rect class="volumen" x="%s" y="%s" width="%s" height="%s" fill="%s" fill-opacity="0.45"><title>%s V=%s</title></rect>`+"\n",
				fmtCoord(x1), fmtCoord(yVol), fmtCoord(anchoCuerpo), fmtCoord(altoVol), color, esc(v.Etiqueta), esc(fmtNum(v.Volumen)))
		}

		if v.Etiqueta != "" && i%pasoEtiqueta == 0 {
			fmt.Fprintf(&b, `<text class="categoria" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
				fmtCoord(cx), fmtCoord(l.abajo+18), colorTexto, esc(v.Etiqueta))
		}
	}

	b.WriteString("</svg>\n")
	return b.String(), nil
}

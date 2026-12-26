package graficos

import (
	"image/color"
	"math"
)

// VelasPNG rasteriza el mismo gráfico de velas OHLC de VelasSVG en PNG
// (Go puro, reutilizando el raster propio de png.go): colores Okabe-Ito
// #009E73 alcista y #D55E00 bajista, mecha y cuerpo por vela y subpanel
// de volumen semitransparente cuando alguna vela tiene Volumen > 0.
// La salida es determinista byte a byte para la misma entrada.
func VelasPNG(velas []Vela, op Opciones) ([]byte, error) {
	minPrecio, maxPrecio, maxVol, err := validarVelas(velas)
	if err != nil {
		return nil, err
	}
	r, err := nuevoRaster(op, nil)
	if err != nil {
		return nil, err
	}
	hayVolumen := maxVol > 0

	// Sublienzo de precio: con volumen reserva la franja inferior,
	// igual que VelasSVG (72 % precio, separación y resto volumen).
	lPrecio := r.l
	var volArriba float64
	if hayVolumen {
		altoTotal := r.l.abajo - r.l.arriba
		separacion := 10.0
		if altoTotal < 80 {
			separacion = 6.0
		}
		lPrecio.abajo = r.l.arriba + (altoTotal-separacion)*0.72
		volArriba = lPrecio.abajo + separacion
	}
	rPrecio := &raster{img: r.img, l: lPrecio}

	ticksY, escY := escalaY(lPrecio, minPrecio, maxPrecio, false)
	r.cabecera(op)
	rPrecio.ejes(op, ticksY, escY)

	anchoPaso := (r.l.der - r.l.izq) / float64(len(velas))
	anchoCuerpo := math.Min(28, math.Max(1.5, anchoPaso*0.65))

	var escVol EscalaLineal
	if hayVolumen {
		ticksVol := TicksBonitos(0, maxVol, 2)
		maxTickVol := ticksVol[len(ticksVol)-1]
		if maxTickVol <= 0 {
			maxTickVol = maxVol
		}
		escVol = EscalaLineal{D0: 0, D1: maxTickVol, R0: r.l.abajo, R1: volArriba}
		r.linea(r.l.izq, volArriba, r.l.izq, r.l.abajo, hexColor(colorEje), 1)
		r.linea(r.l.izq, r.l.abajo, r.l.der, r.l.abajo, hexColor(colorEje), 1)
		et := fmtNum(maxTickVol)
		r.texto(r.l.izq-6-float64(anchoTexto(et, 2)), volArriba-5, et, 2, hexColor(colorTexto))
	}

	maxEtiquetas := math.Max(1, math.Floor((r.l.der-r.l.izq)/65))
	pasoEtiqueta := int(math.Ceil(float64(len(velas)) / maxEtiquetas))
	if pasoEtiqueta < 1 {
		pasoEtiqueta = 1
	}

	for i, v := range velas {
		cx := r.l.izq + (float64(i)+0.5)*anchoPaso
		x1 := cx - anchoCuerpo/2
		hex := colorVelaAlcista
		if v.Cierre < v.Apertura {
			hex = colorVelaBajista
		}
		c := hexColor(hex)

		yMax := escY.Mapear(v.Maximo)
		yMin := escY.Mapear(v.Minimo)
		ySup := escY.Mapear(math.Max(v.Apertura, v.Cierre))
		yInf := escY.Mapear(math.Min(v.Apertura, v.Cierre))
		altoCuerpo := math.Max(1, yInf-ySup)

		r.linea(cx, yMax, cx, yMin, c, 2)
		r.rect(x1, ySup, x1+anchoCuerpo, ySup+altoCuerpo, c)

		if hayVolumen && v.Volumen > 0 {
			yVol := escVol.Mapear(v.Volumen)
			altoVol := math.Max(0.5, r.l.abajo-yVol)
			r.rect(x1, r.l.abajo-altoVol, x1+anchoCuerpo, r.l.abajo, mezclarConBlanco(c, 0.45))
		}

		if v.Etiqueta != "" && i%pasoEtiqueta == 0 {
			r.textoCentrado(cx, r.l.abajo+8, v.Etiqueta, 2, hexColor(colorTexto))
		}
	}
	return r.codificar()
}

// mezclarConBlanco aclara un color hacia el fondo blanco con la
// fracción alfa indicada (equivalente raster del fill-opacity del SVG,
// sin canal alfa real porque el fondo del lienzo es blanco opaco).
func mezclarConBlanco(c color.RGBA, alfa float64) color.RGBA {
	mezcla := func(v uint8) uint8 {
		return uint8(math.Round(float64(v)*alfa + 255*(1-alfa)))
	}
	return color.RGBA{mezcla(c.R), mezcla(c.G), mezcla(c.B), 255}
}

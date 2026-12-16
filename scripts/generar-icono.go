//go:build ignore

// Genera el icono de Chase para Windows (assets/icon/chase.ico y
// chase.png) con la misma huellita de la APK Android: pata café
// #5D4037 sobre crema #FFECB3 (android/.../ic_launcher_*.xml),
// sobre cuadrado de esquinas redondeadas como lo enmascara el
// launcher. Solo biblioteca estándar de Go, sin dependencias:
//
//	go run scripts/generar-icono.go
//
// Después, el recurso que el enlazador de Go incrusta solo en
// chase.exe (cmd/chase/resource_windows_amd64.syso) se regenera con:
//
//	go run github.com/akavel/rsrc@latest -arch amd64 \
//	  -ico assets/icon/chase.ico \
//	  -o cmd/chase/resource_windows_amd64.syso
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

var (
	crema = color.RGBA{0xFF, 0xEC, 0xB3, 0xFF} // fondo APK
	borde = color.RGBA{0xE8, 0xC8, 0x7A, 0xFF} // filo suave, definición en Explorer
	cafe  = color.RGBA{0x5D, 0x40, 0x37, 0xFF} // huellita APK
)

// Elipses de la huellita en el lienzo 108x108 de la APK, escaladas
// x1.12 sobre el centro porque Windows no recorta zona segura como
// el launcher adaptativo de Android: {cx, cy, rx, ry}.
var huellita = [][4]float64{
	{54, 58.5, 17.9, 14.6},   // almohadilla
	{27.1, 40.6, 7.8, 10.1},  // dedo izquierdo
	{45.0, 29.4, 7.8, 11.2},  // dedo centro-izquierda
	{64.1, 29.4, 7.8, 11.2},  // dedo centro-derecha
	{80.9, 40.6, 7.8, 10.1},  // dedo derecho
}

// colorEn devuelve el color en un punto del lienzo 108x108.
func colorEn(x, y float64) (color.RGBA, bool) {
	// Cuadrado redondeado: margen 2, radio 24 (SDF).
	const m, r = 2.0, 24.0
	cx, cy := math.Abs(x-54)-(54-m-r), math.Abs(y-54)-(54-m-r)
	d := math.Hypot(math.Max(cx, 0), math.Max(cy, 0)) + math.Min(math.Max(cx, cy), 0) - r
	if d > 0 {
		return color.RGBA{}, false
	}
	for _, e := range huellita {
		dx, dy := (x-e[0])/e[2], (y-e[1])/e[3]
		if dx*dx+dy*dy <= 1 {
			return cafe, true
		}
	}
	if d > -1.6 {
		return borde, true
	}
	return crema, true
}

// dibuja renderiza size x size con supermuestreo 8x8 (antialias).
func dibuja(size int) *image.RGBA {
	const ss = 8
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(px) + (float64(sx)+0.5)/ss) / float64(size) * 108
					y := (float64(py) + (float64(sy)+0.5)/ss) / float64(size) * 108
					if c, ok := colorEn(x, y); ok {
						r += float64(c.R)
						g += float64(c.G)
						b += float64(c.B)
						a++
					}
				}
			}
			if a == 0 {
				continue
			}
			img.SetRGBA(px, py, color.RGBA{
				uint8(r / a), uint8(g / a), uint8(b / a),
				uint8(a / (ss * ss) * 255),
			})
		}
	}
	return img
}

func pngBytes(size int) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, dibuja(size)); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// ico arma un .ico multi-tamaño con entradas PNG (Windows Vista+).
func ico(sizes []int) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	imgs := make([][]byte, len(sizes))
	for i, s := range sizes {
		imgs[i] = pngBytes(s)
		dim := byte(s)
		if s >= 256 {
			dim = 0
		}
		buf.Write([]byte{dim, dim, 0, 0})
		binary.Write(&buf, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&buf, binary.LittleEndian, uint32(len(imgs[i])))
		binary.Write(&buf, binary.LittleEndian, uint32(offset))
		offset += len(imgs[i])
	}
	for _, im := range imgs {
		buf.Write(im)
	}
	return buf.Bytes()
}

func main() {
	dir := filepath.Join("assets", "icon")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	icoData := ico([]int{16, 20, 24, 32, 40, 48, 64, 128, 256})
	if err := os.WriteFile(filepath.Join(dir, "chase.ico"), icoData, 0o644); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "chase.png"), pngBytes(512), 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("assets/icon/chase.ico %d bytes, chase.png 512x512\n", len(icoData))
}

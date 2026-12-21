// Paquete imagen: capacidad 77. Redimensionar, recortar y convertir
// PNG/JPEG (y decodificar GIF) solo con la biblioteca estándar.
// Fuera de alcance declarado: HEIC/HEIF, WebP, TIFF, rotación EXIF.
package imagen

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
)

// Formato de salida.
type Formato string

const (
	PNG  Formato = "png"
	JPEG Formato = "jpeg"
)

// Decodificar lee PNG, JPEG o GIF y devuelve la imagen y su formato ("png", "jpeg", "gif").
func Decodificar(r io.Reader) (image.Image, string, error) {
	img, f, err := image.Decode(r)
	if err != nil {
		return nil, "", fmt.Errorf("imagen: decodificar: %w", err)
	}
	return img, f, nil
}

// Codificar escribe img como PNG o JPEG (calidad 1-100, 0 = 90).
func Codificar(w io.Writer, img image.Image, f Formato, calidad int) error {
	switch f {
	case PNG:
		return png.Encode(w, img)
	case JPEG:
		if calidad <= 0 {
			calidad = 90
		}
		if calidad > 100 {
			calidad = 100
		}
		return jpeg.Encode(w, Aplanar(img, color.White), &jpeg.Options{Quality: calidad})
	default:
		return fmt.Errorf("imagen: formato no soportado %q (png|jpeg)", f)
	}
}

// Convertir cambia el formato de una imagen en memoria (PNG<->JPEG).
func Convertir(datos []byte, f Formato, calidad int) ([]byte, error) {
	img, _, err := Decodificar(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := Codificar(&buf, img, f, calidad); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Aplanar compone la transparencia sobre un fondo (JPEG no tiene alfa).
func Aplanar(img image.Image, fondo color.Color) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(b)
	draw.Draw(out, b, &image.Uniform{fondo}, image.Point{}, draw.Src)
	draw.Draw(out, b, img, b.Min, draw.Over)
	return out
}

// Recortar devuelve la subimagen del rectángulo r (intersectado con la imagen).
func Recortar(img image.Image, r image.Rectangle) (image.Image, error) {
	inter := r.Intersect(img.Bounds())
	if inter.Empty() {
		return nil, fmt.Errorf("imagen: recorte vacío %v en %v", r, img.Bounds())
	}
	out := image.NewRGBA(image.Rect(0, 0, inter.Dx(), inter.Dy()))
	draw.Draw(out, out.Bounds(), img, inter.Min, draw.Src)
	return out, nil
}

// RecortarCentro recorta al centro con el tamaño pedido (acotado a la imagen).
func RecortarCentro(img image.Image, ancho, alto int) (image.Image, error) {
	b := img.Bounds()
	if ancho <= 0 || alto <= 0 {
		return nil, fmt.Errorf("imagen: tamaño de recorte inválido %dx%d", ancho, alto)
	}
	if ancho > b.Dx() {
		ancho = b.Dx()
	}
	if alto > b.Dy() {
		alto = b.Dy()
	}
	x := b.Min.X + (b.Dx()-ancho)/2
	y := b.Min.Y + (b.Dy()-alto)/2
	return Recortar(img, image.Rect(x, y, x+ancho, y+alto))
}

// Metodo de interpolación al redimensionar.
type Metodo int

const (
	VecinoMasCercano Metodo = iota
	Bilineal
)

// Redimensionar escala a ancho x alto exactos (bilineal por defecto si metodo es Bilineal).
func Redimensionar(img image.Image, ancho, alto int, metodo Metodo) (image.Image, error) {
	if ancho <= 0 || alto <= 0 {
		return nil, fmt.Errorf("imagen: tamaño destino inválido %dx%d", ancho, alto)
	}
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw == 0 || sh == 0 {
		return nil, fmt.Errorf("imagen: imagen vacía")
	}
	// Normalizar a RGBA para muestreo rápido y uniforme.
	src := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(src, src.Bounds(), img, b.Min, draw.Src)
	out := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			if metodo == VecinoMasCercano {
				sx := x * sw / ancho
				sy := y * sh / alto
				out.SetRGBA(x, y, src.RGBAAt(sx, sy))
				continue
			}
			// Bilineal con centros de píxel alineados.
			fx := (float64(x)+0.5)*float64(sw)/float64(ancho) - 0.5
			fy := (float64(y)+0.5)*float64(sh)/float64(alto) - 0.5
			x0 := int(math.Floor(fx))
			y0 := int(math.Floor(fy))
			tx, ty := fx-float64(x0), fy-float64(y0)
			var c [4]float64
			for dy := 0; dy <= 1; dy++ {
				for dx := 0; dx <= 1; dx++ {
					px := clamp(x0+dx, 0, sw-1)
					py := clamp(y0+dy, 0, sh-1)
					w := (boolF(dx == 0)*(1-tx) + boolF(dx == 1)*tx) * (boolF(dy == 0)*(1-ty) + boolF(dy == 1)*ty)
					p := src.RGBAAt(px, py)
					c[0] += float64(p.R) * w
					c[1] += float64(p.G) * w
					c[2] += float64(p.B) * w
					c[3] += float64(p.A) * w
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(math.Round(c[0])), uint8(math.Round(c[1])), uint8(math.Round(c[2])), uint8(math.Round(c[3]))})
		}
	}
	return out, nil
}

func boolF(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Ajustar escala conservando proporción para caber en maxAncho x maxAlto
// (0 = sin límite en ese eje). No amplía si ampliar=false.
func Ajustar(img image.Image, maxAncho, maxAlto int, ampliar bool) (image.Image, error) {
	b := img.Bounds()
	escala := 1.0
	primero := true
	if maxAncho > 0 {
		escala = float64(maxAncho) / float64(b.Dx())
		primero = false
	}
	if maxAlto > 0 {
		e := float64(maxAlto) / float64(b.Dy())
		if primero || e < escala {
			escala = e
		}
	}
	if !ampliar && escala > 1 {
		escala = 1
	}
	ancho := max(1, int(math.Round(float64(b.Dx())*escala)))
	alto := max(1, int(math.Round(float64(b.Dy())*escala)))
	return Redimensionar(img, ancho, alto, Bilineal)
}

// Miniatura genera una miniatura JPEG/PNG que cabe en maxAncho x maxAlto.
func Miniatura(datos []byte, maxAncho, maxAlto int, f Formato) ([]byte, error) {
	img, _, err := Decodificar(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	mini, err := Ajustar(img, maxAncho, maxAlto, false)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := Codificar(&buf, mini, f, 85); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Gris convierte a escala de grises (luminancia Rec. 601, como Pillow "L").
func Gris(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

// Info resume dimensiones y formato sin decodificar todos los píxeles.
func Info(r io.Reader) (ancho, alto int, formato string, err error) {
	cfg, f, err := image.DecodeConfig(r)
	if err != nil {
		return 0, 0, "", fmt.Errorf("imagen: info: %w", err)
	}
	return cfg.Width, cfg.Height, f, nil
}

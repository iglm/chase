package vision

import (
	"image"
	"image/color"
	"math"
	"testing"
)

var (
	verde   = color.RGBA{34, 139, 34, 255}   // sano
	naranja = color.RGBA{255, 140, 0, 255}   // lesión
	gris    = color.RGBA{128, 128, 128, 255} // fondo (saturación 0)
)

// Imagen sintética 10x10: 60 verde, 20 naranja en dos manchas (12+8), 20 gris.
func sintetica() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, verde)
		}
	}
	// mancha A: 4x3 = 12 en esquina superior izquierda
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, naranja)
		}
	}
	// mancha B: 4x2 = 8 abajo a la derecha
	for y := 8; y < 10; y++ {
		for x := 6; x < 10; x++ {
			img.Set(x, y, naranja)
		}
	}
	// fondo gris: filas 3 y 4 completas = 20 (separa manchas, baja verde a 60)
	for y := 3; y < 5; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, gris)
		}
	}
	return img
}

func TestMedicionSintetica(t *testing.T) {
	m, err := Medir(sintetica(), ReglaDefecto())
	if err != nil {
		t.Fatal(err)
	}
	// verde: 100-12-8-20=60; lesión 20; fondo 20.
	// severidad = 20/80 = 25%; cobertura verde = 60%.
	if m.PixelesSanos != 60 || m.PixelesLesion != 20 || m.PixelesFondo != 20 {
		t.Fatalf("conteos: %+v", m)
	}
	if m.SeveridadPct != 25 || m.CoberturaVerdePct != 60 {
		t.Fatalf("severidad %v cobertura %v", m.SeveridadPct, m.CoberturaVerdePct)
	}
	mascara := Mascara(sintetica(), ReglaDefecto(), Lesion)
	n, tamanos := Componentes(mascara, 1)
	if n != 2 || tamanos[0] != 12 || tamanos[1] != 8 {
		t.Fatalf("componentes n=%d tamaños=%v", n, tamanos)
	}
	if n, _ := Componentes(mascara, 10); n != 1 {
		t.Fatalf("componentes >=10px = %d", n)
	}
}

func TestHSVYOtsu(t *testing.T) {
	h, s, _ := HSV(color.RGBA{255, 0, 0, 255})
	if h != 0 || s != 1 {
		t.Fatalf("rojo HSV h=%v s=%v", h, s)
	}
	h, _, _ = HSV(color.RGBA{0, 255, 0, 255})
	if h != 120 {
		t.Fatalf("verde puro h=%v", h)
	}
	// Bimodal negro/blanco: Otsu entre ambos.
	img := image.NewRGBA(image.Rect(0, 0, 4, 1))
	img.Set(0, 0, color.RGBA{0, 0, 0, 255})
	img.Set(1, 0, color.RGBA{10, 10, 10, 255})
	img.Set(2, 0, color.RGBA{240, 240, 240, 255})
	img.Set(3, 0, color.RGBA{255, 255, 255, 255})
	if u := UmbralOtsu(img); u < 10 || u >= 240 {
		t.Fatalf("otsu = %d", u)
	}
	// Sin tejido: severidad NaN declarada.
	solo := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			solo.Set(x, y, gris)
		}
	}
	m, _ := Medir(solo, ReglaDefecto())
	if !math.IsNaN(m.SeveridadPct) {
		t.Fatalf("severidad sin tejido = %v, esperado NaN", m.SeveridadPct)
	}
}

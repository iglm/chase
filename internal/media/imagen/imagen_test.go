package imagen

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func gradiente(ancho, alto int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 255 / max(1, ancho-1)), uint8(y * 255 / max(1, alto-1)), 128, 255})
		}
	}
	return img
}

func TestConvertirYRedimensionar(t *testing.T) {
	var pngBuf bytes.Buffer
	if err := Codificar(&pngBuf, gradiente(100, 50), PNG, 0); err != nil {
		t.Fatal(err)
	}
	jpg, err := Convertir(pngBuf.Bytes(), JPEG, 90)
	if err != nil {
		t.Fatal(err)
	}
	if jpg[0] != 0xFF || jpg[1] != 0xD8 {
		t.Fatal("salida no es JPEG")
	}
	deVuelta, err := Convertir(jpg, PNG, 0)
	if err != nil {
		t.Fatal(err)
	}
	ancho, alto, formato, err := Info(bytes.NewReader(deVuelta))
	if err != nil || ancho != 100 || alto != 50 || formato != "png" {
		t.Fatalf("info=%dx%d %s err=%v", ancho, alto, formato, err)
	}
	img, _, _ := Decodificar(bytes.NewReader(pngBuf.Bytes()))
	mini, err := Ajustar(img, 40, 40, false)
	if err != nil {
		t.Fatal(err)
	}
	if mini.Bounds().Dx() != 40 || mini.Bounds().Dy() != 20 {
		t.Fatalf("miniatura %v, esperado 40x20", mini.Bounds())
	}
	recorte, err := RecortarCentro(img, 30, 30)
	if err != nil || recorte.Bounds().Dx() != 30 {
		t.Fatalf("recorte %v err=%v", recorte.Bounds(), err)
	}
	if _, err := Recortar(img, image.Rect(500, 500, 600, 600)); err == nil {
		t.Fatal("recorte fuera de la imagen debe fallar")
	}
	// Bilineal: el centro de un gradiente 2x1 blanco/negro es gris medio.
	dos := image.NewRGBA(image.Rect(0, 0, 2, 1))
	dos.Set(0, 0, color.Black)
	dos.Set(1, 0, color.White)
	tres, _ := Redimensionar(dos, 3, 1, Bilineal)
	r, _, _, _ := tres.At(1, 0).RGBA()
	if r>>8 < 110 || r>>8 > 145 {
		t.Fatalf("centro bilineal=%d, esperado ~127", r>>8)
	}
	miniatura, err := Miniatura(pngBuf.Bytes(), 25, 25, JPEG)
	if err != nil {
		t.Fatal(err)
	}
	ancho, alto, _, _ = Info(bytes.NewReader(miniatura))
	if ancho != 25 || alto != 13 {
		t.Fatalf("miniatura JPEG %dx%d, esperado 25x13", ancho, alto)
	}
}

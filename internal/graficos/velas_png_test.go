package graficos

import (
	"bytes"
	"image/png"
	"math"
	"testing"
)

func TestVelasPNGHappyPath(t *testing.T) {
	velas := []Vela{
		{Etiqueta: "Lun", Apertura: 100, Maximo: 112, Minimo: 98, Cierre: 110, Volumen: 1200},
		{Etiqueta: "Mar", Apertura: 110, Maximo: 115, Minimo: 102, Cierre: 104, Volumen: 950},
		{Etiqueta: "Mie", Apertura: 104, Maximo: 108, Minimo: 100, Cierre: 104, Volumen: 500},
	}
	datos, err := VelasPNG(velas, Opciones{Titulo: "Precio OHLC", Ancho: 720, Alto: 380})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(datos) < 8 || !bytes.Equal(datos[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		t.Fatal("salida sin firma PNG")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("DecodeConfig: %v", err)
	}
	if cfg.Width != 720 || cfg.Height != 380 {
		t.Errorf("dimensiones = %dx%d, esperaba 720x380", cfg.Width, cfg.Height)
	}

	// Los cuerpos alcista (#009E73) y bajista (#D55E00) deben estar
	// pintados de verdad, no solo declarados.
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	alcista, bajista := hexColor(colorVelaAlcista), hexColor(colorVelaBajista)
	var hayAlcista, hayBajista bool
	for y := 0; y < cfg.Height; y++ {
		for x := 0; x < cfg.Width; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if uint8(r>>8) == alcista.R && uint8(g>>8) == alcista.G && uint8(b>>8) == alcista.B {
				hayAlcista = true
			}
			if uint8(r>>8) == bajista.R && uint8(g>>8) == bajista.G && uint8(b>>8) == bajista.B {
				hayBajista = true
			}
		}
	}
	if !hayAlcista || !hayBajista {
		t.Errorf("colores de vela ausentes: alcista=%v bajista=%v", hayAlcista, hayBajista)
	}

	// Determinismo byte a byte.
	datos2, err := VelasPNG(velas, Opciones{Titulo: "Precio OHLC", Ancho: 720, Alto: 380})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(datos, datos2) {
		t.Error("salida no determinista")
	}

	// Sin volumen el render difiere (sin subpanel) y una sola vela plana
	// (O=H=L=C) no colapsa.
	sinVolumen := []Vela{
		{Etiqueta: "D1", Apertura: 100, Maximo: 112, Minimo: 98, Cierre: 110},
		{Etiqueta: "D2", Apertura: 110, Maximo: 115, Minimo: 102, Cierre: 104},
	}
	datosSV, err := VelasPNG(sinVolumen, Opciones{Titulo: "Precio OHLC", Ancho: 720, Alto: 380})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(datos, datosSV) {
		t.Error("con y sin volumen el PNG debería diferir")
	}
	if _, err := VelasPNG([]Vela{{Etiqueta: "Plana", Apertura: 50, Maximo: 50, Minimo: 50, Cierre: 50}},
		Opciones{Ancho: 720, Alto: 380}); err != nil {
		t.Errorf("vela plana única debió renderizar: %v", err)
	}
}

func TestVelasPNGInvalidInput(t *testing.T) {
	demasiadas := make([]Vela, MaxVelas+1)
	for i := range demasiadas {
		demasiadas[i] = Vela{Apertura: 1, Maximo: 2, Minimo: 0, Cierre: 1.5}
	}
	casos := []struct {
		nombre string
		velas  []Vela
		opts   Opciones
	}{
		{"vacío", nil, Opciones{}},
		{"máximo < mínimo", []Vela{{Apertura: 10, Maximo: 9, Minimo: 11, Cierre: 10}}, Opciones{}},
		{"máximo < cierre", []Vela{{Apertura: 10, Maximo: 11, Minimo: 9, Cierre: 12}}, Opciones{}},
		{"mínimo > apertura", []Vela{{Apertura: 8, Maximo: 12, Minimo: 9, Cierre: 11}}, Opciones{}},
		{"volumen negativo", []Vela{{Apertura: 10, Maximo: 12, Minimo: 9, Cierre: 11, Volumen: -1}}, Opciones{}},
		{"NaN", []Vela{{Apertura: math.NaN(), Maximo: 12, Minimo: 9, Cierre: 11}}, Opciones{}},
		{"Inf", []Vela{{Apertura: 10, Maximo: math.Inf(1), Minimo: 9, Cierre: 11}}, Opciones{}},
		{"excede MaxVelas", demasiadas, Opciones{}},
		{"dimensiones inválidas", []Vela{{Apertura: 10, Maximo: 12, Minimo: 9, Cierre: 11}}, Opciones{Ancho: 100, Alto: 100}},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if datos, err := VelasPNG(tc.velas, tc.opts); err == nil {
				t.Fatalf("esperaba error para %q, obtuve %d bytes", tc.nombre, len(datos))
			}
		})
	}
}

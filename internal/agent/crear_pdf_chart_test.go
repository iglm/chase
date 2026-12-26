package agent

import (
	"bytes"
	"image/jpeg"
	"testing"
)

func TestRenderGraficoJPEG(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantTitle string
		wantErr   bool
	}{
		{
			name:      "barras directo",
			raw:       "barras | titulo=Ventas | Ene=10, Feb=25, Mar=18",
			wantTitle: "Ventas",
		},
		{
			name:      "barras con tipo",
			raw:       "tipo=barras | título=Resumen | A=3, B=7",
			wantTitle: "Resumen",
		},
		{
			name:      "linea directo",
			raw:       "linea | titulo=Tendencia | 1=10, 2=14, 3=12",
			wantTitle: "Tendencia",
		},
		{
			name:      "linea con tipo y acento",
			raw:       "tipo=línea | titulo=Serie | 10, 20, 15",
			wantTitle: "Serie",
		},
		{
			name:      "dispersion directo con pares xy",
			raw:       "dispersion | titulo=Correlación | 1=2, 2=4, 3=5, 4=8",
			wantTitle: "Correlación",
		},
		{
			name:      "dispersion con tipo",
			raw:       "tipo=dispersion | titulo=Dispersión XY | 1.5=3.2, 2.5=5.1, 4=7.9",
			wantTitle: "Dispersión XY",
		},
		{
			name:      "dispersion con acento y puntos indexados",
			raw:       "tipo=dispersión | titulo=Indexados | 5, 9, 4, 12",
			wantTitle: "Indexados",
		},
		{
			name:      "dispersion alias scatter",
			raw:       "scatter | titulo=Scatter | 1=1, 2=3, 3=2",
			wantTitle: "Scatter",
		},
		{
			name:      "dispersion un solo punto",
			raw:       "tipo=dispersion | titulo=Un punto | 5=10",
			wantTitle: "Un punto",
		},
		{
			name:      "velas con volumen",
			raw:       "velas | titulo=Precio | D1:100,108,98,106,1200; D2:106,110,101,103,950",
			wantTitle: "Precio",
		},
		{
			name:      "velas sin etiqueta ni volumen",
			raw:       "velas | titulo=OHLC | 100,108,98,106; 106,110,101,103",
			wantTitle: "OHLC",
		},
		{
			name:      "velas con tipo",
			raw:       "tipo=velas | titulo=Tipo velas | Lun:10,14,9,13; Mar:13,15,10,11",
			wantTitle: "Tipo velas",
		},
		{
			name:      "velas alias candlestick",
			raw:       "candlestick | titulo=Alias | D1:10,14,9,13",
			wantTitle: "Alias",
		},
		{
			name:      "velas alias ohlc una plana",
			raw:       "ohlc | titulo=Plana | D1:50,50,50,50",
			wantTitle: "Plana",
		},
		{
			name:    "sin datos validos",
			raw:     "dispersion | titulo=Vacío | foo=bar",
			wantErr: true,
		},
		{
			name:    "velas sin datos",
			raw:     "velas | titulo=Vacío | ",
			wantErr: true,
		},
		{
			name:    "vela incompleta",
			raw:     "velas | titulo=X | D1:100,108,98",
			wantErr: true,
		},
		{
			name:    "vela con valores de mas",
			raw:     "velas | titulo=X | D1:100,108,98,106,1200,7",
			wantErr: true,
		},
		{
			name:    "vela no numerica",
			raw:     "velas | titulo=X | D1:100,alto,98,106",
			wantErr: true,
		},
		{
			name:    "vela maximo menor que minimo",
			raw:     "velas | titulo=X | D1:100,90,98,95",
			wantErr: true,
		},
		{
			name:    "vela cierre fuera de rango",
			raw:     "velas | titulo=X | D1:100,108,98,120",
			wantErr: true,
		},
		{
			name:    "vela volumen negativo",
			raw:     "velas | titulo=X | D1:100,108,98,106,-5",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jpg, title, err := renderGraficoJPEGForPDF(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("esperaba error, obtuve nil (%d bytes)", len(jpg))
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if title != tc.wantTitle {
				t.Errorf("titulo = %q, esperaba %q", title, tc.wantTitle)
			}
			if len(jpg) < 3 || jpg[0] != 0xFF || jpg[1] != 0xD8 || jpg[2] != 0xFF {
				t.Fatalf("salida no tiene cabecera JPEG válida")
			}
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(jpg))
			if err != nil {
				t.Fatalf("jpeg.DecodeConfig falló: %v", err)
			}
			if cfg.Width != 720 || cfg.Height != 380 {
				t.Errorf("dimensiones = %dx%d, esperaba 720x380", cfg.Width, cfg.Height)
			}
		})
	}

	// Verify dispersion actually produces a different JPEG from linea and barras for the same data.
	b, _, err := renderGraficoJPEGForPDF("barras | titulo=Cmp | 1=2, 2=4, 3=5, 4=8")
	if err != nil {
		t.Fatalf("barras cmp error: %v", err)
	}
	l, _, err := renderGraficoJPEGForPDF("linea | titulo=Cmp | 1=2, 2=4, 3=5, 4=8")
	if err != nil {
		t.Fatalf("linea cmp error: %v", err)
	}
	d, _, err := renderGraficoJPEGForPDF("dispersion | titulo=Cmp | 1=2, 2=4, 3=5, 4=8")
	if err != nil {
		t.Fatalf("dispersion cmp error: %v", err)
	}
	if bytes.Equal(d, b) {
		t.Error("dispersion JPEG es idéntico a barras JPEG")
	}
	if bytes.Equal(d, l) {
		t.Error("dispersion JPEG es idéntico a linea JPEG")
	}

	// Velas también difiere de barras/línea y su PNG compartido (el que
	// incrustan crear_word/crear_pptx) es PNG real de 720x380.
	v, _, err := renderGraficoJPEGForPDF("velas | titulo=Cmp | D1:2,5,1,4; D2:4,6,3,5")
	if err != nil {
		t.Fatalf("velas cmp error: %v", err)
	}
	if bytes.Equal(v, b) || bytes.Equal(v, l) {
		t.Error("velas JPEG es idéntico a barras o linea JPEG")
	}
	pngVelas, tituloVelas, err := renderGraficoPNG("velas | titulo=Precio | D1:100,108,98,106,1200; D2:106,110,101,103,950")
	if err != nil {
		t.Fatalf("renderGraficoPNG velas: %v", err)
	}
	if tituloVelas != "Precio" {
		t.Errorf("titulo PNG velas = %q", tituloVelas)
	}
	if len(pngVelas) < 8 || pngVelas[0] != 0x89 || pngVelas[1] != 'P' || pngVelas[2] != 'N' || pngVelas[3] != 'G' {
		t.Fatal("renderGraficoPNG velas no devolvió PNG")
	}
}

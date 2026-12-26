package modulos

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/media/audio"
	"github.com/iglm/chase/internal/media/imagen"
)

func buildTestTIFF(marca string) []byte {
	// Little-endian TIFF header + 1 IFD entry: tag 0x010F (Make), type ASCII (2).
	var buf bytes.Buffer
	buf.WriteString("II")
	_ = binary.Write(&buf, binary.LittleEndian, uint16(42))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(8)) // offset to IFD0

	val := append([]byte(marca), 0)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))      // 1 entry
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0x010F)) // Make
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))      // ASCII
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(val)))
	if len(val) <= 4 {
		var inline [4]byte
		copy(inline[:], val)
		buf.Write(inline[:])
	} else {
		_ = binary.Write(&buf, binary.LittleEndian, uint32(26)) // 8 + 2 + 12 + 4
	}
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0)) // next IFD = 0
	if len(val) > 4 {
		buf.Write(val)
	}
	return buf.Bytes()
}

func TestLote05(t *testing.T) {
	dir := t.TempDir()

	// XML fixture
	xmlPath := filepath.Join(dir, "doc.xml")
	if err := os.WriteFile(xmlPath, []byte(`<root><item id="1">Hola</item><item id="2">Mundo</item></root>`), 0o600); err != nil {
		t.Fatal(err)
	}

	// YAML fixture
	yamlPath := filepath.Join(dir, "cfg.yaml")
	if err := os.WriteFile(yamlPath, []byte("b: 2\na: hola\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// WAV fixture (0.1s 440Hz mono at 8000 Hz)
	samples := make([]float64, 800)
	for i := range samples {
		samples[i] = 0.5 * math.Sin(2*math.Pi*440*float64(i)/8000)
	}
	wavBytes, err := (&audio.WAV{Frecuencia: 8000, Canales: 1, Muestras: samples}).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	wavPath := filepath.Join(dir, "tono.wav")
	if err := os.WriteFile(wavPath, wavBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	// EXIF (TIFF) fixture
	tiffPath := filepath.Join(dir, "meta.tiff")
	if err := os.WriteFile(tiffPath, buildTestTIFF("ChaseCam"), 0o600); err != nil {
		t.Fatal(err)
	}

	// PNG fixture (8x6)
	img := image.NewRGBA(image.Rect(0, 0, 8, 6))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var pngBuf bytes.Buffer
	if err := imagen.Codificar(&pngBuf, img, imagen.PNG, 0); err != nil {
		t.Fatal(err)
	}
	pngPath := filepath.Join(dir, "img.png")
	if err := os.WriteFile(pngPath, pngBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		cmd  string
		rest []string
		want string
	}{
		{"xml-xpath", []string{xmlPath, "//item"}, "Hola\nMundo"},
		{"yaml-parse", []string{yamlPath}, "a: hola\nb: 2"},
		{"fuentes-doi", []string{"10.1000/182"}, "DOI válido"},
		{"guardrail-fallback", []string{"clave secreta", "remoto"}, "permitido="},
		{"audio-wav", []string{wavPath}, "WAV 8000 Hz, 1 ch, 0.10 s"},
		{"barras-ean", []string{"590123412345"}, "5901234123457"},
		{"exif-leer", []string{tiffPath}, "marca=ChaseCam"},
		{"imagen-info", []string{pngPath}, "png 8x6"},
		{"qr-texto", []string{"hola"}, "QR v1"},
	}

	for _, tc := range cases {
		out, ok, err := runLote05(tc.cmd, tc.rest)
		if !ok {
			t.Fatalf("runLote05(%q, %v) returned ok=false", tc.cmd, tc.rest)
		}
		if err != nil {
			t.Fatalf("runLote05(%q, %v) error: %v", tc.cmd, tc.rest, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Fatalf("runLote05(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
		}
	}

	// Verify unknown command returns ("", false, nil).
	if out, ok, err := runLote05("comando-inexistente-lote05", nil); ok || out != "" || err != nil {
		t.Fatalf("unknown cmd = (%q, %t, %v), want (\"\", false, nil)", out, ok, err)
	}

	// Verify helpLote05 mentions every command.
	for _, tc := range cases {
		if !strings.Contains(helpLote05, tc.cmd) {
			t.Fatalf("helpLote05 missing %q", tc.cmd)
		}
	}
}

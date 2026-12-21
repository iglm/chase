package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

// WAV 16 bits construido como lo haría el módulo wave de Python.
func wav16(muestras []int16, frecuencia, canales int) []byte {
	var buf bytes.Buffer
	datos := make([]byte, 2*len(muestras))
	for i, m := range muestras {
		binary.LittleEndian.PutUint16(datos[2*i:], uint16(m))
	}
	buf.WriteString("RIFF")
	binary.Write(&buf, binary.LittleEndian, uint32(36+len(datos)))
	buf.WriteString("WAVEfmt ")
	binary.Write(&buf, binary.LittleEndian, uint32(16))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(canales))
	binary.Write(&buf, binary.LittleEndian, uint32(frecuencia))
	binary.Write(&buf, binary.LittleEndian, uint32(frecuencia*canales*2))
	binary.Write(&buf, binary.LittleEndian, uint16(canales*2))
	binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	binary.Write(&buf, binary.LittleEndian, uint32(len(datos)))
	buf.Write(datos)
	return buf.Bytes()
}

func TestNivelesParidadPython(t *testing.T) {
	// Oráculo Python: pico 1.0 (0 dBFS), RMS 0.707098 (-3.0104 dBFS).
	w, err := Leer(bytes.NewReader(wav16([]int16{0, 16384, -16384, 32767, -32768}, 8000, 1)))
	if err != nil {
		t.Fatal(err)
	}
	n := w.Medir()
	if math.Abs(n.PicoLineal-1) > 1e-9 || math.Abs(n.RMSLineal-0.7070981495909988) > 1e-9 {
		t.Fatalf("niveles pico=%v rms=%v", n.PicoLineal, n.RMSLineal)
	}
	if math.Abs(n.RMSDBFS-(-3.010405985242465)) > 1e-6 {
		t.Fatalf("rms dBFS=%v", n.RMSDBFS)
	}
}

func TestRecorteYNormalizar(t *testing.T) {
	muestras := make([]int16, 8000)
	for i := range muestras {
		muestras[i] = 8192
	}
	w, _ := Leer(bytes.NewReader(wav16(muestras, 8000, 1)))
	if w.Duracion() != 1 {
		t.Fatalf("duración %v", w.Duracion())
	}
	tramo, err := w.Recortar(0.25, 0.75)
	if err != nil || len(tramo.Muestras) != 4000 {
		t.Fatalf("recorte %d muestras err=%v", len(tramo.Muestras), err)
	}
	norm := w.NormalizarDB(-1)
	if math.Abs(norm.Medir().PicoDBFS-(-1)) > 0.01 {
		t.Fatalf("pico normalizado %v dBFS", norm.Medir().PicoDBFS)
	}
	salida, err := tramo.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	releido, err := Leer(bytes.NewReader(salida))
	if err != nil || len(releido.Muestras) != 4000 {
		t.Fatalf("relectura %v %v", releido, err)
	}
	if _, err := w.Recortar(0.9, 0.1); err == nil {
		t.Fatal("recorte invertido debe fallar")
	}
}

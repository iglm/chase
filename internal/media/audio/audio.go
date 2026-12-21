// Paquete audio: capacidad 79. WAV PCM (8/16/24/32 bits y float32):
// niveles (pico/RMS en dBFS), recorte por tiempo y escritura 16 bits.
// Fuera de alcance declarado: MP3/Opus/AAC (delegar FFmpeg), remuestreo.
package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// WAV decodificado: muestras normalizadas a [-1,1], intercaladas por canal.
type WAV struct {
	Frecuencia int // Hz
	Canales    int
	Muestras   []float64
}

// Duracion en segundos.
func (w *WAV) Duracion() float64 {
	if w.Frecuencia == 0 || w.Canales == 0 {
		return 0
	}
	return float64(len(w.Muestras)/w.Canales) / float64(w.Frecuencia)
}

// Leer parsea un WAV RIFF (fmt + data, con chunks extra ignorados).
func Leer(r io.Reader) (*WAV, error) {
	d, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(d) < 44 || string(d[:4]) != "RIFF" || string(d[8:12]) != "WAVE" {
		return nil, fmt.Errorf("audio: no es WAV RIFF")
	}
	var formato, canales, bits int
	var frecuencia int
	var datos []byte
	for i := 12; i+8 <= len(d); {
		id := string(d[i : i+4])
		tam := int(binary.LittleEndian.Uint32(d[i+4:]))
		inicio := i + 8
		if inicio+tam > len(d) {
			return nil, fmt.Errorf("audio: chunk %q truncado", id)
		}
		cuerpo := d[inicio : inicio+tam]
		switch id {
		case "fmt ":
			if tam < 16 {
				return nil, fmt.Errorf("audio: fmt truncado")
			}
			formato = int(binary.LittleEndian.Uint16(cuerpo))
			canales = int(binary.LittleEndian.Uint16(cuerpo[2:]))
			frecuencia = int(binary.LittleEndian.Uint32(cuerpo[4:]))
			bits = int(binary.LittleEndian.Uint16(cuerpo[14:]))
			if formato == 0xFFFE && tam >= 40 { // WAVE_FORMAT_EXTENSIBLE
				formato = int(binary.LittleEndian.Uint16(cuerpo[24:]))
			}
		case "data":
			datos = cuerpo
		}
		i = inicio + tam + (tam % 2)
	}
	if canales <= 0 || frecuencia <= 0 || datos == nil {
		return nil, fmt.Errorf("audio: WAV sin fmt/data válidos")
	}
	w := &WAV{Frecuencia: frecuencia, Canales: canales}
	bytesMuestra := bits / 8
	if bytesMuestra == 0 {
		return nil, fmt.Errorf("audio: bits por muestra inválidos %d", bits)
	}
	n := len(datos) / bytesMuestra
	w.Muestras = make([]float64, 0, n)
	for i := 0; i < n; i++ {
		b := datos[i*bytesMuestra : (i+1)*bytesMuestra]
		var v float64
		switch {
		case formato == 3 && bits == 32:
			v = float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
		case formato == 1 && bits == 8:
			v = (float64(b[0]) - 128) / 128
		case formato == 1 && bits == 16:
			v = float64(int16(binary.LittleEndian.Uint16(b))) / 32768
		case formato == 1 && bits == 24:
			x := int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16
			if x&0x800000 != 0 {
				x |= ^0xFFFFFF
			}
			v = float64(x) / 8388608
		case formato == 1 && bits == 32:
			v = float64(int32(binary.LittleEndian.Uint32(b))) / 2147483648
		default:
			return nil, fmt.Errorf("audio: formato WAV no soportado formato=%d bits=%d (PCM 8/16/24/32 o float32)", formato, bits)
		}
		w.Muestras = append(w.Muestras, v)
	}
	return w, nil
}

// Niveles resume pico y RMS en dBFS (0 dBFS = fondo de escala).
type Niveles struct {
	PicoDBFS   float64
	RMSDBFS    float64
	PicoLineal float64
	RMSLineal  float64
	Silencio   bool
}

func dbfs(v float64) float64 {
	if v <= 0 {
		return math.Inf(-1)
	}
	return 20 * math.Log10(v)
}

// Medir calcula niveles de todas las muestras.
func (w *WAV) Medir() Niveles {
	var pico, suma float64
	for _, m := range w.Muestras {
		if a := math.Abs(m); a > pico {
			pico = a
		}
		suma += m * m
	}
	var rms float64
	if len(w.Muestras) > 0 {
		rms = math.Sqrt(suma / float64(len(w.Muestras)))
	}
	return Niveles{PicoDBFS: dbfs(pico), RMSDBFS: dbfs(rms), PicoLineal: pico, RMSLineal: rms, Silencio: pico == 0}
}

// Recortar devuelve el tramo [desdeS, hastaS) en segundos (hastaS<=0 = hasta el final).
func (w *WAV) Recortar(desdeS, hastaS float64) (*WAV, error) {
	if desdeS < 0 {
		return nil, fmt.Errorf("audio: inicio negativo")
	}
	frames := len(w.Muestras) / w.Canales
	desde := int(desdeS * float64(w.Frecuencia))
	hasta := frames
	if hastaS > 0 {
		hasta = int(hastaS * float64(w.Frecuencia))
	}
	if desde > frames {
		desde = frames
	}
	if hasta > frames {
		hasta = frames
	}
	if hasta < desde {
		return nil, fmt.Errorf("audio: recorte invertido %.3f..%.3f", desdeS, hastaS)
	}
	out := &WAV{Frecuencia: w.Frecuencia, Canales: w.Canales}
	out.Muestras = append(out.Muestras, w.Muestras[desde*w.Canales:hasta*w.Canales]...)
	return out, nil
}

// GananciaDB aplica ganancia en dB con recorte suave a [-1,1] (hard clip declarado).
func (w *WAV) GananciaDB(db float64) *WAV {
	f := math.Pow(10, db/20)
	out := &WAV{Frecuencia: w.Frecuencia, Canales: w.Canales, Muestras: make([]float64, len(w.Muestras))}
	for i, m := range w.Muestras {
		out.Muestras[i] = math.Max(-1, math.Min(1, m*f))
	}
	return out
}

// NormalizarDB lleva el pico al nivel objetivo en dBFS (p. ej. -1).
func (w *WAV) NormalizarDB(objetivoDBFS float64) *WAV {
	n := w.Medir()
	if n.Silencio {
		return w.GananciaDB(0)
	}
	return w.GananciaDB(objetivoDBFS - n.PicoDBFS)
}

// Escribir escribe WAV PCM 16 bits.
func (w *WAV) Escribir(out io.Writer) error {
	datos := make([]byte, 2*len(w.Muestras))
	for i, m := range w.Muestras {
		v := int16(math.Round(math.Max(-1, math.Min(1, m)) * 32767))
		binary.LittleEndian.PutUint16(datos[2*i:], uint16(v))
	}
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	binary.Write(&buf, binary.LittleEndian, uint32(36+len(datos)))
	buf.WriteString("WAVEfmt ")
	binary.Write(&buf, binary.LittleEndian, uint32(16))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(w.Canales))
	binary.Write(&buf, binary.LittleEndian, uint32(w.Frecuencia))
	binary.Write(&buf, binary.LittleEndian, uint32(w.Frecuencia*w.Canales*2))
	binary.Write(&buf, binary.LittleEndian, uint16(w.Canales*2))
	binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	binary.Write(&buf, binary.LittleEndian, uint32(len(datos)))
	buf.Write(datos)
	_, err := out.Write(buf.Bytes())
	return err
}

// Bytes devuelve el WAV 16 bits en memoria.
func (w *WAV) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	err := w.Escribir(&buf)
	return buf.Bytes(), err
}

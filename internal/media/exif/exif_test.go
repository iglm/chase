package exif

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

// Construye un JPEG mínimo con APP1/Exif (TIFF little-endian) de fixture:
// marca/modelo, orientación, fecha original, ISO, exposición y GPS
// (Sevilla, Valle: aprox. 4.27 N, -75.93). Sin datos reales de nadie.
func jpegConExif() []byte {
	// Datos externos (fuera de los IFD), se colocan tras los tres IFD.
	// Layout: cabecera 8 | IFD0 (6 entradas) | ExifIFD (4) | GPSIFD (5) | datos
	tamIFD := func(n int) int { return 2 + n*12 + 4 }
	offIFD0 := 8
	offExif := offIFD0 + tamIFD(6)
	offGPS := offExif + tamIFD(4)
	offDatos := offGPS + tamIFD(5)

	var datos bytes.Buffer
	offsetDe := map[string]int{}
	agregar := func(nombre string, b []byte) {
		offsetDe[nombre] = offDatos + datos.Len()
		datos.Write(b)
		if datos.Len()%2 == 1 {
			datos.WriteByte(0)
		}
	}
	ascii := func(s string) []byte { return append([]byte(s), 0) }
	racional := func(num, den uint32) []byte {
		b := make([]byte, 8)
		binary.LittleEndian.PutUint32(b, num)
		binary.LittleEndian.PutUint32(b[4:], den)
		return b
	}
	agregar("marca", ascii("FixtureCam"))
	agregar("modelo", ascii("Modelo X1"))
	agregar("fecha", ascii("2026:12:20 10:30:00"))
	agregar("exposicion", racional(1, 125))
	agregar("apertura", racional(28, 10))
	lat := append(append(racional(4, 1), racional(16, 1)...), racional(1200, 100)...)
	lon := append(append(racional(75, 1), racional(55, 1)...), racional(4800, 100)...)
	agregar("lat", lat)
	agregar("lon", lon)
	agregar("alt", racional(1612, 1))

	entrada := func(buf *bytes.Buffer, tag, tipo uint16, count uint32, valor uint32) {
		binary.Write(buf, binary.LittleEndian, tag)
		binary.Write(buf, binary.LittleEndian, tipo)
		binary.Write(buf, binary.LittleEndian, count)
		binary.Write(buf, binary.LittleEndian, valor)
	}
	var tiff bytes.Buffer
	tiff.WriteString("II")
	binary.Write(&tiff, binary.LittleEndian, uint16(42))
	binary.Write(&tiff, binary.LittleEndian, uint32(offIFD0))
	// IFD0
	binary.Write(&tiff, binary.LittleEndian, uint16(6))
	entrada(&tiff, 0x010F, 2, 11, uint32(offsetDe["marca"]))
	entrada(&tiff, 0x0110, 2, 10, uint32(offsetDe["modelo"]))
	entrada(&tiff, 0x0112, 3, 1, 1) // orientación
	entrada(&tiff, 0x0132, 2, 20, uint32(offsetDe["fecha"]))
	entrada(&tiff, 0x8769, 4, 1, uint32(offExif))
	entrada(&tiff, 0x8825, 4, 1, uint32(offGPS))
	binary.Write(&tiff, binary.LittleEndian, uint32(0))
	// ExifIFD
	binary.Write(&tiff, binary.LittleEndian, uint16(4))
	entrada(&tiff, 0x9003, 2, 20, uint32(offsetDe["fecha"]))
	entrada(&tiff, 0x8827, 3, 1, 200) // ISO
	entrada(&tiff, 0x829A, 5, 1, uint32(offsetDe["exposicion"]))
	entrada(&tiff, 0x829D, 5, 1, uint32(offsetDe["apertura"]))
	binary.Write(&tiff, binary.LittleEndian, uint32(0))
	// GPSIFD: latRef "N", lat, lonRef "W", lon, alt
	binary.Write(&tiff, binary.LittleEndian, uint16(5))
	entrada(&tiff, 1, 2, 2, uint32('N'))
	entrada(&tiff, 2, 5, 3, uint32(offsetDe["lat"]))
	entrada(&tiff, 3, 2, 2, uint32('W'))
	entrada(&tiff, 4, 5, 3, uint32(offsetDe["lon"]))
	entrada(&tiff, 6, 5, 1, uint32(offsetDe["alt"]))
	binary.Write(&tiff, binary.LittleEndian, uint32(0))
	tiff.Write(datos.Bytes())

	var jpg bytes.Buffer
	jpg.Write([]byte{0xFF, 0xD8, 0xFF, 0xE1})
	binary.Write(&jpg, binary.BigEndian, uint16(tiff.Len()+8))
	jpg.WriteString("Exif\x00\x00")
	jpg.Write(tiff.Bytes())
	jpg.Write([]byte{0xFF, 0xD9})
	return jpg.Bytes()
}

func TestLeerExif(t *testing.T) {
	d, err := Leer(jpegConExif())
	if err != nil {
		t.Fatal(err)
	}
	if d.Marca != "FixtureCam" || d.Modelo != "Modelo X1" || d.Orientacion != 1 || d.ISO != 200 {
		t.Fatalf("datos %+v", d)
	}
	if d.FechaHora.Year() != 2026 || d.FechaHora.Month() != 12 || d.FechaHora.Day() != 20 {
		t.Fatalf("fecha %v", d.FechaHora)
	}
	if math.Abs(d.ExposicionS-0.008) > 1e-9 || math.Abs(d.AperturaF-2.8) > 1e-9 {
		t.Fatalf("exposición %v apertura %v", d.ExposicionS, d.AperturaF)
	}
	latEsperada := 4 + 16.0/60 + 12.0/3600
	lonEsperada := -(75 + 55.0/60 + 48.0/3600)
	if !d.TieneGPS || math.Abs(d.Latitud-latEsperada) > 1e-9 || math.Abs(d.Longitud-lonEsperada) > 1e-9 {
		t.Fatalf("GPS %v %v", d.Latitud, d.Longitud)
	}
	if !d.TieneAltitud || d.AltitudM != 1612 {
		t.Fatalf("altitud %v", d.AltitudM)
	}
	if _, err := Leer([]byte{0xFF, 0xD8, 0xFF, 0xD9}); err == nil {
		t.Fatal("JPEG sin EXIF debe dar error declarado")
	}
	if _, err := Leer([]byte("no es imagen")); err == nil {
		t.Fatal("formato desconocido debe dar error")
	}
}

package etiquetas

import (
	"bytes"
	"strings"
	"testing"
)

func TestMatrizQRSintetica(t *testing.T) {
	mod, version, err := MatrizQR("HELLO")
	if err != nil || version != 1 || len(mod) != 21 {
		t.Fatalf("v=%d tamaño=%d err=%v", version, len(mod), err)
	}
	// Patrón buscador superior izquierdo: borde oscuro, anillo claro, centro 3x3.
	if !mod[0][0] || !mod[0][6] || mod[1][1] || !mod[3][3] || mod[0][7] {
		t.Fatal("buscador TL incorrecto")
	}
	// Módulo oscuro siempre en (8, size-8).
	if !mod[len(mod)-8][8] {
		t.Fatal("módulo oscuro ausente")
	}
	// Temporización fila 6 alterna empezando oscuro.
	if !mod[6][8] || mod[6][9] || !mod[6][10] {
		t.Fatal("temporización incorrecta")
	}
	// Info de formato EC M máscara 0: bits conocidos 0x5412 ^ BCH.
	// Primera copia: posiciones (8,0..5) = bits 0..5 de 0x... se verifica
	// contra el valor calculado a mano: datos 00000, resto BCH de
	// 00000<<10 con generador 0x537 = 0 -> formato = 0x5412.
	// bit0 de 0x5412 = 0, bit1 = 1, bit4 = 1.
	if mod[0][8] != false || mod[1][8] != true || mod[4][8] != true {
		t.Fatalf("formato: %v %v %v", mod[0][8], mod[1][8], mod[4][8])
	}
	// Determinista y sensible al contenido.
	mod2, _, _ := MatrizQR("HELLO")
	otro, _, _ := MatrizQR("HELLO!")
	iguales, difiere := true, false
	for y := range mod {
		for x := range mod[y] {
			if mod[y][x] != mod2[y][x] {
				iguales = false
			}
			if mod[y][x] != otro[y][x] {
				difiere = true
			}
		}
	}
	if !iguales || !difiere {
		t.Fatal("QR debe ser determinista y cambiar con el texto")
	}
	// Capacidades M byte: v1=14, v4=62.
	if CapacidadBytesQR(1) != 14 || CapacidadBytesQR(4) != 62 {
		t.Fatalf("capacidades %d %d", CapacidadBytesQR(1), CapacidadBytesQR(4))
	}
	if _, _, err := MatrizQR(strings.Repeat("x", 63)); err == nil {
		t.Fatal("texto que no cabe en v4-M debe fallar declarado")
	}
	svg, err := QRSVG("CHASE1|L1|Finca|venta|2026-02-20|0123456789abcdef", 4)
	if err != nil || !strings.HasPrefix(svg, "<svg") || strings.Contains(svg, "http://www.w3.org") == false {
		t.Fatalf("svg: err=%v", err)
	}
}

func TestEscPosEIPP(t *testing.T) {
	b, err := EtiquetaLote("LOTE L1", []string{"Café pergamino", "100 kg"}, "CHASE1|L1|F|venta|2026-02-20|0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte{0x1B, 0x40}) {
		t.Fatal("ESC/POS debe iniciar con ESC @")
	}
	if !bytes.Contains(b, []byte{0x1D, 0x28, 0x6B}) || !bytes.Contains(b, []byte("CHASE1|L1")) {
		t.Fatal("QR nativo GS ( k ausente")
	}
	if !bytes.HasSuffix(b, []byte{0x1D, 0x56, 0x42, 0}) {
		t.Fatal("corte final ausente")
	}
	ipp, err := PeticionIPPPrintJob("ipp://impresora.local/ipp/print", "etiqueta", "application/octet-stream", 7, b)
	if err != nil {
		t.Fatal(err)
	}
	if ipp[0] != 1 || ipp[1] != 1 || ipp[2] != 0 || ipp[3] != 2 {
		t.Fatalf("cabecera IPP: % x", ipp[:4])
	}
	if !bytes.Contains(ipp, []byte("printer-uri")) || !bytes.HasSuffix(ipp, b) {
		t.Fatal("IPP sin atributos o sin documento al final")
	}
	resp, err := ParsearRespuestaIPP([]byte{1, 1, 0, 0, 0, 0, 0, 7, 0x03})
	if err != nil || resp.Estado != 0 || resp.RequestID != 7 {
		t.Fatalf("respuesta IPP: %+v", resp)
	}
	campos, esChase, err := ParsearTextoQR("CHASE1|L1|F|venta|2026-02-20|0123456789abcdef")
	if err != nil || !esChase || len(campos) != 6 {
		t.Fatalf("parseo QR: %v %v %v", campos, esChase, err)
	}
}

// Síndrome cero: datos+ECC de cada bloque es divisible por el generador,
// es decir, recalcular ECC sobre datos+ECC da cero (paridad Reed-Solomon).
func TestQRSindromeCero(t *testing.T) {
	for _, texto := range []string{"A", "HELLO WORLD", "CHASE1|L1|Finca|venta|2026-02-20|0123456789abcdef"} {
		mod, version, err := MatrizQR(texto)
		if err != nil || len(mod) != 17+4*version {
			t.Fatalf("%q v=%d err=%v", texto, version, err)
		}
		cw, err := codewordsQR(texto, version)
		if err != nil {
			t.Fatal(err)
		}
		spec := qrSpecs[version]
		dataCW := spec.totalCW - spec.ecPorBloque*spec.bloques
		porBloque := dataCW / spec.bloques
		for b := 0; b < spec.bloques; b++ {
			var bloque []byte
			for i := 0; i < porBloque; i++ {
				bloque = append(bloque, cw[i*spec.bloques+b])
			}
			var ecc []byte
			for i := 0; i < spec.ecPorBloque; i++ {
				ecc = append(ecc, cw[dataCW+i*spec.bloques+b])
			}
			if got := reedSolomonECC(bloque, spec.ecPorBloque); !bytes.Equal(got, ecc) {
				t.Fatalf("%q bloque %d ECC no coincide", texto, b)
			}
			// Un byte alterado cambia el ECC (detectable).
			bloque[0] ^= 0xFF
			if bytes.Equal(reedSolomonECC(bloque, spec.ecPorBloque), ecc) {
				t.Fatalf("%q alteración no detectada", texto)
			}
		}
	}
}

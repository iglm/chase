package qr

import (
	"strings"
	"testing"
)

func TestCapacidades(t *testing.T) {
	esperadas := map[int]int{1: 14, 2: 26, 3: 42, 4: 62, 5: 84, 6: 106, 7: 122, 8: 152, 9: 180, 10: 213}
	for v, c := range esperadas {
		if CapacidadBytesM(v) != c {
			t.Fatalf("v%d capacidad %d != %d", v, CapacidadBytesM(v), c)
		}
	}
}

func TestGenerarYEstructura(t *testing.T) {
	m, err := Generar("https://lucasmateo.cloud")
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != 2 || m.Tamano() != 25 {
		t.Fatalf("versión %d tamaño %d", m.Version, m.Tamano())
	}
	// Buscador superior izquierdo: esquina y centro oscuros, anillo claro.
	if !m.Modulos[0][0] || !m.Modulos[3][3] || m.Modulos[1][1] {
		t.Fatal("patrón buscador incorrecto")
	}
	// Formato M/máscara0 = 101010000010010 (tabla ISO 18004).
	esperado := "101010000010010"
	var obtenido strings.Builder
	for i := 0; i <= 5; i++ {
		obtenido.WriteByte(bitChar(m.Modulos[8][i]))
	}
	obtenido.WriteByte(bitChar(m.Modulos[8][7]))
	obtenido.WriteByte(bitChar(m.Modulos[8][8]))
	obtenido.WriteByte(bitChar(m.Modulos[7][8]))
	for i := 9; i < 15; i++ {
		obtenido.WriteByte(bitChar(m.Modulos[14-i][8]))
	}
	// obtenido trae bits 0..14 en orden; esperado está MSB primero.
	if reverso(obtenido.String()) != esperado {
		t.Fatalf("formato %s != %s", reverso(obtenido.String()), esperado)
	}
	if _, err := Generar(strings.Repeat("x", 214)); err == nil {
		t.Fatal("214 bytes deben superar v10-M")
	}
	grande, err := Generar(strings.Repeat("á", 100)) // 200 bytes UTF-8 -> v10
	if err != nil || grande.Version != 10 || grande.Tamano() != 57 {
		t.Fatalf("v10: %+v err=%v", grande, err)
	}
	img := m.Imagen(4, 4)
	if img.Bounds().Dx() != (25+8)*4 {
		t.Fatalf("imagen QR %v", img.Bounds())
	}
}

func bitChar(b bool) byte {
	if b {
		return '1'
	}
	return '0'
}
func reverso(s string) string {
	r := []byte(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Síndrome cero: datos+ECC evaluado en alfa^0..alfa^(n-1) debe dar 0.
func TestReedSolomonSindrome(t *testing.T) {
	datos := []byte("CHASE-OLEADA3-QR")
	for _, n := range []int{10, 16, 18, 26} {
		ecc := reedSolomon(datos, n)
		cw := append(append([]byte{}, datos...), ecc...)
		for i := 0; i < n; i++ {
			var suma byte
			for j, c := range cw {
				exp := i * (len(cw) - 1 - j)
				suma ^= gfMul(c, gfExp[exp%255])
			}
			if suma != 0 {
				t.Fatalf("n=%d síndrome[%d]=%d != 0", n, i, suma)
			}
		}
	}
}

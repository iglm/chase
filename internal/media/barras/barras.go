// Paquete barras: capacidad 82. Códigos de barras propios (sin
// dependencias): Code 128 (conjuntos B y C), EAN-13 y EAN-8 con
// dígito de control. Render a imagen con zona tranquila.
// Fuera de alcance declarado: lectura desde foto, Code 39, UPC-A
// (equivalente a EAN-13 con 0 inicial), ITF, DataMatrix.
package barras

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

// Codigo: barras como módulos (true = barra), sin zona tranquila.
type Codigo struct {
	Texto   string // texto codificado (con dígito de control en EAN)
	Modulos []bool
}

// Patrones Code 128: anchos barra/espacio alternos, valores 0..106.
var patrones128 = []string{
	"212222", "222122", "222221", "121223", "121322", "131222", "122213", "122312",
	"132212", "221213", "221312", "231212", "112232", "122132", "122231", "113222",
	"123122", "123221", "223211", "221132", "221231", "213212", "223112", "312131",
	"311222", "321122", "321221", "312212", "322112", "322211", "212123", "212321",
	"232121", "111323", "131123", "131321", "112313", "132113", "132311", "211313",
	"231113", "231311", "112133", "112331", "132131", "113123", "113321", "133121",
	"313121", "211331", "231131", "213113", "213311", "213131", "311123", "311321",
	"331121", "312113", "312311", "332111", "314111", "221411", "431111", "111224",
	"111422", "121124", "121421", "141122", "141221", "112214", "112412", "122114",
	"122411", "142112", "142211", "241211", "221114", "413111", "241112", "134111",
	"111242", "121142", "121241", "114212", "124112", "124211", "411212", "421112",
	"421211", "212141", "214121", "412121", "111143", "111341", "131141", "114113",
	"114311", "411113", "411311", "113141", "114131", "311141", "411131", "211412",
	"211214", "211232", "2331112",
}

func expandir128(valores []int) []bool {
	var out []bool
	for _, v := range valores {
		barra := true
		for _, c := range patrones128[v] {
			for i := 0; i < int(c-'0'); i++ {
				out = append(out, barra)
			}
			barra = !barra
		}
	}
	return out
}

// Code128 codifica ASCII imprimible (32-126). Si todo son dígitos en
// cantidad par usa el conjunto C (mitad de ancho); si no, el B.
func Code128(texto string) (*Codigo, error) {
	if texto == "" {
		return nil, fmt.Errorf("barras: texto vacío")
	}
	soloDigitos := true
	for _, c := range texto {
		if c < '0' || c > '9' {
			soloDigitos = false
		}
		if c < 32 || c > 126 {
			return nil, fmt.Errorf("barras: Code128 solo ASCII imprimible, no %q", c)
		}
	}
	var valores []int
	if soloDigitos && len(texto)%2 == 0 {
		valores = append(valores, 105) // Start C
		for i := 0; i < len(texto); i += 2 {
			valores = append(valores, int(texto[i]-'0')*10+int(texto[i+1]-'0'))
		}
	} else {
		valores = append(valores, 104) // Start B
		for _, c := range texto {
			valores = append(valores, int(c)-32)
		}
	}
	suma := valores[0]
	for i, v := range valores[1:] {
		suma += (i + 1) * v
	}
	valores = append(valores, suma%103, 106) // control + stop
	return &Codigo{Texto: texto, Modulos: expandir128(valores)}, nil
}

// DigitoControlEAN calcula el dígito de control de 12 (EAN-13) o 7 (EAN-8) dígitos.
func DigitoControlEAN(digitos string) (int, error) {
	if len(digitos) != 12 && len(digitos) != 7 {
		return 0, fmt.Errorf("barras: se esperan 12 o 7 dígitos, llegaron %d", len(digitos))
	}
	suma := 0
	for i, c := range digitos {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("barras: no es dígito %q", c)
		}
		peso := 1
		// Desde la derecha (sin control): posiciones impares pesan 3.
		if (len(digitos)-i)%2 == 1 {
			peso = 3
		}
		suma += int(c-'0') * peso
	}
	return (10 - suma%10) % 10, nil
}

var eanL = []string{"0001101", "0011001", "0010011", "0111101", "0100011", "0110001", "0101111", "0111011", "0110111", "0001011"}
var eanG = []string{"0100111", "0110011", "0011011", "0100001", "0011101", "0111001", "0000101", "0010001", "0001001", "0010111"}
var eanR = []string{"1110010", "1100110", "1101100", "1000010", "1011100", "1001110", "1010000", "1000100", "1001000", "1110100"}
var eanParidad = []string{"LLLLLL", "LLGLGG", "LLGGLG", "LLGGGL", "LGLLGG", "LGGLLG", "LGGGLL", "LGLGLG", "LGLGGL", "LGGLGL"}

func bitsDe(s string, out *[]bool) {
	for _, c := range s {
		*out = append(*out, c == '1')
	}
}

// EAN13 acepta 12 dígitos (añade control) o 13 (lo verifica).
func EAN13(digitos string) (*Codigo, error) {
	if len(digitos) == 12 {
		ctrl, err := DigitoControlEAN(digitos)
		if err != nil {
			return nil, err
		}
		digitos += string(rune('0' + ctrl))
	}
	if len(digitos) != 13 {
		return nil, fmt.Errorf("barras: EAN-13 espera 12 o 13 dígitos")
	}
	ctrl, err := DigitoControlEAN(digitos[:12])
	if err != nil {
		return nil, err
	}
	if int(digitos[12]-'0') != ctrl {
		return nil, fmt.Errorf("barras: dígito de control EAN-13 inválido (esperado %d)", ctrl)
	}
	var mod []bool
	bitsDe("101", &mod)
	paridad := eanParidad[digitos[0]-'0']
	for i := 1; i <= 6; i++ {
		d := digitos[i] - '0'
		if paridad[i-1] == 'L' {
			bitsDe(eanL[d], &mod)
		} else {
			bitsDe(eanG[d], &mod)
		}
	}
	bitsDe("01010", &mod)
	for i := 7; i <= 12; i++ {
		bitsDe(eanR[digitos[i]-'0'], &mod)
	}
	bitsDe("101", &mod)
	return &Codigo{Texto: digitos, Modulos: mod}, nil
}

// EAN8 acepta 7 dígitos (añade control) o 8 (lo verifica).
func EAN8(digitos string) (*Codigo, error) {
	if len(digitos) == 7 {
		ctrl, err := DigitoControlEAN(digitos)
		if err != nil {
			return nil, err
		}
		digitos += string(rune('0' + ctrl))
	}
	if len(digitos) != 8 {
		return nil, fmt.Errorf("barras: EAN-8 espera 7 o 8 dígitos")
	}
	ctrl, err := DigitoControlEAN(digitos[:7])
	if err != nil {
		return nil, err
	}
	if int(digitos[7]-'0') != ctrl {
		return nil, fmt.Errorf("barras: dígito de control EAN-8 inválido (esperado %d)", ctrl)
	}
	var mod []bool
	bitsDe("101", &mod)
	for i := 0; i < 4; i++ {
		bitsDe(eanL[digitos[i]-'0'], &mod)
	}
	bitsDe("01010", &mod)
	for i := 4; i < 8; i++ {
		bitsDe(eanR[digitos[i]-'0'], &mod)
	}
	bitsDe("101", &mod)
	return &Codigo{Texto: digitos, Modulos: mod}, nil
}

// Imagen renderiza barras: anchoModulo px por módulo, alto px, zona tranquila en módulos.
func (c *Codigo) Imagen(anchoModulo, alto, zonaTranquila int) image.Image {
	if anchoModulo <= 0 {
		anchoModulo = 2
	}
	if alto <= 0 {
		alto = 60
	}
	if zonaTranquila < 0 {
		zonaTranquila = 10
	}
	ancho := (len(c.Modulos) + 2*zonaTranquila) * anchoModulo
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			mi := x/anchoModulo - zonaTranquila
			col := color.White
			if mi >= 0 && mi < len(c.Modulos) && c.Modulos[mi] {
				col = color.Black
			}
			img.Set(x, y, col)
		}
	}
	return img
}

// Patron devuelve los módulos como cadena de '1'/'0' (auditoría/pruebas).
func (c *Codigo) Patron() string {
	var b strings.Builder
	for _, m := range c.Modulos {
		if m {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	return b.String()
}

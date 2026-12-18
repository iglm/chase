package datos

import (
	"fmt"
	"strconv"
	"strings"
)

// NumeroCO lee 9.500 como 9500 y 1.234,56 como 1234.56.
func NumeroCO(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "$"))
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else {
		p := strings.Split(s, ".")
		if len(p) == 2 && len(p[1]) == 3 {
			s = p[0] + p[1]
		} else if len(p) > 2 {
			s = strings.Join(p, "")
		}
	}
	return strconv.ParseFloat(s, 64)
}

type Fila struct {
	Lote          string
	Kilos, Precio float64
}

func Valor(filas []Fila, filtro string) (total float64, kilos float64, sucias int) {
	for _, f := range filas {
		if filtro != "" && f.Lote != filtro {
			continue
		}
		kilos += f.Kilos
		total += f.Kilos * f.Precio
	}
	return
}
func ParseCSVCO(lineas []string) ([]Fila, []string) {
	var filas []Fila
	var sucias []string
	for i, l := range lineas {
		if i == 0 || strings.TrimSpace(l) == "" {
			continue
		}
		c := strings.Split(l, ";")
		if len(c) < 3 {
			sucias = append(sucias, fmt.Sprintf("línea %d", i+1))
			continue
		}
		k, e1 := NumeroCO(c[1])
		p, e2 := NumeroCO(c[2])
		if e1 != nil || e2 != nil {
			sucias = append(sucias, fmt.Sprintf("línea %d", i+1))
			continue
		}
		filas = append(filas, Fila{c[0], k, p})
	}
	return filas, sucias
}

// Package xref verifica referencias cruzadas capítulo/figura/tabla/ecuación:
// citadas sin definir, definidas sin citar, definiciones duplicadas y huecos
// de numeración. No estaba contemplado (la lista no audita estructura interna
// de manuscritos). Caso de uso: tras reordenar capítulos de un libro, cazar
// que el texto cite la Figura 4.2 que ya no existe o que falte la Tabla 3.
package xref

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Hallazgo struct {
	Tipo    string // citada-no-definida | definida-no-citada | definicion-duplicada | hueco-numeracion
	Detalle string
}

var (
	// Definición: línea que empieza por la etiqueta seguida de . o :
	reDef = regexp.MustCompile(`(?im)^\s*(?:#+\s*)?(cap[ií]tulo|figura|tabla|ecuaci[oó]n)\s+(\d+(?:\.\d+)?)\s*[.:]`)
	// Cita: cualquier otra mención.
	reCita = regexp.MustCompile(`(?i)\b(cap[ií]tulo|figura|tabla|ecuaci[oó]n)\s+(\d+(?:\.\d+)?)\b`)
)

func normalizar(tipo, num string) string {
	tipo = strings.ToLower(tipo)
	tipo = strings.NewReplacer("í", "i", "ó", "o").Replace(tipo)
	return tipo + " " + num
}

// Analizar devuelve hallazgos ordenados por tipo y etiqueta.
func Analizar(texto string) []Hallazgo {
	definidas := map[string]int{}
	lineasDef := map[string]bool{} // "linea|clave" para no contar la definición como cita
	lineas := strings.Split(texto, "\n")
	for i, l := range lineas {
		if m := reDef.FindStringSubmatch(l); m != nil {
			clave := normalizar(m[1], m[2])
			definidas[clave]++
			lineasDef[fmt.Sprintf("%d|%s", i, clave)] = true
		}
	}
	citadas := map[string]int{}
	for i, l := range lineas {
		for _, m := range reCita.FindAllStringSubmatch(l, -1) {
			clave := normalizar(m[1], m[2])
			if lineasDef[fmt.Sprintf("%d|%s", i, clave)] {
				continue
			}
			citadas[clave]++
		}
	}
	var out []Hallazgo
	for clave := range citadas {
		if definidas[clave] == 0 {
			out = append(out, Hallazgo{"citada-no-definida", clave + " se cita pero no está definida"})
		}
	}
	for clave, n := range definidas {
		if citadas[clave] == 0 {
			out = append(out, Hallazgo{"definida-no-citada", clave + " está definida y nunca se cita"})
		}
		if n > 1 {
			out = append(out, Hallazgo{"definicion-duplicada", fmt.Sprintf("%s definida %d veces", clave, n)})
		}
	}
	out = append(out, huecos(definidas)...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tipo != out[j].Tipo {
			return out[i].Tipo < out[j].Tipo
		}
		return out[i].Detalle < out[j].Detalle
	})
	return out
}

// huecos: numeración entera simple por tipo (Figura 1,2,4 -> falta 3) y
// subnumeración por capítulo (Figura 2.1, 2.3 -> falta 2.2).
func huecos(definidas map[string]int) []Hallazgo {
	grupos := map[string]map[int]bool{}
	for clave := range definidas {
		partes := strings.SplitN(clave, " ", 2)
		num := partes[1]
		if i := strings.LastIndex(num, "."); i >= 0 {
			grupo := partes[0] + " " + num[:i] + "."
			n, _ := strconv.Atoi(num[i+1:])
			if grupos[grupo] == nil {
				grupos[grupo] = map[int]bool{}
			}
			grupos[grupo][n] = true
		} else {
			n, _ := strconv.Atoi(num)
			grupo := partes[0] + " "
			if grupos[grupo] == nil {
				grupos[grupo] = map[int]bool{}
			}
			grupos[grupo][n] = true
		}
	}
	var out []Hallazgo
	for grupo, nums := range grupos {
		max := 0
		for n := range nums {
			if n > max {
				max = n
			}
		}
		for n := 1; n <= max; n++ {
			if !nums[n] {
				out = append(out, Hallazgo{"hueco-numeracion",
					fmt.Sprintf("falta %s%d en la numeración", grupo, n)})
			}
		}
	}
	return out
}

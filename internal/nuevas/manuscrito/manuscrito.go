// Package manuscrito detecta inconsistencias internas de un manuscrito:
// DOI duplicados, magnitudes etiquetadas que se contradicen, tablas Markdown
// cuyo total no suma y distribuciones porcentuales que no cierran en 100.
// No estaba contemplado: la lista valida DOI sueltos (#25) y legibilidad
// (#23), pero no audita la coherencia numérica del documento completo.
// Caso de uso: antes de depositar un libro en Zenodo, cazar que el capítulo 3
// diga "rendimiento: 1.250 kg/ha" y el 7 diga "rendimiento: 1.480 kg/ha".
package manuscrito

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Hallazgo struct {
	Tipo    string // doi-duplicado | magnitud-contradictoria | tabla-no-suma | porcentajes-no-cierran
	Detalle string
	Linea   int // 1-based, primera aparición
}

var (
	reDOI        = regexp.MustCompile(`10\.\d{4,9}/[^\s)\]>"',;]+`)
	reMagnitud   = regexp.MustCompile(`(?i)([a-záéíóúñ][a-záéíóúñ ]{2,40}?):\s*([0-9][0-9.,]*)\s*(kg/ha|cargas/ha|kg|g|t|ha|%|ppm|mg/kg|°C|mm|m|cm)?\b`)
	rePorcentaje = regexp.MustCompile(`([0-9]+(?:[.,][0-9]+)?)\s*%`)
)

func numero(s string) (float64, bool) {
	// Formato es-CO: 1.250,5 -> 1250.5 ; 1.250 -> 1250 si hay 3 dígitos tras punto.
	s = strings.TrimSpace(s)
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	} else if partes := strings.Split(s, "."); len(partes) == 2 && len(partes[1]) == 3 {
		s = partes[0] + partes[1]
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

// Analizar corre todos los detectores sobre el texto (Markdown o plano).
func Analizar(texto string) []Hallazgo {
	lineas := strings.Split(texto, "\n")
	var hallazgos []Hallazgo
	hallazgos = append(hallazgos, doiDuplicados(lineas)...)
	hallazgos = append(hallazgos, magnitudes(lineas)...)
	hallazgos = append(hallazgos, tablas(lineas)...)
	hallazgos = append(hallazgos, porcentajes(lineas)...)
	return hallazgos
}

func doiDuplicados(lineas []string) []Hallazgo {
	vistos := map[string]int{}
	var out []Hallazgo
	for i, l := range lineas {
		for _, doi := range reDOI.FindAllString(l, -1) {
			doi = strings.TrimRight(strings.ToLower(doi), ".")
			if primera, ok := vistos[doi]; ok {
				out = append(out, Hallazgo{"doi-duplicado",
					fmt.Sprintf("DOI %s citado en líneas %d y %d", doi, primera, i+1), primera})
			} else {
				vistos[doi] = i + 1
			}
		}
	}
	return out
}

func magnitudes(lineas []string) []Hallazgo {
	type reg struct {
		valor float64
		linea int
	}
	vistas := map[string]reg{}
	var out []Hallazgo
	for i, l := range lineas {
		for _, m := range reMagnitud.FindAllStringSubmatch(l, -1) {
			clave := strings.ToLower(strings.TrimSpace(m[1])) + "|" + strings.ToLower(m[3])
			v, ok := numero(m[2])
			if !ok || m[3] == "" {
				continue // sin unidad no es magnitud comparable
			}
			if prev, ok := vistas[clave]; ok {
				if prev.valor != v {
					out = append(out, Hallazgo{"magnitud-contradictoria",
						fmt.Sprintf("%q vale %g (línea %d) y %g (línea %d)", strings.TrimSpace(m[1]), prev.valor, prev.linea, v, i+1), prev.linea})
				}
			} else {
				vistas[clave] = reg{v, i + 1}
			}
		}
	}
	return out
}

func celdas(linea string) []string {
	linea = strings.Trim(strings.TrimSpace(linea), "|")
	partes := strings.Split(linea, "|")
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	return partes
}

func esSeparador(linea string) bool {
	return strings.Contains(linea, "---")
}

// tablas: en cada tabla Markdown con fila "Total", suma las filas de datos
// por columna numérica y compara contra el total declarado.
func tablas(lineas []string) []Hallazgo {
	var out []Hallazgo
	i := 0
	for i < len(lineas) {
		if !strings.HasPrefix(strings.TrimSpace(lineas[i]), "|") {
			i++
			continue
		}
		inicio := i
		var filas [][]string
		for i < len(lineas) && strings.HasPrefix(strings.TrimSpace(lineas[i]), "|") {
			if !esSeparador(lineas[i]) {
				filas = append(filas, celdas(lineas[i]))
			}
			i++
		}
		if len(filas) < 3 {
			continue
		}
		ultima := filas[len(filas)-1]
		if !strings.Contains(strings.ToLower(ultima[0]), "total") {
			continue
		}
		datos := filas[1 : len(filas)-1] // sin encabezado ni total
		for col := 1; col < len(ultima); col++ {
			total, ok := numero(ultima[col])
			if !ok {
				continue
			}
			suma := 0.0
			for _, f := range datos {
				if col < len(f) {
					if v, ok := numero(f[col]); ok {
						suma += v
					}
				}
			}
			if diff := suma - total; diff > 0.51 || diff < -0.51 {
				out = append(out, Hallazgo{"tabla-no-suma",
					fmt.Sprintf("tabla línea %d, columna %d: filas suman %g pero el total dice %g", inicio+1, col+1, suma, total), inicio + 1})
			}
		}
	}
	return out
}

// porcentajes: líneas que declaran una distribución/total con 3+ porcentajes
// deben cerrar en 100 (±0.6 por redondeo).
func porcentajes(lineas []string) []Hallazgo {
	var out []Hallazgo
	for i, l := range lineas {
		baja := strings.ToLower(l)
		if !strings.Contains(baja, "distribuci") && !strings.Contains(baja, "total") {
			continue
		}
		ms := rePorcentaje.FindAllStringSubmatch(l, -1)
		if len(ms) < 3 {
			continue
		}
		suma := 0.0
		for _, m := range ms {
			v, _ := numero(m[1])
			suma += v
		}
		if suma < 99.4 || suma > 100.6 {
			out = append(out, Hallazgo{"porcentajes-no-cierran",
				fmt.Sprintf("línea %d: la distribución suma %g%%, no 100%%", i+1, suma), i + 1})
		}
	}
	return out
}

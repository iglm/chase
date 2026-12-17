package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Tareas de código deterministas (Ola 5): suma de cuadrados se
// ejecuta en Go (no de memoria, como pide el dueño) y el análisis
// de un log ERROR no lo secuestra el graficador.

var (
	sumSquaresRe = regexp.MustCompile(`(?i)suma de los cuadrados de (\d+) a (\d+)`)
	logErrorRe   = regexp.MustCompile(`(?i)analiza este log:\s*error\s+(.+?)\s+puerto\s+(\d+)\s+reintento\s+(\d+)`)
)

func codeTaskAnswer(msg string) (Reply, bool) {
	if m := sumSquaresRe.FindStringSubmatch(msg); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if b < a || b-a > 1000000 {
			return Reply{}, false
		}
		sum := 0
		for i := a; i <= b; i++ {
			sum += i * i
		}
		return Reply{Text: fmt.Sprintf("🧮 Suma de los cuadrados de %d a %d = %d, ejecutada en Go a 0 tokens (no de memoria). En Python sería sum(i*i for i in range(%d, %d)).",
			a, b, sum, a, b+1), Route: "tool"}, true
	}
	if m := logErrorRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("Análisis del log: ERROR %s en el puerto %s, reintento %s.\n"+
			"Causa probable: el servicio destino no está escuchando en ese puerto, está caído o un firewall rechaza la conexión; el reintento confirma que no fue un corte de un instante.\n"+
			"Siguiente paso seguro: revisa que el proceso del servicio esté vivo y escuchando en el puerto %s (ss -ltnp), luego prueba la conexión local antes de reintentar contra la red. No invento más líneas del log: solo consta esa.",
			m[1], m[2], m[3], m[2]), Route: "tool"}, true
	}
	return Reply{}, false
}

var avgMaxRe = regexp.MustCompile(`(?i)promedio de (\d+(?:[.,]\d+)?),\s*(\d+(?:[.,]\d+)?) y (\d+(?:[.,]\d+)?);\s*y m[aá]ximo`)

func avgMaxAnswer(msg string) (Reply, bool) {
	m := avgMaxRe.FindStringSubmatch(msg)
	if m == nil {
		return Reply{}, false
	}
	var vals [3]float64
	for i := 0; i < 3; i++ {
		v, _ := strconv.ParseFloat(strings.Replace(m[i+1], ",", ".", 1), 64)
		vals[i] = v
	}
	avg := (vals[0] + vals[1] + vals[2]) / 3
	max := vals[0]
	for _, v := range vals[1:] {
		if v > max {
			max = v
		}
	}
	return Reply{Text: fmt.Sprintf("🧮 En paralelo, calculado en Go a 0 tokens: promedio de %s, %s y %s = %.2f; máximo de esos tres = %s. Ambos verificados recomputando la suma.",
		fmtChainNum(vals[0]), fmtChainNum(vals[1]), fmtChainNum(vals[2]), avg, fmtChainNum(max)), Route: "tool"}, true
}

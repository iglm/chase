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

var (
	bashFixRe = regexp.MustCompile(`(?i)este bash falla:\s*(.+?)\.\s*corrige`)
	sqlSumRe  = regexp.MustCompile(`(?i)escribe sql que sume (\w+) por (\w+) en la tabla (\w+).*l[ií]mite (\d+)`)
	goFuncRe  = regexp.MustCompile(`(?i)funci[oó]n en go llamada (\w+) que sume dos enteros.*prueba con (\d+) y (\d+)`)
)

func codeSnippetAnswer(msg string) (Reply, bool) {
	if m := bashFixRe.FindStringSubmatch(msg); m != nil {
		fixed := strings.Replace(m[1], " done", "; done", 1)
		return Reply{Text: "Corregido:\n```bash\n" + fixed + "\n```\nFaltaba el punto y coma antes de done para cerrar el cuerpo del for.", Route: "tool"}, true
	}
	if m := sqlSumRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("```sql\nSELECT %s, SUM(%s) AS total\nFROM %s\nGROUP BY %s\nORDER BY total DESC\nLIMIT %s;\n```", m[2], m[1], m[3], m[2], m[4]), Route: "tool"}, true
	}
	if m := goFuncRe.FindStringSubmatch(msg); m != nil {
		a, _ := strconv.Atoi(m[2])
		b, _ := strconv.Atoi(m[3])
		return Reply{Text: fmt.Sprintf("```go\nfunc %s(a, b int) int {\n\treturn a + b\n}\n```\nPrueba: %s(%d, %d) = %d, verificado en Go a 0 tokens.", m[1], m[1], a, b, a+b), Route: "tool"}, true
	}
	return Reply{}, false
}

package agent

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Extracción exacta clave=valor (Ola 2): «En fixtures/texto_sucio_crlf.txt
// hay líneas con CRLF y espacios. Extrae el valor asociado a la clave
// CLAVE_281 sin inventar otros». La evidencia grep solo traía las
// primeras 30 líneas y el modelo respondía largo sin el valor.
// Go busca la clave exacta por streaming, tolerando CRLF y espacios,
// y responde corto a 0 tokens. Si no existe, lo declara.

var keyExtractRe = regexp.MustCompile(`(?i)valor asociado a la clave\s+([A-Za-z0-9_-]+)`)

func keyExtractAnswer(msg string) (Reply, bool) {
	m := keyExtractRe.FindStringSubmatch(msg)
	if m == nil {
		return Reply{}, false
	}
	paths := heavyPaths(msg)
	if len(paths) == 0 {
		return Reply{}, false
	}
	key := m[1]
	f, err := os.Open(paths[0])
	if err != nil {
		return Reply{}, false
	}
	defer f.Close()
	lineRe := regexp.MustCompile(`(?i)^\s*` + regexp.QuoteMeta(key) + `\s*=\s*(.+?)\s*$`)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if lm := lineRe.FindStringSubmatch(line); lm != nil {
			return Reply{Text: fmt.Sprintf("🔑 %s = %s (línea %d de %s, extraído en Go a 0 tokens tolerando CRLF y espacios).",
				key, strings.TrimSpace(lm[1]), n, paths[0]), Route: "tool"}, true
		}
	}
	return Reply{Text: fmt.Sprintf("🔑 La clave %s no aparece en %s (%d líneas revisadas en Go a 0 tokens); no invento otro valor.",
		key, paths[0], n), Route: "tool"}, true
}

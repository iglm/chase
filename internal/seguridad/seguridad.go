package seguridad

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var prohibidas = map[string]bool{"shell": true, "network": true, "files": true, "secrets": true}

func CapacidadOK(clase, capacidad string) bool {
	if prohibidas[capacidad] {
		return false
	}
	switch clase {
	case "calculo":
		return capacidad == "calculations"
	case "parser":
		return capacidad == "parse-document"
	case "ocr":
		return capacidad == "ocr-image"
	default:
		return false
	}
}

var secretoRe = regexp.MustCompile(`(?i)(api[_-]?key|token|password)\s*[:=]\s*\S+`)

func Redactar(s string) string { return secretoRe.ReplaceAllString(s, "$1=[redactado]") }

type Auditoria struct {
	prev   string
	lineas []string
}

func (a *Auditoria) Registrar(evento string) {
	h := sha256.Sum256([]byte(a.prev + evento))
	a.prev = hex.EncodeToString(h[:8])
	a.lineas = append(a.lineas, fmt.Sprintf("%s %s", a.prev, Redactar(evento)))
}
func (a *Auditoria) Texto() string { return strings.Join(a.lineas, "\n") }

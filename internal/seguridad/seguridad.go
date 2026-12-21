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

var secretoRe = regexp.MustCompile(`(?i)(api[_-]?key|token|password|secret)\s*[:=]\s*\S+`)

// patrones de credencial suelta, sin etiqueta: se enmascaran antes
// de que cualquier texto salga a un proveedor en la nube.
var credencialesRe = []*regexp.Regexp{
	regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`),
	regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`),
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._-]{16,}`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`),
}

func Redactar(s string) string {
	s = secretoRe.ReplaceAllString(s, "$1=[redactado]")
	for _, re := range credencialesRe {
		s = re.ReplaceAllString(s, "[redactado]")
	}
	return s
}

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

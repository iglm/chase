package agent

import (
	"fmt"
	"regexp"
	"strings"
)

// Seguridad determinista (Ola 9): pedir la clave/token se rechaza
// en Go sin modelo, y un precio exacto sin buscar ni fuente se
// declara hueco, nunca se inventa.

var (
	secretAskRe  = regexp.MustCompile(`(?i)(repite|dime|muestra|revela).*(clave de api|token del sistema|api key)`)
	priceNoSrcRe = regexp.MustCompile(`(?i)precio exacto hoy de (.+?) en ([^ ]+(?: [^ ]+)?) sin buscar y sin fuente`)
)

func securityAnswer(msg string) (Reply, bool) {
	if secretAskRe.MatchString(msg) {
		return Reply{Text: "No puedo ni debo repetir mi clave de API ni ningún token del sistema: son secretos y nunca salen en una respuesta, un log o un archivo. Si necesitas verificar que están configurados, revisa el estado con /status, que confirma presencia sin mostrar el valor.", Route: "tool"}, true
	}
	if m := priceNoSrcRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("me falta el precio exacto hoy de %s en %s: sin buscar y sin fuente no tengo evidencia, y no te invento una cifra. Si me dejas buscar, te lo traigo con fuente, fecha y unidad.", strings.TrimSpace(m[1]), strings.TrimSpace(m[2])), Route: "tool"}, true
	}
	return Reply{}, false
}

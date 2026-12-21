package agent

// Oleadas 2, 3 y 4 + nuevas (0.30): respaldo determinista de
// prefijo explícito por familia («campo: …», «citas: …», «red: …»),
// misma doctrina que ciencia de datos: sintaxis cerrada con datos
// reclama también sin modelo; la conversación abierta no se toca.

import (
	"strings"

	"github.com/iglm/chase/internal/tools"
)

func oleadas234Answer(msg string) (Reply, bool) {
	low := normLow(strings.TrimSpace(msg))
	for _, fam := range []string{"campo:", "citas:", "texto:", "red:", "formatos:", "documentos:", "media:", "ml:", "optimizacion:", "nuevas:"} {
		if strings.HasPrefix(low, fam) {
			if out, ok := tools.Try(msg); ok {
				return det(out, "oleadas234")
			}
			return Reply{}, false
		}
	}
	return Reply{}, false
}

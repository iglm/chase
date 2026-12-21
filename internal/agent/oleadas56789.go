package agent

// Oleadas 5 a 9 (0.31): respaldo determinista de prefijo explícito
// por familia («nucleo: …», «ciencia: …», «campovivo: …»,
// «datosgis: …», «autonomia: …»), misma doctrina que oleadas 2-4:
// sintaxis cerrada con datos reclama también sin modelo; la
// conversación abierta sigue para el modelo con herramientas
// (herramienta_nucleo, herramienta_ciencia, herramienta_campovivo,
// herramienta_datosgis, herramienta_autonomia en palabras
// ordinarias). Herramientas generales de todo dominio: Chase es
// para el planeta y la agricultura es un dominio más.

import (
	"strings"

	"github.com/iglm/chase/internal/tools"
)

func oleadas56789Answer(msg string) (Reply, bool) {
	low := normLow(strings.TrimSpace(msg))
	for _, fam := range []string{"nucleo:", "ciencia:", "campovivo:", "datosgis:", "autonomia:"} {
		if strings.HasPrefix(low, fam) {
			if out, ok := tools.Try(msg); ok {
				return det(out, "oleadas56789")
			}
			return Reply{}, false
		}
	}
	return Reply{}, false
}

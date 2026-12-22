package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/iglm/chase/internal/verificador"
)

// verificadorTool: el modelo somete una entrega al verificador
// independiente, pero no se autoverifica: el verificador queda
// fijado por código, allow_local se retira (sin SSRF a la red
// interna) y las rutas deben vivir bajo el cerebro o el directorio
// de trabajo (sin oráculo de archivos arbitrarios).
func (a *Agent) verificadorTool(val string) (string, string) {
	val = strings.TrimSpace(val)
	var caso verificador.Case
	if strings.HasPrefix(val, "{") {
		if err := json.Unmarshal([]byte(val), &caso); err != nil {
			return "", "INVALID_ARGS: caso JSON inválido: " + err.Error()
		}
	} else {
		if !a.rutaVerificadorPermitida(val) {
			return "", "PERMISSION_DENIED: ruta del caso fuera del cerebro/directorio de trabajo"
		}
		c, err := verificador.LoadCase(val)
		if err != nil {
			return "", "INVALID_ARGS: " + err.Error()
		}
		caso = c
	}
	if strings.TrimSpace(caso.Producer) == "" {
		caso.Producer = "chase-productor"
	}
	caso.Verifier = "chase-verificador-independiente"
	for i := range caso.Criteria {
		delete(caso.Criteria[i].Params, "allow_local")
		if p := caso.Criteria[i].Params["path"]; p != "" && !a.rutaVerificadorPermitida(p) {
			return "", "PERMISSION_DENIED: ruta de criterio fuera del cerebro/directorio de trabajo"
		}
	}
	for _, art := range caso.Artifacts {
		if !a.rutaVerificadorPermitida(art.Path) {
			return "", "PERMISSION_DENIED: artefacto fuera del cerebro/directorio de trabajo"
		}
	}
	return verificador.TextoReporte(verificador.Verify(caso, nil, nil)), ""
}

func (a *Agent) rutaVerificadorPermitida(p string) bool {
	abs, err := filepath.Abs(p)
	if err != nil {
		return false
	}
	raices := []string{a.Cerebro}
	if cwd, err := os.Getwd(); err == nil {
		raices = append(raices, cwd)
	}
	for _, raiz := range raices {
		if raiz == "" {
			continue
		}
		rAbs, err := filepath.Abs(raiz)
		if err == nil && (abs == rAbs || strings.HasPrefix(abs, rAbs+string(filepath.Separator))) {
			return true
		}
	}
	return false
}

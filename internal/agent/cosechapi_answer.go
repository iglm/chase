package agent

// Cosecha Pi (M-450): selección de herramientas por nombre con
// +nombre/-nombre persistida en el estado del dueño. Solo apaga:
// encender nunca salta el gobierno de permisos existente.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/iglm/chase/internal/cosechapi"
)

func (a *Agent) seleccionHerramientas() cosechapi.Seleccion {
	var s cosechapi.Seleccion
	data, err := os.ReadFile(filepath.Join(a.dirEstado(), "herramientas-seleccion.json"))
	if err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

func (a *Agent) guardarSeleccion(s cosechapi.Seleccion) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(a.dirEstado(), "herramientas-seleccion.json"), data, 0o600)
}

// herramientasSeleccionTexto atiende /tools +nombre -nombre.
func (a *Agent) herramientasSeleccionTexto(arg string) (string, bool) {
	if !strings.Contains(arg, "+") && !strings.Contains(arg, "-") {
		return "", false
	}
	s, cambios := cosechapi.ParseSeleccion(a.seleccionHerramientas(), arg)
	if len(cambios) == 0 {
		return "🐶 Sin cambios de selección. Uso: /tools -nombre apaga una herramienta, /tools +nombre la vuelve a encender. Apagadas ahora: " + strings.Join(s.NombresApagadas(), ", "), true
	}
	if err := a.guardarSeleccion(s); err != nil {
		return "⛔ No pude guardar la selección 🐶: " + err.Error(), true
	}
	apagadas := s.NombresApagadas()
	extra := "ninguna"
	if len(apagadas) > 0 {
		extra = strings.Join(apagadas, ", ")
	}
	return "🐶 Selección de herramientas actualizada: " + strings.Join(cambios, ", ") + ". Apagadas ahora: " + extra + ". Apagar solo quita; encender nunca salta los permisos de siempre.", true
}

package agent

import (
	"strings"
	"testing"
)

func TestFlujoEvidenciaHerramientaGenerica(t *testing.T) {
	a := &Agent{}
	consulta := "referencia: A1\ncategoria: campo\nfecha: 2026-12-01\nvalor: 100\n---DOCUMENTO---\nreferencia: A1\ncategoria: campo\nfecha: 2026-12-01\nvalor: 999"
	out, errStr := a.execTool(toolCall{Tool: "flujo_evidencia", Args: map[string]any{"consulta": consulta}})
	if errStr != "" {
		t.Fatal(errStr)
	}
	if !strings.Contains(out, "no_cuadra") || !strings.Contains(out, "pendiente_aprobacion_humana") {
		t.Fatalf("salida sin diferencia ni puerta humana: %s", out)
	}
	desc, _ := a.execTool(toolCall{Tool: "descubrir_herramientas", Args: map[string]any{"consulta": "documentos"}})
	if !strings.Contains(desc, "flujo_evidencia") {
		t.Fatal("flujo_evidencia no descubrible")
	}
}

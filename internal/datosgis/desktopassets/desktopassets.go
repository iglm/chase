// Package desktopassets: especificaciones Vega-Lite y diagramas Mermaid
// generadas (assets de desktop). Se genera la especificación JSON/texto;
// el render (Vega-Lite/Plot/pdf.js/mermaid JS) vive en la interfaz desktop
// con assets embebidos en localhost, fuera de este paquete y declarado.
package desktopassets

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Punto struct {
	X     any    `json:"x"`
	Y     any    `json:"y"`
	Serie string `json:"serie,omitempty"`
}

// VegaLite genera una especificación Vega-Lite v5 válida (bar/line/point).
func VegaLite(titulo, marca, tituloX, tituloY string, datos []Punto) (string, error) {
	switch marca {
	case "bar", "line", "point", "area":
	default:
		return "", fmt.Errorf("marca %s fuera del subconjunto", marca)
	}
	spec := map[string]any{
		"$schema": "https://vega.github.io/schema/vega-lite/v5.json",
		"title":   titulo,
		"data":    map[string]any{"values": datos},
		"mark":    marca,
		"encoding": map[string]any{
			"x": map[string]any{"field": "x", "type": tipoCampo(datos, true), "title": tituloX},
			"y": map[string]any{"field": "y", "type": "quantitative", "title": tituloY},
		},
	}
	if haySerie(datos) {
		spec["encoding"].(map[string]any)["color"] = map[string]any{"field": "serie", "type": "nominal"}
	}
	b, err := json.MarshalIndent(spec, "", "  ")
	return string(b), err
}

func tipoCampo(datos []Punto, x bool) string {
	for _, d := range datos {
		v := d.Y
		if x {
			v = d.X
		}
		switch v.(type) {
		case string:
			return "nominal"
		case float64, int, int64:
			return "quantitative"
		}
	}
	return "nominal"
}
func haySerie(datos []Punto) bool {
	for _, d := range datos {
		if d.Serie != "" {
			return true
		}
	}
	return false
}

// ValidarVegaLite: chequeo mínimo de la especificación generada o recibida.
func ValidarVegaLite(spec string) error {
	var m map[string]any
	if err := json.Unmarshal([]byte(spec), &m); err != nil {
		return err
	}
	for _, clave := range []string{"data", "mark", "encoding"} {
		if _, ok := m[clave]; !ok {
			return fmt.Errorf("especificación sin %s", clave)
		}
	}
	return nil
}

// MermaidFlujo genera un flowchart Mermaid desde nodos y aristas.
func MermaidFlujo(nodos []string, aristas [][2]string) string {
	id := map[string]string{}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for i, n := range nodos {
		id[n] = fmt.Sprintf("n%d", i)
		fmt.Fprintf(&b, "  %s[%s]\n", id[n], strings.ReplaceAll(n, "]", ")"))
	}
	for _, a := range aristas {
		fmt.Fprintf(&b, "  %s --> %s\n", id[a[0]], id[a[1]])
	}
	return b.String()
}

// MermaidSecuencia genera un sequenceDiagram.
func MermaidSecuencia(actores []string, mensajes [][3]string) string {
	var b strings.Builder
	b.WriteString("sequenceDiagram\n")
	for _, a := range actores {
		fmt.Fprintf(&b, "  participant %s\n", a)
	}
	for _, m := range mensajes {
		fmt.Fprintf(&b, "  %s->>%s: %s\n", m[0], m[1], m[2])
	}
	return b.String()
}

// HTMLDesktop: página autocontenida que incrusta la especificación y el
// diagrama como datos; el render JS es asset de desktop declarado, no se
// descarga nada desde este paquete.
func HTMLDesktop(titulo, vegaSpec, mermaid string) string {
	return fmt.Sprintf(`<!DOCTYPE html><html lang="es"><head><meta charset="utf-8"><title>%s</title></head>
<body><h1>%s</h1><div id="grafico"></div><pre class="mermaid">%s</pre>
<script type="application/json" id="vega-spec">%s</script>
<!-- render: assets Vega-Lite/Mermaid embebidos en desktop (localhost), declarado -->
</body></html>`, titulo, titulo, mermaid, vegaSpec)
}

// Package tablero genera HTML autocontenido (CSS y JS en línea, cero
// recursos externos, funciona sin señal desde un archivo): tablas,
// gráfico de barras SVG y calculadora interactiva con datos dados.
package tablero

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math"
	"strings"
)

type Columna struct {
	Clave  string
	Titulo string
}

// TablaHTML escapa todo el contenido (nada de HTML inyectado por datos).
func TablaHTML(columnas []Columna, filas []map[string]string) string {
	var sb strings.Builder
	sb.WriteString("<table><thead><tr>")
	for _, c := range columnas {
		sb.WriteString("<th>" + html.EscapeString(c.Titulo) + "</th>")
	}
	sb.WriteString("</tr></thead><tbody>")
	for _, f := range filas {
		sb.WriteString("<tr>")
		for _, c := range columnas {
			sb.WriteString("<td>" + html.EscapeString(f[c.Clave]) + "</td>")
		}
		sb.WriteString("</tr>")
	}
	sb.WriteString("</tbody></table>")
	return sb.String()
}

type Punto struct {
	Etiqueta string
	Valor    float64
}

// BarrasSVG: gráfico de barras horizontal con valores dados.
func BarrasSVG(puntos []Punto, ancho int) (string, error) {
	if len(puntos) == 0 {
		return "", errors.New("tablero: sin puntos dados no hay gráfico")
	}
	if ancho <= 0 {
		ancho = 640
	}
	max := 0.0
	for _, p := range puntos {
		if math.IsNaN(p.Valor) {
			return "", errors.New("tablero: valor NaN en gráfico")
		}
		if math.Abs(p.Valor) > max {
			max = math.Abs(p.Valor)
		}
	}
	if max == 0 {
		max = 1
	}
	const altoBarra, hueco, etiquetaW = 22, 6, 160
	alto := len(puntos)*(altoBarra+hueco) + hueco
	util := float64(ancho - etiquetaW - 70)
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg viewBox="0 0 %d %d" width="100%%" role="img">`, ancho, alto)
	for i, p := range puntos {
		y := hueco + i*(altoBarra+hueco)
		w := math.Abs(p.Valor) / max * util
		color := "#2e7d32"
		if p.Valor < 0 {
			color = "#b71c1c"
		}
		fmt.Fprintf(&sb, `<text x="0" y="%d" font-size="13">%s</text>`, y+altoBarra-7, html.EscapeString(p.Etiqueta))
		fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="%.1f" height="%d" fill="%s"/>`, etiquetaW, y, w, altoBarra, color)
		fmt.Fprintf(&sb, `<text x="%.1f" y="%d" font-size="13">%.2f</text>`, float64(etiquetaW)+w+6, y+altoBarra-7, p.Valor)
	}
	sb.WriteString("</svg>")
	return sb.String(), nil
}

// Calculadora: campos de entrada dados y una fórmula JS dada por el
// llamador (expresión sobre las claves). El JS generado solo lee inputs
// numéricos y evalúa la expresión declarada; sin red ni almacenamiento.
type Campo struct {
	Clave   string
	Titulo  string
	Defecto float64
	Unidad  string
}

func CalculadoraHTML(id, titulo string, campos []Campo, expresionJS, resultadoTitulo string) (string, error) {
	if id == "" || len(campos) == 0 || expresionJS == "" {
		return "", errors.New("tablero: calculadora exige id, campos y expresión dada")
	}
	for _, c := range campos {
		if !claveValida(c.Clave) {
			return "", fmt.Errorf("tablero: clave %q no es identificador seguro", c.Clave)
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<section class="calc" id="%s"><h2>%s</h2>`, html.EscapeString(id), html.EscapeString(titulo))
	for _, c := range campos {
		fmt.Fprintf(&sb, `<label>%s <input type="number" step="any" data-clave="%s" value="%v"> %s</label>`,
			html.EscapeString(c.Titulo), c.Clave, c.Defecto, html.EscapeString(c.Unidad))
	}
	fmt.Fprintf(&sb, `<p class="resultado">%s: <strong data-resultado>—</strong></p></section>`,
		html.EscapeString(resultadoTitulo))
	// La expresión es código dado por quien construye el tablero (no por
	// el usuario final); se incrusta tal cual dentro de la función.
	fmt.Fprintf(&sb, `<script>(function(){var s=document.getElementById(%q);function calc(){var v={};s.querySelectorAll("input").forEach(function(i){v[i.dataset.clave]=parseFloat(i.value)||0;});var r=(function(){with(v){return (%s);}})();s.querySelector("[data-resultado]").textContent=isFinite(r)?r.toFixed(2):"—";}s.addEventListener("input",calc);calc();})();</script>`,
		id, expresionJS)
	return sb.String(), nil
}

func claveValida(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}

// Pagina envuelve secciones en un documento completo autocontenido.
// Verifica que ninguna sección traiga recursos externos (http/https src).
func Pagina(titulo string, secciones ...string) (string, error) {
	cuerpo := strings.Join(secciones, "\n")
	for _, prohibido := range []string{`src="http`, "src='http", `href="http`, "href='http", "@import", "url(http"} {
		if strings.Contains(cuerpo, prohibido) {
			return "", fmt.Errorf("tablero: recurso externo %q rompe el autocontenido offline", prohibido)
		}
	}
	return "<!DOCTYPE html>\n<html lang=\"es\"><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
		"<title>" + html.EscapeString(titulo) + "</title><style>" +
		"body{font-family:system-ui,sans-serif;margin:1rem;max-width:60rem}" +
		"table{border-collapse:collapse;width:100%}th,td{border:1px solid #999;padding:.35rem .5rem;text-align:left}" +
		"label{display:block;margin:.4rem 0}input{width:9rem;padding:.3rem}" +
		".calc{border:1px solid #999;border-radius:.5rem;padding:1rem;margin:1rem 0}" +
		"@media(prefers-color-scheme:dark){body{background:#111;color:#eee}th,td,.calc{border-color:#555}}" +
		"</style></head><body><h1>" + html.EscapeString(titulo) + "</h1>\n" +
		cuerpo + "\n</body></html>", nil
}

// DatosJSON incrusta datos dados como JSON seguro dentro de un script
// (escapa </script> y separadores de línea JS).
func DatosJSON(nombre string, datos interface{}) (string, error) {
	if !claveValida(nombre) {
		return "", fmt.Errorf("tablero: nombre %q no es identificador seguro", nombre)
	}
	b, err := json.Marshal(datos)
	if err != nil {
		return "", err
	}
	s := strings.ReplaceAll(string(b), "</", `<\/`)
	return "<script>var " + nombre + " = " + s + ";</script>", nil
}

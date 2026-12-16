package agent

// Comportamientos de trabajo (0 tokens, determinista, capa aditiva):
// disparadores estrechos y explícitos para no secuestrar preguntas
// normales ni cambiar el esquema de rutas, presupuesto o canales.
//   comportamientos de trabajo · cómo trabajas / modo de trabajo
//   plan por roles para <objetivo> · 6 roles para <objetivo>
//   oposición a <idea> · critica <idea> / objeciones a <idea>
//   validación 7 días para <idea> · validar ingreso <idea>
//   clasifica mi flujo: <tarea>; <tarea>
//   hechos supuestos desconocidos
// En pedidos complejos abiertos, SystemHint viaja en el mismo
// system prompt (sin llamada extra) y nunca pisa los frenos.

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/workstyle"
)

func (a *Agent) workstyleAnswer(msg string) (Reply, bool) {
	low := normLow(strings.TrimSpace(msg))
	rest := func(prefixes ...string) (string, bool) {
		for _, p := range prefixes {
			if strings.HasPrefix(low, p) {
				// Recover the payload from the original message by
				// rune length of the matched prefix; accents may
				// differ but length is preserved for our triggers.
				r := []rune(strings.TrimSpace(msg))
				n := len([]rune(p))
				if n < len(r) {
					return strings.TrimSpace(string(r[n:])), true
				}
				return "", true
			}
		}
		return "", false
	}
	switch {
	case low == "comportamientos de trabajo" || low == "modo de trabajo" ||
		low == "como trabajas":
		return Reply{Text: workstyle.Summary(), Route: "tool"}, true
	case low == "hechos supuestos desconocidos" || low == "hechos, supuestos y desconocidos":
		return Reply{Text: "Así separo siempre la evidencia, sin inventar datos, enlaces, casos ni citas:\n" +
			workstyle.Evidence{}.Render() +
			"Dime un tema y te lo ordeno en esos tres bloques con fuentes reales.", Route: "tool"}, true
	}
	if goal, ok := rest("plan por roles para ", "plan por roles: ", "6 roles para ", "seis roles para "); ok {
		return Reply{Text: workstyle.ComplexTaskPlan(goal), Route: "tool"}, true
	}
	if idea, ok := rest("oposicion a ", "objeciones a ",
		"critica esta idea: ", "critica mi idea: ", "critica la idea: "); ok && idea != "" {
		var b strings.Builder
		fmt.Fprintf(&b, "Oposición independiente a «%s» (sin acuerdo complaciente):\n", idea)
		for i, q := range workstyle.OppositionQuestions(idea) {
			fmt.Fprintf(&b, "%d. %s\n", i+1, q)
		}
		b.WriteString("Respóndeme lo que sepas y separo hechos, supuestos y desconocidos antes de recomendar.")
		return Reply{Text: b.String(), Route: "tool"}, true
	}
	if idea, ok := rest("validacion 7 dias para ", "validacion de 7 dias para ",
		"validar ingreso ", "plan de validacion para "); ok {
		return Reply{Text: workstyle.ValidationPlan7Days(idea, workstyle.IncomeProfile{}), Route: "tool"}, true
	}
	if tasks, ok := rest("clasifica mi flujo: ", "clasifica mi flujo ", "clasifica flujo: "); ok && tasks != "" {
		var list []string
		for _, t := range strings.FieldsFunc(tasks, func(r rune) bool { return r == ';' || r == '\n' }) {
			if t = strings.TrimSpace(t); t != "" {
				list = append(list, t)
			}
		}
		groups := workstyle.ClassifyWorkflow(list)
		var b strings.Builder
		b.WriteString("Tu flujo clasificado (criterio, dinero y palabra final siempre manuales):\n")
		for _, c := range []workstyle.Category{workstyle.Manual, workstyle.Automatizar, workstyle.Eliminar} {
			fmt.Fprintf(&b, "%s:\n", strings.ToUpper(string(c[:1]))+string(c[1:]))
			if len(groups[c]) == 0 {
				b.WriteString("- (nada)\n")
			}
			for _, t := range groups[c] {
				fmt.Fprintf(&b, "- %s\n", t)
			}
		}
		b.WriteString("El ahorro de tiempo es supuesto hasta medirlo; no automatizo lo que no entiendo.")
		return Reply{Text: b.String(), Route: "tool"}, true
	}
	return Reply{}, false
}

// workstyleComplexHint returns the system-prompt hint only for
// explicitly complex open requests, so ordinary chat keeps its
// exact previous prompt and budget behaviour.
func workstyleComplexHint(msg string) string {
	low := normLow(msg)
	for _, k := range []string{"plan completo", "estrategia", "generar ingresos",
		"formas de ingreso", "evalua con puntuacion",
		"analiza a fondo", "6 roles", "seis roles", "comportamientos de trabajo"} {
		if strings.Contains(low, normLow(k)) {
			return "\n" + workstyle.SystemHint()
		}
	}
	return ""
}

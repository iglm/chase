package documents

import (
	"fmt"
	"strings"
	"time"
)

// Template is a built-in document skeleton. Templates render to
// Markdown; Create strips the markup when the target format is .txt.
// Missing fields render as [corchetes] placeholders so the owner sees
// exactly what still needs filling instead of silent blanks.
type Template string

const (
	TemplateCarta   Template = "carta"
	TemplateInforme Template = "informe"
	TemplateActa    Template = "acta"
)

// Templates lists the built-in templates, for help text.
func Templates() []Template {
	return []Template{TemplateCarta, TemplateInforme, TemplateActa}
}

// ParseTemplate maps owner/agent words onto a Template. Empty means
// "no template" and returns "".
func ParseTemplate(s string) (Template, error) {
	switch Normalize(s) {
	case "":
		return "", nil
	case "carta", "oficio":
		return TemplateCarta, nil
	case "informe", "reporte":
		return TemplateInforme, nil
	case "acta", "minuta":
		return TemplateActa, nil
	}
	return "", fmt.Errorf("%w: plantilla %q (usa carta, informe o acta)", ErrInvalid, s)
}

// TemplateData carries the fields templates interpolate. Body is the
// caller's text, placed in the template's main section; empty Body
// renders a writing placeholder. Date zero renders [fecha] (Create
// fills it with Store.Now, so documents created through Create
// always carry a real date).
type TemplateData struct {
	Title     string
	Author    string
	Recipient string
	Subject   string
	Place     string
	Attendees []string
	Body      string
	Date      time.Time
}

// RenderTemplate renders one template to Markdown. It is a pure
// function: the agent can preview a skeleton without writing a file.
func RenderTemplate(t Template, d TemplateData) (string, error) {
	switch t {
	case TemplateCarta:
		return renderCarta(d), nil
	case TemplateInforme:
		return renderInforme(d), nil
	case TemplateActa:
		return renderActa(d), nil
	}
	return "", fmt.Errorf("%w: plantilla %q (usa carta, informe o acta)", ErrInvalid, t)
}

var monthNames = []string{
	"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// FormatDate renders a date the Colombian way: "15 de diciembre de
// 2026". Zero renders the [fecha] placeholder.
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return "[fecha]"
	}
	return fmt.Sprintf("%d de %s de %d", t.Day(), monthNames[int(t.Month())], t.Year())
}

func orPlaceholder(value, placeholder string) string {
	if strings.TrimSpace(value) == "" {
		return placeholder
	}
	return strings.TrimSpace(value)
}

func bodyOr(body, placeholder string) string {
	if strings.TrimSpace(body) == "" {
		return placeholder
	}
	return strings.TrimSpace(body)
}

func renderCarta(d TemplateData) string {
	var b strings.Builder
	title := orPlaceholder(d.Title, "Carta")
	fmt.Fprintf(&b, "# %s\n\n", title)
	place := orPlaceholder(d.Place, "[lugar]")
	fmt.Fprintf(&b, "%s, %s\n\n", place, FormatDate(d.Date))
	fmt.Fprintf(&b, "%s\n\n", orPlaceholder(d.Recipient, "[destinatario]"))
	if strings.TrimSpace(d.Subject) != "" {
		fmt.Fprintf(&b, "**Asunto:** %s\n\n", strings.TrimSpace(d.Subject))
	}
	b.WriteString("Cordial saludo:\n\n")
	b.WriteString(bodyOr(d.Body, "[Escribe aquí el cuerpo de la carta.]"))
	b.WriteString("\n\nAtentamente,\n\n")
	fmt.Fprintf(&b, "%s\n", orPlaceholder(d.Author, "[nombre y firma]"))
	return b.String()
}

func renderInforme(d TemplateData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", orPlaceholder(d.Title, "Informe"))
	fmt.Fprintf(&b, "**Autor:** %s  \n", orPlaceholder(d.Author, "[autor]"))
	fmt.Fprintf(&b, "**Fecha:** %s\n\n", FormatDate(d.Date))
	b.WriteString("## Resumen\n\n[Resumen breve de lo encontrado y lo recomendado.]\n\n")
	b.WriteString("## Introducción\n\n[Contexto y objetivo del informe.]\n\n")
	b.WriteString("## Desarrollo\n\n")
	b.WriteString(bodyOr(d.Body, "[Desarrollo: datos, observaciones y análisis.]"))
	b.WriteString("\n\n## Conclusiones\n\n- [Conclusión 1]\n- [Conclusión 2]\n\n")
	b.WriteString("## Recomendaciones\n\n- [Recomendación 1]\n- [Recomendación 2]\n")
	return b.String()
}

func renderActa(d TemplateData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", orPlaceholder(d.Title, "Acta de reunión"))
	fmt.Fprintf(&b, "**Fecha:** %s  \n", FormatDate(d.Date))
	fmt.Fprintf(&b, "**Lugar:** %s\n\n", orPlaceholder(d.Place, "[lugar]"))
	b.WriteString("## Asistentes\n\n")
	attendees := make([]string, 0, len(d.Attendees))
	for _, a := range d.Attendees {
		if strings.TrimSpace(a) != "" {
			attendees = append(attendees, strings.TrimSpace(a))
		}
	}
	if len(attendees) == 0 {
		b.WriteString("- [asistente 1]\n- [asistente 2]\n")
	} else {
		for _, a := range attendees {
			fmt.Fprintf(&b, "- %s\n", a)
		}
	}
	b.WriteString("\n## Orden del día\n\n1. [Punto 1]\n2. [Punto 2]\n\n")
	b.WriteString("## Desarrollo\n\n")
	b.WriteString(bodyOr(d.Body, "[Lo tratado en cada punto.]"))
	b.WriteString("\n\n## Acuerdos y compromisos\n\n")
	b.WriteString("| Acuerdo | Responsable | Fecha |\n|---|---|---|\n| [acuerdo] | [responsable] | [fecha] |\n\n")
	b.WriteString("## Firmas\n\n")
	if len(attendees) == 0 {
		b.WriteString("- [nombre y firma]\n")
	} else {
		for _, a := range attendees {
			fmt.Fprintf(&b, "- %s\n", a)
		}
	}
	return b.String()
}

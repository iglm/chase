// Package ficha genera la ficha de un libro y sus metadatos Zenodo
// (formato plano de la casa) validados antes del depósito: ORCID con dígito
// de control, DOI, palabras clave, licencia y cita legible. No estaba
// contemplado: la lista valida identificadores sueltos (#25-27) y plantillas
// (#117), pero no arma ni valida el paquete editorial completo.
// Caso de uso: cerrar un libro nuevo y producir meta.json + ficha sin que el
// depósito rebote por un ORCID mal digitado o sin palabras clave.
package ficha

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type Autor struct {
	Nombre string `json:"name"`
	ORCID  string `json:"orcid,omitempty"`
}

type Libro struct {
	Titulo        string   `json:"title"`
	Autores       []Autor  `json:"creators"`
	Descripcion   string   `json:"description"`
	PalabrasClave []string `json:"keywords"`
	Fecha         string   `json:"publication_date"` // AAAA-MM-DD
	DOI           string   `json:"doi,omitempty"`
	Licencia      string   `json:"license"`
	Idioma        string   `json:"language"`
	Version       string   `json:"version,omitempty"`
	Tipo          string   `json:"upload_type"` // book, article...
	Paginas       int      `json:"-"`
}

var (
	reDOI   = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)
	reFecha = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reORCID = regexp.MustCompile(`^\d{4}-\d{4}-\d{4}-\d{3}[\dX]$`)
)

// ORCIDValido verifica formato y dígito de control MOD 11-2.
func ORCIDValido(s string) bool {
	if !reORCID.MatchString(s) {
		return false
	}
	digitos := strings.ReplaceAll(s, "-", "")
	total := 0
	for _, c := range digitos[:15] {
		total = (total + int(c-'0')) * 2
	}
	resto := total % 11
	control := (12 - resto) % 11
	esperado := byte('0' + control)
	if control == 10 {
		esperado = 'X'
	}
	return digitos[15] == esperado
}

// Validar devuelve la lista de problemas; vacía = listo para depositar.
func (l Libro) Validar() []string {
	var p []string
	if strings.TrimSpace(l.Titulo) == "" {
		p = append(p, "título vacío")
	}
	if len(l.Autores) == 0 {
		p = append(p, "sin autores")
	}
	for _, a := range l.Autores {
		if strings.TrimSpace(a.Nombre) == "" {
			p = append(p, "autor sin nombre")
		}
		if a.ORCID != "" && !ORCIDValido(a.ORCID) {
			p = append(p, fmt.Sprintf("ORCID inválido de %s: %s", a.Nombre, a.ORCID))
		}
	}
	if len(l.Descripcion) < 50 {
		p = append(p, "descripción demasiado corta (<50 caracteres)")
	}
	if len(l.PalabrasClave) < 3 {
		p = append(p, "menos de 3 palabras clave")
	}
	if !reFecha.MatchString(l.Fecha) {
		p = append(p, "fecha no es AAAA-MM-DD")
	}
	if l.DOI != "" && !reDOI.MatchString(l.DOI) {
		p = append(p, "DOI con formato inválido")
	}
	if l.Licencia == "" {
		p = append(p, "sin licencia declarada")
	}
	if l.Idioma == "" {
		p = append(p, "sin idioma")
	}
	if l.Tipo == "" {
		p = append(p, "sin tipo de publicación")
	}
	return p
}

// MetaJSON produce el meta.json plano que consume el depositador de la casa.
func (l Libro) MetaJSON() ([]byte, error) {
	if problemas := l.Validar(); len(problemas) > 0 {
		return nil, fmt.Errorf("ficha no válida: %s", strings.Join(problemas, "; "))
	}
	return json.MarshalIndent(l, "", "  ")
}

// Cita produce una cita legible tipo APA simplificada.
func (l Libro) Cita() string {
	nombres := make([]string, len(l.Autores))
	for i, a := range l.Autores {
		nombres[i] = a.Nombre
	}
	anio := l.Fecha
	if len(anio) >= 4 {
		anio = anio[:4]
	}
	cita := fmt.Sprintf("%s (%s). %s.", strings.Join(nombres, "; "), anio, l.Titulo)
	if l.DOI != "" {
		cita += " https://doi.org/" + l.DOI
	}
	return cita
}

// FichaMarkdown es la ficha para la web/catálogo.
func (l Libro) FichaMarkdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", l.Titulo)
	fmt.Fprintf(&b, "**Autores:** %s\n\n", l.CitaAutores())
	if l.Paginas > 0 {
		fmt.Fprintf(&b, "**Páginas:** %d\n\n", l.Paginas)
	}
	if l.DOI != "" {
		fmt.Fprintf(&b, "**DOI:** [%s](https://doi.org/%s)\n\n", l.DOI, l.DOI)
	}
	fmt.Fprintf(&b, "%s\n\n", l.Descripcion)
	fmt.Fprintf(&b, "**Palabras clave:** %s\n\n", strings.Join(l.PalabrasClave, ", "))
	fmt.Fprintf(&b, "**Licencia:** %s · **Idioma:** %s · **Fecha:** %s\n", l.Licencia, l.Idioma, l.Fecha)
	return b.String()
}

func (l Libro) CitaAutores() string {
	nombres := make([]string, len(l.Autores))
	for i, a := range l.Autores {
		nombres[i] = a.Nombre
	}
	return strings.Join(nombres, "; ")
}

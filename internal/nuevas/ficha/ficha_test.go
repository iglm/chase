package ficha

import (
	"encoding/json"
	"strings"
	"testing"
)

// ORCID sintético con dígito de control correcto (ejemplo público de formato).
func libro() Libro {
	return Libro{
		Titulo:        "Café de sombra en Sevilla, Valle del Cauca",
		Autores:       []Autor{{Nombre: "Lucas Mateo Tabares Franco", ORCID: "0000-0002-9662-2087"}},
		Descripcion:   "Guía de campo sobre manejo de sombra, suelo y cosecha selectiva en cafetales de ladera del norte del Valle.",
		PalabrasClave: []string{"café", "sombra", "Sevilla Valle"},
		Fecha:         "2026-12-20", DOI: "10.5281/zenodo.1234567",
		Licencia: "cc-by-4.0", Idioma: "spa", Tipo: "book", Paginas: 210,
	}
}
func TestValidoYMeta(t *testing.T) {
	l := libro()
	if p := l.Validar(); len(p) != 0 {
		t.Fatal(p)
	}
	raw, err := l.MetaJSON()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m["upload_type"] != "book" {
		t.Fatal(err, m)
	}
	if !strings.Contains(l.Cita(), "(2026)") || !strings.Contains(l.FichaMarkdown(), "210") {
		t.Fatal(l.Cita())
	}
}
func TestORCID(t *testing.T) {
	if !ORCIDValido("0000-0002-9662-2087") {
		t.Fatal("ORCID real de Lucas rechazado")
	}
	if ORCIDValido("0000-0002-9662-2088") || ORCIDValido("123") {
		t.Fatal("ORCID inválido aceptado")
	}
}
func TestProblemas(t *testing.T) {
	l := libro()
	l.PalabrasClave = []string{"café"}
	l.Autores[0].ORCID = "0000-0002-9662-2088"
	l.DOI = "zenodo.123"
	p := l.Validar()
	if len(p) != 3 {
		t.Fatal(p)
	}
	if _, err := l.MetaJSON(); err == nil {
		t.Fatal("meta.json de ficha inválida")
	}
}

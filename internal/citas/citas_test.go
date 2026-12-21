package citas

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

type fixtures struct {
	DOI []struct {
		Input string `json:"input"`
		Valid bool   `json:"valid"`
	} `json:"doi"`
	ISBN []struct {
		Input   string `json:"input"`
		Valid10 bool   `json:"valid10"`
		Valid13 bool   `json:"valid13"`
	} `json:"isbn"`
	ORCID []struct {
		Input string `json:"input"`
		Valid bool   `json:"valid"`
	} `json:"orcid"`
	ExtractDOIs struct {
		Text string   `json:"text"`
		DOIs []string `json:"dois"`
	} `json:"extract_dois"`
}

func TestParidadIdentificadores(t *testing.T) {
	data, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fixtures
	if err := json.Unmarshal(data, &fx); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.DOI {
		if got := ValidateDOI(c.Input); got != c.Valid {
			t.Errorf("ValidateDOI(%q): got %v, want %v", c.Input, got, c.Valid)
		}
	}
	for _, c := range fx.ISBN {
		if got := ValidateISBN10(c.Input); got != c.Valid10 {
			t.Errorf("ValidateISBN10(%q): got %v, want %v", c.Input, got, c.Valid10)
		}
		if got := ValidateISBN13(c.Input); got != c.Valid13 {
			t.Errorf("ValidateISBN13(%q): got %v, want %v", c.Input, got, c.Valid13)
		}
	}
	for _, c := range fx.ORCID {
		if got := ValidateORCID(c.Input); got != c.Valid {
			t.Errorf("ValidateORCID(%q): got %v, want %v", c.Input, got, c.Valid)
		}
	}
	if got := ExtractDOIs(fx.ExtractDOIs.Text); !reflect.DeepEqual(got, fx.ExtractDOIs.DOIs) {
		t.Errorf("ExtractDOIs: got %v, want %v", got, fx.ExtractDOIs.DOIs)
	}
}

func TestConversiones(t *testing.T) {
	if got, err := ISBN10To13("0-306-40615-2"); err != nil || got != "9780306406157" {
		t.Errorf("ISBN10To13: %q %v", got, err)
	}
	if got, err := ISBN13To10("9780306406157"); err != nil || got != "0306406152" {
		t.Errorf("ISBN13To10: %q %v", got, err)
	}
	if _, err := ISBN13To10("9791090636071"); err == nil {
		t.Error("ISBN13To10 979 debió fallar")
	}
	if got, err := FormatORCID("0000000296622087"); err != nil || got != "0000-0002-9662-2087" {
		t.Errorf("FormatORCID: %q %v", got, err)
	}
	reg, suf, err := ParseDOI("https://doi.org/10.5281/zenodo.25118805")
	if err != nil || reg != "5281" || suf != "zenodo.25118805" {
		t.Errorf("ParseDOI: %q %q %v", reg, suf, err)
	}
}

const bibEjemplo = `% comentario suelto
@string{zenodo = {Zenodo}}
@comment{esto se salta {con llaves}}
@article{tabares2026cafe,
  author = {Tabares Franco, Lucas Mateo and Jaramillo Ospina, Julián Andrés},
  title = {Fertilización del {café} en ladera},
  journal = "Revista de Agronomía",
  year = 2026,
  month = jan,
  doi = {10.5281/zenodo.25118805},
  note = zenodo # {, cosecha máxima},
}
@book(velasquez2025costos,
  title = {Costos de producción},
  publisher = {Editorial de la casa},
  isbn = {9780306406157}
)
@misc{sinCampos}
`

func TestBibTeX(t *testing.T) {
	entries, err := ParseBibTeX(bibEjemplo)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("entradas: %d (%v)", len(entries), entries)
	}
	e := entries[0]
	if e.Type != "article" || e.Key != "tabares2026cafe" {
		t.Errorf("cabecera: %+v", e)
	}
	esperados := map[string]string{
		"author":  "Tabares Franco, Lucas Mateo and Jaramillo Ospina, Julián Andrés",
		"title":   "Fertilización del {café} en ladera",
		"journal": "Revista de Agronomía",
		"year":    "2026",
		"month":   "January",
		"doi":     "10.5281/zenodo.25118805",
		"note":    "Zenodo, cosecha máxima",
	}
	if !reflect.DeepEqual(e.Fields, esperados) {
		t.Errorf("campos: got %v, want %v", e.Fields, esperados)
	}
	if entries[1].Type != "book" || entries[1].Fields["isbn"] != "9780306406157" {
		t.Errorf("segunda entrada: %+v", entries[1])
	}
	if entries[2].Key != "sinCampos" || len(entries[2].Fields) != 0 {
		t.Errorf("tercera entrada: %+v", entries[2])
	}
	// Ida y vuelta: formatear y reparsear conserva campos.
	reparseadas, err := ParseBibTeX(FormatBibTeXAll(entries))
	if err != nil {
		t.Fatal(err)
	}
	if len(reparseadas) != 3 || !reflect.DeepEqual(reparseadas[0].Fields, esperados) {
		t.Errorf("ida y vuelta: %v", reparseadas)
	}
	if !strings.Contains(FormatBibTeX(e), "@article{tabares2026cafe,") {
		t.Errorf("formato: %s", FormatBibTeX(e))
	}
	if _, err := ParseBibTeX("@article{roto, title = {sin cerrar"); err == nil {
		t.Error("BibTeX roto debió dar error")
	}
}

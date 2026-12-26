package documents

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/documentos/office"
)

// leerDOCXExportado hace la ida y vuelta real: los bytes exportados
// se leen con el lector Word de la casa y se devuelve su texto plano
// junto con los elementos, para verificar estructura y no solo que
// el paquete «parece» un ZIP.
func leerDOCXExportado(t *testing.T, datos []byte) (*office.DocumentoWord, string) {
	t.Helper()
	if !bytes.HasPrefix(datos, []byte{'P', 'K', 0x03, 0x04}) {
		t.Fatalf("la exportación no es un paquete ZIP/DOCX: %q", datos[:min(len(datos), 8)])
	}
	doc, err := office.LeerWord(datos)
	if err != nil {
		t.Fatalf("el lector Word no abrió lo exportado: %v", err)
	}
	return doc, doc.TextoPlano()
}

func TestExportDOCXPlantillasIdaYVuelta(t *testing.T) {
	casos := []struct {
		nombre    string
		plantilla Template
		datos     TemplateData
		quiere    []string
	}{
		{
			nombre:    "carta",
			plantilla: TemplateCarta,
			datos: TemplateData{
				Title: "Carta a la Alcaldía", Author: "Lucas Mateo Tabares Franco",
				Recipient: "Alcaldía de Sevilla", Subject: "Arreglo de la vía",
				Place: "Sevilla", Body: "Solicito el arreglo de la vía del **Venado**.",
			},
			quiere: []string{"Carta a la Alcaldía", "Alcaldía de Sevilla", "Asunto: Arreglo de la vía", "Solicito el arreglo de la vía del Venado.", "Atentamente,"},
		},
		{
			nombre:    "informe",
			plantilla: TemplateInforme,
			datos: TemplateData{
				Title: "Informe de broca", Author: "Lucas Mateo Tabares Franco",
				Body: "La infestación subió al 4,5 % en el lote.",
			},
			quiere: []string{"Informe de broca", "Resumen", "Desarrollo", "La infestación subió al 4,5 % en el lote.", "Conclusiones", "Recomendaciones"},
		},
		{
			nombre:    "acta",
			plantilla: TemplateActa,
			datos: TemplateData{
				Title: "Acta de reunión", Place: "Sevilla",
				Attendees: []string{"Ana", "Luis"},
				Body:      "Se acordó vender el café.",
			},
			quiere: []string{"Acta de reunión", "Asistentes", "Ana", "Luis", "Orden del día", "1. [Punto 1]", "Acuerdos y compromisos", "Acuerdo\tResponsable\tFecha", "Firmas"},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := newTestStore(t)
			creado, err := s.Create(CreateInput{
				Title: c.datos.Title, Template: c.plantilla,
				Author: c.datos.Author, Recipient: c.datos.Recipient,
				Subject: c.datos.Subject, Place: c.datos.Place,
				Attendees: c.datos.Attendees, Content: c.datos.Body,
			})
			if err != nil {
				t.Fatal(err)
			}

			// Export solo renderiza: bytes en memoria, nada a disco.
			out, err := s.Export(creado.Name, ExportWord)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(out.Name, ".docx") || out.Format != ExportWord {
				t.Fatalf("nombre/formato inesperados: %+v", out)
			}
			if out.Content != "" || len(out.Bytes) == 0 {
				t.Fatalf("el binario debe ir en Bytes, no en Content: content=%q bytes=%d", out.Content, len(out.Bytes))
			}
			if _, err := os.Stat(filepath.Join(s.Dir, "exportaciones")); !os.IsNotExist(err) {
				t.Fatal("Export no debe escribir archivos")
			}
			_, texto := leerDOCXExportado(t, out.Bytes)
			for _, quiere := range c.quiere {
				if !strings.Contains(texto, quiere) {
					t.Errorf("docx de %s sin %q:\n%s", c.nombre, quiere, texto)
				}
			}
			if strings.Contains(texto, "**") || strings.Contains(texto, "# ") {
				t.Errorf("docx de %s conservó marcas Markdown:\n%s", c.nombre, texto)
			}

			// WriteExport persiste atómico 0600 y el archivo leído de
			// disco es exactamente el paquete renderizado.
			escrito, err := s.WriteExport(creado.Name, ExportWord)
			if err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(escrito.Path)
			if err != nil {
				t.Fatal(err)
			}
			if perm := info.Mode().Perm(); perm != 0o600 {
				t.Errorf("permiso de exportación = %o, esperaba 600", perm)
			}
			enDisco, err := os.ReadFile(escrito.Path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(enDisco, escrito.Bytes) {
				t.Fatal("lo escrito en disco difiere de lo renderizado")
			}
			if _, textoDisco := leerDOCXExportado(t, enDisco); textoDisco != texto {
				t.Fatal("la ida y vuelta desde disco cambió el texto")
			}
		})
	}
}

func TestExportDOCXEstructuraYEnLinea(t *testing.T) {
	md := "# Título <con> & ñ\n\n" +
		"Texto con **negrita**, *cursiva*, ***ambas***, `código **literal**` y [enlace](https://example.com) y [malo](javascript:alert(1)) y snake_case_intacto.\n\n" +
		"## Sección\n\n- uno\n- dos\n\n1. primero\n2. segundo\n\n> cita importante\n\n---\n\n" +
		"| Insumo | Dosis |\n|---|---|\n| Urea | 25 kg/ha |\n"
	datos, err := ExportDOCX("Título <con> & ñ", md)
	if err != nil {
		t.Fatal(err)
	}
	doc, texto := leerDOCXExportado(t, datos)
	for _, quiere := range []string{
		"Título <con> & ñ",
		"enlace (https://example.com)",
		"malo y snake_case_intacto",
		"1. primero",
		"cita importante",
		"Insumo\tDosis",
		"Urea\t25 kg/ha",
	} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("docx sin %q:\n%s", quiere, texto)
		}
	}
	if strings.Contains(texto, "javascript:") || strings.Contains(texto, "**negrita**") {
		t.Errorf("docx conservó marcas o esquema inseguro:\n%s", texto)
	}
	// Estructura: título 1, título 2, viñetas y tabla reales, y runs
	// con negrita/cursiva donde el Markdown los pidió.
	var tipos []string
	var vioNegrita, vioCursiva, vioAmbas bool
	for _, e := range doc.Elementos {
		tipos = append(tipos, e.Tipo)
		for _, r := range e.Runs {
			switch {
			case r.Texto == "negrita" && r.Negrita && !r.Cursiva:
				vioNegrita = true
			case r.Texto == "cursiva" && r.Cursiva && !r.Negrita:
				vioCursiva = true
			case r.Texto == "ambas" && r.Negrita && r.Cursiva:
				vioAmbas = true
			}
		}
	}
	for _, quiere := range []string{"titulo1", "titulo2", "vineta", "tabla"} {
		encontrado := false
		for _, tipo := range tipos {
			if tipo == quiere {
				encontrado = true
			}
		}
		if !encontrado {
			t.Errorf("sin elemento %q en %v", quiere, tipos)
		}
	}
	if !vioNegrita || !vioCursiva || !vioAmbas {
		t.Errorf("runs en línea mal: negrita=%v cursiva=%v ambas=%v", vioNegrita, vioCursiva, vioAmbas)
	}
	// El título «# » del Markdown no se duplica con el título dado.
	if strings.Count(texto, "Título <con> & ñ") != 1 {
		t.Errorf("título duplicado:\n%s", texto)
	}
}

func TestExportDOCXSinTituloMarkdownYVacio(t *testing.T) {
	datos, err := ExportDOCX("Apunte de campo", "Solo texto plano.\r\nSegunda línea.\r\n")
	if err != nil {
		t.Fatal(err)
	}
	doc, texto := leerDOCXExportado(t, datos)
	if len(doc.Elementos) == 0 || doc.Elementos[0].Tipo != "titulo1" {
		t.Fatalf("debió anteponer el título como titulo1: %+v", doc.Elementos)
	}
	if !strings.Contains(texto, "Apunte de campo") || !strings.Contains(texto, "Segunda línea.") {
		t.Fatalf("texto inesperado:\n%s", texto)
	}

	vacio, err := ExportDOCX("", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, textoVacio := leerDOCXExportado(t, vacio); strings.TrimSpace(textoVacio) != "" {
		t.Fatalf("docx vacío con texto: %q", textoVacio)
	}

	if _, err := ExportDOCX("grande", strings.Repeat("a", maxDOCXMarkdownBytes+1)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("entrada gigante: error %v, esperaba ErrInvalid", err)
	}
}

func TestParseExportFormatDOCX(t *testing.T) {
	for _, palabra := range []string{"docx", ".docx", "DOCX", "word", " Word "} {
		f, err := ParseExportFormat(palabra)
		if err != nil || f != ExportWord {
			t.Errorf("ParseExportFormat(%q) = %q, %v", palabra, f, err)
		}
	}
	if _, err := ParseExportFormat("pdf"); !errors.Is(err, ErrInvalid) {
		t.Errorf("pdf no es formato de exportación del cajón: %v", err)
	}
}

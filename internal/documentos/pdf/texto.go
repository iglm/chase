package pdf

import (
	"strings"

	"github.com/iglm/chase/internal/pdfread"
)

// Lectura de texto delegada en el motor único (pdfread): mismas
// páginas, mismo orden de lectura en doble columna y mismos
// límites que usa el resto de Chase. Este archivo solo adapta la
// API histórica del paquete.

// Palabra es una palabra con su caja (x0, y0, x1, y1) en puntos
// PDF, tal como la entrega el motor único.
type Palabra = pdfread.Word

// ContarPaginas devuelve el número de páginas del PDF.
func ContarPaginas(datos []byte) (int, error) {
	d, err := analizar(datos)
	if err != nil {
		return 0, err
	}
	return len(d.paginas), nil
}

// ExtraerTexto devuelve el texto de cada página, en orden de
// lectura (doble columna detectada por coordenadas). Las páginas
// sin texto extraíble quedan como cadena vacía.
func ExtraerTexto(datos []byte) ([]string, error) {
	return ExtraerTextoConLimites(datos, LimitesPorDefecto())
}

// ExtraerTextoConLimites es ExtraerTexto con límites explícitos del
// motor único.
func ExtraerTextoConLimites(datos []byte, lim Limits) ([]string, error) {
	doc, err := pdfread.OpenBytes(datos, pdfread.WithLimits(lim))
	if err != nil {
		return nil, traducirError(err)
	}
	if doc.Info().Encrypted {
		return nil, ErrCifrado
	}
	return doc.PageTexts(), nil
}

// ExtraerTextoCompleto une las páginas con una línea en blanco.
func ExtraerTextoCompleto(datos []byte) (string, error) {
	paginas, err := ExtraerTexto(datos)
	if err != nil {
		return "", err
	}
	return strings.Join(paginas, "\n\n"), nil
}

// ExtraerPalabras devuelve las palabras de una página (1-basada)
// con coordenadas (x0, y0, x1, y1), en orden de lectura, para
// detectar tablas y columnas estilo pdfplumber ligero.
func ExtraerPalabras(datos []byte, pagina int) ([]Palabra, error) {
	doc, err := pdfread.OpenBytes(datos, pdfread.WithLimits(LimitesPorDefecto()))
	if err != nil {
		return nil, traducirError(err)
	}
	if doc.Info().Encrypted {
		return nil, ErrCifrado
	}
	return doc.PageWords(pagina)
}

package pdf

import "github.com/iglm/chase/internal/pdfread"

// Limits es el tipo de límites del motor único (pdfread.Limits):
// un solo motor y unos solos límites para leer, extraer palabras y
// manipular. Los campos en cero toman los valores por defecto.
type Limits = pdfread.Limits

// LimitesPorDefecto devuelve los límites compartidos por defecto.
func LimitesPorDefecto() Limits { return pdfread.DefaultLimits() }

// Constantes históricas del paquete, alineadas con los valores por
// defecto del motor único (verificado por prueba).
const (
	MaxPDFBytes       = 32 << 20 // 32 MiB archivo
	MaxPDFPages       = 2000     // tope de páginas procesadas
	MaxPDFTextBytes   = 4 << 20  // 4 MiB texto extraído
	MaxPDFStreamBytes = 16 << 20 // 16 MiB flujo descomprimido (anti zip-bomb)
)

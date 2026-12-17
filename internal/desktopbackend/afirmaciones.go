package desktopbackend

import (
	"fmt"
	"strings"
	"time"
)

// TipoAfirmacion clasifica el respaldo de una afirmación (D20).
type TipoAfirmacion string

const (
	ConFuente TipoAfirmacion = "fuente"   // externa: exige fuente y fecha
	Calculada TipoAfirmacion = "calculo"  // exige fórmula visible
	Incierta  TipoAfirmacion = "incierto" // etiquetada como incierta
)

// Afirmacion es una afirmación de una respuesta con su respaldo (D20).
type Afirmacion struct {
	Texto   string         `json:"texto"`
	Tipo    TipoAfirmacion `json:"tipo"`
	Fuente  string         `json:"fuente,omitempty"` // URL o cita
	Fecha   time.Time      `json:"fecha,omitempty"`  // fecha de la fuente
	Formula string         `json:"formula,omitempty"`
	Certeza float64        `json:"certeza"` // 0..1
}

// Validar exige: fuente+fecha para externas, fórmula para calculadas,
// certeza en rango y, si es incierta, certeza < 0.8 (no disfrazarla).
func (a Afirmacion) Validar() error {
	if strings.TrimSpace(a.Texto) == "" {
		return fmt.Errorf("afirmación vacía")
	}
	if a.Certeza < 0 || a.Certeza > 1 {
		return fmt.Errorf("certeza fuera de 0..1: %v", a.Certeza)
	}
	switch a.Tipo {
	case ConFuente:
		if a.Fuente == "" || a.Fecha.IsZero() {
			return fmt.Errorf("afirmación externa sin fuente o sin fecha: %q", a.Texto)
		}
	case Calculada:
		if strings.TrimSpace(a.Formula) == "" {
			return fmt.Errorf("afirmación calculada sin fórmula: %q", a.Texto)
		}
	case Incierta:
		if a.Certeza >= 0.8 {
			return fmt.Errorf("incierta con certeza alta, reclasificar: %q", a.Texto)
		}
	default:
		return fmt.Errorf("tipo de afirmación desconocido: %q", a.Tipo)
	}
	return nil
}

// EtiquetaUI es el distintivo que la UI muestra junto a la afirmación (D20).
func (a Afirmacion) EtiquetaUI() string {
	switch a.Tipo {
	case ConFuente:
		return fmt.Sprintf("[fuente: %s · %s · certeza %.0f%%]", a.Fuente, a.Fecha.Format("2006-01-02"), a.Certeza*100)
	case Calculada:
		return fmt.Sprintf("[cálculo: %s · certeza %.0f%%]", a.Formula, a.Certeza*100)
	default:
		return fmt.Sprintf("[incierto · certeza %.0f%%]", a.Certeza*100)
	}
}

// Auditar devuelve los errores de una respuesta completa; vacío = ninguna
// afirmación sin fuente ni etiqueta (prueba D20).
func Auditar(as []Afirmacion) []error {
	var errs []error
	for _, a := range as {
		if err := a.Validar(); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// RenderRespuesta une afirmaciones con su etiqueta para la UI.
func RenderRespuesta(as []Afirmacion) string {
	partes := make([]string, len(as))
	for i, a := range as {
		partes[i] = a.Texto + " " + a.EtiquetaUI()
	}
	return strings.Join(partes, "\n")
}

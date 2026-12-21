// Package editorial: pipeline de producción verificable con compuertas (libros, informes, cursos, documentación: todo dominio).
// Investigación -> esquema -> borrador -> revisión en frío -> depósito -> curso/video.
// Cada compuerta exige evidencia nombrada; quien produce no se revisa solo;
// el historial lleva cadena de hash (auditable, no reescribible en silencio).
package editorial

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type Etapa string

const (
	Investigacion Etapa = "investigacion"
	Esquema       Etapa = "esquema"
	Borrador      Etapa = "borrador"
	RevisionFrio  Etapa = "revision_en_frio"
	Deposito      Etapa = "deposito"
	Difusion      Etapa = "difusion" // curso/video
	Cerrada       Etapa = "cerrada"
)

var orden = []Etapa{Investigacion, Esquema, Borrador, RevisionFrio, Deposito, Difusion, Cerrada}

type Evidencia struct {
	Etapa   Etapa
	Actor   string
	Detalle string // DOI, ruta, conteo, veredicto: evidencia nombrada
	Fecha   time.Time
	Hash    string
}

type Obra struct {
	Titulo    string
	Productor string
	Etapa     Etapa
	DOI       string
	Historial []Evidencia
}

var reDOI = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)

func NuevaObra(titulo, productor string) *Obra {
	return &Obra{Titulo: titulo, Productor: productor, Etapa: Investigacion}
}

func (o *Obra) siguiente() (Etapa, bool) {
	for i, e := range orden {
		if e == o.Etapa && i+1 < len(orden) {
			return orden[i+1], true
		}
	}
	return "", false
}

// Avanzar aplica la compuerta de la etapa destino. Sin evidencia no hay avance.
func (o *Obra) Avanzar(actor, detalle string, ahora time.Time) error {
	destino, ok := o.siguiente()
	if !ok {
		return errors.New("obra ya cerrada")
	}
	if strings.TrimSpace(detalle) == "" {
		return fmt.Errorf("compuerta %s: falta evidencia nombrada", destino)
	}
	switch destino {
	case RevisionFrio:
		// la revisión la hace otro; el productor no se aprueba solo
		if actor == o.Productor {
			return errors.New("compuerta revision_en_frio: el productor no se revisa solo")
		}
		if !strings.Contains(strings.ToUpper(detalle), "PASA") {
			return errors.New("compuerta revision_en_frio: el detalle debe traer veredicto PASA")
		}
	case Deposito:
		doi := extraerDOI(detalle)
		if doi == "" {
			return errors.New("compuerta deposito: falta DOI válido en la evidencia")
		}
		o.DOI = doi
	case Difusion:
		if o.DOI == "" {
			return errors.New("compuerta difusion: sin DOI no hay curso/video")
		}
	}
	prev := ""
	if len(o.Historial) > 0 {
		prev = o.Historial[len(o.Historial)-1].Hash
	}
	h := sha256.Sum256([]byte(prev + "|" + string(destino) + "|" + actor + "|" + detalle + "|" + ahora.Format(time.RFC3339)))
	o.Historial = append(o.Historial, Evidencia{Etapa: destino, Actor: actor, Detalle: detalle, Fecha: ahora, Hash: hex.EncodeToString(h[:])})
	o.Etapa = destino
	return nil
}

func extraerDOI(s string) string {
	for _, campo := range strings.Fields(s) {
		campo = strings.Trim(campo, "(),;")
		if reDOI.MatchString(campo) {
			return campo
		}
	}
	return ""
}

// VerificarCadena re-computa los hash del historial.
func (o *Obra) VerificarCadena() bool {
	prev := ""
	for _, e := range o.Historial {
		h := sha256.Sum256([]byte(prev + "|" + string(e.Etapa) + "|" + e.Actor + "|" + e.Detalle + "|" + e.Fecha.Format(time.RFC3339)))
		if hex.EncodeToString(h[:]) != e.Hash {
			return false
		}
		prev = e.Hash
	}
	return true
}

// ChequeosManuscrito: compuertas de contenido antes de revisión.
type Hallazgo struct{ Regla, Detalle string }

func ChequeosManuscrito(texto string, minPalabras int) []Hallazgo {
	var out []Hallazgo
	palabras := len(strings.Fields(texto))
	if palabras < minPalabras {
		out = append(out, Hallazgo{"extension", fmt.Sprintf("%d palabras < mínimo %d", palabras, minPalabras)})
	}
	for _, marca := range []string{"TODO", "XXX", "[por verificar]", "lorem ipsum"} {
		if strings.Contains(strings.ToLower(texto), strings.ToLower(marca)) {
			out = append(out, Hallazgo{"marcador_pendiente", marca})
		}
	}
	if !strings.Contains(texto, "10.") {
		out = append(out, Hallazgo{"sin_citas_doi", "ningún DOI citado"})
	}
	return out
}

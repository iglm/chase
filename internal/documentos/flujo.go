package documentos

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/filita"
)

type Ruta string

const (
	RutaTexto   Ruta = "texto"
	RutaTabla   Ruta = "tabla"
	RutaPDF     Ruta = "pdf"
	RutaGeo     Ruta = "geo"
	RutaOCR     Ruta = "ocr"
	RutaRechazo Ruta = "rechazo"
)

// OCR es el motor de lectura de imágenes. Sin motor instalado
// (MotorOCR nil) el preflight lo declara y no encola: nada queda
// «analizando» esperando un OCR que no existe en el equipo.
type OCR interface {
	Leer(imagen []byte) (texto string, confianza float64, err error)
}

type Flujo struct {
	Cola     *filita.Cola
	MotorOCR OCR
	MaxBytes int
}

func TipoReal(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("%PDF")):
		return "pdf"
	case bytes.HasPrefix(b, []byte{0x50, 0x4b, 0x03, 0x04}):
		return "zip"
	case bytes.HasPrefix(b, []byte{0xff, 0xd8}):
		return "jpg"
	case bytes.HasPrefix(b, []byte{0x89, 'P', 'N', 'G'}):
		return "png"
	case len(b) >= 12 && bytes.HasPrefix(b, []byte("RIFF")) && string(b[8:12]) == "WEBP":
		return "webp"
	default:
		return "otro"
	}
}

func tieneExt(nombre string, exts ...string) bool {
	for _, e := range exts {
		if strings.HasSuffix(nombre, e) {
			return true
		}
	}
	return false
}

// Preflight decide la ruta por magic bytes antes de encolar, y solo
// promete lo que el lector real del agente sabe abrir (PDF, office
// xlsx/docx, OpenDocument ods/odt verificado con LeerODF de este
// mismo paquete, csv/tsv, gpx/kml, txt/md/json/html; imagen solo
// con OCR instalado). Un .ods/.odt cuyo contenedor no sea el ODF
// declarado se rechaza aquí, con el motivo, sin tocar la filita.
func (f *Flujo) Preflight(nombre string, b []byte) (Ruta, string) {
	if len(b) == 0 {
		return RutaRechazo, "el archivo llegó vacío"
	}
	if f != nil && f.MaxBytes > 0 && len(b) > f.MaxBytes {
		return RutaRechazo, "el archivo supera el tamaño máximo"
	}
	n := strings.ToLower(nombre)
	tipo := TipoReal(b)
	switch {
	case tipo == "pdf":
		return RutaPDF, ""
	case tipo == "jpg" || tipo == "png" || tipo == "webp":
		if f == nil || f.MotorOCR == nil {
			return RutaRechazo, "es una imagen y el OCR no está instalado en este equipo; no lo dejo analizando"
		}
		return RutaOCR, ""
	case tipo == "zip":
		if tieneExt(n, ".ods", ".odt") {
			// No basta el magic ZIP: se verifica con el lector
			// real (contenedor, mimetype, cuerpo y límites) antes
			// de prometer la ruta.
			if _, err := LeerODF(n, b); err != nil {
				return RutaRechazo, fmt.Sprintf("«%s» dice ser OpenDocument pero no lo pude leer como tal: %v; no lo encolo a ciegas.", nombre, err)
			}
			return RutaTabla, ""
		}
		if tieneExt(n, ".xlsx", ".docx") {
			return RutaTabla, ""
		}
		return RutaRechazo, fmt.Sprintf("«%s» es un ZIP y todavía no lo leo así. Sí puedo con PDF, Excel, Word, CSV, texto e imágenes con OCR.", nombre)
	case tieneExt(n, ".xlsx", ".ods", ".docx", ".odt"):
		return RutaRechazo, fmt.Sprintf("«%s» dice ser de oficina pero por dentro no lo es; no lo encolo a ciegas.", nombre)
	case tieneExt(n, ".jpg", ".jpeg", ".png", ".webp", ".gif"):
		return RutaRechazo, fmt.Sprintf("«%s» dice ser imagen pero por dentro no lo es; no lo encolo a ciegas.", nombre)
	case tieneExt(n, ".csv", ".tsv"):
		return RutaTabla, ""
	case tieneExt(n, ".gpx", ".kml"):
		return RutaGeo, ""
	case tieneExt(n, ".txt", ".md", ".json", ".html"):
		return RutaTexto, ""
	default:
		return RutaRechazo, fmt.Sprintf("«%s» es un archivo %s y todavía no lo leo. Sí puedo con PDF, Excel, Word, CSV, texto e imágenes con OCR.", nombre, tipo)
	}
}

// Recibir valida antes de encolar: lo rechazado nunca toca la
// filita. Reenviar el mismo contenido (mismo hash) no reprocesa:
// devuelve el estado ya alcanzado, y «ya lo leí» solo se dice con
// resultado en mano, nunca sobre una misión sin texto.
func (f *Flujo) Recibir(nombre string, b []byte) string {
	ruta, motivo := f.Preflight(nombre, b)
	if ruta == RutaRechazo {
		return motivo
	}
	if f == nil || f.Cola == nil {
		return "no tengo la filita de documentos lista; no lo dejo analizando"
	}
	m, nueva := f.Cola.Encolar(nombre, string(ruta), b)
	// Copia sin carrera: otro worker puede estar drenando esta
	// misma misión mientras este chat la reenvía.
	estado, ok := f.Cola.Buscar(m.ID)
	if !ok {
		return fmt.Sprintf("Recibí «%s», va por la ruta %s.", nombre, ruta)
	}
	if !nueva {
		switch estado.Estado {
		case filita.Completada:
			if strings.TrimSpace(estado.Resultado) == "" {
				return "Ese documento ya pasó por la filita pero quedó sin texto; no lo doy por leído."
			}
			return "Ya lo leí: " + estado.Resultado
		case filita.Fallida, filita.Cancelada:
			if strings.TrimSpace(estado.Motivo) == "" {
				return "Ya lo intenté y falló sin motivo registrado."
			}
			return "Ya lo intenté y falló: " + estado.Motivo
		default:
			return fmt.Sprintf("«%s» ya está en la filita (ruta %s); no lo encolo dos veces.", nombre, ruta)
		}
	}
	return fmt.Sprintf("Recibí «%s», va por la ruta %s.", nombre, ruta)
}

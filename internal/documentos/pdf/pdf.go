// Paquete pdf: generación y manipulación de PDF con solo biblioteca
// estándar, sobre el motor único de lectura de internal/pdfread.
//
// Unificación (ítem 4 de la Ola 1): este paquete ya no tiene un
// segundo analizador. La extracción de texto, las palabras con
// coordenadas, la expansión de flujos de objetos (ObjStm), los
// filtros con predictores PNG/TIFF y los límites anti zip-bomb
// viven en pdfread (un solo motor, unos solos Limits); aquí quedan
// la generación (generar.go), la manipulación de páginas
// (manipular.go, que copia objetos del grafo ya expandido por
// pdfread.ParseRaw) y las utilidades de diccionario en texto que la
// renumeración necesita. Fuera de alcance, declarado: PDF cifrado,
// OCR y texto como contornos vectoriales.
package pdf

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/pdfread"
)

var (
	// ErrCifrado: el PDF está cifrado; no se intenta descifrar.
	ErrCifrado = errors.New("pdf: documento cifrado, fuera de alcance")
	// ErrNoPDF: la entrada no empieza como un PDF.
	ErrNoPDF = errors.New("pdf: la entrada no es un PDF")
)

type objeto struct {
	num       int
	dict      string // diccionario (o cuerpo completo si no hay flujo)
	flujo     []byte // bytes crudos del flujo, aún codificados
	hayFlujo  bool
	expandido bool // vino de un ObjStm
	raw       *pdfread.RawObject
}

type documento struct {
	objetos map[int]*objeto
	paginas []*pagina
}

type pagina struct {
	num       int
	obj       *objeto
	recursos  string // valor crudo de /Resources (ref o dict), heredado si falta
	mediaBox  string
	heredados map[string]string
}

var reRef = regexp.MustCompile(`(\d+)[ \t]+(\d+)[ \t]+R\b`)

// analizar delega en el motor único: pdfread.ParseRaw expande los
// ObjStm, resuelve el árbol de páginas con herencia y aplica los
// límites compartidos. Aquí solo se adapta el grafo a los tipos que
// la manipulación ya usaba.
func analizar(datos []byte) (*documento, error) {
	return analizarConLimites(datos, LimitesPorDefecto())
}

func analizarConLimites(datos []byte, lim Limits) (*documento, error) {
	rd, err := pdfread.ParseRaw(datos, lim)
	if err != nil {
		return nil, traducirError(err)
	}
	d := &documento{objetos: make(map[int]*objeto, len(rd.Objects))}
	for num, ro := range rd.Objects {
		d.objetos[num] = &objeto{
			num: num, dict: ro.Dict, flujo: ro.Stream,
			hayFlujo: ro.HasStream, expandido: ro.Expanded, raw: ro,
		}
	}
	for _, rp := range rd.Pages {
		d.paginas = append(d.paginas, &pagina{
			num: rp.Num, obj: d.objetos[rp.Num],
			recursos: rp.Resources, mediaBox: rp.MediaBox,
			heredados: rp.Inherited,
		})
	}
	return d, nil
}

// traducirError conserva los errores históricos del paquete sin
// perder la cadena del motor (errors.Is funciona con ambos).
func traducirError(err error) error {
	switch {
	case errors.Is(err, pdfread.ErrNotPDF):
		return fmt.Errorf("%w: %w", ErrNoPDF, err)
	case errors.Is(err, pdfread.ErrEncrypted):
		return fmt.Errorf("%w: %w", ErrCifrado, err)
	default:
		return err
	}
}

// decodificarFlujo decodifica con la cadena de filtros y
// predictores del motor único, acotada por los límites compartidos.
func decodificarFlujo(o *objeto) ([]byte, error) {
	if o == nil || o.raw == nil || !o.hayFlujo {
		return nil, fmt.Errorf("pdf: objeto sin flujo")
	}
	return o.raw.Decode(LimitesPorDefecto())
}

// --- utilidades de diccionario (texto, para renumerar al copiar) ---

var reTipo = regexp.MustCompile(`/Type\s*/([A-Za-z]+)`)

func tipoDe(dict string) string {
	m := reTipo.FindStringSubmatch(dict)
	if m == nil {
		return ""
	}
	return m[1]
}

// valorEnDict devuelve el valor crudo de /Clave: una referencia, un
// diccionario <<...>> balanceado, un arreglo [...] balanceado, un
// nombre o un número.
func valorEnDict(dict, clave string) (string, bool) {
	idx := strings.Index(dict, "/"+clave)
	for idx >= 0 {
		despues := idx + 1 + len(clave)
		// La clave debe terminar ahí (no /ResourcesX).
		if despues < len(dict) && esLetraDict(dict[despues]) {
			sig := strings.Index(dict[despues:], "/"+clave)
			if sig < 0 {
				return "", false
			}
			idx = despues + sig
			continue
		}
		resto := strings.TrimLeft(dict[despues:], " \t\r\n")
		switch {
		case strings.HasPrefix(resto, "<<"):
			return balanceado(resto, "<<", ">>"), true
		case strings.HasPrefix(resto, "["):
			return balanceado(resto, "[", "]"), true
		default:
			// Referencia pegada a la siguiente clave: "45 0 R/MediaBox".
			if m := regexp.MustCompile(`^(\d+)\s+(\d+)\s+R\b`).FindStringSubmatch(resto); m != nil {
				return m[1] + " " + m[2] + " R", true
			}
			campos := strings.Fields(resto)
			if len(campos) >= 1 {
				return campos[0], true
			}
			return "", false
		}
	}
	return "", false
}

func esLetraDict(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func balanceado(s, abre, cierra string) string {
	prof := 0
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], abre) {
			prof++
			i += len(abre)
			continue
		}
		if strings.HasPrefix(s[i:], cierra) {
			prof--
			i += len(cierra)
			if prof == 0 {
				return s[:i]
			}
			continue
		}
		i++
	}
	return s
}

// --- decodificación de flujos ---

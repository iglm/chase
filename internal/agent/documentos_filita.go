package agent

// Integración documentos/filita (arreglo documentos-OCR): la
// entrada de documentos pasa por documentos.Recibir —preflight por
// magic bytes antes de encolar, lo no soportado y la imagen sin OCR
// se declaran de una vez y nunca tocan la cola— y el worker que ya
// corre el documento (la filita por chat de Telegram) drena con
// filita.Drenar antes de responder, así cada documento sale con
// estado final en la misma respuesta y nada queda «analizando».
// Reenviar el mismo contenido no reprocesa: el hash devuelve la
// misión ya cerrada y el texto guardado restaura el hilo.
// No hay OCR real en esta integración: MotorOCR queda nil y la
// imagen se declara en el preflight, sin encolarse.

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/iglm/chase/internal/documentos"
	"github.com/iglm/chase/internal/filita"
)

// maxDocsLeidos acota el texto guardado para reenvíos; la misión
// (hash+estado+ficha) vive en la cola con su propia poda mayor.
const maxDocsLeidos = 16

// maxRunasTextoLeido acota cada texto guardado (cabeza+cola, como
// la sesión): la respuesta con caption busca fragmentos en él sin
// retener el PDF entero por cada reenvío posible.
const maxRunasTextoLeido = 200_000

type docLeido struct {
	ficha     string
	text      string
	docAnswer string
	caption   string // la pregunta con que se calculó docAnswer
}

// documentosHolder es el estado compartido entre clones: un solo
// flujo (una cola) y el texto de los últimos documentos leídos.
type documentosHolder struct {
	flujo *documentos.Flujo

	mu       sync.Mutex
	leidos   map[string]docLeido
	orden    []string
	captions map[string]string
}

func nuevoDocumentosHolder() *documentosHolder {
	return &documentosHolder{
		// Sin MotorOCR: no hay OCR real instalado y el preflight
		// lo declara. MaxBytes en 0: sin tope nuevo aquí; el
		// canal que descarga ya acota (Telegram 20 MiB).
		flujo:    &documentos.Flujo{Cola: filita.Nueva()},
		leidos:   map[string]docLeido{},
		captions: map[string]string{},
	}
}

// documentosHolder devuelve el holder compartido, creándolo si el
// agente nunca pasó por ensureShared (tests, llamada directa).
func (a *Agent) documentosHolder() *documentosHolder {
	if a.docsFilita != nil {
		return a.docsFilita
	}
	agentSharedInitMu.Lock()
	defer agentSharedInitMu.Unlock()
	if a.docsFilita == nil {
		a.docsFilita = nuevoDocumentosHolder()
	}
	return a.docsFilita
}

// registrarCaption guarda la primera pregunta vista para una
// misión: el ejecutor genérico la usa para la respuesta de tabla,
// y un reenvío con otra pregunta no la pisa (responde desde el
// texto guardado).
func (h *documentosHolder) registrarCaption(id, caption string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.captions[id]; !ok {
		h.captions[id] = caption
	}
}

func (h *documentosHolder) captionDe(id string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.captions[id]
}

func (h *documentosHolder) guardarLeido(id string, d docLeido) {
	d.text = acotarTextoLeido(d.text)
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.leidos[id]; !ok {
		h.orden = append(h.orden, id)
	}
	h.leidos[id] = d
	delete(h.captions, id)
	for len(h.orden) > maxDocsLeidos {
		delete(h.leidos, h.orden[0])
		h.orden = h.orden[1:]
	}
}

func (h *documentosHolder) leido(id string) (docLeido, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d, ok := h.leidos[id]
	return d, ok
}

func acotarTextoLeido(text string) string {
	r := []rune(text)
	if len(r) <= maxRunasTextoLeido {
		return text
	}
	half := maxRunasTextoLeido / 2
	return string(r[:half]) + "\n[…documento largo, parte media omitida…]\n" + string(r[len(r)-half:])
}

// ejecutar es el ejecutor genérico de filita.Drenar: trabaja solo
// con la misión (nombre, ruta, contenido), nunca con los bytes del
// chat que casualmente drena. La extracción local es determinista,
// así que su fallo es permanente: reintentar lo mismo no lo arregla
// y la misión cierra fallida con el motivo, en estado final.
func (h *documentosHolder) ejecutar(ctx context.Context, m *filita.Mision) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err // turno cerrado: no extraigo tras el cierre declarado
	}
	ruta := documentos.Ruta(m.Tarea)
	if ruta == documentos.RutaOCR {
		// Inalcanzable sin motor (el preflight rechaza la imagen);
		// defensa por si una misión OCR llega por otra vía.
		return "", filita.ErrorPermanente{Msg: "es una imagen y el OCR no está instalado en este equipo; no lo dejo analizando"}
	}
	caption := h.captionDe(m.ID)
	ficha, text, docAnswer, err := extractDocumentBytesRuta(m.Nombre, m.Contenido, caption, ruta)
	if err != nil {
		return "", filita.ErrorPermanente{Msg: shortErr(err)}
	}
	if strings.TrimSpace(text) == "" {
		return "", filita.ErrorPermanente{Msg: "quedó sin texto extraíble; no lo doy por leído"}
	}
	if strings.TrimSpace(ficha) == "" {
		ficha = "📄 " + m.Nombre
	}
	h.guardarLeido(m.ID, docLeido{ficha: ficha, text: text, docAnswer: docAnswer, caption: caption})
	// El Resultado de la misión es la ficha: texto corto y real,
	// lo que un reenvío puede citar como «ya lo leí» sin volcar
	// el documento entero.
	return ficha, nil
}

// recibirYDrenar corre el flujo completo en el worker actual:
// preflight y Recibir antes de encolar nada, Drenar hasta estado
// final, y el documento leído (o el motivo declarado) de vuelta.
// declaracion, si no viene vacía, es la respuesta ya redactada
// para el usuario (rechazo de preflight o reenvío ya fallido con
// su «ya lo intenté» y la evidencia); si viene vacía, el llamador
// compone el «no pude leer» con el motivo del error.
func (h *documentosHolder) recibirYDrenar(ctx context.Context, name string, data []byte, caption string) (leido docLeido, declaracion string, err error) {
	ruta, _ := h.flujo.Preflight(name, data)
	if ruta == documentos.RutaRechazo {
		// Recibir revalida y declara sin encolar: la filita ni se toca.
		return docLeido{}, h.flujo.Recibir(name, data), fmt.Errorf("rechazado en preflight")
	}
	id := filita.IDDe(string(ruta), data)
	h.registrarCaption(id, caption)
	msgRecibir := h.flujo.Recibir(name, data)
	if strings.HasPrefix(msgRecibir, "Ya lo intenté") {
		declaracion = msgRecibir
	}

	m, ok := h.flujo.Cola.Buscar(id)
	if ok && (m.Estado == filita.Pendiente || m.Estado == filita.Corriendo) {
		h.flujo.Cola.DrenarContext(ctx, h.ejecutar)
		m, ok = h.flujo.Cola.Buscar(id)
	}
	if !ok {
		return docLeido{}, declaracion, fmt.Errorf("la misión del documento no quedó registrada; no lo doy por leído")
	}
	switch m.Estado {
	case filita.Completada:
		if d, hit := h.leido(id); hit && strings.TrimSpace(d.text) != "" {
			return d, declaracion, nil
		}
		// Misión cerrada pero texto ya podado de la caché: se
		// reextrae de los bytes que el usuario trae en la mano
		// para restaurar su hilo, sin reencolar la misión.
		ficha, text, docAnswer, xerr := extractDocumentBytesRuta(name, data, caption, ruta)
		if xerr != nil || strings.TrimSpace(text) == "" {
			return docLeido{}, declaracion, fmt.Errorf("ya lo había leído (%s) pero no conservo su texto en este hilo", strings.TrimSpace(m.Resultado))
		}
		d := docLeido{ficha: ficha, text: text, docAnswer: docAnswer, caption: caption}
		h.guardarLeido(id, d)
		return d, declaracion, nil
	case filita.Fallida, filita.Cancelada:
		motivo := strings.TrimSpace(m.Motivo)
		if motivo == "" {
			motivo = "falló sin motivo registrado"
		}
		return docLeido{}, declaracion, fmt.Errorf("%s", motivo)
	default:
		// Drenar garantiza estado final; si algo lo impidió, se
		// declara en vez de fingir que sigue analizando.
		return docLeido{}, declaracion, fmt.Errorf("quedó en estado %s sin cerrar; no lo doy por leído", m.Estado)
	}
}

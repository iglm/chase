package d51d100

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------- D61: corrección de vocabulario propio del dictado ----------

// CorregirVocabulario aplica el diccionario propio (nombres, lotes,
// productos) sobre la transcripción, sin tocar el resto. Claves
// insensibles a mayúsculas; el valor se inserta tal cual.
func CorregirVocabulario(texto string, vocab map[string]string) string {
	claves := make([]string, 0, len(vocab))
	for k := range vocab {
		claves = append(claves, k)
	}
	sort.Slice(claves, func(i, j int) bool { return len(claves[i]) > len(claves[j]) })
	out := texto
	for _, k := range claves {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(k) + `\b`)
		out = re.ReplaceAllString(out, vocab[k])
	}
	return out
}

// ---------- D62: conversación por voz con interrupción ----------

// ConversacionVoz es la máquina de estados manos libres: la
// interrupción (barge-in) corta la lectura sin perder el contexto.
type ConversacionVoz struct {
	Estado   string   // escuchando|pensando|hablando|silencio
	Contexto []string // turnos conservados
}

func (c *ConversacionVoz) Escuchar(turno string) {
	c.Contexto = append(c.Contexto, turno)
	c.Estado = "pensando"
}
func (c *ConversacionVoz) Hablar() { c.Estado = "hablando" }

// Interrumpir corta el habla y vuelve a escuchar con el contexto
// intacto: retoma sin repetir todo.
func (c *ConversacionVoz) Interrumpir() {
	if c.Estado == "hablando" {
		c.Estado = "escuchando"
	}
}
func (c *ConversacionVoz) SilencioFisico() { c.Estado = "silencio" }

// ---------- D63: acta de reunión desde transcripción con marcas ----------

// LineaTiempo es un fragmento transcrito con su marca.
type LineaTiempo struct {
	Segundos int
	Texto    string
}

var marcaRe = regexp.MustCompile(`^\[?(\d{1,2}):(\d{2})(?::(\d{2}))?\]?\s*(.*)$`)

// ParsearTranscripcion lee líneas "[mm:ss] texto" o "[hh:mm:ss] texto".
func ParsearTranscripcion(s string) []LineaTiempo {
	var out []LineaTiempo
	for _, ln := range strings.Split(s, "\n") {
		m := marcaRe.FindStringSubmatch(strings.TrimSpace(ln))
		if m == nil || strings.TrimSpace(m[4]) == "" {
			continue
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		seg := a*60 + b
		if m[3] != "" {
			c, _ := strconv.Atoi(m[3])
			seg = a*3600 + b*60 + c
		}
		out = append(out, LineaTiempo{seg, strings.TrimSpace(m[4])})
	}
	return out
}

// ActaReunion extrae acuerdos, tareas y cifras SOLO de lo dicho:
// cero tareas inventadas. Cada ítem cita su marca de tiempo.
type ActaReunion struct {
	Acuerdos []string
	Tareas   []string
	Cifras   []string
}

var cifraRe = regexp.MustCompile(`\b\d+(?:[.,]\d+)?\s?(?:%|kg|g|ha|pesos|dólares|usd|litros|bultos|sacos)?\b`)

func Acta(lineas []LineaTiempo) ActaReunion {
	var a ActaReunion
	for _, l := range lineas {
		low := strings.ToLower(l.Texto)
		cita := fmt.Sprintf("[%02d:%02d] %s", l.Segundos/60, l.Segundos%60, l.Texto)
		switch {
		case strings.Contains(low, "acordamos") || strings.Contains(low, "queda acordado") || strings.Contains(low, "decidimos"):
			a.Acuerdos = append(a.Acuerdos, cita)
		case strings.Contains(low, "tarea:") || strings.Contains(low, "queda encargado") || strings.Contains(low, "se encarga"):
			a.Tareas = append(a.Tareas, cita)
		}
		if cifraRe.MatchString(l.Texto) && (strings.Contains(low, "precio") || strings.Contains(low, "dosis") || strings.Contains(low, "costo") || strings.Contains(low, "total")) {
			a.Cifras = append(a.Cifras, cita)
		}
	}
	return a
}

// ---------- D64: lectura en voz alta reanudable ----------

// TrozoTTS es una frase leíble con su encabezado vigente.
type TrozoTTS struct {
	Encabezado string
	Texto      string
}

// TrocearParaVoz parte por encabezados Markdown y frases: pausar y
// reanudar en la frase exacta es guardar el índice.
func TrocearParaVoz(doc string) []TrozoTTS {
	var out []TrozoTTS
	enc := ""
	for _, ln := range strings.Split(doc, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "#") {
			enc = strings.TrimSpace(strings.TrimLeft(t, "#"))
			out = append(out, TrozoTTS{enc, enc})
			continue
		}
		if t == "" {
			continue
		}
		for _, frase := range regexp.MustCompile(`[^.!?]+[.!?]?`).FindAllString(t, -1) {
			if f := strings.TrimSpace(frase); f != "" {
				out = append(out, TrozoTTS{enc, f})
			}
		}
	}
	return out
}

// SaltarAEncabezado devuelve el índice del primer trozo de un título.
func SaltarAEncabezado(trozos []TrozoTTS, titulo string) int {
	for i, t := range trozos {
		if strings.EqualFold(t.Encabezado, titulo) {
			return i
		}
	}
	return -1
}

// ---------- D65: imagen pegada, acciones y EXIF fuera ----------

// TipoImagen detecta por magic bytes, no por extensión.
func TipoImagen(b []byte) string {
	switch {
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "jpeg"
	case len(b) > 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', 13, 10, 26, 10}):
		return "png"
	case len(b) > 6 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a"):
		return "gif"
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "webp"
	}
	return ""
}

// QuitarEXIFJPEG retira los segmentos APP1 (EXIF/XMP: GPS, equipo)
// de un JPEG sin tocar la imagen. Dato sensible fuera antes de
// cualquier análisis o envío.
func QuitarEXIFJPEG(b []byte) []byte {
	if TipoImagen(b) != "jpeg" {
		return b
	}
	out := []byte{0xFF, 0xD8}
	i := 2
	for i+4 <= len(b) {
		if b[i] != 0xFF {
			return append(out, b[i:]...)
		}
		marcador := b[i+1]
		if marcador == 0xDA { // SOS: resto es imagen
			return append(out, b[i:]...)
		}
		largo := int(b[i+2])<<8 | int(b[i+3])
		if largo < 2 || i+2+largo > len(b) {
			return append(out, b[i:]...)
		}
		if marcador != 0xE1 { // APP1 fuera
			out = append(out, b[i:i+2+largo]...)
		}
		i += 2 + largo
	}
	return append(out, b[i:]...)
}

// AccionesImagen propone qué hacer con la imagen pegada.
func AccionesImagen() []string {
	return []string{"extraer texto (OCR local)", "explicar el error de la captura", "contar elementos", "comparar con otra imagen"}
}

// ---------- D66: preguntas por minuto sobre video ----------

// BuscarEnVideo encuentra el minuto donde se dice algo, citando la
// marca. No sube el archivo: trabaja sobre la transcripción local.
func BuscarEnVideo(lineas []LineaTiempo, pregunta string) (LineaTiempo, bool) {
	q := palabras(pregunta)
	mejor, score := -1, 0
	for i, l := range lineas {
		s := 0
		for w := range palabras(l.Texto) {
			if q[w] {
				s++
			}
		}
		if s > score {
			mejor, score = i, s
		}
	}
	if mejor < 0 || score == 0 {
		return LineaTiempo{}, false
	}
	return lineas[mejor], true
}

// ---------- D67: cámara/micrófono con permiso por sesión ----------

// PermisoSesion concede cámara/micrófono solo por la sesión, con
// registro de encendido y apagado. Nada graba por defecto.
type PermisoSesion struct {
	Dispositivo string
	Desde       time.Time
	Hasta       time.Time
	Registro    []string
	activo      bool
}

func ConcederPermiso(dispositivo string, duracion time.Duration, ahora time.Time) *PermisoSesion {
	return &PermisoSesion{Dispositivo: dispositivo, Desde: ahora, Hasta: ahora.Add(duracion),
		Registro: []string{fmt.Sprintf("%s encendido %s (permiso de sesión)", dispositivo, ahora.Format(time.RFC3339))},
		activo:   true}
}

// Vigente: vencido el plazo, el dispositivo se apaga solo.
func (p *PermisoSesion) Vigente(ahora time.Time) bool {
	if p.activo && !ahora.Before(p.Hasta) {
		p.Cerrar(ahora)
	}
	return p.activo
}

func (p *PermisoSesion) Cerrar(ahora time.Time) {
	if p.activo {
		p.activo = false
		p.Registro = append(p.Registro, fmt.Sprintf("%s apagado %s", p.Dispositivo, ahora.Format(time.RFC3339)))
	}
}

// ---------- D68: croquis a polígono con área ----------

// Punto es un vértice del croquis en metros (tras confirmar escala).
type Punto struct{ X, Y float64 }

// AreaPoligonoM2 aplica la fórmula de la lazada (shoelace).
func AreaPoligonoM2(pts []Punto) float64 {
	if len(pts) < 3 {
		return 0
	}
	suma := 0.0
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		suma += p.X*q.Y - q.X*p.Y
	}
	return math.Abs(suma) / 2
}

// ---------- D69: subtítulos en vivo sin guardar por defecto ----------

// Subtitulo es un segmento con ventana de tiempo.
type Subtitulo struct {
	DesdeSeg, HastaSeg int
	Texto              string
}

// Subtitular parte la transcripción en ventanas legibles. Guardar
// es decisión aparte: por defecto no se guarda archivo alguno.
func Subtitular(lineas []LineaTiempo, ventanaSeg int) []Subtitulo {
	if ventanaSeg <= 0 {
		ventanaSeg = 4
	}
	var out []Subtitulo
	for _, l := range lineas {
		out = append(out, Subtitulo{l.Segundos, l.Segundos + ventanaSeg, l.Texto})
	}
	return out
}

// ---------- D70: bandeja multimodal universal ----------

// PiezaBandeja es lo soltado/pegado, clasificado con procedencia.
type PiezaBandeja struct {
	Nombre      string `json:"nombre"`
	Clase       string `json:"clase"` // texto|audio|imagen|pdf|enlace|carpeta|hoja|otro
	Accion      string `json:"accion_propuesta"`
	Huella      string `json:"huella_sha256"`
	Procedencia string `json:"procedencia"`
}

// ClasificarPieza decide por magic bytes y extensión, a 0 tokens.
func ClasificarPieza(nombre string, contenido []byte, procedencia string) PiezaBandeja {
	p := PiezaBandeja{Nombre: nombre, Procedencia: procedencia, Huella: HuellaFuente(string(contenido))}
	ext := strings.ToLower(filepath.Ext(nombre))
	switch {
	case TipoImagen(contenido) != "":
		p.Clase, p.Accion = "imagen", "extraer texto o explicar (EXIF fuera primero)"
	case len(contenido) > 4 && string(contenido[:4]) == "%PDF":
		p.Clase, p.Accion = "pdf", "indexar y resumir por fragmentos relevantes"
	case strings.HasPrefix(strings.TrimSpace(string(contenido)), "http://") || strings.HasPrefix(strings.TrimSpace(string(contenido)), "https://"):
		p.Clase, p.Accion = "enlace", "leer como dato no confiable y resumir con procedencia"
	case ext == ".ogg" || ext == ".mp3" || ext == ".wav" || ext == ".m4a" || ext == ".opus":
		p.Clase, p.Accion = "audio", "transcribir local y enrutar herramienta-primero"
	case ext == ".csv" || ext == ".xlsx" || ext == ".tsv":
		p.Clase, p.Accion = "hoja", "tabla tipada: totales y anomalías a 0 tokens"
	case ext == ".txt" || ext == ".md" || ext == ".markdown" || ext == ".log":
		p.Clase, p.Accion = "texto", "archivar en memoria con procedencia"
	case ext == "":
		p.Clase, p.Accion = "carpeta", "inventariar sin mover nada"
	default:
		p.Clase, p.Accion = "otro", "preguntar qué hacer; no ejecutar nada"
	}
	return p
}

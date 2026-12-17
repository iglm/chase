// Package canalesux holds the deterministic, 0-token cores of ideas
// 51-60 (channels, UX, accessibility): terminal suggestions and
// destructive-action guard (51), drag-and-drop classification (52),
// Telegram buttons (53), WhatsApp family menu (54), plain language
// (57), accessibility preferences and WCAG contrast (58), cross-channel
// continuity codes and single-notice dedup (59) and field mode (60).
// Channel transports already exist (internal/telegram, internal/whatsapp,
// internal/desktop, internal/router); this package is the shared logic
// they can call without spending tokens.
package canalesux

import (
	"bytes"
	"crypto/sha256"
	"encoding/base32"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// --- 51: terminal sin comandos ---

// Sugerir returns history entries starting with the typed prefix,
// most recent first, deduplicated, capped at max (default 5).
func Sugerir(historial []string, prefijo string, max int) []string {
	if max <= 0 {
		max = 5
	}
	p := strings.ToLower(strings.TrimSpace(prefijo))
	seen := map[string]bool{}
	var out []string
	for i := len(historial) - 1; i >= 0 && len(out) < max; i-- {
		h := strings.TrimSpace(historial[i])
		if h == "" || seen[strings.ToLower(h)] {
			continue
		}
		if p == "" || strings.HasPrefix(strings.ToLower(h), p) {
			seen[strings.ToLower(h)] = true
			out = append(out, h)
		}
	}
	return out
}

var destructivos = []string{"borra", "borrar", "elimina", "eliminar", "formatea", "rm ", "paga", "pagar", "envia todo", "vacía", "vacia"}

// EsDestructivo reports whether the request needs confirmation first.
func EsDestructivo(texto string) bool {
	t := " " + strings.ToLower(texto) + " "
	for _, d := range destructivos {
		if strings.Contains(t, d) {
			return true
		}
	}
	return false
}

// ConfirmacionDestructiva is the plain-language gate for 51/57.
func ConfirmacionDestructiva(texto string) string {
	return "Esto no se puede deshacer fácil: «" + strings.TrimSpace(texto) +
		"». ¿Seguro? Responde «sí, hazlo» o «no»."
}

// --- 52: arrastrar y soltar ---

// AccionPropuesta is one big-button action offered after a drop.
type AccionPropuesta struct{ ID, Etiqueta string }

// Clasificar identifies a dropped file by magic bytes first, then by
// extension, and proposes plain-language actions. 0 tokens.
func Clasificar(nombre string, cabecera []byte) (string, []AccionPropuesta) {
	tipo := "desconocido"
	switch {
	case bytes.HasPrefix(cabecera, []byte("%PDF")):
		tipo = "pdf"
	case bytes.HasPrefix(cabecera, []byte{0x89, 'P', 'N', 'G'}), bytes.HasPrefix(cabecera, []byte{0xFF, 0xD8}):
		tipo = "foto"
	case bytes.HasPrefix(cabecera, []byte("OggS")), bytes.HasPrefix(cabecera, []byte("ID3")):
		tipo = "audio"
	case bytes.HasPrefix(cabecera, []byte("PK\x03\x04")):
		tipo = "comprimido"
	default:
		ext := strings.ToLower(nombre)
		if i := strings.LastIndex(ext, "."); i >= 0 {
			switch ext[i+1:] {
			case "mp3", "wav", "m4a", "ogg", "opus":
				tipo = "audio"
			case "jpg", "jpeg", "png", "webp":
				tipo = "foto"
			case "pdf":
				tipo = "pdf"
			case "csv", "xlsx", "xls":
				tipo = "tabla"
			case "txt", "md":
				tipo = "texto"
			}
		}
	}
	acciones := map[string][]AccionPropuesta{
		"audio":      {{"transcribir", "Escuchar y pasar a texto"}, {"guardar", "Guardar como nota"}},
		"foto":       {{"leer", "Leer lo que dice"}, {"guardar", "Guardar en la biblioteca"}},
		"pdf":        {{"resumir", "Resumir"}, {"buscar", "Buscar un dato adentro"}, {"guardar", "Guardar"}},
		"tabla":      {{"totales", "Ver totales"}, {"guardar", "Guardar"}},
		"texto":      {{"guardar", "Guardar como nota"}, {"resumir", "Resumir"}},
		"comprimido": {{"revisar", "Revisar qué trae (sin abrirlo todo)"}},
	}
	if a, ok := acciones[tipo]; ok {
		return tipo, a
	}
	return tipo, []AccionPropuesta{{"guardar", "Guardar"}, {"preguntar", "Preguntarle a Chase qué es"}}
}

// --- 53: Telegram con botones ---

// Boton is one inline-keyboard button (text + callback data).
type Boton struct{ Texto, Data string }

// TecladoRespuesta is the standard reply keyboard of idea 53.
func TecladoRespuesta() [][]Boton {
	return [][]Boton{
		{{"Guardar", "guardar"}, {"Corregir", "corregir"}},
		{{"Escuchar respuesta", "escuchar"}, {"Ver detalle", "detalle"}},
	}
}

// ValidarCallback accepts only the declared callback actions, so a
// forged callback can never invent a new action.
func ValidarCallback(data string) bool {
	switch data {
	case "guardar", "corregir", "escuchar", "detalle":
		return true
	}
	return false
}

// --- 54: WhatsApp modo familiar ---

// MenuFamiliar is the numbered, jargon-free menu.
func MenuFamiliar() string {
	return "Hola, soy Chase. Escribe el número o mándame un audio:\n" +
		"1. Guardar una nota\n2. Escuchar mis notas\n3. Borrar una nota\n4. Hablar con Chase"
}

// OpcionMenu maps a menu reply to an action id.
func OpcionMenu(entrada string) (string, bool) {
	switch strings.TrimSpace(entrada) {
	case "1":
		return "guardar-nota", true
	case "2":
		return "escuchar-notas", true
	case "3":
		return "borrar-nota", true
	case "4":
		return "hablar", true
	}
	return "", false
}

func soloDigitos(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// EsAutorizado checks the family allowlist by digits only, so
// "+57 300 123 4567" and "573001234567" are the same person.
// An empty list authorizes nobody (fail closed).
func EsAutorizado(numero string, lista []string) bool {
	n := soloDigitos(numero)
	if n == "" {
		return false
	}
	for _, l := range lista {
		if soloDigitos(l) == n {
			return true
		}
	}
	return false
}

// --- 57: persona no técnica ---

var mensajesLlanos = map[string]string{
	"sin-red":          "No hay internet ahora. Guardé tu pedido y lo hago apenas vuelva la señal; no tienes que repetirlo.",
	"archivo-danado":   "Ese archivo llegó dañado y no lo pude abrir. Si puedes, mándalo otra vez; lo demás quedó guardado.",
	"audio-inaudible":  "No se entendió el audio (mucho ruido). Acércate al micrófono y grábalo de nuevo, por favor.",
	"permiso-denegado": "No tengo permiso para eso todavía. Pídele al dueño que lo autorice; mientras tanto no hice ningún cambio.",
	"ambiguo":          "Entendí dos cosas posibles y no quiero adivinar. ¿Me lo dices de otra forma o eliges una opción?",
}

// MensajeLlano translates an error code into what happened + what to do.
func MensajeLlano(codigo string) string {
	if m, ok := mensajesLlanos[codigo]; ok {
		return m
	}
	return "Algo salió mal de mi lado, no del tuyo. No se perdió nada; inténtalo otra vez en un momento."
}

// NoEntiendo is the text behind the "No entiendo" button.
func NoEntiendo() string {
	return "Claro, te lo explico simple: dime qué quieres lograr (por ejemplo «guardar esta nota») y yo me encargo de los pasos."
}

// --- 58: accesibilidad ---

// Preferencias are the accessibility settings of idea 58.
type Preferencias struct {
	LetraGrande, ContrasteAlto, ReducirMovimiento, Subtitulos bool
}

// CSS renders the preferences as CSS custom properties for Desktop.
func (p Preferencias) CSS() string {
	letra, contraste, movimiento := "16px", "normal", "auto"
	if p.LetraGrande {
		letra = "20px"
	}
	if p.ContrasteAlto {
		contraste = "alto"
	}
	if p.ReducirMovimiento {
		movimiento = "reducido"
	}
	return fmt.Sprintf(":root{--chase-letra:%s;--chase-contraste:%s;--chase-movimiento:%s}", letra, contraste, movimiento)
}

func luminancia(hex string) (float64, error) {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 6 {
		return 0, fmt.Errorf("color %q: se espera #RRGGBB", hex)
	}
	var lin [3]float64
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(hex[i*2:i*2+2], 16, 8)
		if err != nil {
			return 0, err
		}
		c := float64(v) / 255
		if c <= 0.03928 {
			lin[i] = c / 12.92
		} else {
			lin[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*lin[0] + 0.7152*lin[1] + 0.0722*lin[2], nil
}

// ContrasteRatio is the WCAG 2.x contrast ratio between two #RRGGBB colors.
func ContrasteRatio(frente, fondo string) (float64, error) {
	l1, err := luminancia(frente)
	if err != nil {
		return 0, err
	}
	l2, err := luminancia(fondo)
	if err != nil {
		return 0, err
	}
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05), nil
}

// CumpleAA reports WCAG AA: 4.5:1 normal text, 3:1 large text.
func CumpleAA(ratio float64, textoGrande bool) bool {
	if textoGrande {
		return ratio >= 3
	}
	return ratio >= 4.5
}

// --- 59: continuidad entre canales ---

// CodigoCorto derives an 8-char continuity code from session + expiry.
// It carries no data; the receiving channel looks the session up.
func CodigoCorto(sesion string, expira time.Time) string {
	sum := sha256.Sum256([]byte(sesion + "|" + expira.UTC().Format(time.RFC3339)))
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:5])
}

// VerificarCodigo recomputes and compares, rejecting expired codes.
func VerificarCodigo(codigo, sesion string, expira, ahora time.Time) bool {
	if ahora.After(expira) {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(codigo), CodigoCorto(sesion, expira))
}

// Avisos guarantees a task notifies on exactly one channel (59):
// the first DebeAvisar for a key wins, later channels stay silent.
type Avisos struct{ vistos map[string]bool }

// NuevoAvisos creates an empty single-notice registry.
func NuevoAvisos() *Avisos { return &Avisos{vistos: map[string]bool{}} }

// DebeAvisar returns true only the first time a key is seen.
func (a *Avisos) DebeAvisar(clave string) bool {
	if a.vistos[clave] {
		return false
	}
	a.vistos[clave] = true
	return true
}

// --- 60: modo campo ---

// MensajeCampo is one queued outbound item in field mode.
type MensajeCampo struct {
	Texto   string
	Urgente bool
	Bytes   int
}

// OrdenarCampo sends urgent first, then smallest first (cheap data).
func OrdenarCampo(msgs []MensajeCampo) []MensajeCampo {
	out := append([]MensajeCampo(nil), msgs...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Urgente != out[j].Urgente {
			return out[i].Urgente
		}
		return out[i].Bytes < out[j].Bytes
	})
	return out
}

// EnHorarioSilencioso handles ranges that wrap past midnight (22->6).
func EnHorarioSilencioso(hora, desde, hasta int) bool {
	if desde <= hasta {
		return hora >= desde && hora < hasta
	}
	return hora >= desde || hora < hasta
}

// DebeComprimir: on a slow link, audios over ~200 KB get compressed
// before sending; text always goes first (see OrdenarCampo).
func DebeComprimir(bytes int, redLenta bool) bool {
	return redLenta && bytes > 200_000
}

// ResumenAvisos groups queued notices into a single summary (60),
// instead of one buzz per message when signal returns.
func ResumenAvisos(msgs []MensajeCampo) string {
	if len(msgs) == 0 {
		return ""
	}
	if len(msgs) == 1 {
		return msgs[0].Texto
	}
	urgentes := 0
	for _, m := range msgs {
		if m.Urgente {
			urgentes++
		}
	}
	return fmt.Sprintf("Tienes %d avisos guardados (%d urgentes). El primero: %s",
		len(msgs), urgentes, msgs[0].Texto)
}

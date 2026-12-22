package emparejamiento

// Política SecondPhone de apps protegidas y acciones sensibles.
//
// Una IA con manos en un teléfono actúa como el dueño en las apps
// no bloqueadas; por eso el alcance se diseña potrero por potrero:
// solo lectura por defecto, las categorías protegidas se niegan
// (desbloquear una app protegida sería decisión expresa por app,
// nunca global, y no es parte de este patrón) y toda acción
// sensible pide aprobación del dueño una por una, aunque la app no
// esté protegida. La auditoría guarda hash y decisión, jamás
// tokens, pantalla, portapapeles ni el texto libre de la acción.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Decision es el veredicto de la política.
type Decision string

const (
	// Permitir: solo lectura en app no protegida.
	Permitir Decision = "allow"
	// Denegar: app o categoría protegida.
	Denegar Decision = "deny"
	// RequiereAprobacion: acción sensible o no reconocida como
	// solo lectura; el dueño aprueba esa acción concreta o no va.
	RequiereAprobacion Decision = "require-approval"
)

// Solicitud describe lo que se quiere hacer, sin contenido: nombre
// de la app, su categoría si se conoce y la acción en palabras.
// Nunca pantalla, portapapeles ni texto de mensajes.
type Solicitud struct {
	App       string
	Categoria string
	Accion    string
}

// Resultado es el veredicto con su porqué en español.
type Resultado struct {
	Decision        Decision
	Motivo          string
	Categoria       string // categoría protegida detectada, si hubo
	AccionDetectada string // verbo sensible o de lectura detectado
}

// CategoriasProtegidas nombra las categorías negadas por defecto.
func CategoriasProtegidas() []string {
	return []string{
		"banca", "pagos", "salud", "gobierno",
		"correo principal", "mensajería principal",
		"autenticadores", "contraseñas",
	}
}

// palabras protegidas por categoría: raíces (prefijo de token) y
// tokens exactos, en español e inglés, incluidas apps conocidas de
// cada categoría para que el nombre solo ya bloquee.
var protegidas = []struct {
	categoria string
	raices    []string // raíces para app/categoría declaradas
	exactas   []string // tokens exactos para app/categoría
	apps      []string // nombres de app que bloquean aunque vengan en la acción
}{
	{"banca",
		[]string{"banc", "bank"},
		[]string{"bancolombia", "davivienda", "bbva", "scotiabank", "bancoomeva", "bancamia"},
		[]string{"bancolombia", "davivienda", "bbva", "scotiabank"}},
	{"pagos",
		[]string{"pago", "pagar", "wallet", "billetera"},
		[]string{"nequi", "daviplata", "paypal", "payu", "mercadopago", "binance", "coinbase"},
		[]string{"nequi", "daviplata", "paypal", "mercadopago", "binance", "coinbase"}},
	{"salud",
		[]string{"salud", "health", "clinic", "hospital", "medical", "medic"},
		[]string{"eps", "ips", "sura", "sanitas", "coosalud", "nuevaeps"},
		[]string{"sanitas", "coosalud", "nuevaeps"}},
	{"gobierno",
		[]string{"gobierno", "gubernamental", "alcaldia", "ministerio", "registraduria"},
		[]string{"gov", "gob", "dian", "simit", "runt", "icfes", "prosperidadsocial"},
		[]string{"dian", "simit", "runt", "icfes"}},
	{"correo principal",
		[]string{"correo", "email", "gmail", "outlook", "protonmail", "hotmail", "yahoo"},
		[]string{"mail"},
		[]string{"gmail", "outlook", "protonmail", "hotmail"}},
	{"mensajería principal",
		[]string{"mensaj", "whatsapp", "telegram", "messenger", "signal"},
		[]string{"sms", "imessage"},
		[]string{"whatsapp", "telegram", "messenger", "signal"}},
	{"autenticadores",
		[]string{"autentic", "authentic", "totp", "authy"},
		[]string{"2fa", "otp"},
		[]string{"authy", "authenticator"}},
	{"contraseñas",
		[]string{"contrasen", "password", "bitwarden", "1password", "keepass", "lastpass"},
		[]string{"vaultwarden"},
		[]string{"bitwarden", "1password", "keepass", "lastpass", "vaultwarden"}},
}

// acciones sensibles: raíces de verbo en español e inglés. Pagar y
// transferir entran por comprar/pagos: mover plata siempre aprueba
// el dueño, aunque la app no esté protegida.
var sensibles = []struct {
	nombre  string
	raices  []string
	exactas []string
}{
	{"enviar", []string{"envi"}, []string{"send", "sent"}},
	{"llamar", []string{"llam"}, []string{"call", "dial"}},
	{"comprar", []string{"compr", "transfer"}, []string{"buy", "purchase", "pay", "pagar", "pago"}},
	{"instalar", []string{"instal"}, []string{"install"}},
	{"borrar", []string{"borr", "elimin"}, []string{"delete", "remove", "erase"}},
	{"compartir", []string{"compart", "public"}, []string{"share", "publish", "post"}},
}

// verbos de solo lectura reconocidos; cualquier otra acción no se
// presume inocente: pide aprobación.
var deLectura = map[string]bool{
	"leer": true, "ver": true, "listar": true, "buscar": true,
	"consultar": true, "mostrar": true, "revisar": true, "abrir": true,
	"read": true, "list": true, "get": true, "search": true,
	"view": true, "show": true, "check": true, "status": true,
	"open": true, "fetch": true, "find": true,
}

// Evaluar aplica la política: protegida niega, sensible pide
// aprobación, solo lectura en app común permite, y lo no reconocido
// pide aprobación (solo lectura por defecto, no al revés).
func Evaluar(s Solicitud) Resultado {
	// La categoría protegida se detecta en la app/categoría
	// declaradas. En la acción solo bloquean nombres de app
	// concretos (Gmail, WhatsApp, Bancolombia): palabras genéricas
	// de la frase como "mensaje", "pagar" o "salud" son la acción,
	// no la app, y caen en la regla de acciones sensibles.
	textoApp := tokens(s.App + " " + s.Categoria)
	textoAccion := tokens(s.Accion)
	for _, p := range protegidas {
		if coincide(textoApp, p.raices, p.exactas) || coincide(textoAccion, p.apps, nil) {
			return Resultado{
				Decision:  Denegar,
				Categoria: p.categoria,
				Motivo:    fmt.Sprintf("la categoría %s está protegida por defecto: Chase no actúa ahí como si fueras tú; desbloquear una app así sería tu decisión expresa por esa app, nunca un permiso global", p.categoria),
			}
		}
	}
	accion := tokens(s.Accion)
	for _, sen := range sensibles {
		if coincide(accion, sen.raices, sen.exactas) {
			return Resultado{
				Decision:        RequiereAprobacion,
				AccionDetectada: sen.nombre,
				Motivo:          fmt.Sprintf("%s es una acción sensible: necesita tu aprobación para esta vez concreta antes de hacerse", sen.nombre),
			}
		}
	}
	for _, t := range accion {
		if deLectura[t] {
			return Resultado{
				Decision:        Permitir,
				AccionDetectada: t,
				Motivo:          "solo lectura en una app no protegida: permitido por defecto",
			}
		}
	}
	return Resultado{
		Decision: RequiereAprobacion,
		Motivo:   "esa acción no se reconoce como solo lectura, y el defecto es solo lectura: necesita tu aprobación para esta vez concreta",
	}
}

func coincide(toks, raices, exactas []string) bool {
	for _, t := range toks {
		for _, e := range exactas {
			if t == e {
				return true
			}
		}
		for _, r := range raices {
			if strings.HasPrefix(t, r) {
				return true
			}
		}
	}
	return false
}

// tokens parte en palabras minúsculas sin acentos: "Contraseñas" y
// "contrasenas" son la misma palabra para la política.
func tokens(s string) []string {
	s = strings.Map(func(r rune) rune {
		switch unicode.ToLower(r) {
		case 'á', 'à', 'ä':
			return 'a'
		case 'é', 'è', 'ë':
			return 'e'
		case 'í', 'ì', 'ï':
			return 'i'
		case 'ó', 'ò', 'ö':
			return 'o'
		case 'ú', 'ù', 'ü':
			return 'u'
		case 'ñ':
			return 'n'
		default:
			return unicode.ToLower(r)
		}
	}, s)
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// RegistroAuditoria es el recibo sin secretos de una decisión o de
// un evento de emparejamiento: cuándo, hash de la app o servidor,
// categoría y acción detectadas, decisión y hash del propio
// registro. Nunca tokens, pantalla, portapapeles ni texto libre.
type RegistroAuditoria struct {
	Cuando          time.Time `json:"cuando"`
	AppHash         string    `json:"app_hash"`
	Categoria       string    `json:"categoria,omitempty"`
	AccionDetectada string    `json:"accion_detectada,omitempty"`
	Decision        Decision  `json:"decision"`
	Motivo          string    `json:"motivo"`
	Hash            string    `json:"hash"`
}

// NuevoRegistro arma el recibo de una solicitud evaluada.
func NuevoRegistro(s Solicitud, r Resultado, cuando time.Time) RegistroAuditoria {
	reg := RegistroAuditoria{
		Cuando:          cuando.UTC(),
		AppHash:         hashCorto(strings.ToLower(strings.TrimSpace(s.App + "|" + s.Categoria))),
		Categoria:       r.Categoria,
		AccionDetectada: r.AccionDetectada,
		Decision:        r.Decision,
		Motivo:          r.Motivo,
	}
	reg.Hash = reg.calcularHash()
	return reg
}

func (r RegistroAuditoria) calcularHash() string {
	canonico := strings.Join([]string{
		r.Cuando.UTC().Format(time.RFC3339Nano), r.AppHash, r.Categoria,
		r.AccionDetectada, string(r.Decision), r.Motivo,
	}, "|")
	suma := sha256.Sum256([]byte(canonico))
	return hex.EncodeToString(suma[:])
}

// RutaAuditoria: junto al estado, gembridge-pairing.auditoria.jsonl
// para la ruta por defecto.
func (a *Almacen) RutaAuditoria() string {
	ext := filepath.Ext(a.Ruta)
	return strings.TrimSuffix(a.Ruta, ext) + ".auditoria.jsonl"
}

// RegistrarAuditoria evalúa la solicitud y deja su recibo sin
// secretos en el archivo de auditoría (0600, una línea JSON por
// decisión). Devuelve el veredicto para que quien llama lo obedezca.
func (a *Almacen) RegistrarAuditoria(s Solicitud) (Resultado, RegistroAuditoria, error) {
	r := Evaluar(s)
	reg := NuevoRegistro(s, r, a.ahora())
	if err := a.anexarAuditoria(reg); err != nil {
		return r, reg, err
	}
	return r, reg, nil
}

// auditarEvento deja recibo de conectar/pausar/reanudar/revocar.
// Es de mejor esfuerzo: la pausa y la revocación (kill switch)
// jamás quedan bloqueadas porque la auditoría falló.
func (a *Almacen) auditarEvento(evento, base string) {
	reg := RegistroAuditoria{
		Cuando:          a.ahora().UTC(),
		AppHash:         hashCorto(strings.ToLower(strings.TrimSpace(base))),
		AccionDetectada: evento,
		Decision:        Permitir,
		Motivo:          "evento de emparejamiento hecho por el dueño en este equipo: " + evento,
	}
	reg.Hash = reg.calcularHash()
	_ = a.anexarAuditoria(reg)
}

func (a *Almacen) anexarAuditoria(reg RegistroAuditoria) error {
	ruta := a.RutaAuditoria()
	dir := filepath.Dir(ruta)
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(reg)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_ = f.Chmod(0o600)
	_, err = f.Write(append(b, '\n'))
	return err
}

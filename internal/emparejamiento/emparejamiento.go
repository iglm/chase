// Package emparejamiento implementa el patrón SecondPhone
// (M-371, autorizado por Lucas) para conectar Chase con el
// GemBridge del propio dueño sin copiar ni mostrar tokens jamás:
// OAuth2 authorization_code con PKCE, registro dinámico de cliente,
// aprobación en el GemBridge del dueño, callback en loopback
// (127.0.0.1, puerto efímero) con state, y recurso /mcp/ro por
// defecto, es decir solo lectura. El token vive únicamente en un
// archivo de estado 0600 que Chase guarda y refresca solo, con
// rotación del token de refresco, pausa local (kill switch que no
// depende de la red) y revocación que borra el estado.
//
// Solo biblioteca estándar (más el cliente HTTP de la casa, httpx,
// por el resolver de Android). Ningún texto de usuario ni error de
// este paquete incluye tokens, códigos de autorización ni el
// verificador PKCE.
package emparejamiento

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/iglm/chase/internal/httpx"
)

// Errores centinela: quien llama decide el texto final, pero todos
// ya traen explicación en español y ninguno lleva secretos.
var (
	// ErrSinEmparejar: no hay estado guardado todavía.
	ErrSinEmparejar = errors.New("sin emparejar: todavía no hay conexión aprobada con tu GemBridge (conecta con: chase emparejar conectar <url-de-tu-GemBridge>)")
	// ErrPausado: el kill switch local está activo.
	ErrPausado = errors.New("emparejamiento pausado por ti: Chase no usa tu GemBridge hasta que reanudes (chase emparejar reanudar)")
	// ErrVencido: el acceso venció y el refresco ya no sirve.
	ErrVencido = errors.New("la conexión con tu GemBridge venció y no se pudo refrescar: vuelve a conectar con chase emparejar conectar <url-de-tu-GemBridge>")
)

// RecursoSoloLectura es el recurso MCP por defecto: solo lectura.
// Pedir control o escritura sería otro alcance, con aprobación
// separada del dueño; este paquete no lo pide.
const RecursoSoloLectura = "/mcp/ro"

// Estado es lo persistido en disco (0600). Contiene los tokens: por
// eso nunca se imprime entero; para mostrar está EstadoPublico.
type Estado struct {
	Version      int       `json:"version"`
	BaseURL      string    `json:"base_url"`
	Recurso      string    `json:"resource"`
	ClienteID    string    `json:"client_id"`
	ClienteSec   string    `json:"client_secret,omitempty"`
	Acceso       string    `json:"access_token"`
	Refresco     string    `json:"refresh_token,omitempty"`
	Vence        time.Time `json:"expires_at"`
	Alcance      string    `json:"scope,omitempty"`
	Pausado      bool      `json:"paused"`
	EmparejadoEn time.Time `json:"paired_at"`
	Actualizado  time.Time `json:"updated_at"`
}

// EstadoPublico es la vista segura del estado: sin tokens ni
// secreto de cliente, lista para mostrarle al dueño.
type EstadoPublico struct {
	Emparejado bool
	BaseURL    string
	Recurso    string
	ClienteID  string
	Alcance    string
	Vence      time.Time
	Pausado    bool
	Ruta       string
}

// Texto explica el estado en español natural, sin secretos.
func (e EstadoPublico) Texto(ahora time.Time) string {
	if !e.Emparejado {
		return "Sin emparejar: Chase todavía no tiene una conexión aprobada con tu GemBridge.\n" +
			"Para conectar sin copiar ningún token, ejecuta: chase emparejar conectar <url-de-tu-GemBridge>\n" +
			"Chase te mostrará un enlace, tú apruebas en tu propio GemBridge y la conexión queda guardada solo en este equipo, en solo lectura."
	}
	var b strings.Builder
	b.WriteString("Emparejado con tu GemBridge, sin tokens copiados a mano.\n")
	fmt.Fprintf(&b, "Servidor: %s\n", e.BaseURL)
	fmt.Fprintf(&b, "Recurso aprobado: %s (solo lectura por defecto)\n", e.Recurso)
	if e.Alcance != "" {
		fmt.Fprintf(&b, "Alcance: %s\n", e.Alcance)
	}
	fmt.Fprintf(&b, "Cliente registrado: %s\n", e.ClienteID)
	switch {
	case e.Vence.IsZero():
		b.WriteString("Vencimiento del acceso: tu GemBridge no lo declaró; Chase refrescará antes de usarlo si hace falta.\n")
	case ahora.After(e.Vence):
		fmt.Fprintf(&b, "Acceso vencido desde %s: Chase lo refrescará solo al usarlo, si el refresco sigue válido.\n", e.Vence.Local().Format("2006-01-02 15:04"))
	default:
		fmt.Fprintf(&b, "Acceso válido hasta %s; Chase lo refresca solo antes de que venza, con rotación.\n", e.Vence.Local().Format("2006-01-02 15:04"))
	}
	if e.Pausado {
		b.WriteString("Estado: PAUSADO por ti. Chase no usa tu GemBridge aunque la conexión exista; reanuda con: chase emparejar reanudar\n")
	} else {
		b.WriteString("Estado: activo. Puedes pausarlo ya mismo, sin depender de la red, con: chase emparejar pausar\n")
	}
	fmt.Fprintf(&b, "Estado guardado en %s (permisos 0600, solo tu usuario). Revocar y borrarlo: chase emparejar revocar\n", e.Ruta)
	b.WriteString("Apps protegidas por defecto (banca, pagos, salud, gobierno, correo y mensajería principales, autenticadores y contraseñas) se niegan, y las acciones sensibles (enviar, llamar, comprar, instalar, borrar, compartir) piden tu aprobación una por una.")
	return b.String()
}

// RutaPorDefecto: CHASE_GEMBRIDGE_STATE si el dueño la fija; si no,
// gembridge-pairing.json dentro de la carpeta de configuración de
// Chase (~/.config/chase en Linux).
func RutaPorDefecto() string {
	if v := strings.TrimSpace(os.Getenv("CHASE_GEMBRIDGE_STATE")); v != "" {
		return v
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return filepath.Join(d, "chase", "gembridge-pairing.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "chase", "gembridge-pairing.json")
}

// Almacen guarda y usa el estado de emparejamiento. Los campos son
// inyectables para pruebas (httptest, reloj fijo); en producción se
// crea con Nuevo o PorDefecto.
type Almacen struct {
	Ruta   string
	HTTP   *http.Client
	Ahora  func() time.Time
	Margen time.Duration // refrescar si vence dentro de este margen
}

// Nuevo crea un almacén sobre una ruta concreta.
func Nuevo(ruta string) *Almacen {
	if strings.TrimSpace(ruta) == "" {
		ruta = RutaPorDefecto()
	}
	return &Almacen{Ruta: ruta, Ahora: time.Now, Margen: time.Minute}
}

// PorDefecto crea el almacén de producción (env o ~/.config/chase).
func PorDefecto() *Almacen { return Nuevo(RutaPorDefecto()) }

func (a *Almacen) ahora() time.Time {
	if a != nil && a.Ahora != nil {
		return a.Ahora()
	}
	return time.Now()
}

func (a *Almacen) margen() time.Duration {
	if a != nil && a.Margen > 0 {
		return a.Margen
	}
	return time.Minute
}

// clienteHTTP devuelve una copia con redirecciones solo al mismo
// origen: un 307 a otro servidor no puede llevarse el token de
// refresco en el cuerpo.
func (a *Almacen) clienteHTTP() *http.Client {
	base := a.HTTP
	if base == nil {
		base = httpx.Client(15 * time.Second)
	}
	copia := *base
	if copia.CheckRedirect == nil {
		copia.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("demasiadas redirecciones")
			}
			if !mismoOrigen(req.URL.String(), via[0].URL.String()) {
				return errors.New("redirección a otro origen rechazada")
			}
			return nil
		}
	}
	return &copia
}

func mismoOrigen(x, y string) bool {
	ux, err1 := url.Parse(x)
	uy, err2 := url.Parse(y)
	if err1 != nil || err2 != nil || ux.Host == "" || uy.Host == "" {
		return false
	}
	return strings.EqualFold(ux.Scheme, uy.Scheme) && strings.EqualFold(ux.Host, uy.Host)
}

// Cargar lee el estado. Sin archivo devuelve ErrSinEmparejar; un
// archivo ilegible o de una versión futura es error (fallar cerrado
// es mejor que adivinar con tokens de por medio).
func (a *Almacen) Cargar() (Estado, error) {
	b, err := os.ReadFile(a.Ruta)
	if errors.Is(err, os.ErrNotExist) {
		return Estado{}, ErrSinEmparejar
	}
	if err != nil {
		return Estado{}, fmt.Errorf("no pude leer el estado de emparejamiento en %s: %w", a.Ruta, err)
	}
	var e Estado
	if err := json.Unmarshal(b, &e); err != nil {
		return Estado{}, fmt.Errorf("el estado de emparejamiento en %s está dañado; revócalo con chase emparejar revocar y vuelve a conectar", a.Ruta)
	}
	if e.Version > 1 {
		return Estado{}, fmt.Errorf("el estado de emparejamiento en %s es de una versión más nueva de Chase; actualiza Chase o revócalo con chase emparejar revocar", a.Ruta)
	}
	if e.BaseURL == "" || e.ClienteID == "" || e.Acceso == "" {
		return Estado{}, fmt.Errorf("el estado de emparejamiento en %s está incompleto; revócalo con chase emparejar revocar y vuelve a conectar", a.Ruta)
	}
	return e, nil
}

// Guardar escribe el estado atómico con permisos 0600: temporal en
// la misma carpeta, chmod antes de escribir, rename al final. La
// carpeta se crea 0700 si no existía (sin tocar permisos de una
// carpeta ajena ya existente, p. ej. si la ruta apunta a /tmp).
func (a *Almacen) Guardar(e Estado) error {
	e.Version = 1
	e.Actualizado = a.ahora().UTC()
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(a.Ruta)
	if dir == "" {
		dir = "."
	}
	_, statErr := os.Stat(dir)
	nueva := errors.Is(statErr, os.ErrNotExist)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("no pude crear la carpeta del estado de emparejamiento: %w", err)
	}
	if nueva {
		_ = os.Chmod(dir, 0o700)
	}
	f, err := os.CreateTemp(dir, ".gembridge-pairing-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.Ruta); err != nil {
		return err
	}
	// Por si el rename heredó algo raro en algún sistema: 0600 sí o sí.
	return os.Chmod(a.Ruta, 0o600)
}

// conCandado serializa entre procesos las operaciones que leen,
// modifican y escriben el estado (refresco con rotación, pausa,
// revocación): dos canales refrescando a la vez invalidarían el
// token rotado del otro, y un refresco tardío no debe resucitar un
// estado recién revocado. Candado huérfano de un proceso muerto se
// retira pasado un minuto y medio.
func (a *Almacen) conCandado(fn func() error) error {
	dir := filepath.Dir(a.Ruta)
	if dir == "" {
		dir = "."
	}
	_ = os.MkdirAll(dir, 0o700)
	candado := a.Ruta + ".lock"
	limite := time.Now().Add(20 * time.Second)
	for {
		f, err := os.OpenFile(candado, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			defer os.Remove(candado)
			return fn()
		}
		if fi, serr := os.Stat(candado); serr == nil && time.Since(fi.ModTime()) > 90*time.Second {
			_ = os.Remove(candado)
			continue
		}
		if time.Now().After(limite) {
			return errors.New("otro proceso de Chase está usando el emparejamiento ahora mismo; inténtalo de nuevo en unos segundos")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// Publico devuelve la vista segura; sin emparejar no es error, es
// simplemente Emparejado=false, para que el estado se pueda mostrar.
func (a *Almacen) Publico() (EstadoPublico, error) {
	e, err := a.Cargar()
	if errors.Is(err, ErrSinEmparejar) {
		return EstadoPublico{Emparejado: false, Ruta: a.Ruta}, nil
	}
	if err != nil {
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	return publicoDe(e, a.Ruta), nil
}

func publicoDe(e Estado, ruta string) EstadoPublico {
	return EstadoPublico{
		Emparejado: true, BaseURL: e.BaseURL, Recurso: e.Recurso,
		ClienteID: e.ClienteID, Alcance: e.Alcance, Vence: e.Vence,
		Pausado: e.Pausado, Ruta: ruta,
	}
}

// Pausar activa el kill switch local: desde ese momento TokenValido
// y el cliente GemBridge se niegan, sin depender de la red.
func (a *Almacen) Pausar() (EstadoPublico, error) { return a.fijarPausa(true) }

// Reanudar levanta la pausa local.
func (a *Almacen) Reanudar() (EstadoPublico, error) { return a.fijarPausa(false) }

func (a *Almacen) fijarPausa(pausado bool) (EstadoPublico, error) {
	var pub EstadoPublico
	err := a.conCandado(func() error {
		e, err := a.Cargar()
		if err != nil {
			return err
		}
		e.Pausado = pausado
		if err := a.Guardar(e); err != nil {
			return err
		}
		pub = publicoDe(e, a.Ruta)
		return nil
	})
	if err != nil {
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	evento := "reanudar"
	if pausado {
		evento = "pausar"
	}
	a.auditarEvento(evento, pub.BaseURL)
	return pub, nil
}

// Revocar borra el estado local (tokens incluidos). Devuelve si
// había algo que borrar. La auditoría sin secretos queda como
// recibo; el token deja de existir en este equipo de inmediato.
func (a *Almacen) Revocar() (bool, error) {
	habia := false
	base := ""
	err := a.conCandado(func() error {
		if e, err := a.Cargar(); err == nil {
			habia = true
			base = e.BaseURL
		} else if !errors.Is(err, ErrSinEmparejar) {
			// Estado dañado: igual se borra, es la salida que el
			// propio mensaje de error recomienda.
			habia = true
		}
		if err := os.Remove(a.Ruta); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no pude borrar el estado de emparejamiento en %s: %w", a.Ruta, err)
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if habia {
		a.auditarEvento("revocar", base)
	}
	return habia, nil
}

// normalizarBase acepta la URL que el dueño escriba (con o sin
// esquema, la base de su GemBridge o directamente el recurso
// /mcp/ro) y devuelve base y recurso absolutos. HTTPS obligatorio
// salvo loopback: los tokens no viajan en claro.
func normalizarBase(cruda, recursoCrudo string) (base, recurso string, err error) {
	cruda = strings.TrimSpace(cruda)
	if cruda == "" {
		return "", "", errors.New("falta la URL de tu GemBridge (uso: chase emparejar conectar <url-de-tu-GemBridge>)")
	}
	if !strings.Contains(cruda, "://") {
		cruda = "https://" + cruda
	}
	u, err := url.Parse(cruda)
	if err != nil || u.Host == "" {
		return "", "", fmt.Errorf("esa URL no se entiende: %q; escribe la de tu GemBridge, por ejemplo https://gembridge.tu-dominio", cruda)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", "", errors.New("la URL de tu GemBridge no debe traer usuario, consulta ni fragmento; escribe solo su dirección")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && esLoopback(u.Hostname())) {
		return "", "", errors.New("tu GemBridge debe ir por HTTPS para que la conexión aprobada no viaje en claro (solo se acepta HTTP en 127.0.0.1/localhost, para pruebas)")
	}
	ruta := strings.TrimSuffix(u.Path, "/")
	switch {
	case strings.HasSuffix(ruta, RecursoSoloLectura):
		recurso = u.Scheme + "://" + u.Host + ruta
		ruta = strings.TrimSuffix(ruta, RecursoSoloLectura)
	case strings.HasSuffix(ruta, "/mcp"):
		ruta = strings.TrimSuffix(ruta, "/mcp")
	}
	base = u.Scheme + "://" + u.Host + ruta
	if strings.TrimSpace(recursoCrudo) != "" {
		r := strings.TrimSpace(recursoCrudo)
		if strings.HasPrefix(r, "/") {
			recurso = u.Scheme + "://" + u.Host + r
		} else {
			ru, rerr := url.Parse(r)
			if rerr != nil || ru.Host == "" || !mismoOrigen(r, base) {
				return "", "", errors.New("el recurso pedido debe vivir en el mismo GemBridge que apruebas; no se aprueba acceso a otro servidor")
			}
			recurso = r
		}
	}
	if recurso == "" {
		recurso = base + RecursoSoloLectura
	}
	return base, recurso, nil
}

func esLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// OpcionesConexion gobierna Conectar. Avisar es obligatorio: recibe
// la URL de autorización para enseñársela al dueño (él aprueba en
// su GemBridge; Chase nunca le pide copiar códigos ni tokens).
type OpcionesConexion struct {
	URL     string        // base de tu GemBridge (o su /mcp/ro)
	Recurso string        // vacío = <base>/mcp/ro, solo lectura
	Alcance string        // vacío = el que tu GemBridge asigne a ese recurso
	Espera  time.Duration // vacío = 5 minutos para aprobar
	Avisar  func(urlAutorizacion string)
}

// Conectar ejecuta el flujo completo: callback loopback en puerto
// efímero, registro dinámico del cliente, URL de autorización con
// PKCE y state para que el dueño apruebe en su GemBridge, e
// intercambio del código por tokens que solo quedan en el estado
// 0600. Devuelve la vista pública, jamás los tokens.
func (a *Almacen) Conectar(ctx context.Context, op OpcionesConexion) (EstadoPublico, error) {
	if op.Avisar == nil {
		return EstadoPublico{Ruta: a.Ruta}, errors.New("falta cómo mostrarte el enlace de aprobación; no conecto a ciegas")
	}
	base, recurso, err := normalizarBase(op.URL, op.Recurso)
	if err != nil {
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	espera := op.Espera
	if espera <= 0 {
		espera = 5 * time.Minute
	}

	escucha, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return EstadoPublico{Ruta: a.Ruta}, fmt.Errorf("no pude abrir el puerto local de retorno para la aprobación: %w", err)
	}
	retorno := "http://" + escucha.Addr().String() + "/callback"

	clienteID, clienteSec, err := a.registrarCliente(ctx, base, retorno, op.Alcance)
	if err != nil {
		escucha.Close()
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	verificador, err := aleatorio()
	if err != nil {
		escucha.Close()
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	estadoCSRF, err := aleatorio()
	if err != nil {
		escucha.Close()
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	suma := sha256.Sum256([]byte(verificador))
	desafio := base64.RawURLEncoding.EncodeToString(suma[:])

	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {clienteID},
		"redirect_uri":          {retorno},
		"state":                 {estadoCSRF},
		"code_challenge":        {desafio},
		"code_challenge_method": {"S256"},
		"resource":              {recurso},
	}
	if strings.TrimSpace(op.Alcance) != "" {
		q.Set("scope", strings.TrimSpace(op.Alcance))
	}
	urlAutorizacion := base + "/oauth/authorize?" + q.Encode()

	type resultado struct {
		codigo string
		err    error
	}
	canal := make(chan resultado, 1)
	var intentosMalos atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		vals := r.URL.Query()
		fallo := func(mensaje string, final bool) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "<!doctype html><html lang=\"es\"><body><h1>Chase no pudo completar la conexión</h1><p>%s</p></body></html>", mensaje)
			if final {
				select {
				case canal <- resultado{err: errors.New(mensaje)}:
				default:
				}
			}
		}
		if subtle.ConstantTimeCompare([]byte(vals.Get("state")), []byte(estadoCSRF)) != 1 {
			if intentosMalos.Add(1) >= 3 {
				fallo("Llegaron respuestas de aprobación que no coinciden con esta conexión; por seguridad la cancelé. Vuelve a ejecutar chase emparejar conectar.", true)
				return
			}
			fallo("Esa respuesta no coincide con esta conexión y la ignoré. Aprueba en el enlace que te mostró Chase.", false)
			return
		}
		if e := vals.Get("error"); e != "" {
			if e == "access_denied" {
				fallo("Rechazaste la aprobación en tu GemBridge, así que Chase no quedó conectado. Cuando quieras, vuelve a ejecutar chase emparejar conectar.", true)
			} else {
				fallo("Tu GemBridge no aprobó la conexión ("+codigoSeguro(e)+"). Revisa tu GemBridge y vuelve a intentarlo.", true)
			}
			return
		}
		codigo := vals.Get("code")
		if codigo == "" {
			fallo("Tu GemBridge respondió sin código de aprobación; vuelve a ejecutar chase emparejar conectar.", true)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><html lang=\"es\"><body><h1>Listo, Chase quedó conectado a tu GemBridge en solo lectura</h1><p>Ya puedes cerrar esta pestaña. No copiaste ningún token: la conexión quedó guardada solo en tu equipo y puedes pausarla o revocarla cuando quieras con chase emparejar pausar o chase emparejar revocar.</p></body></html>")
		select {
		case canal <- resultado{codigo: codigo}:
		default:
		}
	})
	servidor := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = servidor.Serve(escucha) }()
	defer func() {
		ctxCierre, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelar()
		_ = servidor.Shutdown(ctxCierre)
	}()

	op.Avisar(urlAutorizacion)

	var codigo string
	temporizador := time.NewTimer(espera)
	defer temporizador.Stop()
	select {
	case <-ctx.Done():
		return EstadoPublico{Ruta: a.Ruta}, errors.New("conexión cancelada antes de que aprobaras en tu GemBridge; no quedó nada guardado")
	case <-temporizador.C:
		return EstadoPublico{Ruta: a.Ruta}, fmt.Errorf("pasaron %s sin que aprobaras en tu GemBridge; por seguridad esa ventana se cerró y no quedó nada guardado. Vuelve a ejecutar chase emparejar conectar", espera)
	case res := <-canal:
		if res.err != nil {
			return EstadoPublico{Ruta: a.Ruta}, res.err
		}
		codigo = res.codigo
	}

	forma := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {codigo},
		"redirect_uri":  {retorno},
		"client_id":     {clienteID},
		"code_verifier": {verificador},
		"resource":      {recurso},
	}
	if clienteSec != "" {
		forma.Set("client_secret", clienteSec)
	}
	tokens, err := a.pedirTokens(ctx, base, forma)
	if err != nil {
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	ahora := a.ahora().UTC()
	e := Estado{
		BaseURL: base, Recurso: recurso, ClienteID: clienteID, ClienteSec: clienteSec,
		Acceso: tokens.Acceso, Refresco: tokens.Refresco,
		Vence: ahora.Add(tokens.Vida), Alcance: tokens.Alcance,
		Pausado: false, EmparejadoEn: ahora,
	}
	if e.Alcance == "" {
		if strings.TrimSpace(op.Alcance) != "" {
			e.Alcance = strings.TrimSpace(op.Alcance)
		} else {
			e.Alcance = "solo-lectura (" + RecursoSoloLectura + ")"
		}
	}
	if err := a.conCandado(func() error { return a.Guardar(e) }); err != nil {
		return EstadoPublico{Ruta: a.Ruta}, err
	}
	a.auditarEvento("conectar", base)
	return publicoDe(e, a.Ruta), nil
}

// registrarCliente: registro dinámico RFC 7591 como cliente público
// (sin secreto, PKCE manda). Si el servidor igual entrega secreto,
// se guarda en el estado 0600 y se usa solo contra ese servidor.
func (a *Almacen) registrarCliente(ctx context.Context, base, retorno, alcance string) (string, string, error) {
	cuerpo := map[string]any{
		"client_name":                "Chase",
		"redirect_uris":              []string{retorno},
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	}
	if strings.TrimSpace(alcance) != "" {
		cuerpo["scope"] = strings.TrimSpace(alcance)
	}
	b, _ := json.Marshal(cuerpo)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/oauth/register", bytes.NewReader(b))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := a.clienteHTTP().Do(req)
	if err != nil {
		return "", "", fmt.Errorf("no pude hablar con tu GemBridge en %s para registrar a Chase: revisa que esté encendido y que la URL sea la suya", base)
	}
	defer resp.Body.Close()
	datos, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var salida struct {
		ClienteID  string `json:"client_id"`
		ClienteSec string `json:"client_secret"`
		Error      string `json:"error"`
	}
	_ = json.Unmarshal(datos, &salida)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || salida.ClienteID == "" {
		detalle := codigoSeguro(salida.Error)
		if detalle != "" {
			detalle = " (" + detalle + ")"
		}
		return "", "", fmt.Errorf("tu GemBridge rechazó registrar a Chase como cliente%s; revisa que tenga activado el registro de clientes OAuth", detalle)
	}
	return salida.ClienteID, salida.ClienteSec, nil
}

type respuestaTokens struct {
	Acceso   string
	Refresco string
	Vida     time.Duration
	Alcance  string
}

// pedirTokens intercambia código o refresco en /oauth/token. Los
// errores solo nombran el código OAuth saneado: jamás el cuerpo
// crudo, que podría devolver eco de algo sensible.
func (a *Almacen) pedirTokens(ctx context.Context, base string, forma url.Values) (respuestaTokens, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/oauth/token", strings.NewReader(forma.Encode()))
	if err != nil {
		return respuestaTokens{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := a.clienteHTTP().Do(req)
	if err != nil {
		return respuestaTokens{}, fmt.Errorf("no pude hablar con tu GemBridge en %s para completar la conexión aprobada", base)
	}
	defer resp.Body.Close()
	datos, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var salida struct {
		Acceso   string `json:"access_token"`
		Refresco string `json:"refresh_token"`
		Tipo     string `json:"token_type"`
		ExpiraEn int64  `json:"expires_in"`
		Alcance  string `json:"scope"`
		Error    string `json:"error"`
	}
	_ = json.Unmarshal(datos, &salida)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || salida.Acceso == "" {
		detalle := codigoSeguro(salida.Error)
		if detalle == "" {
			detalle = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return respuestaTokens{}, fmt.Errorf("tu GemBridge no entregó la conexión aprobada (%s); vuelve a conectar con chase emparejar conectar", detalle)
	}
	if salida.Tipo != "" && !strings.EqualFold(salida.Tipo, "Bearer") {
		return respuestaTokens{}, errors.New("tu GemBridge entregó un tipo de acceso que Chase no sabe usar; no guardé nada")
	}
	vida := time.Duration(salida.ExpiraEn) * time.Second
	if vida <= 0 {
		// Sin vencimiento declarado, asumir corto: refrescar pronto
		// es más seguro que creer que dura para siempre.
		vida = 5 * time.Minute
	}
	return respuestaTokens{Acceso: salida.Acceso, Refresco: salida.Refresco, Vida: vida, Alcance: salida.Alcance}, nil
}

// TokenValido devuelve un acceso vigente para usar contra el
// GemBridge emparejado, refrescándolo antes de que venza (con
// rotación: si el servidor entrega un refresco nuevo, el viejo se
// reemplaza en el estado y no se vuelve a usar). Pausado, sin
// emparejar o vencido sin refresco válido son errores centinela.
func (a *Almacen) TokenValido(ctx context.Context) (string, error) {
	e, err := a.Cargar()
	if err != nil {
		return "", err
	}
	if e.Pausado {
		return "", ErrPausado
	}
	if a.ahora().Add(a.margen()).Before(e.Vence) {
		return e.Acceso, nil
	}
	var token string
	err = a.conCandado(func() error {
		// Releer dentro del candado: otro proceso pudo refrescar
		// (y rotar) o pausar mientras esperábamos.
		e, err := a.Cargar()
		if err != nil {
			return err
		}
		if e.Pausado {
			return ErrPausado
		}
		if a.ahora().Add(a.margen()).Before(e.Vence) {
			token = e.Acceso
			return nil
		}
		if e.Refresco == "" {
			return ErrVencido
		}
		forma := url.Values{
			"grant_type":    {"refresh_token"},
			"refresh_token": {e.Refresco},
			"client_id":     {e.ClienteID},
			"resource":      {e.Recurso},
		}
		if e.ClienteSec != "" {
			forma.Set("client_secret", e.ClienteSec)
		}
		tokens, err := a.pedirTokens(ctx, e.BaseURL, forma)
		if err != nil {
			return fmt.Errorf("%w", ErrVencido)
		}
		e.Acceso = tokens.Acceso
		if tokens.Refresco != "" {
			e.Refresco = tokens.Refresco // rotación
		}
		e.Vence = a.ahora().UTC().Add(tokens.Vida)
		if tokens.Alcance != "" {
			e.Alcance = tokens.Alcance
		}
		if err := a.Guardar(e); err != nil {
			return err
		}
		token = e.Acceso
		return nil
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

func aleatorio() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("no pude generar la protección de la conexión: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// codigoSeguro deja pasar solo códigos OAuth cortos y sin sorpresas
// para poder nombrarlos en un error sin filtrar cuerpos crudos.
func codigoSeguro(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 64 {
		return ""
	}
	for _, r := range s {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-'
		if !ok {
			return ""
		}
	}
	return s
}

// hashCorto resume un identificador para auditoría sin guardarlo.
func hashCorto(s string) string {
	suma := sha256.Sum256([]byte(s))
	return hex.EncodeToString(suma[:])[:16]
}

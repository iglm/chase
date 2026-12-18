// Package debloat implementa el debloat seguro de un Android por ADB.
//
// Reglas de la casa, sin excepción:
//   - Nunca se desinstala nada: solo `pm disable-user` / `pm enable`,
//     que es reversible sin root y sin perder datos de la app.
//   - Catálogo verde/rojo: solo se desactiva lo que está en verde.
//     Lo rojo (sistema, telefonía, launcher, teclado, permisos…) y lo
//     desconocido quedan bloqueados por defecto (fallo cerrado).
//   - Todo plan lleva hash SHA-256 de su contenido exacto y solo se
//     ejecuta si la persona escribe la confirmación ligada a ese hash.
//   - Sin inventario fresco del equipo y sin respaldo verificado, la
//     compuerta (respaldo.go) bloquea la ejecución.
//   - Una batería hinchada o en estado crítico bloquea todo: primero
//     la seguridad física, después el debloat (bateria.go).
//
// Solo biblioteca estándar; ADB se invoca sin shell, con argumentos
// validados uno a uno.
package debloat

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Zona clasifica un paquete en el catálogo.
type Zona string

const (
	ZonaVerde       Zona = "verde"       // opcional: se puede desactivar
	ZonaRoja        Zona = "roja"        // sostiene el sistema: jamás tocar
	ZonaDesconocida Zona = "desconocida" // no está en el catálogo: bloqueado
)

// Entrada es una ficha del catálogo.
type Entrada struct {
	Paquete string
	Nombre  string
	Zona    Zona
	Motivo  string
}

// Catalogo es la lista curada. Verde = app opcional preinstalada o de
// relleno del fabricante, reactivable en cualquier momento. Rojo =
// pieza de la que dependen arranque, llamadas, pantalla de inicio,
// teclado, permisos o servicios de Google.
var Catalogo = []Entrada{
	// --- Verde: relleno y opcionales ---
	{"com.samsung.android.bixby.agent", "Bixby", ZonaVerde, "asistente opcional de Samsung"},
	{"com.samsung.android.app.tips", "Consejos de Samsung", ZonaVerde, "consejos promocionales"},
	{"com.samsung.android.game.gamehome", "Game Launcher", ZonaVerde, "lanzador de juegos opcional"},
	{"com.microsoft.office.officehubrow", "Microsoft 365 (preinstalado)", ZonaVerde, "ofimática preinstalada opcional"},
	{"com.microsoft.skydrive", "OneDrive (preinstalado)", ZonaVerde, "nube preinstalada opcional"},
	{"com.spotify.music", "Spotify (preinstalado)", ZonaVerde, "música preinstalada opcional"},
	{"com.netflix.mediaclient", "Netflix (preinstalado)", ZonaVerde, "video preinstalado opcional"},
	{"com.google.android.videos", "Google TV / Películas", ZonaVerde, "tienda de video opcional"},
	{"com.google.android.apps.magazines", "Google Noticias", ZonaVerde, "noticias opcional"},
	{"com.google.android.apps.podcasts", "Google Podcasts", ZonaVerde, "podcasts opcional"},
	{"com.google.android.apps.youtube.music", "YouTube Music", ZonaVerde, "música opcional"},
	{"com.miui.msa.global", "MSA de Xiaomi", ZonaVerde, "publicidad del sistema MIUI"},
	{"com.miui.analytics", "Analítica de Xiaomi", ZonaVerde, "telemetría del fabricante"},
	{"com.xiaomi.mipicks", "GetApps de Xiaomi", ZonaVerde, "tienda alternativa opcional"},
	{"com.miui.player", "Música de Xiaomi", ZonaVerde, "reproductor opcional"},
	{"com.heytap.browser", "Navegador de ColorOS", ZonaVerde, "navegador del fabricante, opcional"},
	{"com.coloros.gamespace", "Espacio de juegos ColorOS", ZonaVerde, "lanzador de juegos opcional"},
	{"com.vivo.browser", "Navegador de vivo", ZonaVerde, "navegador del fabricante, opcional"},
	{"com.huawei.browser", "Navegador de Huawei", ZonaVerde, "navegador del fabricante, opcional"},
	{"com.amazon.mShop.android.shopping", "Amazon (preinstalado)", ZonaVerde, "tienda preinstalada opcional"},
	{"com.facebook.appmanager", "Gestor de apps de Meta", ZonaVerde, "instalador promocional de Meta"},
	{"com.facebook.services", "Servicios de Meta", ZonaVerde, "servicio promocional de Meta"},
	{"com.google.android.apps.tachyon", "Google Meet (antiguo Duo)", ZonaVerde, "videollamada opcional"},
	{"com.google.android.apps.docs.editors.docs", "Google Docs", ZonaVerde, "ofimática opcional"},

	// --- Rojo: jamás desactivar ---
	{"android", "Marco del sistema Android", ZonaRoja, "núcleo del sistema"},
	{"com.android.systemui", "Interfaz del sistema", ZonaRoja, "barra de estado y pantalla de bloqueo"},
	{"com.android.settings", "Ajustes", ZonaRoja, "sin Ajustes no hay recuperación cómoda"},
	{"com.android.phone", "Telefonía", ZonaRoja, "llamadas y red móvil"},
	{"com.android.server.telecom", "Servidor de telecomunicaciones", ZonaRoja, "enruta las llamadas"},
	{"com.android.dialer", "Teléfono", ZonaRoja, "marcador de llamadas"},
	{"com.samsung.android.incallui", "Pantalla de llamada Samsung", ZonaRoja, "interfaz durante la llamada"},
	{"com.google.android.gms", "Servicios de Google Play", ZonaRoja, "del que dependen casi todas las apps"},
	{"com.google.android.gsf", "Marco de servicios de Google", ZonaRoja, "base de los servicios de Google"},
	{"com.android.vending", "Google Play Store", ZonaRoja, "tienda e instalador principal"},
	{"com.android.packageinstaller", "Instalador de paquetes", ZonaRoja, "instala y desinstala apps"},
	{"com.google.android.packageinstaller", "Instalador de paquetes de Google", ZonaRoja, "instala y desinstala apps"},
	{"com.android.permissioncontroller", "Controlador de permisos", ZonaRoja, "concede y revoca permisos"},
	{"com.google.android.permissioncontroller", "Controlador de permisos de Google", ZonaRoja, "concede y revoca permisos"},
	{"com.android.inputmethod.latin", "Teclado AOSP", ZonaRoja, "sin teclado no se puede ni desbloquear con PIN"},
	{"com.samsung.android.honeyboard", "Teclado Samsung", ZonaRoja, "teclado principal"},
	{"com.miui.securitycenter", "Centro de seguridad MIUI", ZonaRoja, "permisos y batería de MIUI"},
	{"com.android.launcher3", "Launcher AOSP", ZonaRoja, "pantalla de inicio"},
	{"com.google.android.apps.nexuslauncher", "Pixel Launcher", ZonaRoja, "pantalla de inicio"},
	{"com.sec.android.app.launcher", "One UI Home", ZonaRoja, "pantalla de inicio"},
	{"com.miui.home", "Launcher MIUI", ZonaRoja, "pantalla de inicio"},
	{"com.android.bluetooth", "Bluetooth", ZonaRoja, "pila Bluetooth del sistema"},
	{"com.android.nfc", "NFC", ZonaRoja, "pila NFC del sistema"},
	{"com.android.keychain", "Llavero del sistema", ZonaRoja, "certificados y credenciales"},
	{"com.android.certinstaller", "Instalador de certificados", ZonaRoja, "certificados del sistema"},
	{"com.android.providers.telephony", "Proveedor de telefonía", ZonaRoja, "SMS y datos de red"},
	{"com.android.providers.contacts", "Proveedor de contactos", ZonaRoja, "base de datos de contactos"},
	{"com.android.providers.media.module", "Proveedor multimedia", ZonaRoja, "índice de fotos y archivos"},
}

// patronesRojos atrapan familias peligrosas aunque no estén fichadas
// una a una (variantes por fabricante o por versión de Android).
var patronesRojos = []*regexp.Regexp{
	regexp.MustCompile(`(^|\.)systemui$`),
	regexp.MustCompile(`(^|\.)launcher\d*$`),
	regexp.MustCompile(`^com\.android\.providers\.`),
	regexp.MustCompile(`(^|\.)(inputmethod|keyboard|honeyboard)(\.|$)`),
	regexp.MustCompile(`(^|\.)(permissioncontroller|packageinstaller)$`),
}

var rePaquete = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
var reSerial = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]*$`)

// PaqueteValido dice si el nombre tiene forma de paquete Android y por
// tanto puede viajar como argumento de ADB sin riesgo de inyección.
func PaqueteValido(p string) bool { return rePaquete.MatchString(p) }

// SerialValido dice si el serial del equipo es seguro como argumento.
func SerialValido(s string) bool { return reSerial.MatchString(s) }

// Clasificar devuelve la zona de un paquete. Lo rojo gana siempre:
// aunque una ficha verde coincidiera con un patrón rojo, manda el rojo.
// Lo que no está en el catálogo es desconocido y se bloquea igual.
func Clasificar(paquete string) (Zona, Entrada) {
	for _, p := range patronesRojos {
		if p.MatchString(paquete) {
			return ZonaRoja, Entrada{Paquete: paquete, Zona: ZonaRoja,
				Motivo: "familia de sistema protegida por patrón"}
		}
	}
	for _, e := range Catalogo {
		if e.Paquete == paquete {
			return e.Zona, e
		}
	}
	return ZonaDesconocida, Entrada{Paquete: paquete, Zona: ZonaDesconocida,
		Motivo: "no está en el catálogo verde: bloqueado por defecto"}
}

// Accion es lo que un plan hace con cada paquete. No existe
// "desinstalar" a propósito.
type Accion string

const (
	Desactivar Accion = "desactivar"
	Reactivar  Accion = "reactivar"
)

// Paso es un paquete aprobado dentro del plan.
type Paso struct {
	Paquete string `json:"paquete"`
	Nombre  string `json:"nombre,omitempty"`
}

// Bloqueo es un paquete pedido que el plan se niega a tocar, con motivo.
type Bloqueo struct {
	Paquete string `json:"paquete"`
	Motivo  string `json:"motivo"`
}

// Plan es la orden exacta, revisable antes de ejecutarla. Su hash cubre
// serial, acción, pasos e inventario de partida: si algo cambia, el
// hash cambia y la confirmación anterior deja de valer.
type Plan struct {
	Serial         string    `json:"serial"`
	Accion         Accion    `json:"accion"`
	Pasos          []Paso    `json:"pasos"`
	Bloqueados     []Bloqueo `json:"bloqueados,omitempty"`
	HashInventario string    `json:"hash_inventario"`
	CreadoEn       time.Time `json:"creado_en"`
	Hash           string    `json:"hash"`
}

// ConstruirPlan clasifica lo pedido contra el catálogo y el inventario
// real del equipo. Solo entran pasos verdes, instalados y en el estado
// contrario al buscado (desactivar lo activo, reactivar lo desactivado).
// Reactivar también admite paquetes rojos: devolver algo a su estado
// normal nunca hace daño y es la vía de recuperación.
func ConstruirPlan(serial string, accion Accion, solicitados []string, inv *Inventario, ahora time.Time) (*Plan, error) {
	if !SerialValido(serial) {
		return nil, fmt.Errorf("debloat: serial no válido %q", serial)
	}
	if accion != Desactivar && accion != Reactivar {
		return nil, fmt.Errorf("debloat: acción no válida %q", accion)
	}
	if inv == nil {
		return nil, fmt.Errorf("debloat: sin inventario no hay plan")
	}
	if inv.Serial != serial {
		return nil, fmt.Errorf("debloat: el inventario es de %q, no de %q", inv.Serial, serial)
	}
	plan := &Plan{Serial: serial, Accion: accion, HashInventario: inv.Hash(), CreadoEn: ahora}
	vistos := map[string]bool{}
	ordenados := append([]string(nil), solicitados...)
	sort.Strings(ordenados)
	for _, pkg := range ordenados {
		pkg = strings.TrimSpace(pkg)
		if pkg == "" || vistos[pkg] {
			continue
		}
		vistos[pkg] = true
		if !PaqueteValido(pkg) {
			plan.Bloqueados = append(plan.Bloqueados, Bloqueo{pkg, "nombre de paquete no válido"})
			continue
		}
		zona, ficha := Clasificar(pkg)
		activo, instalado := inv.Paquetes[pkg]
		switch {
		case accion == Desactivar && zona != ZonaVerde:
			plan.Bloqueados = append(plan.Bloqueados, Bloqueo{pkg,
				fmt.Sprintf("zona %s: %s", zona, ficha.Motivo)})
		case accion == Reactivar && zona == ZonaDesconocida:
			plan.Bloqueados = append(plan.Bloqueados, Bloqueo{pkg,
				"zona desconocida: no se reactiva lo que no se conoce"})
		case !instalado:
			plan.Bloqueados = append(plan.Bloqueados, Bloqueo{pkg, "no está instalado en el equipo"})
		case accion == Desactivar && !activo:
			plan.Bloqueados = append(plan.Bloqueados, Bloqueo{pkg, "ya está desactivado"})
		case accion == Reactivar && activo:
			plan.Bloqueados = append(plan.Bloqueados, Bloqueo{pkg, "ya está activo"})
		default:
			plan.Pasos = append(plan.Pasos, Paso{Paquete: pkg, Nombre: ficha.Nombre})
		}
	}
	plan.Hash = plan.calcularHash()
	return plan, nil
}

func (p *Plan) calcularHash() string {
	var b strings.Builder
	fmt.Fprintf(&b, "serial=%s\naccion=%s\ninventario=%s\n", p.Serial, p.Accion, p.HashInventario)
	for _, paso := range p.Pasos {
		fmt.Fprintf(&b, "paso=%s\n", paso.Paquete)
	}
	h := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(h[:])
}

// ConfirmacionEsperada es la frase exacta que la persona debe escribir.
// Lleva el prefijo del hash: confirma este plan, no uno parecido.
func (p *Plan) ConfirmacionEsperada() string {
	return "CONFIRMO " + strings.ToUpper(p.Hash[:12])
}

// Resumen es el texto que se muestra antes de pedir la confirmación.
func (p *Plan) Resumen() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Plan de %s en el equipo %s (%d paquetes)\n", p.Accion, p.Serial, len(p.Pasos))
	for _, paso := range p.Pasos {
		fmt.Fprintf(&b, "  - %s", paso.Paquete)
		if paso.Nombre != "" {
			fmt.Fprintf(&b, " (%s)", paso.Nombre)
		}
		b.WriteString("\n")
	}
	for _, bl := range p.Bloqueados {
		fmt.Fprintf(&b, "  BLOQUEADO %s: %s\n", bl.Paquete, bl.Motivo)
	}
	fmt.Fprintf(&b, "Hash del plan: %s\n", p.Hash)
	fmt.Fprintf(&b, "Para ejecutar, escribe exactamente: %s\n", p.ConfirmacionEsperada())
	b.WriteString("Nada se desinstala: todo se puede reactivar con el plan inverso.\n")
	return b.String()
}

// Comandos devuelve los argv de ADB del plan, para revisión en seco.
func (p *Plan) Comandos() [][]string {
	out := make([][]string, 0, len(p.Pasos))
	for _, paso := range p.Pasos {
		out = append(out, comandoPM(p.Serial, p.Accion, paso.Paquete))
	}
	return out
}

func comandoPM(serial string, accion Accion, paquete string) []string {
	if accion == Desactivar {
		return []string{"-s", serial, "shell", "pm", "disable-user", "--user", "0", paquete}
	}
	return []string{"-s", serial, "shell", "pm", "enable", paquete}
}

// Runner ejecuta ADB con argumentos separados, nunca por shell.
type Runner interface {
	Run(ctx context.Context, args ...string) (string, error)
}

// ADBRunner es el Runner real sobre el binario adb.
type ADBRunner struct{ Ruta string } // vacío = "adb" del PATH

func (r ADBRunner) Run(ctx context.Context, args ...string) (string, error) {
	ruta := r.Ruta
	if ruta == "" {
		ruta = "adb"
	}
	out, err := exec.CommandContext(ctx, ruta, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("adb %s: %w: %s",
			strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// Resultado cuenta qué se aplicó de verdad antes de un posible fallo,
// para poder revertir exactamente eso.
type Resultado struct {
	Aplicados []string
	Fallo     string // paquete donde se detuvo, vacío si todo salió
}

// Ejecutar corre el plan solo si: la compuerta de respaldo/inventario/
// batería pasa, el hash del plan sigue siendo el de su contenido, la
// confirmación escrita es la ligada a ese hash y cada paso sigue en
// zona permitida (defensa en profundidad ante un plan manipulado).
// Se detiene en el primer fallo y reporta lo ya aplicado.
func Ejecutar(ctx context.Context, runner Runner, plan *Plan, confirmacion string, compuerta *Compuerta) (*Resultado, error) {
	if plan == nil || runner == nil {
		return nil, fmt.Errorf("debloat: plan o runner ausente")
	}
	if len(plan.Pasos) == 0 {
		return nil, fmt.Errorf("debloat: el plan no tiene pasos ejecutables")
	}
	if compuerta == nil {
		return nil, fmt.Errorf("debloat: sin compuerta de respaldo no se ejecuta")
	}
	if bloqueos := compuerta.Evaluar(plan.Serial); len(bloqueos) > 0 {
		return nil, fmt.Errorf("debloat: compuerta cerrada: %s", strings.Join(bloqueos, "; "))
	}
	if plan.Hash != plan.calcularHash() {
		return nil, fmt.Errorf("debloat: el hash no coincide con el contenido del plan (¿plan manipulado?)")
	}
	esperada := plan.ConfirmacionEsperada()
	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(confirmacion)), []byte(esperada)) != 1 {
		return nil, fmt.Errorf("debloat: confirmación incorrecta; se esperaba %q", esperada)
	}
	for _, paso := range plan.Pasos {
		if !PaqueteValido(paso.Paquete) {
			return nil, fmt.Errorf("debloat: paquete no válido en el plan: %q", paso.Paquete)
		}
		zona, _ := Clasificar(paso.Paquete)
		if plan.Accion == Desactivar && zona != ZonaVerde {
			return nil, fmt.Errorf("debloat: %s ya no está en zona verde; plan rechazado", paso.Paquete)
		}
		if plan.Accion == Reactivar && zona == ZonaDesconocida {
			return nil, fmt.Errorf("debloat: %s es desconocido; plan rechazado", paso.Paquete)
		}
	}
	res := &Resultado{}
	for _, paso := range plan.Pasos {
		salida, err := runner.Run(ctx, comandoPM(plan.Serial, plan.Accion, paso.Paquete)...)
		if err == nil && !salidaConfirma(plan.Accion, salida) {
			err = fmt.Errorf("salida inesperada de pm: %q", strings.TrimSpace(salida))
		}
		if err != nil {
			res.Fallo = paso.Paquete
			return res, fmt.Errorf("debloat: falló %s en %s: %w", plan.Accion, paso.Paquete, err)
		}
		res.Aplicados = append(res.Aplicados, paso.Paquete)
	}
	return res, nil
}

// salidaConfirma exige que pm declare el nuevo estado; un exit 0 sin
// esa línea no cuenta como hecho.
func salidaConfirma(accion Accion, salida string) bool {
	s := strings.ToLower(salida)
	if accion == Desactivar {
		return strings.Contains(s, "new state: disabled")
	}
	return strings.Contains(s, "new state: enabled")
}

// Revertir reactiva, en orden inverso, los paquetes que un plan de
// desactivar alcanzó a aplicar. Volver al estado seguro no pide
// compuerta ni confirmación, pero solo toca paquetes del propio plan.
func Revertir(ctx context.Context, runner Runner, plan *Plan, aplicados []string) (*Resultado, error) {
	if plan == nil || runner == nil {
		return nil, fmt.Errorf("debloat: plan o runner ausente")
	}
	enPlan := map[string]bool{}
	for _, paso := range plan.Pasos {
		enPlan[paso.Paquete] = true
	}
	res := &Resultado{}
	for i := len(aplicados) - 1; i >= 0; i-- {
		pkg := aplicados[i]
		if !enPlan[pkg] || !PaqueteValido(pkg) {
			res.Fallo = pkg
			return res, fmt.Errorf("debloat: %s no pertenece al plan; no se toca", pkg)
		}
		salida, err := runner.Run(ctx, comandoPM(plan.Serial, Reactivar, pkg)...)
		if err == nil && !salidaConfirma(Reactivar, salida) {
			err = fmt.Errorf("salida inesperada de pm: %q", strings.TrimSpace(salida))
		}
		if err != nil {
			res.Fallo = pkg
			return res, fmt.Errorf("debloat: no se pudo reactivar %s: %w", pkg, err)
		}
		res.Aplicados = append(res.Aplicados, pkg)
	}
	return res, nil
}

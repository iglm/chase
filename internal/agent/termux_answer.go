package agent

// Termux:API al máximo en palabras ordinarias (orden de Lucas,
// 2026-12-21). Sintaxis cerrada determinista antes del modelo:
// verbo explícito de teléfono («toma una foto», «¿dónde estoy?»,
// «enciende la linterna», «manda un sms a …») ejecuta en Go a 0
// tokens si Chase corre en Termux; fuera de Android degrada con
// la guía de activación, sin fingir. SMS y llamada llevan freno:
// primero se muestra lo que se haría y solo la frase exacta
// «confirma enviar sms a <número>: <texto>» / «confirma llamar a
// <número>» ejecuta. Conversación y opinión no reclaman.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/campovivo/termuxapi"
	"github.com/iglm/chase/internal/termuxbridge"
)

// termuxCliente es inyectable en pruebas.
var termuxCliente = termuxapi.ClienteReal()

var (
	reConfirmaSMS     = regexp.MustCompile(`(?i)^confirma enviar sms a (\+?[0-9][0-9 ()-]{5,19})\s*:\s*(.+)$`)
	reConfirmaLlamada = regexp.MustCompile(`(?i)^confirma llamar a (\+?[0-9][0-9 ()-]{5,19})$`)
	reSMS             = regexp.MustCompile(`(?i)^(manda|envia|envía) (un )?(sms|mensaje de texto) a (\+?[0-9][0-9 ()-]{5,19})\s*:\s*(.+)$`)
	reLlamada         = regexp.MustCompile(`(?i)^llama(r)? a (\+?[0-9][0-9 ()-]{5,19})$`)
	reHablar          = regexp.MustCompile(`(?i)^(di|dilo|habla|lee en voz alta)\s*:\s*(.+)$`)
	reNotificar       = regexp.MustCompile(`(?i)^notifica(me)?\s*:\s*(.+)$`)
	reCopiar          = regexp.MustCompile(`(?i)^copia (esto )?al portapapeles\s*:\s*(.+)$`)
	reGrabar          = regexp.MustCompile(`(?i)^graba (un )?audio( de)? (\d{1,4}) ?(segundos|seg|s)?$`)
	reSensor          = regexp.MustCompile(`(?i)^lee el sensor (.+)$`)
	reTrabajo         = regexp.MustCompile(`(?i)^programa trabajo cada (\d{1,3}) ?(horas|hora|h)$`)
)

func (a *Agent) termuxAnswer(msg string) (Reply, bool) {
	orig := strings.TrimSpace(msg)
	low := strings.Trim(normLow(orig), "¿?¡!., ")
	det := func(s string) (Reply, bool) {
		return Reply{Text: s, Route: "termux", Origin: origenSistema}, true
	}
	ctx := a.ctxTurno()
	cliente := termuxCliente

	// --- Estado y guía (siempre responde, esté donde esté) ---
	if low == "termux estado" || low == "estado termux" || low == "/termux" ||
		low == "que puedes hacer con mi celular" || low == "que puedes hacer en termux" {
		return det(a.termuxEstadoTexto())
	}
	if low == "accesos termux" || low == "complementos termux" {
		comp := termuxbridge.Complementos("")
		var vivos []string
		for _, n := range []string{"api", "widget", "tasker", "boot", "float", "x11", "services", "backup", "sshd"} {
			estado := "no detectado"
			if comp[n] {
				estado = "presente ✅"
			}
			vivos = append(vivos, "• "+n+": "+estado)
		}
		return det("Complementos Termux 🐶:\n" + strings.Join(vivos, "\n") + "\n«crea acceso de estado» deja un scriptlet de Widget de un toque; Boot y Tasker corren con tu confirmación.")
	}
	if low == "crea acceso de estado" || low == "crea acceso estado" {
		br := termuxbridge.New(termuxbridge.Config{})
		p, err := br.Instalar(termuxbridge.ChannelWidget, "estado-chase.sh", "chase status || chase /status\n")
		if err != nil {
			return det("No pude crear el acceso: " + err.Error())
		}
		return det("Acceso creado 🐶 en " + p + ". Añade el widget de Termux:Widget a tu pantalla y tócalo cuando quieras mi estado.")
	}
	if low == "termux guia" || low == "como activo termux" || low == "activa termux" {
		if termuxapi.EnAPK() {
			return det(termuxapi.GuiaActivacionAPK())
		}
		return det(termuxapi.GuiaActivacion())
	}

	// --- Frenos: confirmación exacta ejecuta ---
	if m := reConfirmaSMS.FindStringSubmatch(orig); m != nil {
		if !a.esDuenoDelTurno() {
			return det("Eso lo hace solo el dueño 🐶.")
		}
		if !termuxapi.BinarioDisponible("sms-enviar") {
			return det(termuxapi.Degradado("sms-enviar"))
		}
		aprobacionID, err := a.consumirAprobacion("sms", strings.TrimSpace(m[1]), strings.TrimSpace(m[2]))
		if err != nil {
			return det("No salió el SMS: aprobación no consumible (" + err.Error() + ").")
		}
		if _, err := cliente.EjecutarConfirmadoConID(ctx, true, "aprobacion-"+aprobacionID, "sms-enviar", "-n", strings.TrimSpace(m[1]), strings.TrimSpace(m[2])); err != nil {
			return det("No salió el SMS: " + err.Error() + "\n" + termuxapi.Degradado("sms-enviar"))
		}
		return det("SMS enviado a " + strings.TrimSpace(m[1]) + " 🐶.")
	}
	if m := reConfirmaLlamada.FindStringSubmatch(orig); m != nil {
		if !a.esDuenoDelTurno() {
			return det("Eso lo hace solo el dueño 🐶.")
		}
		if !termuxapi.BinarioDisponible("llamada") {
			return det(termuxapi.Degradado("llamada"))
		}
		aprobacionID, err := a.consumirAprobacion("llamada", strings.TrimSpace(m[1]), "")
		if err != nil {
			return det("No salió la llamada: aprobación no consumible (" + err.Error() + ").")
		}
		if _, err := cliente.EjecutarConfirmadoConID(ctx, true, "aprobacion-"+aprobacionID, "llamada", strings.TrimSpace(m[1])); err != nil {
			return det("No salió la llamada: " + err.Error())
		}
		return det("Llamando a " + strings.TrimSpace(m[1]) + " 🐶.")
	}
	if m := reSMS.FindStringSubmatch(orig); m != nil {
		num, texto := strings.TrimSpace(m[4]), strings.TrimSpace(m[5])
		return det(fmt.Sprintf("Freno 🐶: voy a enviar un SMS a %s con este texto exacto:\n«%s»\nSi va, respóndeme: confirma enviar sms a %s: %s", num, texto, num, texto))
	}
	if m := reLlamada.FindStringSubmatch(orig); m != nil {
		num := strings.TrimSpace(m[2])
		return det(fmt.Sprintf("Freno 🐶: voy a llamar a %s desde tu teléfono. Si va, respóndeme: confirma llamar a %s", num, num))
	}

	// --- Capacidades directas: solo reclaman con verbo claro ---
	nombre := ""
	switch {
	case low == "toma una foto" || low == "tomame una foto" || low == "foto con la camara" || low == "toma foto":
		nombre = "foto"
	case low == "donde estoy" || low == "mi ubicacion" || low == "ubicacion gps" || low == "dame mi ubicacion":
		nombre = "ubicacion"
	case low == "bateria del celular" || low == "cuanta bateria" || low == "cuanta bateria tiene el celular":
		nombre = "bateria"
	case low == "enciende la linterna" || low == "apaga la linterna":
		nombre = "linterna"
	case low == "que dice el portapapeles" || low == "lee el portapapeles":
		nombre = "portapapeles"
	case low == "mis contactos" || low == "lista de contactos del celular":
		nombre = "contactos"
	case low == "ultimos sms" || low == "mis sms" || low == "lee mis sms":
		nombre = "sms-lista"
	case low == "registro de llamadas" || low == "ultimas llamadas":
		nombre = "registro-llamadas"
	case low == "redes wifi cercanas" || low == "escanea wifi":
		nombre = "wifi-escaneo"
	case low == "wifi actual" || low == "a que wifi estoy conectado":
		nombre = "wifi"
	case low == "lista de sensores" || low == "que sensores tiene el celular":
		nombre = "sensores"
	case low == "vibra" || low == "haz vibrar el celular":
		nombre = "vibrar"
	case low == "mantenme despierto" || low == "no te duermas":
		nombre = "despertar"
	case low == "puedes dormir" || low == "suelta el wake lock":
		nombre = "dormir"
	case low == "trabajos programados" || low == "que trabajos hay programados":
		nombre = "trabajos-lista"
	case low == "pendientes por sincronizar" || low == "cola de campo":
		if n, err := termuxapi.PendientesOffline(a.dirEstado()); err == nil {
			return det(fmt.Sprintf("Cola offline 🐶: %d archivo(s) de campo esperando señal para entregarse una sola vez, sin duplicar.", n))
		}
		return det("Cola offline: aún sin registros en este equipo.")
	}
	if m := reHablar.FindStringSubmatch(orig); m != nil {
		if !termuxapi.BinarioDisponible("hablar") {
			return det(termuxapi.Degradado("hablar"))
		}
		if err := cliente.Hablar(ctx, strings.TrimSpace(m[2])); err != nil {
			return det("No pude hablar: " + err.Error())
		}
		return det("Dicho en voz alta 🐶.")
	}
	if m := reNotificar.FindStringSubmatch(orig); m != nil {
		if !termuxapi.BinarioDisponible("notificacion") {
			return det(termuxapi.Degradado("notificacion"))
		}
		if err := cliente.Notificar(ctx, "Chase", strings.TrimSpace(m[2])); err != nil {
			return det("No salió la notificación: " + err.Error())
		}
		return det("Notificación puesta 🐶.")
	}
	if m := reCopiar.FindStringSubmatch(orig); m != nil {
		if !termuxapi.BinarioDisponible("portapapeles-escribir") {
			return det(termuxapi.Degradado("portapapeles-escribir"))
		}
		if err := cliente.PortapapelesEscribir(ctx, strings.TrimSpace(m[2])); err != nil {
			return det("No pude copiar: " + err.Error())
		}
		return det("Copiado al portapapeles 🐶, listo para pegar donde quieras.")
	}
	if m := reGrabar.FindStringSubmatch(low); m != nil {
		seg, _ := strconv.Atoi(m[3])
		if seg < 1 || seg > 3600 {
			return det("Grabo de 1 a 3600 segundos; dime «graba audio de 30 segundos».")
		}
		if !termuxapi.BinarioDisponible("grabar-audio") {
			return det(termuxapi.Degradado("grabar-audio"))
		}
		dir := termuxapi.CarpetaCampo(a.dirEstado())
		_ = os.MkdirAll(dir, 0o700)
		ruta := filepath.Join(dir, termuxapi.NombreArchivoCampo("audio", ".m4a"))
		if err := cliente.GrabarAudio(ctx, ruta, seg); err != nil {
			return det("No grabó: " + err.Error() + "\n" + termuxapi.Degradado("grabar-audio"))
		}
		extra := ""
		if e, creado, err := termuxapi.EncolarOffline(a.dirEstado(), ruta); err == nil {
			extra = fmt.Sprintf(" Encolado offline (%s, huella %.8s, nuevo=%v): se entrega una sola vez al volver la señal.", e.Name, e.Hash, creado)
		}
		return det(fmt.Sprintf("Audio de %d s guardado en %s 🐶.%s", seg, ruta, extra))
	}
	if m := reSensor.FindStringSubmatch(orig); m != nil {
		if !termuxapi.BinarioDisponible("sensor-leer") {
			return det(termuxapi.Degradado("sensor-leer"))
		}
		out, err := cliente.JSONGenerico(ctx, "sensor-leer", "-s", strings.TrimSpace(m[1]), "-n", "1")
		if err != nil {
			return det("No leí el sensor: " + err.Error())
		}
		return det("Sensor " + strings.TrimSpace(m[1]) + " 🐶:\n" + out)
	}
	if m := reTrabajo.FindStringSubmatch(low); m != nil {
		horas, _ := strconv.Atoi(m[1])
		if horas < 1 || horas > 168 {
			return det("Programo trabajo cada 1 a 168 horas (Android exige mínimo 15 minutos por trabajo).")
		}
		if termuxapi.EnAPK() && !termuxapi.EnTermux() {
			return det("El trabajo persistente de Termux lo programa Chase dentro de Termux; desde la APK ya tienes Telegram/cron en «En este teléfono», que corre solo desde el teléfono 🐶.")
		}
		if !termuxapi.BinarioDisponible("trabajo-programado") {
			return det(termuxapi.Degradado("trabajo-programado"))
		}
		script := filepath.Join(a.dirEstado(), "termux-trabajo.sh")
		if _, err := os.Stat(script); err != nil {
			_ = os.MkdirAll(a.dirEstado(), 0o700)
			_ = os.WriteFile(script, []byte("#!/data/data/com.termux/files/usr/bin/sh\n# Trabajo persistente de Chase: sincroniza campo y avisa.\nchase \"pendientes por sincronizar\" >> \"$HOME/chase-trabajo.log\" 2>&1\n"), 0o700)
		}
		if _, err := cliente.Ejecutar(ctx, "trabajo-programado", "--script", script,
			"--period-ms", fmt.Sprint(horas*3600*1000), "--persisted", "true", "--job-id", "421"); err != nil {
			return det("No quedó programado: " + err.Error())
		}
		return det(fmt.Sprintf("Trabajo persistente programado cada %d h 🐶: sobrevive reinicio del teléfono y corre aunque Chase duerma.", horas))
	}

	if nombre == "" {
		return Reply{}, false
	}
	if !termuxapi.BinarioDisponible(nombre) {
		return det(termuxapi.Degradado(nombre))
	}
	switch nombre {
	case "foto":
		dir := termuxapi.CarpetaCampo(a.dirEstado())
		_ = os.MkdirAll(dir, 0o700)
		ruta := filepath.Join(dir, termuxapi.NombreArchivoCampo("foto", ".jpg"))
		if err := cliente.Foto(ctx, 0, ruta); err != nil {
			return det("No salió la foto: " + err.Error())
		}
		extra := ""
		if e, creado, err := termuxapi.EncolarOffline(a.dirEstado(), ruta); err == nil {
			extra = fmt.Sprintf(" Encolada offline (%s, huella %.8s, nueva=%v) para entregarse una sola vez con señal.", e.Name, e.Hash, creado)
		}
		_, _ = cliente.Ejecutar(ctx, "media-escanear", ruta)
		return det("Foto guardada en " + ruta + " 🐶." + extra)
	case "ubicacion":
		u, err := cliente.Ubicacion(ctx)
		if err != nil {
			return det("No obtuve GPS: " + err.Error() + "\n" + termuxapi.Degradado("ubicacion"))
		}
		return det(fmt.Sprintf("Estás en %.6f, %.6f 🐶 (altitud %.0f m, precisión ±%.0f m, %s).", u.Latitud, u.Longitud, u.Altitud, u.Precision, u.Proveedor))
	case "bateria":
		b, err := cliente.Bateria(ctx)
		if err != nil {
			return det("No leí la batería: " + err.Error())
		}
		return det(fmt.Sprintf("Batería %d%% 🐶 (%s, salud %s, %.1f °C).", b.Porcentaje, b.Estado, b.Salud, b.Temperatura))
	case "linterna":
		enc := strings.Contains(low, "enciende")
		if err := cliente.Linterna(ctx, enc); err != nil {
			return det("No respondió la linterna: " + err.Error())
		}
		if enc {
			return det("Linterna encendida 🐶.")
		}
		return det("Linterna apagada 🐶.")
	case "portapapeles":
		t, err := cliente.PortapapelesLeer(ctx)
		if err != nil {
			return det("No leí el portapapeles: " + err.Error())
		}
		if t == "" {
			return det("El portapapeles está vacío 🐶.")
		}
		return det("Portapapeles 🐶:\n" + t)
	case "vibrar":
		_, err := cliente.Ejecutar(ctx, "vibrar", "-d", "300")
		if err != nil {
			return det("No vibró: " + err.Error())
		}
		return det("📳")
	case "despertar", "dormir":
		if _, err := cliente.Ejecutar(ctx, nombre); err != nil {
			return det("No se pudo: " + err.Error())
		}
		if nombre == "despertar" {
			return det("Despierto con pantalla apagada 🐶 (wake-lock puesto; «puedes dormir» lo suelta).")
		}
		return det("Wake-lock soltado 🐶.")
	default:
		args := map[string][]string{
			"sms-lista": {"-l", "10"}, "registro-llamadas": {"-l", "10"},
			"sensores": {"-l"},
		}[nombre]
		out, err := cliente.JSONGenerico(ctx, nombre, args...)
		if err != nil {
			return det("No pude: " + err.Error() + "\n" + termuxapi.Degradado(nombre))
		}
		c, _ := termuxapi.Info(nombre)
		return det(c.Descripcion + " 🐶:\n" + out)
	}
}

func (a *Agent) termuxEstadoTexto() string {
	e := termuxapi.EstadoActual()
	var b strings.Builder
	if e.EnTermux {
		fmt.Fprintf(&b, "Termux:API en este teléfono 🐶: %d de %d capacidades con binario presente.\n", e.Disponibles, e.Declarados)
	} else if e.Via == "apk-puente" {
		semaforo := func(ok bool) string {
			if ok {
				return "🟢"
			}
			return "🔴"
		}
		fmt.Fprintf(&b, "Chase.apk cableada a Termux 🐶: %d de %d capacidades por el puente. Tablero: %s Termux · %s Termux:API · %s permiso RUN_COMMAND.\n",
			e.Disponibles, e.Declarados, semaforo(e.Puente.TermuxInstalado),
			semaforo(e.Puente.TermuxAPIInstalado), semaforo(e.Puente.PermisoRunCommand))
	} else {
		fmt.Fprintf(&b, "Aquí no estoy en Termux (sistema %s): el catálogo Termux:API tiene %d capacidades listas para cuando corra en tu teléfono.\n", e.Sistema, e.Declarados)
	}
	b.WriteString("En palabras ordinarias: «toma una foto», «graba audio de 30 segundos», «¿dónde estoy?», «enciende la linterna», «lee el sensor …», «últimos sms», «mis contactos», «di: …», «notifícame: …», «copia al portapapeles: …», «programa trabajo cada 6 horas», «pendientes por sincronizar». SMS y llamada con freno de confirmación.\n")
	b.WriteString("Permisos que puedes conceder uno a uno: " + strings.Join(e.Permisos, ", ") + ".\n")
	if e.GuiaActivacion != "" {
		b.WriteString(e.GuiaActivacion)
	}
	return strings.TrimSpace(b.String())
}

// termuxTool es la herramienta del modelo: misma ruta cerrada,
// el modelo pide en palabras ordinarias y Go ejecuta o degrada.
func (a *Agent) termuxTool(consulta string) (string, string) {
	if rep, ok := a.termuxAnswer(consulta); ok {
		return rep.Text, ""
	}
	return "", "NOT_FOUND: pide una capacidad de teléfono en palabras ordinarias («toma una foto», «¿dónde estoy?», «termux estado»)"
}

func termuxGuiaTexto() string { return termuxapi.GuiaActivacion() }

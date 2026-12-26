package agent

// Despachador del registro central de comandos (internal/comandos,
// orden de Lucas 2026-12-20): /status y /restart reales y el set
// completo examinando Claude Code, OpenCode, OpenClaw, Hermes y
// jcode. Sintaxis cerrada determinista ANTES del modelo (slash o
// frase ordinaria exacta): lo que Chase puede hacer, Chase lo hace;
// nunca devuelve la tarea con un tutorial. Los comandos que ya
// existían (/api, /cli, /model, /provider, /update, /goal) se
// unifican en el registro y delegan en sus manejadores de siempre.

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/campovivo/termuxapi"
	"github.com/iglm/chase/internal/comandos"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/guardianes"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/premortem"
	"github.com/iglm/chase/internal/redsegura"
	"github.com/iglm/chase/internal/reinicio"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/termuxbridge"
	"github.com/iglm/chase/internal/tools"
	"github.com/iglm/chase/internal/updater"
	"github.com/iglm/chase/internal/verificador"
)

// arranqueProceso para el uptime probado de /status.
var arranqueProceso = time.Now()

// IsOwnerOnlyCommand es la compuerta de canales con aprobados
// (Telegram/WhatsApp), igual que IsConnectCommand para /api.
func IsOwnerOnlyCommand(msg string) bool { return comandos.EsSoloDueno(msg) }

// esDuenoDelTurno: local/terminal/desktop/api es el dueño en su
// equipo; en Telegram/WhatsApp manda la lista de dueños del canal.
func (a *Agent) esDuenoDelTurno() bool {
	id := a.confirmID
	switch id.canal {
	case "telegram":
		for _, o := range strings.Split(os.Getenv("CHASE_TELEGRAM_OWNER_IDS"), ",") {
			if strings.TrimSpace(o) == id.principal && id.principal != "" {
				return true
			}
		}
		return false
	case "whatsapp":
		duenos := os.Getenv("CHASE_WHATSAPP_OWNER_NUMBERS")
		if duenos == "" {
			duenos = os.Getenv("CHASE_WHATSAPP_ALLOWED_NUMBERS")
		}
		for _, o := range strings.Split(duenos, ",") {
			if soloDigitos(o) == soloDigitos(id.principal) && id.principal != "" {
				return true
			}
		}
		return false
	default:
		return true
	}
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

func (a *Agent) sesionID(sess *session.Session) string {
	if sess != nil && sess.ID != "" {
		return sess.ID
	}
	return a.confirmID.sesion
}

func (a *Agent) dirEstado() string {
	if a.LedgerPath != "" {
		return filepath.Dir(a.LedgerPath)
	}
	if a.Cerebro != "" {
		return a.Cerebro
	}
	return "."
}

// comandosAnswer reclama solo sintaxis cerrada del registro.
func (a *Agent) comandosAnswer(msg string, sess *session.Session) (Reply, bool) {
	cmd, arg, ok := comandos.Parse(msg)
	if !ok {
		return Reply{}, false
	}
	det := func(s string) (Reply, bool) {
		return Reply{Text: s, Route: "comando", Origin: origenSistema}, true
	}
	if cmd.Dueno && !a.esDuenoDelTurno() {
		return det("Eso lo hace solo el dueño 🐶.")
	}
	sid := a.sesionID(sess)
	switch cmd.Nombre {
	case "help":
		a.wireRouterInfo()
		return det(a.Router.Help("es") + "\n\n" + comandos.Ayuda("es") + "\n" + tools.CountLineES() + "\n" + swarmHelpSection() + "\n" + declaredLimitsES)
	case "commands":
		return det(comandos.Ayuda("es") + "\n" + tools.CountLineES())
	case "status":
		return det(a.detailedStatus("es") + "\n" + a.saludProbada())
	case "doctor":
		return det(a.doctorProbado())
	case "restart":
		return det(a.reiniciarAhora())
	case "new":
		a.ensureShared()
		if sid != "" {
			a.Sessions.Clear(sid)
		}
		return det("Hilo olvidado 🐶. Empezamos de cero; la memoria durable sigue intacta. Pregúntame lo que necesites.")
	case "compact":
		a.ensureShared()
		n := 0
		if sid != "" {
			n = a.Sessions.Compact(sid)
		}
		if n == 0 {
			return det("El hilo ya está compacto 🐶: no había turnos verbatim que plegar.")
		}
		return det(fmt.Sprintf("Hilo compactado 🐶: %d turno(s) plegados en el resumen con procedencia. Seguimos donde íbamos.", n))
	case "sessions":
		if normLow(msg) == "/hilo" && sess != nil {
			return det(sess.Describe())
		}
		return det(a.sesionesTexto(arg))
	case "memory":
		return det(a.memoriaTexto(arg, sess))
	case "tools":
		if txt, ok := a.herramientasSeleccionTexto(arg); ok {
			return det(txt)
		}
		return det(herramientasTexto(arg))
	case "usage":
		return det(a.usoTexto())
	case "stop":
		return det("🐶 No hay misión en curso que detener en este proceso. En Telegram/WhatsApp, /stop limpia la filita de tu chat al instante; la misión ya corriendo termina y entrega su final, no se mata a mitad de camino.")
	case "undo":
		a.ensureShared()
		if sid == "" {
			return det("Sin hilo en este canal no hay turno que deshacer 🐶.")
		}
		turno, ok := a.Sessions.UndoLast(sid)
		if !ok {
			return det("No hay último turno registrado que deshacer 🐶; nada se fingió deshecho.")
		}
		return det("Deshecho 🐶: retiré del hilo tu último turno («" + recortaRunas(turno.User, 80) + "»). La memoria durable no se tocó.")
	case "export":
		return a.exportarTexto(sess)
	case "logs":
		return det(a.registrosTexto(arg))
	case "version":
		return det("🐶 Chase " + buildinfo.Version + " (canal: releases de GitHub; /update busca y aplica con informe de mejoras).")
	case "whoami":
		return det(a.quienSoyTexto())
	case "termux":
		if strings.Contains(normLow(arg), "guia") {
			return det(termuxGuiaTexto())
		}
		return det(a.termuxEstadoTexto())
	case "potencia":
		consulta := "potencia estado"
		switch {
		case strings.Contains(normLow(arg), "desahog"):
			consulta = "desahoga mi celular"
		case strings.Contains(normLow(arg), "coloros"):
			consulta = "guia coloros"
		}
		if rep, ok := a.potenciaAnswer(consulta); ok {
			return rep, true
		}
		return det(comandos.Ayuda("es"))
	case "verificar":
		if arg == "" {
			return det("🙋 Verificador independiente listo 🐶: productor distinto del verificador, capa determinista a 0 tokens que manda sobre cualquier modelo, evidencia por afirmación y recibo por efecto externo. Uso: /verificar <caso.json> o en terminal «chase verificar <caso.json>» y «chase verificar ejemplo» para la plantilla.")
		}
		caso, err := verificador.LoadCase(arg)
		if err != nil {
			return det("⛔ No pude leer el caso 🐶: " + err.Error())
		}
		return det(verificador.TextoReporte(verificador.Verify(caso, nil, nil)))
	case "arnes":
		consulta := "arnes recursivo"
		if strings.Contains(normLow(arg), "ciclo") || strings.Contains(normLow(msg), "ciclo") {
			consulta = "ejecuta ciclo de arnes recursivo"
		}
		if rep, ok := a.arnesAnswer(consulta, sess); ok {
			rep.Origin = origenSistema
			return rep, true
		}
		return det(comandos.Ayuda("es"))
	case "aprendizaje":
		if rep, ok := a.aprendizajeAnswer(msg); ok {
			return rep, true
		}
		return det("📚 Uso: /aprendizaje [estado|ciclo|informe|activar|pausar], o en palabras ordinarias: «activa aprendizaje», «ejecuta ciclo de aprendizaje», «informe de aprendizaje», «aprendizaje temas: a; b; c».")
	case "premortem":
		return det(premortem.Plantilla(arg))
	case "redsegura":
		return det(redsegura.Plantilla(arg))
	case "guardianes":
		return det(guardianes.Render())
	case "toon", "rustyard", "gain":
		consulta := msg
		if cmd.Nombre == "rustyard" && arg != "" {
			consulta = "rustyard " + arg
		}
		if rep, ok := a.toonRustyardAnswer(consulta); ok {
			return rep, true
		}
		return det(comandos.Ayuda("es"))
	case "model", "provider", "api", "cli", "update", "goal":
		// Unificados en el registro; ejecutan sus manejadores de
		// siempre, que ya corren antes en la cascada. Si el turno
		// llegó hasta aquí (frase ordinaria), se delega igual.
		if rep, ok := a.connectAnswer(msg); ok {
			return rep, true
		}
		if rep, ok := a.proveedorAnswer(strings.TrimSpace(msg), normLow(msg)); ok {
			rep.Origin = origenSistema
			return rep, true
		}
		if rep, ok := a.metaAnswerSess(msg, sess); ok {
			return rep, true
		}
		return det(comandos.Ayuda("es"))
	}
	return Reply{}, false
}

// reiniciarAhora: reinicio real de sí mismo, nunca un tutorial.
// Si este proceso ya es el reiniciado (one-shot), avisa y consume.
func (a *Agent) reiniciarAhora() string {
	dir := a.dirEstado()
	if m, ok := reinicio.Pendiente(dir); ok && reinicio.YaReiniciado(m) {
		reinicio.Consumir(dir)
		return m.Aviso(time.Now())
	}
	pausa := 4 * time.Second
	if v := os.Getenv("CHASE_RESTART_PAUSE_MS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms >= 0 {
			pausa = time.Duration(ms) * time.Millisecond
		}
	}
	canal := a.confirmID.canal
	if canal == "" {
		canal = "terminal"
	}
	m, err := reinicio.Programar(dir, canal, a.confirmID.principal, pausa)
	if err != nil {
		return "No pude reiniciarme 🐶: " + err.Error() + ". Sigo corriendo sin cambios; /doctor te dice la causa probada."
	}
	return fmt.Sprintf("Me reinicio yo mismo ahora 🐶 (Chase %s, PID %d): guardo el hilo y la filita, vuelvo en unos segundos y te aviso aquí mismo al volver. No tienes que hacer nada.", m.Version, m.PID)
}

// saludProbada es la sección de /status con datos medidos o
// «no probado» declarado: último fallo real, motor local sondeado,
// RAM del proceso y del equipo, sesiones y canales.
func (a *Agent) saludProbada() string {
	var b strings.Builder
	fmt.Fprintf(&b, "• Uptime del proceso: %s (PID %d)\n", time.Since(arranqueProceso).Round(time.Second), os.Getpid())
	if a.Client == nil {
		b.WriteString("• Último fallo real del modelo: sin modelo configurado en este proceso\n")
	}
	if a.Client != nil {
		snap := a.Client.LastSnapshot()
		if snap.Error != "" {
			fmt.Fprintf(&b, "• Último fallo real del modelo: %s (%s)\n", snap.Error, snap.ErrorAt.Format("2006-01-02 15:04:05"))
		} else {
			b.WriteString("• Último fallo real del modelo: ninguno registrado en este proceso\n")
		}
	}
	b.WriteString("• Motor local: " + a.sondaMotorLocal() + "\n")
	b.WriteString("• RAM: " + ramTexto() + "\n")
	a.ensureShared()
	fmt.Fprintf(&b, "• Sesiones vivas: %d\n", len(a.Sessions.List()))
	b.WriteString("• Canales configurados: " + canalesTexto())
	if m, ok := reinicio.Pendiente(a.dirEstado()); ok {
		fmt.Fprintf(&b, "\n• Reinicio pendiente de aviso: pedido %s por %s", m.At.Format("15:04:05"), m.Canal)
	}
	return strings.TrimRight(b.String(), "\n")
}

// sondaMotorLocal prueba de verdad el endpoint local configurado.
// Primero mira la base VIVA del cliente (M-627): tras instalar
// desde el chat el motor corre en un puerto dinámico que no vive
// en el entorno, y sondear solo el entorno decía «sin endpoint
// activo» mientras el modelo local sí respondía.
func (a *Agent) sondaMotorLocal() string {
	if a != nil && a.Client != nil {
		snap := a.Client.Snapshot()
		if base := snap.BaseURL; snap.Provider == "llamacpp" && base != "" && esLoopback(base) {
			cliente := &http.Client{Timeout: 900 * time.Millisecond}
			resp, err := cliente.Get(strings.TrimSuffix(base, "/v1") + "/health")
			if err == nil {
				resp.Body.Close()
				return fmt.Sprintf("motor propio responde en %s (HTTP %d)", base, resp.StatusCode)
			}
			return fmt.Sprintf("motor propio en %s NO responde (%s)", base, shortErrTexto(err))
		}
	}
	return sondaMotorLocalEnv()
}

func sondaMotorLocalEnv() string {
	base := os.Getenv("CHASE_OFFLINE_BASE_URL")
	etiqueta := "reserva offline"
	if base == "" {
		base = os.Getenv("CHASE_API_BASE")
		etiqueta = "API configurada"
	}
	modelo := os.Getenv("CHASE_LOCAL_MODEL_FILE")
	if base == "" || !esLoopback(base) {
		if modelo != "" {
			return "modelo descargado (" + filepath.Base(modelo) + ") sin endpoint local activo sondeable"
		}
		return "sin motor local configurado (no probado: nada que sondear)"
	}
	cliente := &http.Client{Timeout: 900 * time.Millisecond}
	resp, err := cliente.Get(strings.TrimSuffix(base, "/v1") + "/health")
	if err != nil {
		resp, err = cliente.Get(strings.TrimSuffix(base, "/") + "/models")
	}
	if err != nil {
		return fmt.Sprintf("%s en %s NO responde (%s)", etiqueta, base, shortErrTexto(err))
	}
	defer resp.Body.Close()
	extra := ""
	if modelo != "" {
		extra = ", modelo " + filepath.Base(modelo)
	}
	return fmt.Sprintf("%s responde en %s (HTTP %d%s)", etiqueta, base, resp.StatusCode, extra)
}

func esLoopback(base string) bool {
	return strings.Contains(base, "127.0.0.1") || strings.Contains(base, "localhost") || strings.Contains(base, "[::1]")
}

func shortErrTexto(err error) string {
	s := err.Error()
	if len(s) > 100 {
		s = s[:100] + "…"
	}
	return s
}

func ramTexto() string {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	proc := fmt.Sprintf("proceso heap %.1f MiB (sys %.1f MiB)", float64(ms.HeapAlloc)/1048576, float64(ms.Sys)/1048576)
	if data, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, linea := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(linea, "VmRSS:") {
				proc += ", RSS " + strings.TrimSpace(strings.TrimPrefix(linea, "VmRSS:"))
			}
		}
	}
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		var total, libre string
		for _, linea := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(linea, "MemTotal:") {
				total = strings.TrimSpace(strings.TrimPrefix(linea, "MemTotal:"))
			}
			if strings.HasPrefix(linea, "MemAvailable:") {
				libre = strings.TrimSpace(strings.TrimPrefix(linea, "MemAvailable:"))
			}
		}
		if total != "" {
			proc += fmt.Sprintf("; equipo %s total, %s disponible", total, libre)
		}
	}
	return proc
}

func canalesTexto() string {
	var cs []string
	if os.Getenv("CHASE_TELEGRAM_BOT_TOKEN") != "" {
		cs = append(cs, "Telegram")
	}
	if os.Getenv("CHASE_WHATSAPP_ALLOWED_NUMBERS") != "" {
		cs = append(cs, "WhatsApp")
	}
	if os.Getenv("CHASE_AGENT_API_TOKEN") != "" {
		cs = append(cs, "API /v1")
	}
	cs = append(cs, "terminal/desktop local")
	return strings.Join(cs, " · ")
}

// doctorProbado: diagnóstico activo con sondas acotadas; cada
// línea es dato medido o «no probado» declarado, con arreglo.
func (a *Agent) doctorProbado() string {
	var b strings.Builder
	b.WriteString("🩺 Doctor de Chase (sondas reales, 0 tokens)\n")
	// Config legible y permisos.
	cfgOK := false
	for _, p := range envfile.Candidates() {
		if fi, err := os.Stat(p); err == nil {
			cfgOK = true
			perm := fi.Mode().Perm()
			nota := "✅"
			if perm&0o077 != 0 {
				nota = "⚠️ permisos " + perm.String() + ": debería ser 0600 (contiene claves); arreglo: chmod 600 " + p
			}
			fmt.Fprintf(&b, "• Config %s %s\n", p, nota)
			break
		}
	}
	if !cfgOK {
		b.WriteString("• Config: sin chase.env encontrado (modo local sin clave, válido)\n")
	}
	// Disco del cerebro/estado.
	if fi, err := os.Stat(a.dirEstado()); err == nil && fi.IsDir() {
		tmp := filepath.Join(a.dirEstado(), ".doctor-sonda")
		if err := os.WriteFile(tmp, []byte("ok"), 0o600); err == nil {
			_ = os.Remove(tmp)
			b.WriteString("• Disco de estado: escribible ✅ (" + a.dirEstado() + ")\n")
		} else {
			b.WriteString("• Disco de estado: NO escribible ⚠️ (" + shortErrTexto(err) + ")\n")
		}
	} else {
		b.WriteString("• Disco de estado: no probado (directorio no legible)\n")
	}
	// Red/DNS acotado.
	ctx, cancel := context.WithTimeout(a.ctxTurno(), 2*time.Second)
	if _, err := net.DefaultResolver.LookupHost(ctx, "github.com"); err == nil {
		b.WriteString("• Red/DNS: resuelve github.com ✅\n")
	} else {
		b.WriteString("• Red/DNS: no resuelve ⚠️ (" + shortErrTexto(err) + "); lo local sigue a 0 tokens\n")
	}
	cancel()
	// Proveedor: saldo vivo ya es sonda real sin gastar tokens.
	if a.Client != nil && a.Client.Available() {
		bal := a.Client.Balance()
		fmt.Fprintf(&b, "• Proveedor %s: saldo/sonda → %s\n", a.providerName(), balanceLine(bal, "es"))
		if snap := a.Client.LastSnapshot(); snap.Error != "" {
			fmt.Fprintf(&b, "• Último fallo real: %s (%s)\n", snap.Error, snap.ErrorAt.Format("2006-01-02 15:04:05"))
		}
	} else {
		b.WriteString("• Proveedor: sin modelo configurado (local determinista)\n")
	}
	b.WriteString("• Motor local: " + a.sondaMotorLocal() + "\n")
	tz := os.Getenv("CHASE_TZ")
	if tz == "" {
		tz = "America/Bogota"
	}
	fmt.Fprintf(&b, "• Reloj/zona: %s (%s)\n", time.Now().Format("2006-01-02 15:04:05 -07:00"), tz)
	// Versión vs última publicada, acotado.
	ctx2, cancel2 := context.WithTimeout(a.ctxTurno(), 3*time.Second)
	rel, newer, err := updater.Check(ctx2)
	cancel2()
	switch {
	case err != nil:
		fmt.Fprintf(&b, "• Versión: %s (última publicada no probada: %s)\n", buildinfo.Version, shortErrTexto(err))
	case newer:
		fmt.Fprintf(&b, "• Versión: %s, hay %s publicada; arreglo: /update\n", buildinfo.Version, rel.Tag)
	default:
		fmt.Fprintf(&b, "• Versión: %s, al día ✅\n", buildinfo.Version)
	}
	if termuxapi.EnTermux() {
		comp := termuxbridge.Complementos("")
		var vivos []string
		for n, ok := range comp {
			if ok {
				vivos = append(vivos, n)
			}
		}
		fmt.Fprintf(&b, "• Complementos Termux presentes: %s\n", strings.Join(vivos, ", "))
	}
	b.WriteString(a.saludProbada())
	return b.String()
}

func (a *Agent) sesionesTexto(arg string) string {
	a.ensureShared()
	if arg != "" {
		if sess := a.Sessions.Get(arg); sess != nil {
			return "🐶 Sesión " + arg + ":\n" + sess.Describe() +
				"\nEl hilo vive en su chat; escríbele ahí y retoma donde iba."
		}
		return "No existe una sesión viva con ese ID 🐶. /sessions lista las vivas."
	}
	lista := a.Sessions.List()
	if len(lista) == 0 {
		return "🐶 Sin sesiones vivas todavía."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🐶 Sesiones vivas (%d):\n", len(lista))
	for i, s := range lista {
		if i >= 20 {
			fmt.Fprintf(&b, "… y %d más.\n", len(lista)-20)
			break
		}
		fmt.Fprintf(&b, "• %s — %d turno(s), último %s", s.ID, len(s.Turns), s.Updated.Format("2006-01-02 15:04"))
		if s.LastTopic != "" {
			b.WriteString(" — «" + recortaRunas(s.LastTopic, 60) + "»")
		}
		b.WriteString("\n")
	}
	b.WriteString("Retomar: /sessions <id> muestra el hilo; seguir, en su propio chat.")
	return b.String()
}

func (a *Agent) memoriaTexto(arg string, sess *session.Session) string {
	arg = strings.TrimSpace(arg)
	low := comandos.Normaliza(arg)
	switch {
	case strings.HasPrefix(low, "buscar "):
		q := strings.TrimSpace(arg[len("buscar "):])
		if a.Store == nil {
			return "Sin cerebro cargado en este proceso 🐶: nada que buscar."
		}
		snips := a.Store.Search(q, 3000)
		if len(snips) == 0 {
			return "En mi memoria no encontré «" + q + "» 🐶 (búsqueda real, 0 tokens)."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "🐶 En mi memoria, sobre «%s»:\n", q)
		for _, s := range snips {
			fmt.Fprintf(&b, "• %s\n  %s\n", s.Citation(), recortaRunas(strings.TrimSpace(s.Text), 220))
		}
		return strings.TrimRight(b.String(), "\n")
	case strings.HasPrefix(low, "olvidar confirmar "):
		q := strings.TrimSpace(arg[len("olvidar confirmar "):])
		if sess == nil {
			return "Sin hilo en este canal no hay nada que olvidar 🐶."
		}
		n := sess.ForgetMatching(q)
		return fmt.Sprintf("Olvidado del hilo 🐶: %d turno(s)/línea(s) sobre «%s». La memoria durable (archivos del cerebro) no se borra desde el chat: se edita en sus archivos.", n, q)
	case strings.HasPrefix(low, "olvidar "):
		q := strings.TrimSpace(arg[len("olvidar "):])
		return "Para olvidar «" + q + "» del hilo, confirma con: /memory olvidar confirmar " + q +
			"\n(La memoria durable no se borra desde el chat.)"
	default:
		paras, terms := 0, 0
		if a.Store != nil {
			paras, terms = a.Store.Stats()
		}
		return fmt.Sprintf("🐶 Mi memoria durable: %d párrafos, %d términos indexados.\n• Buscar: /memory buscar <texto>\n• Olvidar del hilo: /memory olvidar <texto> (con confirmación)\n• Hilo actual: /sessions", paras, terms)
	}
}

func herramientasTexto(arg string) string {
	cat := tools.Catalog()
	filtro := comandos.Normaliza(arg)
	var nombres []string
	for _, t := range cat {
		if filtro == "" || strings.Contains(comandos.Normaliza(t.Name+" "+t.Description), filtro) {
			nombres = append(nombres, t.Name)
		}
	}
	sort.Strings(nombres)
	var b strings.Builder
	b.WriteString(tools.CountLineES() + "\n")
	if filtro != "" {
		fmt.Fprintf(&b, "Coinciden con «%s»: %d\n", arg, len(nombres))
	}
	limite := 60
	if len(nombres) < limite {
		limite = len(nombres)
	}
	b.WriteString(strings.Join(nombres[:limite], " · "))
	if len(nombres) > limite {
		fmt.Fprintf(&b, "\n… y %d más; filtra con /tools <texto>.", len(nombres)-limite)
	}
	return b.String()
}

func (a *Agent) usoTexto() string {
	if a.Ledger == nil {
		return "Sin registro de uso en este proceso 🐶."
	}
	d, err := a.Ledger.Detail(time.Now())
	if err != nil {
		return "No pude leer el registro de uso 🐶: " + err.Error()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🐶 Uso medido (0 tokens por consultar):\n• Hoy: %d tokens (%d entrada + %d salida, %d llamadas) de %d de presupuesto\n• Últimos 7 días: %d tokens (%d llamadas)\n• Total registrado: %d tokens (%d llamadas)",
		d.TodayTotalTokens(), d.TodayInput, d.TodayOutput, d.TodayCalls, a.Limits.MaxPerDay,
		d.WeekInput+d.WeekOutput, d.WeekCalls, d.AllInput+d.AllOutput, d.AllCalls)
	for _, m := range d.TodayByModel {
		fmt.Fprintf(&b, "\n  - %s hoy: %d tokens (%d llamadas)", m.Model, m.Total(), m.Calls)
	}
	return b.String()
}

func (a *Agent) exportarTexto(sess *session.Session) (Reply, bool) {
	md := sess.ExportMarkdown()
	nombre := "chase-conversacion.md"
	path := filepath.Join(os.TempDir(), nombre)
	rep := Reply{Route: "comando", Origin: origenSistema}
	if err := os.WriteFile(path, []byte(md), 0o600); err == nil {
		rep.Files = []ReplyFile{{Path: path, Name: nombre, Caption: "Conversación exportada en Markdown"}}
		rep.Text = "🐶 Conversación exportada a Markdown (" + strconv.Itoa(len(md)) + " bytes), adjunta. Vista previa:\n" + recortaRunas(md, 800)
	} else {
		rep.Text = "🐶 Conversación en Markdown (no pude adjuntar el archivo: " + err.Error() + "):\n" + recortaRunas(md, 3000)
	}
	return rep, true
}

func (a *Agent) registrosTexto(arg string) string {
	n := 15
	if v, err := strconv.Atoi(strings.TrimSpace(arg)); err == nil && v > 0 && v <= 100 {
		n = v
	}
	var lineas []string
	for _, nombre := range []string{"auditoria.jsonl", filepath.Base(a.LedgerPath)} {
		if nombre == "" || nombre == "." {
			continue
		}
		data, err := os.ReadFile(filepath.Join(a.dirEstado(), nombre))
		if err != nil {
			continue
		}
		todas := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
		if len(todas) > n {
			todas = todas[len(todas)-n:]
		}
		lineas = append(lineas, "— "+nombre+" (últimas "+strconv.Itoa(len(todas))+"):")
		for _, l := range todas {
			lineas = append(lineas, recortaRunas(memory.RedactSecrets(l), 220))
		}
	}
	if len(lineas) == 0 {
		return "🐶 Sin registros legibles junto al estado todavía."
	}
	return "🐶 Mi registro (redactado):\n" + strings.Join(lineas, "\n")
}

func (a *Agent) quienSoyTexto() string {
	id := a.confirmID
	nivel := "aprobado"
	if a.esDuenoDelTurno() {
		nivel = "dueño"
	}
	canal := id.canal
	if canal == "" {
		canal = "terminal"
	}
	principal := id.principal
	if principal == "" {
		principal = "local"
	}
	return fmt.Sprintf("🐶 Para mí eres el %s en este canal (%s, principal %s). Los comandos de dueño (/restart, /api, /cli, /update, /sessions, /logs, /stop) %s.",
		nivel, canal, principal, map[bool]string{true: "te responden a ti", false: "no te responden"}[nivel == "dueño"])
}

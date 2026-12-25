// Package comandos es el registro central único de comandos de
// Chase (patrón Hermes, orden de Lucas 2026-12-20): de aquí salen
// la ayuda (/help, /commands), el menú de Telegram
// (setMyCommands), la lista de WhatsApp y las tarjetas/plantillas
// del desktop, para que ningún canal quede atrás. Cada comando
// también responde en palabras ordinarias exactas («reiníciate»,
// «como reinicio chase»): sintaxis cerrada determinista antes del
// modelo, sin secuestrar la conversación abierta.
package comandos

import (
	"sort"
	"strings"
)

// Comando es una entrada del registro.
type Comando struct {
	Nombre      string   // canónico sin barra: "restart"
	Alias       []string // sin barra: "reiniciar"
	Frases      []string // palabras ordinarias exactas, normalizadas
	Descripcion string   // ES, una línea
	DescEN      string
	Dueno       bool   // solo dueño en canales con aprobados
	Argumento   string // pista de argumento, "" si no lleva
}

// Registro es la lista completa, en orden de ayuda.
var Registro = []Comando{
	{Nombre: "help", Alias: []string{"ayuda", "start"}, Frases: nil,
		Descripcion: "Ayuda general: qué sé hacer y cómo pedírmelo", DescEN: "General help: what I can do and how to ask"},
	{Nombre: "commands", Alias: []string{"comandos"}, Frases: []string{"comandos", "lista de comandos", "que comandos tienes"},
		Descripcion: "Lista completa de comandos (este registro)", DescEN: "Full command list (this registry)"},
	{Nombre: "status", Alias: []string{"estado"}, Frases: nil,
		Descripcion: "Estado real probado: versión, modelo, último fallo, RAM, gasto, sesiones", DescEN: "Probed real status: version, model, last failure, RAM, spend, sessions"},
	{Nombre: "doctor", Frases: []string{"revisate", "hazte un diagnostico"},
		Descripcion: "Diagnóstico activo con sondas reales y arreglo propuesto", DescEN: "Active diagnostics with real probes and proposed fixes"},
	{Nombre: "restart", Alias: []string{"reiniciar", "reinicio"}, Frases: []string{"reiniciate", "reinicia chase", "como reinicio chase", "como te reinicio", "reiniciar chase"},
		Descripcion: "Me reinicio yo mismo y te aviso al volver (solo dueño)", DescEN: "I restart myself and tell you when I am back (owner only)", Dueno: true},
	{Nombre: "new", Alias: []string{"nuevo", "reset", "clear", "limpiar"}, Frases: []string{"nueva conversacion", "nuevo hilo", "empezar de cero", "olvida el hilo"},
		Descripcion: "Conversación nueva sin perder la memoria durable", DescEN: "New conversation, durable memory kept"},
	{Nombre: "compact", Alias: []string{"compactar"}, Frases: []string{"compacta el hilo", "resume el hilo y sigue", "compactar"},
		Descripcion: "Compacto el hilo en un resumen y seguimos", DescEN: "Compact the thread into a summary and continue"},
	{Nombre: "sessions", Alias: []string{"sesiones", "resume", "hilo"}, Frases: []string{"lista de sesiones"},
		Descripcion: "Sesiones vivas: listar y retomar (solo dueño)", DescEN: "Live sessions: list and resume (owner only)", Dueno: true, Argumento: "[id]"},
	{Nombre: "memory", Alias: []string{"memoria"}, Frases: nil,
		Descripcion: "Qué recuerdo, buscar en memoria, olvidar con confirmación", DescEN: "What I remember, search memory, forget with confirmation", Argumento: "[buscar <texto>|olvidar <texto>]"},
	{Nombre: "tools", Alias: []string{"herramientas"}, Frases: nil,
		Descripcion: "Catálogo real de herramientas invocables a 0 tokens", DescEN: "Real catalog of callable 0-token tools", Argumento: "[filtro]"},
	{Nombre: "usage", Alias: []string{"uso", "cost", "costo"}, Frases: nil,
		Descripcion: "Tokens y costo hoy/semana por modelo, medidos", DescEN: "Measured tokens and cost today/week by model"},
	{Nombre: "stop", Alias: []string{"para", "detener"}, Frases: []string{"deten eso", "para la mision", "cancela la mision"},
		Descripcion: "Detener la corrida/filita en curso (solo dueño)", DescEN: "Stop the running mission/queue (owner only)", Dueno: true},
	{Nombre: "undo", Alias: []string{"deshacer"}, Frases: []string{"deshaz eso", "deshacer el ultimo turno"},
		Descripcion: "Deshacer el último turno/acción reversible registrada", DescEN: "Undo the last recorded reversible turn/action"},
	{Nombre: "export", Alias: []string{"exportar"}, Frases: []string{"exporta la conversacion", "exportar conversacion"},
		Descripcion: "Exportar esta conversación a Markdown", DescEN: "Export this conversation to Markdown"},
	{Nombre: "logs", Alias: []string{"registro", "log"}, Frases: nil,
		Descripcion: "Últimas líneas de mi registro, redactadas (solo dueño)", DescEN: "Last lines of my log, redacted (owner only)", Dueno: true, Argumento: "[n]"},
	{Nombre: "version", Alias: []string{"versión"}, Frases: []string{"que version eres", "cual es tu version", "what version are you"},
		Descripcion: "Versión y canal de actualización", DescEN: "Version and update channel"},
	{Nombre: "whoami", Alias: []string{"quien-soy", "quien_soy"}, Frases: []string{"quien soy para ti", "que permiso tengo"},
		Descripcion: "Tu nivel de permiso en este canal", DescEN: "Your permission level on this channel"},
	{Nombre: "model", Alias: []string{"modelo", "models", "modelos"}, Frases: []string{"que modelo usas", "cambia de modelo"},
		Descripcion: "Modelo activo, catálogo vivo y cambio de modelo", DescEN: "Active model, live catalog and model switch", Argumento: "[nombre|#]"},
	{Nombre: "provider", Alias: []string{"proveedor"}, Frases: []string{"cambia de proveedor", "que proveedor usas"},
		Descripcion: "Proveedor activo y cambio guiado sin exponer claves", DescEN: "Active provider and guided switch, keys never shown", Dueno: true},
	{Nombre: "api", Frases: []string{"conectate por api", "bloque api"},
		Descripcion: "Bloque de conexión API listo para copiar (solo dueño)", DescEN: "Copy-ready API connection block (owner only)", Dueno: true},
	{Nombre: "cli", Frases: []string{"conectate por cli", "bloque cli"},
		Descripcion: "Bloque de conexión CLI listo para copiar (solo dueño)", DescEN: "Copy-ready CLI connection block (owner only)", Dueno: true},
	{Nombre: "update", Alias: []string{"actualizar", "uodate", "updte", "actualiza"}, Frases: []string{"actualizate", "actualiza chase", "hay actualizacion", "update", "uodate"},
		Descripcion: "Buscar y aplicar actualización con informe de mejoras", DescEN: "Check and apply updates with improvement report", Dueno: true},
	{Nombre: "goal", Alias: []string{"meta"}, Frases: []string{"cual es mi meta", "en que va mi meta"},
		Descripcion: "Meta activa: crear, ver y ejecutar al decir «sí»", DescEN: "Active goal: create, view, run on «yes»", Argumento: "[lo que quieres lograr]"},
	{Nombre: "skills", Alias: []string{"habilidades"}, Frases: []string{"que skills tienes", "lista de skills"},
		Descripcion: "Catálogo seleccionable de 25 skills: listar y buscar sin cargarlas todas", DescEN: "Selectable catalog of 25 skills: list and search without loading them all", Argumento: "[buscar <texto>]"},
	{Nombre: "termux", Frases: []string{"termux estado", "que puedes hacer con mi celular"},
		Descripcion: "Teléfono completo por Termux:API: foto, audio, GPS, sensores, SMS y llamada con freno, linterna, voz, trabajo persistente y cola offline (solo dueño)", DescEN: "Full phone via Termux:API: photo, audio, GPS, sensors, SMS and calls with brake, torch, voice, persistent jobs and offline queue (owner only)", Dueno: true, Argumento: "[estado|guia]"},
	{Nombre: "potencia", Alias: []string{"potenciar"}, Frases: []string{"potencia mi celular", "potencia estado", "desahoga mi celular", "guia coloros"},
		Descripcion: "Potenciar el celular: lo pesado a tu servidor, Chase local ultraligero que se duerme solo, desahogo de almacenamiento con vista previa y confirmación, guía ColorOS (solo dueño)", DescEN: "Phone boost: heavy work to your own server, ultralight local Chase that sleeps alone, storage relief with preview and confirmation, ColorOS guide (owner only)", Dueno: true, Argumento: "[estado|desahogo|coloros]"},
	{Nombre: "verificar", Alias: []string{"verificador"}, Frases: []string{"verificador estado", "verifica independiente"},
		Descripcion: "Verificador independiente: nada se entrega como listo sin criterios deterministas con evidencia, productor distinto del verificador (solo dueño)", DescEN: "Independent verifier: nothing ships as done without deterministic criteria and evidence, producer different from verifier (owner only)", Dueno: true, Argumento: "[caso.json]"},
	{Nombre: "arnes", Alias: []string{"harness"}, Frases: []string{"arnes recursivo", "ejecuta ciclo de arnes recursivo"},
		Descripcion: "Automejora recursiva tipo Harness²: Propose–Probe–Compose sobre ocho componentes, lecciones con evidencia, candidato en cuarentena (solo dueño)", DescEN: "Harness²-style recursive self-improvement: Propose–Probe–Compose over eight components, evidence-backed lessons, quarantined candidate (owner only)", Dueno: true, Argumento: "[ciclo]"},
	{Nombre: "aprendizaje", Frases: []string{"aprendizaje estado", "activa aprendizaje", "activa el aprendizaje autonomo", "pausa aprendizaje", "ejecuta ciclo de aprendizaje", "aprendizaje ciclo", "informe de aprendizaje"},
		Descripcion: "Aprendizaje autónomo programado sobre Muse: búsqueda 08:00 y 20:00 en español, inglés, chino y japonés, skills en cuarentena, informe 22:00 con enlaces reales (solo dueño)", DescEN: "Scheduled autonomous learning about Muse: search at 08:00 and 20:00 in Spanish, English, Chinese and Japanese, quarantined skills, 22:00 report with real links (owner only)", Dueno: true, Argumento: "[estado|ciclo|informe|activar|pausar]"},
	{Nombre: "toon", Frases: []string{"toon estado"},
		Descripcion: "TOON capa de prompt: datos tabulares al modelo solo si miden menos que JSON, convertir y comparar con cifras medidas", DescEN: "TOON prompt layer: tabular data to the model only when smaller than JSON, convert and compare with measured figures", Argumento: "[{json}]"},
	{Nombre: "rustyard", Frases: []string{"rustyard estado"},
		Descripcion: "Alternativas Rust con Rustyard: buscar y comparar lectura libre, instalar solo con tu frase exacta y checksum verificado (solo dueño instala)", DescEN: "Rust alternatives with Rustyard: search and compare read-only, install only with your exact phrase and verified checksum (owner only installs)", Dueno: true, Argumento: "[estado|buscar <programa>|comparar <app> <app>]"},
	{Nombre: "premortem", Alias: []string{"pre-mortem", "premortem"}, Frases: []string{"haz un premortem", "haz un pre-mortem", "premortem de esto"},
		Descripcion: "Pre-mortem: imaginar el fracaso a 6 meses, riesgos puntuados, senales tempranas y criterios de parada; tambien se activa solo antes de misiones largas o irreversibles", DescEN: "Premortem: imagine failure in 6 months, scored risks, early signals and kill criteria; also auto-activates before long or irreversible missions", Argumento: "[plan]"},
	{Nombre: "redsegura", Alias: []string{"red-segura", "auditoria"}, Frases: []string{"red segura", "puerta de auditoria", "audita candidatos"},
		Descripcion: "Red segura y puerta de auditoria: reputacion declarada, fallar cerrado, velocidad no es confianza, siete candidatos con licencia verificada; nada se instala sin confirmacion",
		DescEN:      "Safe network and audit gate: declared reputation, fail-closed, speed is not trust, seven candidates with verified licenses; nothing installs without confirmation", Argumento: "[pedido]"},
	{Nombre: "guardianes", Alias: []string{"guardian", "evidencia"}, Frases: []string{"guardianes estado", "puerta de evidencia", "no afirmes sin evidencia"},
		Descripcion: "Guardianes de evidencia: latido con lease y estado desconocido, puerta de evidencia con canario, juez contra log real, QA con regresion, permisos sin autoaprobacion y cuota con frescura",
		DescEN:      "Evidence guardians: lease heartbeat with formal unknown state, evidence gate with planted canary, judge against the real log, QA with regression, permissions with no auto-approval and quota with declared freshness", Argumento: "[pedido]"},
	{Nombre: "gain", Alias: []string{"ahorro"}, Frases: []string{"ahorro de tokens", "tablero de ahorro"},
		Descripcion: "Tablero de ahorro de tokens medido en casa: compresión por familia y contexto aislado, sin porcentajes ajenos", DescEN: "Home-measured token savings board: per-family compression and isolated context, no borrowed percentages"},
}

// Normaliza: minúsculas, sin acentos ni signos de apertura/cierre,
// espacios colapsados. Es la forma en que se comparan las frases.
func Normaliza(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	r := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
		"¿", "", "?", "", "¡", "", "!", "", ".", "", ",", "")
	s = r.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

var porNombre = func() map[string]*Comando {
	m := map[string]*Comando{}
	for i := range Registro {
		c := &Registro[i]
		m[c.Nombre] = c
		for _, a := range c.Alias {
			m[Normaliza(a)] = c
		}
	}
	return m
}()

var porFrase = func() map[string]*Comando {
	m := map[string]*Comando{}
	for i := range Registro {
		for _, f := range Registro[i].Frases {
			m[Normaliza(f)] = &Registro[i]
		}
	}
	return m
}()

// Parse reconoce un comando slash («/restart», «/memory buscar café»,
// con sufijo de bot «/status@MiBot») o una frase ordinaria exacta.
// Devuelve el comando y su argumento. Una frase abierta que solo
// contiene la palabra («¿cómo reinicio el router?») NO reclama:
// es conversación y va al modelo.
func Parse(msg string) (*Comando, string, bool) {
	t := strings.TrimSpace(msg)
	if t == "" {
		return nil, "", false
	}
	if strings.HasPrefix(t, "/") {
		resto := strings.TrimSpace(t[1:])
		nombre, arg, _ := strings.Cut(resto, " ")
		if i := strings.Index(nombre, "@"); i >= 0 {
			nombre = nombre[:i]
		}
		if c, ok := porNombre[Normaliza(nombre)]; ok {
			return c, strings.TrimSpace(arg), true
		}
		return nil, "", false
	}
	n := Normaliza(t)
	if c, ok := porFrase[n]; ok {
		return c, "", true
	}
	// Frase con argumento cerrado: «busca en tu memoria café» no;
	// solo prefijos declarados con argumento en el registro.
	for _, pre := range []struct{ frase, nombre string }{
		{"busca en tu memoria ", "memory"},
		{"olvida de tu memoria ", "memory"},
	} {
		// Pedido compuesto (memoria + cálculo/cruce) no es el
		// comando: va al enjambre/modelo, que cruza y calcula.
		if strings.HasPrefix(n, pre.frase) && !strings.ContainsAny(n, "?") &&
			!strings.Contains(n, "cruza") && !strings.Contains(n, "calculo") &&
			!strings.Contains(n, "cuanto") && !strings.Contains(n, "cuantas") {
			// El argumento se toma del texto original tras el
			// prefijo aproximado: se devuelve normalizado, que
			// es lo que la búsqueda de memoria tokeniza igual.
			return porNombre[pre.nombre], strings.TrimSpace(n[len(pre.frase):]), true
		}
	}
	return nil, "", false
}

// EsSoloDueno dice si el mensaje es un comando reservado al dueño
// (para la compuerta de canales con aprobados, como /api).
func EsSoloDueno(msg string) bool {
	c, _, ok := Parse(msg)
	return ok && c.Dueno
}

// Ayuda genera la lista completa desde el registro (ES o EN).
func Ayuda(lang string) string {
	en := lang != "" && lang != "es"
	var b strings.Builder
	if en {
		b.WriteString("🐶 Chase commands (all also work in plain words, 0 tokens):\n")
	} else {
		b.WriteString("🐶 Comandos de Chase (todos también en palabras ordinarias, 0 tokens):\n")
	}
	for _, c := range Registro {
		desc := c.Descripcion
		if en {
			desc = c.DescEN
		}
		b.WriteString("• /" + c.Nombre)
		if c.Argumento != "" {
			b.WriteString(" " + c.Argumento)
		}
		b.WriteString(" — " + desc + "\n")
	}
	if en {
		b.WriteString("Or just ask in plain words: «restart yourself», «how is your health?», «new conversation».")
	} else {
		b.WriteString("O pídelo en palabras ordinarias: «reiníciate», «¿cómo estás de salud?», «nueva conversación».")
	}
	return b.String()
}

// MenuTelegram es la lista para setMyCommands (nombre sin barra,
// descripción corta). Telegram exige nombres [a-z0-9_], 1-32.
func MenuTelegram() [][2]string {
	out := make([][2]string, 0, len(Registro))
	for _, c := range Registro {
		nombre := strings.ReplaceAll(c.Nombre, "-", "_")
		desc := c.Descripcion
		if r := []rune(desc); len(r) > 256 {
			desc = string(r[:256])
		}
		out = append(out, [2]string{nombre, desc})
	}
	return out
}

// ListaWhatsApp es el texto corto de comandos para WhatsApp.
func ListaWhatsApp() string {
	var nombres []string
	for _, c := range Registro {
		nombres = append(nombres, "/"+c.Nombre)
	}
	sort.Strings(nombres)
	return "Comandos (o en palabras ordinarias): " + strings.Join(nombres, " · ") +
		". Escribe /commands para la lista con descripción."
}

// Tarjeta es una acción rápida del desktop generada del registro.
type Tarjeta struct {
	Comando     string `json:"comando"`
	Descripcion string `json:"descripcion"`
	Dueno       bool   `json:"dueno"`
}

// TarjetasDesktop genera las tarjetas/plantillas slash del desktop.
func TarjetasDesktop() []Tarjeta {
	out := make([]Tarjeta, 0, len(Registro))
	for _, c := range Registro {
		out = append(out, Tarjeta{Comando: "/" + c.Nombre, Descripcion: c.Descripcion, Dueno: c.Dueno})
	}
	return out
}

// Package platformexpert makes Chase an expert on every platform it
// runs on — Windows, macOS, Linux, Android/Termux and ChaseOS — not
// only Termux. Pure deterministic functions (0 tokens): detection
// from declared inputs, per-platform adapters (install, autostart,
// survival, update, uninstall, known friction), resource limits by
// RAM, the same layer-zero safety gate, and honest declared limits
// (unsigned Windows/macOS builds, no APK without stable keystore,
// ChaseOS not proven on real hardware until tested).
package platformexpert

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Platform identifiers.
const (
	Windows = "windows"
	MacOS   = "macos"
	Linux   = "linux"
	Android = "android"
	Termux  = "termux"
	ChaseOS = "chaseos"
	Generic = "generic"
)

// Adapter is the per-platform layer: where things live, how Chase
// survives, updates and leaves cleanly, and the honest friction.
type Adapter struct {
	Platform     string
	Install      string
	Autostart    string
	Survival     string
	Update       string
	Uninstall    string
	Friction     string
	FirstSuccess string
}

var adapters = map[string]Adapter{
	Windows: {
		Platform:     Windows,
		Install:      "chase-windows-amd64.zip de la release, o scripts/install.ps1; binario único, sin instalador pesado",
		Autostart:    "Programador de tareas o carpeta Inicio, solo si el dueño lo pide",
		Survival:     "sin wake-lock: si el equipo duerme, Chase duerme; cola offline idempotente reanuda al despertar y declara dónde quedó",
		Update:       "/update descarga la release, verifica SHA-256 y guarda chase.anterior para reversa",
		Uninstall:    "borrar la carpeta de Chase y su tarea programada; datos del cerebro solo con confirmación por hash",
		Friction:     "SmartScreen dice «editor desconocido» porque el binario no está firmado con certificado: se declara, no se disimula; Más información → Ejecutar de todas formas",
		FirstSuccess: "chase plataforma y una auditoría solo lectura sin clave en menos de un minuto",
	},
	MacOS: {
		Platform:     MacOS,
		Install:      "chase-macos-amd64/arm64.tar.gz de la release según el chip; binario único",
		Autostart:    "LaunchAgent en ~/Library/LaunchAgents, solo si el dueño lo pide",
		Survival:     "App Nap y reposo duermen a Chase; cola offline idempotente reanuda y declara dónde quedó",
		Update:       "/update verifica SHA-256 y guarda chase.anterior para reversa",
		Uninstall:    "borrar el binario y el LaunchAgent si existe; cerebro solo con confirmación por hash",
		Friction:     "Gatekeeper bloquea binarios sin notarizar: clic derecho → Abrir la primera vez; se declara, no se promete firma que no hay",
		FirstSuccess: "chase plataforma y auditoría solo lectura sin clave",
	},
	Linux: {
		Platform:     Linux,
		Install:      "curl install.sh, .deb o tar.gz de la release (amd64/arm64/armv7/armv6/386/riscv64/ppc64le/s390x)",
		Autostart:    "servicio systemd de usuario o del sistema, según el dueño decida",
		Survival:     "systemd Restart=always en servidor; en escritorio, cola offline idempotente tras suspensión",
		Update:       "/update verifica SHA-256, guarda chase.anterior y reinicia servicios si existen",
		Uninstall:    "scripts/uninstall.sh; cerebro y configuración solo con confirmación por hash",
		Friction:     "la plataforma de referencia: batería completa Linux+Telegram probada; PATH y .desktop se dejan listos",
		FirstSuccess: "chase plataforma, chase setup y primer éxito sin clave",
	},
	Android: {
		Platform:     Android,
		Install:      "hoy vía Termux (binario arm64 nativo); APK solo cuando exista keystore estable, nunca firma efímera",
		Autostart:    "Termux:Boot si está instalado; si no, arranque manual declarado",
		Survival:     "wake-lock + batería sin restricciones guiada por marca; cada marca mata procesos distinto, Xiaomi el más agresivo",
		Update:       "instalador Termux idempotente con SHA-256 obligatorio y chase.anterior",
		Uninstall:    "borrar $PREFIX/bin/chase y datos solo con confirmación por hash",
		Friction:     "sin root Chase guía y verifica los ajustes protegidos, no finge cambiarlos solo; promesa: se siente como nuevo, nunca gama alta",
		FirstSuccess: "auditoría de almacenamiento solo lectura con propuesta citada, sin clave",
	},
	Termux: {
		Platform:     Termux,
		Install:      "un comando scripts/termux.sh: descarga a temporal, SHA-256 obligatorio, renombrado atómico a $PREFIX/bin/chase",
		Autostart:    "Termux:Boot con script wake-lock si existe; ausencia declarada",
		Survival:     "chase-arranque con wake-lock, límites por RAM y wake-unlock al salir; sin Ubuntu/proot encima",
		Update:       "mismo comando, idempotente: si ya está la última verificada no re-descarga ni toca el binario",
		Uninstall:    "uninstall.sh del paquete; reversa con chase.anterior en un comando",
		Friction:     "ColorOS/MIUI pueden matar Termux aun con wake-lock: presencia 24/7 garantizada es un equipo encendido en casa",
		FirstSuccess: "chase termux: diagnóstico solo lectura de marca, modo, límites y supervivencia",
	},
	ChaseOS: {
		Platform:     ChaseOS,
		Install:      "ISO Alpine Live escritorio o terminal con Chase fijado a versión exacta verificada por SHA-256; probar sin tocar el disco primero",
		Autostart:    "arranca Chase al boot en modo live; persistencia ChaseUSB solo por UUID en medio removible, nunca disco interno",
		Survival:     "live en RAM con respaldo; LUKS opcional para persistencia; cierre sucio protegido con sync y última copia buena",
		Update:       "ISO nueva por release con latest.json como fuente única de versión; manifiesto con sha/bytes reales",
		Uninstall:    "retirar el USB; instalación junto a Windows bloqueada hasta prueba en hardware real",
		Friction:     "ISO construida y verificada en CI/QEMU, aún sin prueba en hardware real ni USB física cifrada: declarado siempre",
		FirstSuccess: "boot live, asistente elige modelo local descargable o API, o solo herramientas a 0 tokens",
	},
}

// Platforms lists coverage in a stable order for docs and UI.
func Platforms() []string {
	return []string{Windows, MacOS, Linux, Android, Termux, ChaseOS}
}

// AdapterFor returns the adapter or the declared generic fallback.
func AdapterFor(platform string) Adapter {
	if a, ok := adapters[strings.ToLower(strings.TrimSpace(platform))]; ok {
		return a
	}
	return Adapter{
		Platform:     Generic,
		Install:      "binario Go único de la release para tu arquitectura, si existe; si no, se declara",
		Friction:     "plataforma sin adaptador: solo núcleo común, nada específico se promete",
		FirstSuccess: "chase plataforma declara qué leyó y qué no pudo leer",
	}
}

// Normalize maps GOOS and user words to a platform identifier.
func Normalize(s string) string {
	low := strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.Contains(low, "termux"):
		return Termux
	case strings.Contains(low, "chaseos"), strings.Contains(low, "chase os"):
		return ChaseOS
	case strings.Contains(low, "windows"), low == "win":
		return Windows
	case strings.Contains(low, "darwin"), strings.Contains(low, "mac"), strings.Contains(low, "osx"):
		return MacOS
	case strings.Contains(low, "android"):
		return Android
	case strings.Contains(low, "linux"):
		return Linux
	default:
		return Generic
	}
}

// DetectCurrent reads only what this machine exposes.
func DetectCurrent() (platform string, ramGB int, arch string) {
	arch = runtime.GOARCH
	platform = Normalize(runtime.GOOS)
	if os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux") {
		platform = Termux
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "MemTotal:") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					if kb, err := strconv.ParseInt(f[1], 10, 64); err == nil && kb > 0 {
						ramGB = int(float64(kb)/1024/1024 + 0.5)
					}
				}
			}
		}
	}
	return platform, ramGB, arch
}

// LimitsFor mirrors the phone contract on every platform: Chase
// caps itself by RAM so it never becomes why the machine feels slow.
func LimitsFor(ramGB int) (goMemMiB, goGC int) {
	switch {
	case ramGB <= 0:
		return 0, 0 // unread: declared, no cap invented
	case ramGB <= 2:
		return 192, 50
	case ramGB <= 4:
		return 320, 50
	case ramGB <= 6:
		return 512, 50
	case ramGB <= 8:
		return 768, 75
	default:
		return 1024, 100
	}
}

// Doctor renders the expert diagnosis for one platform, 0 tokens.
func Doctor(platform string, ramGB int, arch string) string {
	a := AdapterFor(platform)
	mem, gc := LimitsFor(ramGB)
	var b strings.Builder
	b.WriteString("🖥️ Chase experto en plataformas — " + a.Platform + " (" + arch + "), solo lectura, 0 tokens\n")
	if ramGB > 0 {
		b.WriteString(fmt.Sprintf("RAM leída: %d GB → límites propios GOMEMLIMIT=%dMiB GOGC=%d\n", ramGB, mem, gc))
	} else {
		b.WriteString("RAM no leída en esta plataforma: se declara, no se inventa un tope.\n")
	}
	b.WriteString("Instalación: " + a.Install + "\n")
	b.WriteString("Arranque automático: " + a.Autostart + "\n")
	b.WriteString("Supervivencia: " + a.Survival + "\n")
	b.WriteString("Actualización: " + a.Update + "\n")
	b.WriteString("Desinstalación: " + a.Uninstall + "\n")
	b.WriteString("Fricción honesta: " + a.Friction + "\n")
	b.WriteString("Primer éxito sin clave: " + a.FirstSuccess + "\n")
	b.WriteString("Capa cero en toda plataforma: foto del antes, vista previa, confirmación ligada a hash, papelera con manifiesto y deshacer; secretos fuera de plasmidos y registros; sin mejora medida antes/después, se revierte.\n")
	b.WriteString("Cobertura: " + strings.Join(Platforms(), ", ") + ". Pregúntame por cualquiera: «Chase en Windows», «mi Mac está lento», «instalar en ChaseOS».\n")
	return b.String()
}

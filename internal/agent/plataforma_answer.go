package agent

// Experto en plataformas en lenguaje natural, 0 tokens: Termux y
// Android por marca, Windows, macOS, Linux y ChaseOS. Solo entra
// con intención de instalar/diagnosticar/supervivencia; preguntas
// de precio u opinión no se secuestran (van a web/modelo).

import (
	"strings"

	"github.com/iglm/chase/internal/platformexpert"
	"github.com/iglm/chase/internal/termuxexpert"
)

func plataformaAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	plat := ""
	switch {
	case contieneAlguna(low, "termux"):
		plat = platformexpert.Termux
	case contieneAlguna(low, "chaseos", "chase os"):
		plat = platformexpert.ChaseOS
	case contieneAlguna(low, "windows", "smartscreen"):
		plat = platformexpert.Windows
	case contieneAlguna(low, "macos", "mac os", "gatekeeper", "mi mac", "en mac"):
		plat = platformexpert.MacOS
	case contieneAlguna(low, "android", "samsung", "xiaomi", "redmi", "motorola", "realme", "vivo", "pixel"):
		plat = platformexpert.Android
	case contieneAlguna(low, "linux", "ubuntu", "debian", "systemd"):
		plat = platformexpert.Linux
	default:
		return Reply{}, false
	}
	intencion := contieneAlguna(low,
		"instala", "instalar", "instalacion", "diagnostico", "diagnostica",
		"lento", "lenta", "se traba", "limpieza", "limpia", "espacio",
		"almacenamiento", "bateria", "se cierra", "se muere", "mata",
		"segundo plano", "actualiza", "actualizar", "desinstala",
		"arranque", "autostart", "inicio automatico", "wake-lock",
		"experto", "guia", "paso a paso", "revisa", "arregla",
		"primer exito", "sin clave", "supervivencia", "debloat",
		"ram virtual", "90 hz", "medicion", "antes y despues")
	if !intencion {
		return Reply{}, false
	}
	// Termux/Android con marca conocida: diagnóstico por marca.
	if plat == platformexpert.Termux || plat == platformexpert.Android {
		brand := "generic"
		for _, b := range termuxexpert.Brands() {
			if strings.Contains(low, b) {
				brand = b
			}
		}
		if strings.Contains(low, "redmi") || strings.Contains(low, "poco") {
			brand = "xiaomi"
		}
		p := termuxexpert.Detect()
		if brand != "generic" {
			p.Brand = brand
		}
		text := termuxexpert.Doctor(p)
		if contieneAlguna(low, "ram virtual", "90 hz") {
			text += "\nPrueba A/B reversible:\n- " + strings.Join(termuxexpert.ABPlan(p.Brand), "\n- ") + "\n"
		}
		if contieneAlguna(low, "debloat", "deshabilita") {
			text += "\nDebloat: lista verde por marca, tandas de 5, un día entre tandas, reversa con Habilitar. Lista roja intocable: WhatsApp, banco, teléfono, mensajes, reloj, WebView, launcher, teclado y servicios de Google.\n"
		}
		text += "\nGuía: docs/termux-experto.md · Comando: chase termux"
		return Reply{Text: text, Route: "plataforma-experto"}, true
	}
	_, ramGB, arch := platformexpert.DetectCurrent()
	text := platformexpert.Doctor(plat, ramGB, arch)
	text += "\nGuía: docs/plataformas-experto.md · Comando: chase plataforma"
	return Reply{Text: text, Route: "plataforma-experto"}, true
}

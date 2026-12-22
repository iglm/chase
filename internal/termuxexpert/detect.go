package termuxexpert

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/procgroup"
)

// ParseMeminfoRAMGB extracts physical RAM (rounded GB) from
// /proc/meminfo content. 0 = unread, never guessed.
func ParseMeminfoRAMGB(content string) int {
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				kb, err := strconv.ParseInt(f[1], 10, 64)
				if err == nil && kb > 0 {
					gb := float64(kb) / 1024 / 1024
					return int(gb + 0.5)
				}
			}
		}
	}
	return 0
}

// ParseAndroidMajor parses "14", "14.0" or "15" from getprop.
func ParseAndroidMajor(s string) int {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, ". "); i >= 0 {
		s = s[:i]
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// BrandFromManufacturer normalizes getprop ro.product.manufacturer.
func BrandFromManufacturer(s string) string {
	low := strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.Contains(low, "samsung"):
		return "samsung"
	case strings.Contains(low, "xiaomi"), strings.Contains(low, "redmi"), strings.Contains(low, "poco"):
		return "xiaomi"
	case strings.Contains(low, "motorola"), strings.Contains(low, "moto"):
		return "motorola"
	case strings.Contains(low, "oppo"):
		return "oppo"
	case strings.Contains(low, "realme"):
		return "realme"
	case strings.Contains(low, "vivo"), strings.Contains(low, "iqoo"):
		return "vivo"
	case strings.Contains(low, "google"), strings.Contains(low, "pixel"):
		return "pixel"
	default:
		return "generic"
	}
}

func getprop(key string) string {
	path, err := exec.LookPath("getprop")
	if err != nil {
		return ""
	}
	// Antes: goroutine abandonada al vencer los 2s y getprop
	// colgado seguía vivo. Ahora el plazo cancela de verdad y
	// mata el grupo entero.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, key)
	procgroup.Configurar(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// InTermux reports whether Chase is running inside Termux.
func InTermux() bool {
	if os.Getenv("TERMUX_VERSION") != "" {
		return true
	}
	p := os.Getenv("PREFIX")
	return strings.Contains(p, "com.termux")
}

// Detect reads only what the phone actually exposes; unread fields
// stay zero and Classify declares them instead of inventing.
func Detect() Profile {
	p := Profile{
		Arch:   runtime.GOARCH,
		Prefix: os.Getenv("PREFIX"),
		Home:   os.Getenv("HOME"),
		Brand:  "generic",
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		p.RAMGB = ParseMeminfoRAMGB(string(b))
	}
	if _, err := exec.LookPath("termux-wake-lock"); err == nil {
		p.HasTermuxAPI = true
	}
	if p.Home != "" {
		if _, err := os.Stat(p.Home + "/.termux/boot"); err == nil {
			p.HasBoot = true
		}
	}
	if InTermux() || runtime.GOOS == "android" {
		p.AndroidMajor = ParseAndroidMajor(getprop("ro.build.version.release"))
		if m := getprop("ro.product.manufacturer"); m != "" {
			p.Brand = BrandFromManufacturer(m)
		}
		if strings.Contains(strings.ToLower(getprop("ro.build.flavor")), "go") {
			p.AndroidGo = true
		}
	}
	return p
}

// Doctor renders the full honest diagnosis: what was read, mode,
// adapter routes, limits and survival plan. 0 tokens.
func Doctor(p Profile) string {
	mode, reasons := Classify(p)
	a := AdapterFor(p.Brand)
	lim := LimitsFor(p.RAMGB)
	var b strings.Builder
	b.WriteString("📱 Chase experto Termux/Android — diagnóstico solo lectura, 0 tokens\n")
	b.WriteString("Leído de verdad: marca=" + p.Brand + " Android=" + itoa(p.AndroidMajor) +
		" RAM=" + itoa(p.RAMGB) + " GB almacenamiento=" + itoa(p.StorageGB) +
		" GB arch=" + p.Arch + " Termux:API=" + siNo(p.HasTermuxAPI) +
		" Termux:Boot=" + siNo(p.HasBoot) + "\n")
	b.WriteString("Campo en 0 = no leído, declarado, nunca inventado.\n")
	b.WriteString("Modo: " + string(mode) + " — " + strings.Join(reasons, "; ") + "\n")
	b.WriteString("Promesa honesta: se siente como nuevo; nunca gama alta en cámara o juegos.\n")
	b.WriteString("Adaptador " + a.Brand + ": inicio automático: " + a.AutoStartPath + "\n")
	b.WriteString("Batería sin restricciones: " + a.BatteryPath + "\n")
	b.WriteString("Nota de marca: " + a.BloatNote + "\n")
	b.WriteString("Límites que Chase se pone: " + strings.Join(lim.Env(), " ") + "\n")
	b.WriteString("Supervivencia sin proot:\n")
	for _, s := range SurvivalPlan(p) {
		b.WriteString("- " + s + "\n")
	}
	b.WriteString("Capa cero: foto del antes, vista previa, confirmación por hash, papelera con manifiesto y deshacer antes de tocar nada. Caché sí; datos de banco/2FA jamás sin respaldo verificado.\n")
	b.WriteString("Medición antes/después obligatoria: GB libres, apertura de WhatsApp/banco/cámara, recargas, horas de pantalla, temperatura y tokens por tarea. Sin mejora medida, se revierte.\n")
	return b.String()
}

func itoa(n int) string { return strconv.Itoa(n) }
func siNo(v bool) string {
	if v {
		return "sí"
	}
	return "no"
}

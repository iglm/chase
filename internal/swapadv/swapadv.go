// Package swapadv explains and plans optional swap on removable
// media. Swap is emergency overflow on disk, never real RAM:
// Chase itself peaks around 36 MB, so swap only matters as a
// safety cushion for a local model on a RAM-poor host. This
// package never runs privileged commands; it only assesses and
// prints a reviewed plan for the human to run explicitly.
package swapadv

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

type Input struct {
	GOOS      string
	RAMMB     int // host RAM; 0 = unknown
	ModelMB   int // local model peak; 0 = no local model
	FreeUSBMB int
	FS        string // filesystem of the USB, e.g. exfat, ext4
}

type Verdict struct {
	Needed        bool
	RecommendedMB int
	Reason        string
	Warnings      []string
}

// Assess decides honestly: no local model -> swap pointless for
// Chase; model fits RAM -> pointless; model overflows RAM ->
// swap can prevent OOM kills but will be painfully slow on USB
// flash and wears it out, so cap it and prefer a smaller model,
// zram, or swap on internal SSD.
func Assess(in Input) Verdict {
	if in.ModelMB <= 0 {
		return Verdict{Reason: "Chase solo usa ~36 MB de RAM: sin modelo local, el swap en USB no aporta nada."}
	}
	if in.RAMMB > 0 && in.ModelMB+512 <= in.RAMMB {
		return Verdict{Reason: "El modelo local cabe en la RAM del equipo con holgura: swap innecesario."}
	}
	deficit := 1024
	if in.RAMMB > 0 {
		deficit = in.ModelMB + 512 - in.RAMMB
		if deficit < 512 {
			deficit = 512
		}
	}
	if deficit > 4096 {
		deficit = 4096
	}
	v := Verdict{Needed: true, RecommendedMB: deficit,
		Reason: "Solo como colchón de emergencia anti-cierre (OOM) para el modelo local: no es RAM, será lento en USB y desgasta la memoria. Mejor: modelo más pequeño, zram o swap en disco interno SSD."}
	switch strings.ToLower(in.FS) {
	case "exfat", "fat32", "vfat", "ntfs":
		v.Warnings = append(v.Warnings, "El sistema de archivos "+in.FS+" no sirve para swapfile de Linux: haría falta una partición ext4/xfs dedicada en la USB, perdiendo compatibilidad Windows/macOS.")
	}
	if in.FreeUSBMB > 0 && in.FreeUSBMB < deficit+256 {
		v.Warnings = append(v.Warnings, "La USB no tiene espacio libre suficiente para ese swap sin ahogar el cerebro/config.")
	}
	if in.GOOS == "windows" {
		v.Warnings = append(v.Warnings, "Windows no permite pagefile en medios removibles; ReadyBoost es caché de disco, no RAM, y en equipos con SSD apenas aporta.")
	}
	if in.GOOS == "darwin" {
		v.Warnings = append(v.Warnings, "macOS gestiona su swap interno automáticamente y no admite swap en USB.")
	}
	return v
}

// LinuxPlan returns the exact commands for a human with sudo.
// It refuses filesystems that cannot host a swapfile and never
// writes /etc/fstab: a removable device must not be required
// at boot, and must be swapped off before ejecting.
func LinuxPlan(path string, sizeMB int, fs string) ([]string, error) {
	switch strings.ToLower(fs) {
	case "ext4", "xfs":
	case "btrfs":
		return nil, fmt.Errorf("btrfs exige crear el swapfile con nocow y sin compresión; hazlo a mano siguiendo la guía, no con este plan")
	default:
		return nil, fmt.Errorf("swapfile no soportado en %q: usa una partición ext4/xfs dedicada", fs)
	}
	if sizeMB < 256 || sizeMB > 8192 {
		return nil, fmt.Errorf("tamaño fuera de rango seguro: %d MB (256-8192)", sizeMB)
	}
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		return nil, fmt.Errorf("ruta absoluta sin .. requerida: %q", path)
	}
	return []string{
		fmt.Sprintf("sudo fallocate -l %dM %s   # o: sudo dd if=/dev/zero of=%s bs=1M count=%d", sizeMB, path, path, sizeMB),
		"sudo chmod 600 " + path,
		"sudo mkswap " + path,
		"sudo swapon --priority 10 " + path + "   # prioridad baja: solo emergencia",
		"swapon --show   # verificar",
		"# ANTES de retirar la USB, siempre:  sudo swapoff " + path,
		"# NO agregues la USB a /etc/fstab: si falta al arrancar, el equipo puede colgar el boot.",
	}, nil
}

// HostRAMMB reads MemTotal on Linux; 0 elsewhere/unknown.
func HostRAMMB() int {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				kb, _ := strconv.Atoi(f[1])
				return kb / 1024
			}
		}
	}
	return 0
}

func Describe(lang string) string {
	ram := HostRAMMB()
	ramTxt := "desconocida"
	if ram > 0 {
		ramTxt = fmt.Sprintf("%d MB", ram)
	}
	if strings.HasPrefix(lang, "en") {
		return fmt.Sprintf("Swap on USB, honestly: Chase peaks at ~36 MB RAM, so it needs no swap. Swap is disk overflow, not RAM: on USB flash it is far slower and wears the drive. It only helps as an emergency cushion so a local model is not killed when RAM runs out. Host: %s, RAM %s. Prefer a smaller model, zram, or swap on the internal SSD. Linux plan: chase swap plan linux /path/swapfile 1024 ext4 (prints commands, runs nothing). Windows: no pagefile on removable media; ReadyBoost is cache, not RAM. macOS: no USB swap.", runtime.GOOS, ramTxt)
	}
	return fmt.Sprintf("Swap en USB, con honestidad: Chase usa ~36 MB de RAM pico, no necesita swap. El swap es desbordamiento a disco, no RAM: en una USB es muchísimo más lento y la desgasta. Solo sirve como colchón de emergencia para que un modelo local no sea cerrado cuando se acaba la RAM. Equipo: %s, RAM %s. Mejor: modelo más pequeño, zram o swap en el SSD interno. Plan Linux: chase swap plan linux /ruta/swapfile 1024 ext4 (imprime comandos, no ejecuta nada). Windows: sin pagefile en removibles; ReadyBoost es caché, no RAM. macOS: sin swap en USB.", runtime.GOOS, ramTxt)
}

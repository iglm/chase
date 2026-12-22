// Package devdiag diagnostica el equipo donde Chase está corriendo
// (celular en Termux Android primero, computador también) leyendo
// datos reales del sistema sin root y sin permisos invasivos, a
// 0 tokens y sin llamar al modelo. Nació de una prueba real: Lucas
// le dijo «repara mi celular» a Chase en su Oppo y Chase respondió
// genérico desde el modelo, gastando tokens, sin mirar el equipo.
// Eso es exactamente lo contrario de la promesa de Chase.
package devdiag

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Snapshot es lo que se pudo leer del equipo. Un campo en cero o
// vacío significa «no lo pude leer» y el informe lo dice así, en
// vez de inventar el dato.
type Snapshot struct {
	OS             string // android | linux | windows | darwin
	Manufacturer   string
	Model          string
	OSVersion      string // versión de Android o del sistema
	RAMTotalGB     float64
	RAMAvailGB     float64
	StorageTotalGB float64
	StorageFreeGB  float64
	StoragePath    string
	BatteryPct     int     // -1 = no leído
	BatteryTempC   float64 // 0 = no leído
	BatteryState   string
	Load1          float64 // -1 = no leído
	NumCPU         int
	BigFolders     []Folder
}

// Folder es una carpeta grande del usuario, para señalar dónde
// está el peso sin borrar nada.
type Folder struct {
	Path string
	GB   float64
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

func norm(s string) string {
	s = accents.Replace(strings.ToLower(strings.TrimSpace(s)))
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune("¿?¡!.,;:()\"'«»", r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func has(q string, phrases ...string) bool {
	for _, p := range phrases {
		if strings.Contains(" "+q+" ", " "+p+" ") {
			return true
		}
	}
	return false
}

// Intent dice si el mensaje pide diagnosticar o mejorar el equipo
// donde Chase corre, en lenguaje natural. Es estrecho a propósito:
// «¿cuánto cuesta el Reno7?» o «busca un celular nuevo» no entran.
func Intent(msg string) bool {
	q := norm(msg)
	if q == "" {
		return false
	}
	// La guía paso a paso de limpieza ya tiene su ruta propia;
	// el diagnóstico real entra cuando piden diagnosticar,
	// reparar o mejorar, no cuando piden la guía escrita.
	if has(q, "limpieza segura", "paso a paso") && !has(q, "diagnostica", "diagnostico", "repara", "arregla") {
		return false
	}
	equipo := has(q, "celular", "telefono", "movil", "smartphone", "equipo", "computador", "computadora", "pc", "portatil", "laptop", "reno 7", "reno7", "oppo")
	accion := has(q,
		"repara", "reparar", "arregla", "arreglar", "diagnostica", "diagnosticar", "diagnostico",
		"revisa", "revisar", "mejora", "mejorar", "mejor", "optimiza", "optimizar", "acelera", "acelerar",
		"hazte cargo", "encargate", "cuida", "cuidar", "atiende", "manten", "mantener",
		"lento", "lenta", "lentitud", "se traba", "se congela", "se pega", "va mal", "anda mal",
		"hazlo mejor", "hacerlo mejor", "sin comprar", "no quiero comprar", "no comprar",
		"todavia sirve", "aun sirve", "vale la pena cambiar", "necesito cambiar", "debo cambiar")
	if equipo && accion {
		return true
	}
	// Frases completas que ya traen el equipo implícito.
	if has(q,
		"repara mi celular", "arregla mi celular", "diagnostica mi celular",
		"mi celular esta lento", "mi telefono esta lento", "haz mi celular mejor",
		"diagnostico del celular", "diagnostico de mi equipo", "revisa mi equipo",
		"no quiero comprar celular nuevo", "sin comprar celular nuevo") {
		return true
	}
	// El modelo pelado, como respuesta corta en contexto de
	// reparación («oppo reno 7» a secas), también activa el
	// diagnóstico del equipo real en vez de ir al modelo.
	if q == "oppo reno 7" || q == "reno 7" || q == "reno7" || q == "oppo reno7" {
		return true
	}
	return false
}

// Collect lee el equipo real. Nunca borra ni modifica nada.
func Collect() Snapshot { return CollectContext(context.Background()) }

// CollectContext es Collect con cancelación: si el dueño cierra
// la aplicación o cancela la consulta, el pesaje de carpetas se
// detiene en vez de seguir leyendo disco hasta agotar su plazo
// (auditoría de goroutines 2026-12-19).
func CollectContext(ctx context.Context) Snapshot {
	s := Snapshot{OS: runtime.GOOS, BatteryPct: -1, Load1: -1, NumCPU: runtime.NumCPU()}
	if isAndroid() {
		s.OS = "android"
		s.Manufacturer = getprop("ro.product.manufacturer")
		s.Model = getprop("ro.product.model")
		if v := getprop("ro.build.version.release"); v != "" {
			s.OSVersion = "Android " + v
		}
	}
	s.RAMTotalGB, s.RAMAvailGB = readMeminfo()
	if s.RAMTotalGB == 0 {
		s.RAMTotalGB = platformRAMGB()
	}
	home, _ := os.UserHomeDir()
	storagePath := home
	if s.OS == "android" {
		if _, err := os.Stat("/storage/emulated/0"); err == nil {
			storagePath = "/storage/emulated/0"
		}
	}
	if storagePath != "" {
		s.StorageTotalGB, s.StorageFreeGB = storageGB(storagePath)
		s.StoragePath = storagePath
	}
	s.BatteryPct, s.BatteryTempC, s.BatteryState = readBattery()
	s.Load1 = readLoad1()
	s.BigFolders = bigFolders(ctx, home, storagePath)
	return s
}

func isAndroid() bool {
	if runtime.GOOS == "android" {
		return true
	}
	// Termux corre el binario linux/arm64 o android/arm64 según la
	// compilación; las variables de Termux delatan el celular.
	return os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux")
}

func getprop(key string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "getprop", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func readMeminfo() (totalGB, availGB float64) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		kb, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalGB = kb / 1024 / 1024
		case "MemAvailable:":
			availGB = kb / 1024 / 1024
		}
	}
	return totalGB, availGB
}

func readLoad1() float64 {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return -1
	}
	fields := strings.Fields(string(b))
	if len(fields) == 0 {
		return -1
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return -1
	}
	return v
}

func readBattery() (pct int, tempC float64, state string) {
	pct = -1
	// Termux:API, si la persona la tiene instalada, da el dato
	// limpio sin root. Si no está, se intenta /sys y si tampoco,
	// el informe dice que no se pudo leer.
	if path, err := exec.LookPath("termux-battery-status"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(ctx, path).Output(); err == nil {
			var v struct {
				Percentage  int     `json:"percentage"`
				Temperature float64 `json:"temperature"`
				Status      string  `json:"status"`
			}
			if json.Unmarshal(out, &v) == nil && v.Percentage > 0 {
				return v.Percentage, v.Temperature, v.Status
			}
		}
	}
	base := "/sys/class/power_supply/battery"
	if b, err := os.ReadFile(filepath.Join(base, "capacity")); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
			pct = n
		}
	}
	if b, err := os.ReadFile(filepath.Join(base, "temp")); err == nil {
		if n, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64); err == nil && n > 0 {
			tempC = n / 10 // décimas de grado, como lo expone el kernel
		}
	}
	if b, err := os.ReadFile(filepath.Join(base, "status")); err == nil {
		state = strings.TrimSpace(string(b))
	}
	return pct, tempC, state
}

// bigFolders suma las carpetas de primer nivel del usuario con
// límites duros de tiempo y de entradas, para señalar el peso sin
// tardar ni tocar nada. Solo lectura.
func bigFolders(ctx context.Context, roots ...string) []Folder {
	deadline := time.Now().Add(2500 * time.Millisecond)
	seen := map[string]bool{}
	var dirs []string
	for _, root := range roots {
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	// Cuadrilla: cada carpeta se pesa en su goroutine, máximo 4 a
	// la vez, mismo plazo global y mismo tope de entradas. Antes
	// una carpeta lenta se comía el plazo de todas las demás.
	sizes := make([]int64, len(dirs))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, d := range dirs {
		wg.Add(1)
		go func(i int, d string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			sizes[i] = dirSize(ctx, d, deadline, 8000)
		}(i, d)
	}
	wg.Wait()
	var out []Folder
	for i, size := range sizes {
		if size > 100*1024*1024 {
			out = append(out, Folder{Path: dirs[i], GB: float64(size) / 1024 / 1024 / 1024})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GB > out[j].GB })
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

func dirSize(ctx context.Context, root string, deadline time.Time, maxEntries int) int64 {
	var total int64
	count := 0
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		count++
		if count > maxEntries || time.Now().After(deadline) || ctx.Err() != nil {
			return filepath.SkipAll
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

func gb(v float64) string {
	if v >= 10 {
		return fmt.Sprintf("%.0f GB", v)
	}
	return fmt.Sprintf("%.1f GB", v)
}

// Report arma el veredicto en español sencillo desde el snapshot.
// Es determinista y se prueba con datos simulados.
func Report(s Snapshot) string {
	var b strings.Builder
	esCelular := s.OS == "android"
	equipo := "tu equipo"
	if esCelular {
		equipo = "tu celular"
	}
	b.WriteString("📱 Diagnóstico de " + equipo + ", hecho aquí mismo a 0 tokens, sin preguntarle a ningún modelo. Esto es lo que leí de verdad:\n")

	nombre := strings.TrimSpace(s.Manufacturer + " " + s.Model)
	if nombre != "" {
		b.WriteString("• Equipo: " + nombre)
		if s.OSVersion != "" {
			b.WriteString(" · " + s.OSVersion)
		}
		b.WriteString("\n")
	} else if s.OSVersion != "" {
		b.WriteString("• Sistema: " + s.OSVersion + "\n")
	} else {
		b.WriteString("• Equipo: no pude leer el modelo desde aquí (sin root Android no siempre lo expone).\n")
	}
	if s.RAMTotalGB > 0 {
		line := "• Memoria RAM: " + gb(s.RAMTotalGB) + " en total"
		if s.RAMAvailGB > 0 {
			line += ", " + gb(s.RAMAvailGB) + " disponible ahora"
		}
		b.WriteString(line + ".\n")
	} else {
		b.WriteString("• Memoria RAM: no la pude leer desde aquí.\n")
	}
	freePct := -1.0
	if s.StorageTotalGB > 0 {
		freePct = 100 * s.StorageFreeGB / s.StorageTotalGB
		b.WriteString(fmt.Sprintf("• Almacenamiento: %s libres de %s (%.0f%% libre).\n", gb(s.StorageFreeGB), gb(s.StorageTotalGB), freePct))
	} else {
		b.WriteString("• Almacenamiento: no lo pude leer desde aquí.\n")
	}
	if s.BatteryPct >= 0 {
		line := fmt.Sprintf("• Batería: %d%%", s.BatteryPct)
		if s.BatteryState != "" {
			line += " (" + s.BatteryState + ")"
		}
		if s.BatteryTempC > 0 {
			line += fmt.Sprintf(", %.0f °C", s.BatteryTempC)
		}
		b.WriteString(line + ".\n")
	} else if esCelular {
		b.WriteString("• Batería: no la pude leer desde Termux sin la app Termux:API; mírala en Ajustes → Batería.\n")
	}
	if s.Load1 >= 0 && s.NumCPU > 0 {
		b.WriteString(fmt.Sprintf("• Carga del procesador ahora: %.1f con %d núcleos.\n", s.Load1, s.NumCPU))
	}
	if len(s.BigFolders) > 0 {
		b.WriteString("• Carpetas que más pesan de las que puedo ver:\n")
		for _, f := range s.BigFolders {
			b.WriteString(fmt.Sprintf("  - %s: %s\n", f.Path, gb(f.GB)))
		}
	}

	// Veredicto y freno principal, solo desde los datos leídos.
	var frenos []string
	if freePct >= 0 && freePct < 5 {
		frenos = append(frenos, "el almacenamiento casi lleno, que es la causa número uno de lentitud y de aplicaciones que se cierran")
	} else if freePct >= 0 && freePct < 10 {
		frenos = append(frenos, "el almacenamiento justo, porque Android se vuelve lento cuando le queda menos del 10% libre")
	}
	if s.RAMTotalGB > 0 && s.RAMTotalGB < 2.5 {
		frenos = append(frenos, "la memoria RAM pequeña, que limita cuántas aplicaciones pueden vivir abiertas a la vez")
	}
	if s.RAMTotalGB > 0 && s.RAMAvailGB > 0 && s.RAMAvailGB/s.RAMTotalGB < 0.10 {
		frenos = append(frenos, "la memoria disponible muy baja en este momento, señal de aplicaciones pesadas abiertas o de una que se quedó pegada")
	}
	if s.BatteryTempC >= 45 {
		frenos = append(frenos, "la temperatura alta de la batería, porque con calor Android baja la velocidad para protegerse")
	}
	if s.Load1 >= 0 && s.NumCPU > 0 && s.Load1 > float64(s.NumCPU)*1.5 {
		frenos = append(frenos, "el procesador muy cargado en este momento")
	}

	b.WriteString("\n**Veredicto**\n")
	switch {
	case s.RAMTotalGB >= 3 && (freePct < 0 || freePct >= 5):
		b.WriteString("Tu " + strings.TrimPrefix(equipo, "tu ") + " todavía sirve y no necesitas comprar uno nuevo por ahora. Con esa memoria, lo normal es que la lentitud venga de almacenamiento, aplicaciones pesadas o ajustes, y eso se arregla sin gastar en equipo nuevo.\n")
	case s.RAMTotalGB > 0 && s.RAMTotalGB < 2.5:
		b.WriteString("Tu equipo es modesto de memoria y tiene un techo real, pero antes de pensar en cambiarlo conviene hacer la limpieza y los ajustes de abajo: muchas veces revive lo suficiente para seguir trabajando. Si después de eso sigue sin dar la talla para tu uso diario, ahí sí el cambio se justifica, no antes.\n")
	default:
		b.WriteString("Con lo que pude leer no veo una razón para comprar equipo nuevo de inmediato. Primero hagamos la limpieza y los ajustes de abajo y volvemos a medir; si el problema sigue, el siguiente diagnóstico ya nos dice dónde mirar.\n")
	}
	if len(frenos) > 0 {
		b.WriteString("Lo que más lo está frenando, según los datos: " + strings.Join(frenos, "; ") + ".\n")
	} else {
		b.WriteString("En los datos que pude leer no aparece un freno grave: ni almacenamiento ahogado, ni memoria al límite, ni calor peligroso.\n")
	}

	b.WriteString("\n**Plan de mejora, de lo más fácil y seguro a lo más fuerte**\n")
	b.WriteString("Lo que puedo hacer yo, solo con tu confirmación y sin borrar nada a escondidas:\n")
	b.WriteString("1. Revisar contigo las carpetas grandes que señalé arriba y decirte qué se puede borrar o mover, archivo por archivo, antes de tocar nada.\n")
	b.WriteString("2. Volver a correr este diagnóstico después de cada paso para medir si el espacio libre y la memoria mejoraron de verdad.\n")
	if esCelular {
		b.WriteString("\nLo que tocas tú en los ajustes, guiado paso a paso:\n")
		b.WriteString("3. Reinicia el celular una vez: suena simple y libera aplicaciones pegadas.\n")
		b.WriteString("4. Ajustes → Almacenamiento: deja libre al menos el 10% del total. Vacía las papeleras de Fotos y Archivos, revisa Descargas y los videos grandes de WhatsApp en Ajustes de WhatsApp → Almacenamiento y datos → Administrar almacenamiento. Respalda tus fotos antes de borrar copias locales.\n")
		b.WriteString("5. Desinstala aplicaciones que no usas hace meses y en las grandes que sí usas usa «Borrar caché». Nunca «Borrar datos» sin saber, porque cierra sesiones y pierde ajustes. Nada de aplicaciones «limpiadoras» ni «aceleradores de RAM».\n")
		b.WriteString("6. Ajustes → Batería: si una aplicación que casi no usas encabeza el gasto, actualízala, restríngele el segundo plano o desinstálala. Brillo automático y apagado de pantalla corto ayudan mucho.\n")
		b.WriteString("7. Actualiza el sistema y las aplicaciones, y revisa si la lentitud empezó justo después de instalar algo: esa aplicación es la primera candidata a salir.\n")
		b.WriteString("\nLo que sí exige técnico, porque ningún programa lo arregla:\n")
		b.WriteString("8. Batería hinchada, olor raro, apagados solos con carga, pantalla o puerto de carga dañados, o calor fuerte sin usarlo: deja de cargarlo si hay hinchazón y ve a servicio técnico de confianza.\n")
		b.WriteString("\nLímites honestos: sin root no puedo ver la salud real de la batería ni sus ciclos, no puedo desinstalar aplicaciones del sistema ni ver el gasto interno de cada aplicación; eso se mira en Ajustes. Tampoco prometo milagros: si el hardware está dañado, el diagnóstico lo señala pero no lo repara.\n")
	} else {
		b.WriteString("\nLo que tocas tú, guiado paso a paso:\n")
		b.WriteString("3. Reinicia el equipo una vez y cierra los programas que no estés usando.\n")
		b.WriteString("4. Deja libre al menos el 10% del disco: vacía la papelera, revisa Descargas y desinstala programas que no usas hace meses, respaldando antes tus archivos importantes.\n")
		b.WriteString("5. Actualiza el sistema y los programas, y revisa si la lentitud empezó tras instalar algo: ese programa es el primer candidato a salir.\n")
		b.WriteString("\nLo que sí exige técnico: disco con ruidos o errores, batería hinchada en portátil, apagados solos o calor fuerte sin carga de trabajo.\n")
	}
	if esCelular {
		b.WriteString("\n**Potenciación, no solo diagnóstico** (Frente D): dime «potencia mi celular» y lo pesado —transcribir, OCR, video, PDF largo, Excel de precios, modelo grande— se descarga a tu servidor propio para que el teléfono solo capture y muestre; sin señal o sin servidor va a la cola offline en vez de ahogar el equipo. «Desahoga mi celular» te muestra con vista previa lo que más pesa y solo mueve a mi papelera lo que confirmes con frase exacta, nunca borrado definitivo. «Guía coloros» te lleva paso a paso por animaciones 0,5×, 90 Hz fijos, RAM virtual y batería sin restricción, con verificación al final. Y yo mismo me duermo solo: tras 15 minutos sin turnos suelto cachés y devuelvo la memoria al sistema. Honesto: sin permiso especial Android no me deja dormir aplicaciones de otros ni limpiar su caché por dentro; eso no te lo prometo. En Android no hay systemd ni sudo: todo corre en Termux o en la APK, en rutas escribibles del teléfono.\n")
	}
	b.WriteString("\nCuando quieras, dime «diagnostica mi celular» otra vez después de un paso y comparamos los números.")
	return b.String()
}

// Diagnose es el atajo completo: leer el equipo y reportar.
func Diagnose() string { return Report(Collect()) }

// DiagnoseContext es Diagnose con cancelación propagada.
func DiagnoseContext(ctx context.Context) string { return Report(CollectContext(ctx)) }

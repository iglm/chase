// Chase: token-light personal agent over a cerebro memory.
//
// Channels: terminal chat (`chase`), desktop chat (`chase desktop`),
// one-shot CLI, and optional Telegram. Telegram is never required.
// Flow per message: deterministic router (0 tokens) -> memory search
// (0 tokens) -> packed prompt under a hard budget -> cheap model ->
// ledger. The model never sees history, skill bodies or tool dumps.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/archivos"
	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/campohibrido"
	"github.com/iglm/chase/internal/compact"
	"github.com/iglm/chase/internal/compresion"
	"github.com/iglm/chase/internal/config"
	"github.com/iglm/chase/internal/connectors"
	"github.com/iglm/chase/internal/cosechagithub"
	"github.com/iglm/chase/internal/desktop"
	"github.com/iglm/chase/internal/devdiag"
	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/emparejamiento"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/graph"
	langpkg "github.com/iglm/chase/internal/lang"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/mejoras"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/modulos"
	"github.com/iglm/chase/internal/patchedit"
	"github.com/iglm/chase/internal/platformexpert"
	"github.com/iglm/chase/internal/potencia"
	"github.com/iglm/chase/internal/ramguard"
	"github.com/iglm/chase/internal/reinicio"
	"github.com/iglm/chase/internal/repomap"
	"github.com/iglm/chase/internal/rustyard"
	"github.com/iglm/chase/internal/seguridad"
	"github.com/iglm/chase/internal/setup"
	"github.com/iglm/chase/internal/swapadv"
	"github.com/iglm/chase/internal/telegram"
	"github.com/iglm/chase/internal/termuxexpert"
	"github.com/iglm/chase/internal/toon"
	"github.com/iglm/chase/internal/ui"
	"github.com/iglm/chase/internal/verificador"
	"github.com/iglm/chase/internal/webui"
	"github.com/iglm/chase/internal/whatsapp"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// normalizeArgs drops a duplicated executable path that some
// Android/Termux launches insert as argv[1] (the dynamic linker
// hands Go [linker, /data/data/com.termux/.../chase, setup...]),
// which made `chase setup` arrive as a chat message starting with
// the binary path: "Ese comando no lo conozco todavía:
// /data/data/com.termux/...". Only a self-path followed by nothing,
// a known subcommand or a flag is dropped, never a user message.
func normalizeArgs(args []string, exe string) []string {
	if len(args) < 2 {
		return args
	}
	first := args[1]
	base := first
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	isSelf := first == exe ||
		((base == "chase" || base == "chase.exe") && strings.ContainsAny(first, `/\`))
	if !isSelf {
		return args
	}
	if len(args) == 2 {
		return args[:1]
	}
	switch args[2] {
	case "cosecha", "mejoras", "seguridad", "security", "emparejar", "pair", "archivos", "files", "approvals", "aprobaciones", "efectos", "potencia", "verificar", "aprendizaje", "toon", "rustyard", "gain", "comprimir", "diff-audit", "usage-summary", "webui", "panel", "setup", "chat", "desktop", "escritorio", "connectors", "conectores", "mcp", "cli", "graph", "grafo", "where", "instancia", "universal", "swap", "modelo-local", "local-model", "modelo", "agent", "agente", "api", "daemon", "demonio", "plataforma", "plataformas", "termux", "android", "exportar-config-apk", "config", "repomap", "patch", "filosofia", "modulos", "compact":
		return append(args[:1], args[2:]...)
	}
	if strings.HasPrefix(args[2], "-") {
		return append(args[:1], args[2:]...)
	}
	return args
}

// reorderModeAfterFlags: la APK lanza el binario embebido como
// [libchase.so -cerebro <dir> -ledger <file> desktop]; sin esto el
// modo quedaba tras las banderas, "desktop" caía como mensaje de
// chat y la APK mostraba el degradado "no tengo modelo configurado"
// sin abrir nunca la interfaz (prueba real de Lucas, 2026-12-21).
// Solo se mueve un subcomando conocido tras banderas conocidas.
func reorderModeAfterFlags(args []string) []string {
	i := 1
	for i < len(args) {
		switch args[i] {
		case "-cerebro", "--cerebro", "-ledger", "--ledger":
			i += 2
		case "-strong", "--strong", "-dry", "--dry":
			i++
		default:
			goto done
		}
	}
done:
	if i <= 1 || i >= len(args) {
		return args
	}
	switch args[i] {
	case "cosecha", "mejoras", "seguridad", "security", "emparejar", "pair", "archivos", "files", "approvals", "aprobaciones", "efectos", "potencia", "verificar", "aprendizaje", "toon", "rustyard", "gain", "comprimir", "diff-audit", "usage-summary", "webui", "panel", "setup", "chat", "desktop", "escritorio", "connectors", "conectores", "mcp", "cli", "graph", "grafo", "where", "instancia", "universal", "swap", "modelo-local", "local-model", "modelo", "agent", "agente", "api", "daemon", "demonio", "plataforma", "plataformas", "termux", "android", "exportar-config-apk", "config", "repomap", "patch", "filosofia", "modulos", "compact":
	default:
		return args
	}
	out := []string{args[0], args[i]}
	out = append(out, args[1:i]...)
	out = append(out, args[i+1:]...)
	return out
}

// exportarConfigAPK imprime en JSON solo las claves de modelo que la
// APK necesita importar desde Termux (sandboxes distintos: la APK no
// puede leer el chase.env de Termux). Lo invoca únicamente el puente
// interno de la APK con comando fijo, tras el permiso del dueño;
// en Termux el dueño ya puede leer su propio chase.env.
// clavesExportablesAPK: toda clave de proveedor del catálogo vivo
// (25 proveedores, no solo OpenRouter/7API: Lucas configuró Gemini
// y la APK lo descartaba) más proveedor, modelos y fallback.
func clavesExportablesAPK() []string {
	keys := []string{"CHASE_PROVIDER", "CHASE_API_BASE", "CHASE_MODEL_CHEAP",
		"CHASE_MODEL_STRONG", "CHASE_FALLBACK_MODELS", "CHASE_FALLBACKS",
		"CHASE_GEMINI_MODEL", "SEVENAPI_API_KEY"}
	seen := map[string]bool{}
	for _, k := range keys {
		seen[k] = true
	}
	for _, p := range model.ProviderPresets {
		if p.KeyEnv != "" && !seen[p.KeyEnv] {
			seen[p.KeyEnv] = true
			keys = append(keys, p.KeyEnv)
		}
	}
	return keys
}

func exportarConfigAPKMap() map[string]string {
	out := map[string]string{}
	for _, k := range clavesExportablesAPK() {
		if v := os.Getenv(k); v != "" {
			out[k] = v
		}
	}
	return out
}

func exportarConfigAPK() {
	_ = json.NewEncoder(os.Stdout).Encode(exportarConfigAPKMap())
}

// asegurarPuenteTermux activa allow-external-apps=true en
// ~/.termux/termux.properties (idempotente, reversible quitando la
// línea): sin ese interruptor Termux ignora el intent RUN_COMMAND
// y la APK no puede agarrar Termux ni importar la configuración.
// Devuelve true si tuvo que repararlo.
func asegurarPuenteTermux(home string) bool {
	if home == "" {
		return false
	}
	dir := filepath.Join(home, ".termux")
	path := filepath.Join(dir, "termux.properties")
	b, _ := os.ReadFile(path)
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "allow-external-apps=true" {
			return false
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	content := string(b)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += "allow-external-apps=true\n"
	return os.WriteFile(path, []byte(content), 0o644) == nil
}

// mergeChaseEnv merges lines into chase.env (0600, backup kept),
// preserving everything else the owner configured.
func mergeChaseEnv(lines []string) error {
	envPath := envfile.DefaultSetupPath()
	existing, _ := os.ReadFile(envPath)
	replace := map[string]bool{}
	for _, l := range lines {
		replace[strings.SplitN(l, "=", 2)[0]] = true
	}
	keep := []string{}
	for _, line := range strings.Split(string(existing), "\n") {
		k := strings.SplitN(line, "=", 2)[0]
		if replace[k] || k == "CHASE_LOCAL_MODEL_FILE" {
			continue
		}
		if strings.TrimSpace(line) != "" {
			keep = append(keep, line)
		}
	}
	keep = append(keep, lines...)
	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil && filepath.Dir(envPath) != "." {
		return err
	}
	if len(existing) > 0 {
		_ = os.WriteFile(envPath+".bak", existing, 0o600)
	}
	return os.WriteFile(envPath, []byte(strings.Join(keep, "\n")+"\n"), 0o600)
}

func writeChaseEnv(lines []string, en bool) error {
	if err := mergeChaseEnv(lines); err != nil {
		return err
	}
	if en {
		fmt.Printf("Done. Chase configured in %s. Just run: chase\n", envfile.DefaultSetupPath())
	} else {
		fmt.Printf("Listo. Chase configurado en %s. Simplemente ejecuta: chase\n", envfile.DefaultSetupPath())
	}
	return nil
}

// runLocalModel is the intuitive no-API path: detect the machine,
// recommend the tested local model for its RAM, download it once
// and point chase.env at it. Option 2 hands over to `chase setup`
// for people who do have an API key. Plain language, one question.
func runLocalModel(args []string) error {
	lang := os.Getenv("CHASE_LANG")
	en := strings.HasPrefix(strings.ToLower(lang), "en")
	h := localmodel.Detect()
	onlyRecommend, yes, enginesOnly := false, false, false
	for _, a := range args {
		switch a {
		case "--solo-recomendar", "--recommend-only":
			onlyRecommend = true
		case "--si", "--yes", "-y":
			yes = true
		case "--motores", "--engines", "--proveedores", "--providers":
			enginesOnly = true
		}
	}
	// No llama-only bias (Lucas 2026-12-16): if a local engine
	// already runs here (Ollama, LM Studio, Jan, ...), using it
	// beats downloading anything. Hugging Face is the model
	// library behind the download route, not an engine.
	running := localmodel.Probe(context.Background(), nil)
	if enginesOnly {
		fmt.Print(localmodel.DescribeEngines(lang, running))
		return nil
	}
	fmt.Println(localmodel.Describe(h, lang))
	// Lucas 2026-12-16: no depender de Ollama ni de ningun motor
	// que el usuario instale. La ruta por defecto es propia: Chase
	// descarga el modelo Y su motor, y lo arranca solo. Los demas
	// motores quedan como opcion informativa en --motores.
	if onlyRecommend {
		return nil
	}
	m, ok := localmodel.Recommend(h)
	if !ok {
		if en {
			fmt.Println("Run: chase setup  (paste an API key) — or keep deterministic mode.")
		} else {
			fmt.Println("Ejecuta: chase setup  (pega una clave API) — o sigue en modo determinista.")
		}
		return nil
	}
	if !yes {
		if en {
			fmt.Printf("\n1) Download %s now (recommended, works offline)\n2) I have an API key instead\n3) Not now\nChoose [1]: ", m.Name)
		} else {
			fmt.Printf("\n1) Descargar %s ahora (recomendado, trabaja sin internet)\n2) Mejor pego mi clave API\n3) Ahora no\nElige [1]: ", m.Name)
		}
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		switch strings.TrimSpace(line) {
		case "", "1":
		case "2":
			_, err := setup.Run(setup.Config{ReadSecret: readSecret})
			return err
		default:
			return nil
		}
	}
	dir := os.Getenv("CHASE_LOCAL_MODEL_DIR")
	if dir == "" {
		if pd := envfile.PortableConfigPath(); pd != "" {
			dir = filepath.Join(filepath.Dir(filepath.Dir(pd)), "modelos")
		} else if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, ".chase", "modelos")
		} else {
			dir = "modelos"
		}
	}
	last := int64(-1)
	dst, err := localmodel.Download(m, dir, func(done, total int64) {
		pct := done * 100 / total
		if pct/10 != last/10 {
			last = pct
			fmt.Printf("\r  %d%%", pct)
		}
	})
	if err != nil {
		return err
	}
	fmt.Println()
	if en {
		fmt.Println("Downloading Chase's own engine (once, verified)...")
	} else {
		fmt.Println("Descargando el motor propio de Chase (una sola vez, verificado)...")
	}
	bin, err := localmodel.EnsureEngine(dir, nil)
	if err != nil {
		return err
	}
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		return err
	}
	eng.Stop()
	envPath := envfile.DefaultSetupPath()
	if err := mergeChaseEnv(m.EnvLines(dst)); err != nil {
		return err
	}
	if en {
		fmt.Printf("Done and tested. Chase downloaded the model and its own engine; nothing else to install. Just run: chase\n")
	} else {
		fmt.Printf("Listo y probado. Chase descargó el modelo y su propio motor; no hay que instalar nada más. Simplemente ejecuta: chase\n")
	}
	_ = envPath
	return nil
}

func main() {
	exe, _ := os.Executable()
	os.Args = reorderModeAfterFlags(normalizeArgs(os.Args, exe))
	// Load chase.env automatically: a Windows/desktop user must
	// never source env files by hand.
	envfile.LoadDefault()
	// Registro durable de efectos (Frente B): junto al cerebro
	// salvo que el dueño fije CHASE_EFECTOS_DIR. Las rutas de
	// salida cableadas (conectores MCP/CLI) lo abren por ahí.
	if os.Getenv("CHASE_EFECTOS_DIR") == "" {
		_ = os.Setenv("CHASE_EFECTOS_DIR", efectos.DirPorDefecto(envfile.DefaultCerebro()))
	}
	if termuxexpert.InTermux() {
		home, _ := os.UserHomeDir()
		if asegurarPuenteTermux(home) {
			fmt.Fprintln(os.Stderr, "Puente APK activado: allow-external-apps=true en ~/.termux/termux.properties (reinicia Termux una vez para que la APK te agarre).")
		}
	}
	// En Termux Chase se pone sus propios límites por RAM leída
	// (contrato termuxexpert), salvo que el dueño ya fijó los suyos.
	if termuxexpert.InTermux() && os.Getenv("GOMEMLIMIT") == "" {
		lim := termuxexpert.LimitsFor(termuxexpert.Detect().RAMGB)
		debug.SetMemoryLimit(int64(lim.GoMemLimitMiB) << 20)
		if os.Getenv("GOGC") == "" {
			debug.SetGCPercent(lim.GoGC)
		}
	} else {
		// Límite blando también en servidor/desktop (0.38):
		// suelo generoso 512 MiB, 1/8 de la RAM, techo 1 GiB.
		// GOMEMLIMIT del dueño manda; CHASE_RAM_OFF=1 lo apaga;
		// CHASE_RAM_LIMIT_MIB fija el valor del dueño.
		ramguard.ApplySoftLimit(nil)
	}
	// Subcommands, Hermes-style: `chase` = terminal chat,
	// `chase desktop`, `chase setup`, `chase chat`.
	// chase version|update|help = /version|/update|/help (maraton M-205)
	if len(os.Args) > 1 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		fmt.Println("Chase — comandos: chase (chat) · chase setup · chase desktop · chase plataforma [windows|macos|linux|android|termux|chaseos] · chase termux · chase api · chase daemon · chase agent · chase version · chase update · chase help · chase status · chase restart · chase comandos · chase seguridad plan|auditoria · chase emparejar estado|conectar <url-de-tu-GemBridge>|pausar|reanudar|revocar · chase webui [127.0.0.1:8080] · chase cosecha ayuda · chase modelo ayuda · chase doctor --json")
		fmt.Println("Experto en plataformas: chase plataforma y chase termux son diagnóstico solo lectura a 0 tokens.")
		return
	}
	if len(os.Args) > 1 {
		switch strings.ToLower(os.Args[1]) {
		case "version", "versión":
			os.Args[1] = "/version"
		case "update", "uodate", "updte", "actualiza", "actualizar":
			os.Args[1] = "/update"
		case "help", "ayuda":
			os.Args[1] = "/help"
		case "status", "estado":
			os.Args[1] = "/status"
		case "restart", "reiniciar":
			os.Args[1] = "/restart"
		case "comandos", "commands":
			os.Args[1] = "/commands"
		case "doctor":
			if len(os.Args) > 2 && os.Args[2] == "--json" {
				out, err := cosechagithub.Run([]string{"doctor-json"})
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Println(out)
				if !cosechagithub.Doctor().OK {
					os.Exit(1)
				}
				return
			}
			os.Args[1] = "/doctor"
		case "config":
			cfg := config.FromOS()
			if data, err := json.MarshalIndent(cfg, "", "  "); err == nil {
				fmt.Println(string(data))
			}
			return
		case "repomap":
			dir := "."
			if len(os.Args) > 2 {
				dir = os.Args[2]
			}
			sums, err := repomap.Build(dir, repomap.Options{MaxTokens: 1600})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Print(repomap.Render(sums, 1600))
			return
		case "patch":
			if len(os.Args) >= 4 && os.Args[2] == "rollback" {
				if err := patchedit.RollbackFromFile(os.Args[3]); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Println("Rollback completado desde:", os.Args[3])
				return
			}
			if len(os.Args) < 4 || (os.Args[2] != "preview" && os.Args[2] != "apply") {
				fmt.Fprintln(os.Stderr, "uso: chase patch <preview|apply> <edits.json> [root] | chase patch rollback <snapshot.json>")
				os.Exit(2)
			}
			root := "."
			if len(os.Args) > 4 {
				root = os.Args[4]
			}
			raw, err := os.ReadFile(os.Args[3])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			var edits []patchedit.Edit
			if err := json.Unmarshal(raw, &edits); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			plan, err := patchedit.Prepare(root, edits)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Print(plan.Preview)
			if os.Args[2] == "apply" {
				snap, err := plan.Apply()
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				if b, err := json.Marshal(snap); err == nil {
					_ = os.WriteFile(os.Args[3]+".rollback.json", b, 0o600)
					fmt.Println("Respaldo rollback:", os.Args[3]+".rollback.json")
				}
			}
			return
		case "filosofia":
			if len(os.Args) > 2 && strings.EqualFold(os.Args[2], "json") {
				if b, err := json.MarshalIndent(agent.CatalogoFilosofia100(), "", "  "); err == nil {
					fmt.Println(string(b))
				}
				return
			}
			fmt.Print(agent.ResumenFilosofia())
			return
		case "modulos":
			out, err := modulos.Run(os.Args[2:])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(out)
			return
		case "compact":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "uso: chase compact <messages.json>")
				os.Exit(2)
			}
			raw, err := os.ReadFile(os.Args[2])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			var msgs []compact.Message
			if err := json.Unmarshal(raw, &msgs); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			res := compact.Compact(msgs, compact.Options{MaxTokens: 4000, KeepLast: 6})
			if data, err := json.MarshalIndent(res, "", "  "); err == nil {
				fmt.Println(string(data))
			}
			return
		}
	}
	mode := ""
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "cosecha", "mejoras", "seguridad", "security", "emparejar", "pair", "archivos", "files", "approvals", "aprobaciones", "efectos", "potencia", "verificar", "aprendizaje", "toon", "rustyard", "gain", "comprimir", "diff-audit", "usage-summary", "webui", "panel", "setup", "chat", "desktop", "escritorio", "connectors", "conectores", "mcp", "cli", "graph", "grafo", "where", "instancia", "universal", "swap", "modelo-local", "local-model", "modelo", "agent", "agente", "api", "daemon", "demonio", "plataforma", "plataformas", "termux", "android", "exportar-config-apk", "config", "repomap", "patch", "filosofia", "modulos", "compact":
			mode = os.Args[1]
			os.Args = append(os.Args[:1], os.Args[2:]...)
		}
	}
	if mode == "archivos" || mode == "files" {
		out, err := archivos.Run(context.Background(), os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
		return
	}
	if mode == "mejoras" {
		out, err := mejoras.Run(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
		return
	}
	if mode == "cosecha" {
		out, err := cosechagithub.Run(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
		return
	}
	if mode == "seguridad" || mode == "security" {
		// chase seguridad plan <plan.json> <accion> [ruta] |
		// chase seguridad auditoria <auditoria.json>
		// (cosecha defensiva Decepticon M-382: plan aprobado con
		// alcance, lista blanca de rutas, auditoría por hashes;
		// solo lectura, sin capacidades ofensivas).
		out, err := seguridad.Run(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
		return
	}
	if mode == "emparejar" || mode == "pair" {
		// chase emparejar estado|conectar <url>|pausar|reanudar|revocar
		// (SecondPhone M-371: aprobación en tu GemBridge, sin copiar
		// tokens, solo lectura /mcp/ro, pausa y revocación locales).
		if err := emparejamiento.Run(context.Background(), os.Args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if mode == "exportar-config-apk" {
		exportarConfigAPK()
		return
	}
	if mode == "plataforma" || mode == "plataformas" || mode == "termux" || mode == "android" {
		// chase plataforma [windows|macos|linux|android|termux|chaseos]
		// chase termux = diagnóstico experto Android/Termux, 0 tokens.
		if mode == "termux" || mode == "android" {
			fmt.Print(termuxexpert.Doctor(termuxexpert.Detect()))
			return
		}
		plat, ramGB, arch := platformexpert.DetectCurrent()
		if len(os.Args) > 1 {
			plat = platformexpert.Normalize(os.Args[1])
		}
		fmt.Print(platformexpert.Doctor(plat, ramGB, arch))
		return
	}
	if mode == "approvals" || mode == "aprobaciones" {
		// chase approvals list|approve|reject|inspect <id>|prune
		q, err := campohibrido.OpenQueue(campohibrido.DirPorDefecto(envfile.DefaultCerebro()))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		args := os.Args[1:]
		cmd := "list"
		if len(args) > 0 {
			cmd = args[0]
		}
		switch cmd {
		case "list", "lista":
			reqs, err := q.Listar()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(campohibrido.TextoLista(reqs))
		case "approve", "aprueba", "reject", "rechaza", "inspect", "inspecciona":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "uso: chase approvals "+cmd+" <id>")
				os.Exit(2)
			}
			var req campohibrido.ApprovalRequest
			var err error
			switch cmd {
			case "approve", "aprueba":
				req, err = q.Aprobar(args[1], "cli-dueno")
			case "reject", "rechaza":
				req, err = q.Rechazar(args[1], "cli-dueno")
			default:
				req, err = q.Inspect(args[1])
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Printf("%s %s -> %s [%s] digest=%s\n", req.ID, req.Kind, req.Target, req.Estado, req.Digest[:12])
		case "prune", "poda":
			n, err := q.Prune(7 * 24 * time.Hour)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Printf("prune seguro: %d terminal(es) vieja(s) borrada(s); pendientes intactas\n", n)
		default:
			fmt.Fprintln(os.Stderr, "uso: chase approvals list|approve|reject|inspect <id>|prune")
			os.Exit(2)
		}
		return
	}
	if mode == "efectos" {
		// chase efectos list|cuarentena|resolver <id> confirmado|ausente --confirmo "RESOLVER <id> CONFIRMADO|AUSENTE"|poda
		ef, err := efectos.Open(efectos.DirPorDefecto(envfile.DefaultCerebro()), efectos.Options{})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		args := os.Args[1:]
		cmd := "cuarentena"
		if len(args) > 0 {
			cmd = args[0]
		}
		switch cmd {
		case "list", "lista":
			todos, err := ef.List()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if len(todos) == 0 {
				fmt.Println("Sin efectos externos registrados todavía 🐶.")
			}
			for _, e := range todos {
				fmt.Printf("%s [%s] %s → %s (intentos %d) %s\n", e.ID, e.Estado, e.Herramienta, e.Destino, e.Intentos, e.Evidencia)
			}
		case "cuarentena", "quarantine":
			lista, err := ef.Cuarentena()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(efectos.TextoCuarentena(lista))
			if bloqueados, err := ef.BloqueadosPor(); err == nil && len(bloqueados) > 0 {
				for raiz, deps := range bloqueados {
					fmt.Printf("  %s bloquea a: %s\n", raiz, strings.Join(deps, ", "))
				}
			}
		case "resolver", "resolve":
			// resolver <id> confirmado|ausente --confirmo "RESOLVER <id> CONFIRMADO|AUSENTE"
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, "uso: chase efectos resolver <id> confirmado|ausente --confirmo \"RESOLVER <id> CONFIRMADO|AUSENTE\"")
				os.Exit(2)
			}
			confirmado := args[2] == "confirmado" || args[2] == "confirmed"
			frase := ""
			for i := 3; i+1 < len(args); i++ {
				if args[i] == "--confirmo" {
					frase = args[i+1]
				}
			}
			e, err := ef.ResolverManual(args[1], confirmado, frase)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Printf("%s -> %s 🐶\n", e.ID, e.Estado)
		case "poda", "prune":
			n, err := ef.Prune(time.Now().Add(-30 * 24 * time.Hour))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Printf("poda segura: %d terminal(es) vieja(s) borrada(s); inciertos y cuarentena intactos\n", n)
		default:
			fmt.Fprintln(os.Stderr, "uso: chase efectos list|cuarentena|resolver <id> confirmado|ausente --confirmo \"RESOLVER <id> CONFIRMADO|AUSENTE\"|poda")
			os.Exit(2)
		}
		return
	}
	if mode == "potencia" {
		// chase potencia [estado|desahogo|coloros|servidor <texto>]
		// Frente D: lo pesado al servidor propio, desahogo con
		// vista previa (nunca borra) y guía ColorOS verificable.
		args := os.Args[1:]
		cmd := "estado"
		if len(args) > 0 {
			cmd = args[0]
		}
		snap := devdiag.Collect()
		cfg := potencia.ConfigDesdeEnv(os.Getenv)
		env := potencia.Entorno{
			EnLinea: campohibrido.EnLinea(), ServidorConfigurado: cfg.Configurado(),
			BateriaPct: snap.BatteryPct, RAMLibreGB: snap.RAMAvailGB,
			AlmacenLibreGB: snap.StorageFreeGB,
		}
		raiz := snap.StoragePath
		if raiz == "" {
			raiz, _ = os.UserHomeDir()
		}
		switch cmd {
		case "estado", "status":
			fmt.Println(potencia.TextoPotencia(env, cfg.Configurado()))
		case "desahogo":
			cands, err := potencia.Escanear(context.Background(), []string{raiz}, potencia.Opciones{})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(potencia.PlanDesahogo(cands, snap.StorageFreeGB, snap.StorageTotalGB))
		case "coloros":
			fmt.Println(potencia.GuiaColorOS(potencia.Datos{
				LibreGB: snap.StorageFreeGB, TotalGB: snap.StorageTotalGB,
				RAMGB: snap.RAMTotalGB, BateriaPct: snap.BatteryPct,
			}))
		case "servidor":
			texto := strings.TrimSpace(strings.Join(args[1:], " "))
			if texto == "" {
				fmt.Fprintln(os.Stderr, "uso: chase potencia servidor <instrucción pesada>")
				os.Exit(2)
			}
			tarea := potencia.Tarea{Tipo: "modelo-grande", Texto: texto}
			dec := potencia.Decidir(tarea, env)
			if dec.Ruta != "servidor" {
				fmt.Println("No lo corrí aquí para no cargar el equipo:", dec.Motivo)
				return
			}
			out, err := cfg.Ejecutar(context.Background(), tarea, texto)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(out)
		default:
			fmt.Fprintln(os.Stderr, "uso: chase potencia [estado|desahogo|coloros|servidor <texto>]")
			os.Exit(2)
		}
		return
	}
	if mode == "verificar" {
		// chase verificar <caso.json> [--json] | chase verificar ejemplo
		// Verificador independiente: capa determinista 0 tokens manda;
		// salida 0 pass, 1 fail, 3 needs_human.
		args := os.Args[1:]
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "uso: chase verificar <caso.json> [--json] | chase verificar ejemplo")
			os.Exit(2)
		}
		if args[0] == "ejemplo" {
			data, _ := json.MarshalIndent(verificador.Ejemplo(), "", "  ")
			fmt.Println(string(data))
			return
		}
		caso, err := verificador.LoadCase(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		// Ronda impuesta por los reportes ya guardados junto al
		// caso, no declarada por el productor; y caché por hash:
		// si un reporte previo tiene el mismo case_hash, se reusa.
		dirCaso := filepath.Dir(args[0])
		previos, _ := filepath.Glob(filepath.Join(dirCaso, "reporte-*-ronda*.json"))
		for _, previo := range previos {
			data, err := os.ReadFile(previo)
			if err != nil {
				continue
			}
			var r verificador.Report
			if json.Unmarshal(data, &r) == nil && r.CaseID == caso.ID && r.CaseHash == verificador.CaseHash(caso) {
				fmt.Println(verificador.TextoReporte(r) + "\n(caché por hash del caso: sin cambios, no se reverificó)")
				if r.Verdict == "needs_human" {
					os.Exit(3)
				} else if r.Verdict != "pass" {
					os.Exit(1)
				}
				return
			}
		}
		caso.Round = len(previos) + 1
		reporte := verificador.Verify(caso, nil, nil)
		if dir := filepath.Dir(args[0]); dir != "" {
			if _, err := verificador.SaveReport(dir, reporte); err != nil {
				fmt.Fprintln(os.Stderr, "reporte no guardado:", err)
			}
		}
		if len(args) > 1 && args[1] == "--json" {
			data, _ := json.MarshalIndent(reporte, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Println(verificador.TextoReporte(reporte))
		}
		switch reporte.Verdict {
		case "pass":
			return
		case "needs_human":
			os.Exit(3)
		default:
			os.Exit(1)
		}
	}
	if mode == "aprendizaje" {
		// chase aprendizaje [estado|ciclo|informe|activar|pausar|temas a; b]
		// Aprendizaje autónomo programado (Lucas, 2026-12-22): reusa
		// el agente con el cerebro y el ledger por defecto, frase
		// cerrada del dueño, 0 tokens de modelo.
		args := os.Args[1:]
		cmd := "estado"
		if len(args) > 0 {
			cmd = strings.ToLower(args[0])
		}
		if cmd != "temas" && len(args) > 1 {
			fmt.Fprintln(os.Stderr, "uso: chase aprendizaje [estado|ciclo|informe|activar|pausar] sin argumentos extra, o temas \"tema uno; tema dos\"")
			os.Exit(2)
		}
		var msg string
		switch cmd {
		case "estado", "status":
			msg = "aprendizaje estado"
		case "ciclo":
			msg = "ejecuta ciclo de aprendizaje"
		case "informe":
			msg = "informe de aprendizaje"
		case "activar":
			msg = "activa aprendizaje"
		case "pausar":
			msg = "pausa aprendizaje"
		case "temas":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "uso: chase aprendizaje temas \"tema uno; tema dos\"")
				os.Exit(2)
			}
			msg = "aprendizaje temas: " + strings.Join(args[1:], " ")
		default:
			fmt.Fprintln(os.Stderr, "uso: chase aprendizaje [estado|ciclo|informe|activar|pausar|temas]")
			os.Exit(2)
		}
		cerebro := envfile.DefaultCerebro()
		ledger := os.Getenv("CHASE_LEDGER")
		if ledger == "" {
			ledger = filepath.Join(cerebro, ".ledger.jsonl")
		}
		a, err := agent.New(cerebro, ledger)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		rep, err := a.Answer(msg, false)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(rep.Text)
		return
	}
	if mode == "toon" || mode == "rustyard" || mode == "gain" || mode == "comprimir" {
		// chase toon [archivo.json] | chase toon --json < archivo
		// chase toon --desde-toon [archivo.toon] (vuelve a JSON)
		// chase rustyard [estado|buscar <programa>|comparar <a> <b>]
		// chase rustyard instalar <app> --confirmo "confirmo instalar <app> con rustyard"
		// chase gain | chase comprimir [familia] < salida
		args := os.Args[1:]
		dirCompresion := filepath.Join(envfile.DefaultCerebro(), "compresion")
		leerEntrada := func() string {
			if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
				data, err := os.ReadFile(args[0])
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(2)
				}
				return string(data)
			}
			data, _ := os.ReadFile("/dev/stdin")
			return string(data)
		}
		switch mode {
		case "toon":
			desdeTOON := len(args) > 0 && args[0] == "--desde-toon"
			if desdeTOON {
				args = args[1:]
			}
			entrada := leerEntrada()
			if desdeTOON {
				js, err := toon.DecodificarAJSON(entrada)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Println(string(js))
				return
			}
			v, err := toon.DesdeJSON([]byte(strings.TrimSpace(entrada)))
			if err != nil {
				fmt.Fprintln(os.Stderr, "uso: chase toon [archivo.json] (o JSON por stdin); chase toon --desde-toon [archivo.toon]")
				os.Exit(2)
			}
			m, err := toon.Medir(v)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(m.TOON)
			fmt.Fprintf(os.Stderr, "medido en casa: JSON compacto %d bytes, TOON %d bytes, ahorro %d bytes (%.1f%%)\n",
				m.BytesJSON, m.BytesTOON, m.AhorroBytes, m.AhorroPct)
		case "rustyard":
			cliente := &rustyard.Cliente{}
			cmd := "estado"
			if len(args) > 0 {
				cmd = strings.ToLower(args[0])
			}
			var out string
			var err error
			switch cmd {
			case "estado", "status":
				out = cliente.Estado() + "\n" + rustyard.DeclaracionMCP
			case "buscar", "search":
				if len(args) < 2 {
					fmt.Fprintln(os.Stderr, "uso: chase rustyard buscar <programa>")
					os.Exit(2)
				}
				out, err = cliente.Buscar(context.Background(), strings.Join(args[1:], " "))
			case "comparar", "compare":
				out, err = cliente.Comparar(context.Background(), args[1:]...)
			case "instalar", "install":
				// Instalar exige la frase exacta también en CLI:
				// chase rustyard instalar <app> --confirmo "confirmo instalar <app> con rustyard"
				frase := ""
				for i, a := range args {
					if a == "--confirmo" && i+1 < len(args) {
						frase = args[i+1]
					}
				}
				if len(args) < 2 {
					fmt.Fprintln(os.Stderr, "uso: chase rustyard instalar <app> --confirmo \"confirmo instalar <app> con rustyard\"")
					os.Exit(2)
				}
				out, err = cliente.Instalar(context.Background(), args[1], frase)
			default:
				fmt.Fprintln(os.Stderr, "uso: chase rustyard [estado|buscar <programa>|comparar <app> <app>|instalar <app> --confirmo \"...\"]")
				os.Exit(2)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(out)
		case "gain":
			fmt.Println(compresion.ResumenGain(dirCompresion))
		case "comprimir":
			familia := ""
			if len(args) > 0 {
				familia = args[0]
				args = nil
			}
			entrada := leerEntrada()
			r := compresion.ComprimirYGuardar(dirCompresion, entrada, familia, 0)
			fmt.Println(r.Texto)
			fmt.Fprintf(os.Stderr, "medido en casa: familia=%s %d -> %d bytes (%.1f%%), pérdida declarada=%v, puntero=%s\n",
				r.Familia, r.BytesAntes, r.BytesDespues, r.AhorroPct, r.Perdida, r.Puntero)
		}
		return
	}
	if mode == "diff-audit" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "uso: chase diff-audit <archivoA> <archivoB>")
			os.Exit(2)
		}
		a, err1 := os.ReadFile(os.Args[1])
		b, err2 := os.ReadFile(os.Args[2])
		if err1 != nil || err2 != nil {
			fmt.Fprintln(os.Stderr, err1, err2)
			os.Exit(1)
		}
		fmt.Println(campohibrido.DiffAudit(string(a), string(b)))
		return
	}
	if mode == "usage-summary" {
		session, provider := "", ""
		args := os.Args[1:]
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "--session" {
				session = args[i+1]
			}
			if args[i] == "--provider" {
				provider = args[i+1]
			}
		}
		out, err := campohibrido.ResumenUsage(envfile.DefaultCerebro(), session, provider)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
		return
	}
	if mode == "webui" || mode == "panel" {
		// Panel ligero solo-loopback en todo el sistema (no solo
		// Termux): reutiliza campohibrido, no duplica el desktop.
		addr := webui.DefaultListenAddr
		if len(os.Args) > 1 && os.Args[1] != "" {
			addr = os.Args[1]
		}
		cerebro := envfile.DefaultCerebro()
		store := webui.FileStore{ProfilePath: filepath.Join(cerebro, "profile_override")}
		var chatOnce sync.Once
		var chatAgent *agent.Agent
		var chatErr error
		srv, err := webui.NewServer(webui.Config{
			Addr:           addr,
			DiffBasePath:   filepath.Join(cerebro, "diff", "base.md"),
			DiffTargetPath: filepath.Join(cerebro, "diff", "target.md"),
			GetProfile:     store.GetProfile,
			SetProfile:     store.SetProfile,
			DiffAudit:      webui.MakeDiffAudit(webui.DefaultWebDiffMaxBytes),
			UsageSummary: func(session, provider string) (string, error) {
				return campohibrido.ResumenUsage(cerebro, session, provider)
			},
			Chat: func(ctx context.Context, msg string) (string, error) {
				// Agente real, perezoso y una sola vez: el panel no
				// es un juguete, conversa con todo Chase.
				chatOnce.Do(func() {
					chatAgent, chatErr = agent.New(cerebro, filepath.Join(cerebro, ".ledger.jsonl"))
				})
				if chatErr != nil {
					return "", chatErr
				}
				rep, err := chatAgent.AnswerInSession("webui:local", msg, false)
				return rep.Text, err
			},
			Approvals: func() (string, error) {
				q, err := campohibrido.OpenQueue(campohibrido.DirPorDefecto(cerebro))
				if err != nil {
					return "", err
				}
				reqs, err := q.Listar()
				if err != nil {
					return "", err
				}
				return campohibrido.TextoLista(reqs), nil
			},
			Maintenance: func(ctx context.Context) (string, error) {
				q, err := campohibrido.OpenQueue(campohibrido.DirPorDefecto(cerebro))
				if err != nil {
					return "", err
				}
				n, err := q.Prune(7 * 24 * time.Hour)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("Mantenimiento seguro: %d terminal(es) vieja(s) podada(s); pendientes intactas.", n), nil
			},
			DoctorRun: func(ctx context.Context) (string, error) {
				prof := termuxexpert.Detect()
				pendientes := 0
				if q, qerr := campohibrido.OpenQueue(campohibrido.DirPorDefecto(cerebro)); qerr == nil {
					if reqs, lerr := q.Listar(); lerr == nil {
						pendientes = len(reqs)
					}
				}
				enLinea := campohibrido.EnLinea()
				tablero := campohibrido.Tablero(campohibrido.Senales{
					EnLinea: enLinea, NubeOK: enLinea,
				}, termuxexpert.InTermux(), 0, false)
				return tablero + "\n" + campohibrido.DoctorHardware(
					float64(prof.RAMGB), float64(prof.StorageGB), nil, 0, pendientes), nil
			},
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "webui:", err)
			os.Exit(1)
		}
		fmt.Printf("Chase panel local en http://%s/ (solo este equipo; Ctrl+C para parar)\n", srv.Addr())
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintln(os.Stderr, "webui:", err)
			os.Exit(1)
		}
		return
	}
	if mode == "modelo" {
		if err := runModelo(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "modelo:", err)
			os.Exit(1)
		}
		return
	}
	if mode == "modelo-local" || mode == "local-model" {
		// --fuente <automatico|huggingface|ollama|llamacpp|api>
		// delega en la elección de fuente (M-386).
		for i, a := range os.Args[1:] {
			if a == "--fuente" && i+2 < len(os.Args) {
				if err := runModelo(os.Args[i+2:]); err != nil {
					fmt.Fprintln(os.Stderr, "modelo:", err)
					os.Exit(1)
				}
				return
			}
		}
		if err := runLocalModel(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "modelo-local:", err)
			os.Exit(1)
		}
		return
	}
	if mode == "where" || mode == "instancia" || mode == "universal" {
		lang := os.Getenv("CHASE_LANG")
		fmt.Println(envfile.CurrentInstance().Describe(lang))
		return
	}
	if mode == "swap" {
		// chase swap | chase swap plan linux /ruta/swapfile 1024 ext4
		// Solo evalúa e imprime el plan; nunca ejecuta sudo ni swapon.
		args := os.Args[1:]
		if len(args) == 5 && args[0] == "plan" && args[1] == "linux" {
			sizeMB := 0
			fmt.Sscan(args[3], &sizeMB)
			plan, err := swapadv.LinuxPlan(args[2], sizeMB, args[4])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			for _, line := range plan {
				fmt.Println(line)
			}
			return
		}
		fmt.Println(swapadv.Describe(os.Getenv("CHASE_LANG")))
		return
	}
	if mode == "graph" || mode == "grafo" {
		// chase graph [--json] [-cerebro dir]: Android/desktop data, 0 tokens.
		dir := envfile.DefaultCerebro()
		asJSON := false
		for i, arg := range os.Args[1:] {
			if arg == "--json" || arg == "-json" {
				asJSON = true
			}
			if arg == "-cerebro" && i+2 < len(os.Args) {
				dir = os.Args[i+2]
			}
		}
		g, err := graph.Build(dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if asJSON {
			_ = json.NewEncoder(os.Stdout).Encode(g)
		} else {
			fmt.Printf("Grafo: %d notas, %d etiquetas, %d faltantes, %d conexiones, %d huérfanas\n", g.Stats.Notes, g.Stats.Tags, g.Stats.Missing, g.Stats.Edges, g.Stats.Orphans)
		}
		return
	}
	if mode == "connectors" || mode == "conectores" || mode == "mcp" || mode == "cli" {
		if err := runConnectors(mode, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	setupMode := mode == "setup"
	cerebro := flag.String("cerebro", envfile.DefaultCerebro(), "cerebro memory directory")
	ledgerPath := flag.String("ledger", os.Getenv("CHASE_LEDGER"), "token ledger JSONL (default <cerebro>/.ledger.jsonl)")
	setupFlag := flag.Bool("setup", false, "run the guided installer wizard")
	setupOut := flag.String("setup-out", envfile.DefaultSetupPath(), "env file the installer writes (0600)")
	setupLang := flag.String("setup-lang", "", "installer language code: es en pt fr de it nl ru zh ja km ko hi ar vi th id tr pl uk or any ISO code (default: ask)")
	setupForce := flag.Bool("setup-force", false, "installer overwrites the env file without asking (backup kept)")
	strong := flag.Bool("strong", false, "use the strong model tier")
	dry := flag.Bool("dry", false, "show the packed prompt and token estimate, call nothing")
	wa := flag.Bool("whatsapp", false, "") // dormant compatibility only; not offered publicly
	tg := flag.Bool("telegram", false, "run the Telegram channel (CHASE_TELEGRAM_BOT_TOKEN; access by owner pairing)")
	tgApprove := flag.String("telegram-approve", "", "approve a Telegram pairing code or user ID, then exit")
	tgDeny := flag.String("telegram-deny", "", "deny a Telegram pairing code or user ID, then exit")
	tgRevoke := flag.Int64("telegram-revoke", 0, "revoke an approved Telegram user ID, then exit")
	tgOwner := flag.Int64("telegram-owner", 0, "enroll a Telegram user ID as owner (bootstrap), then exit")
	tgUsers := flag.Bool("telegram-users", false, "list Telegram owners/approved/pending, then exit")
	version := flag.Bool("version", false, "print Chase version and exit")
	sched := flag.Bool("scheduler", false, "run the safe cron daemon (allowlisted actions, budget, JSONL log)")
	daemonFlag := flag.Bool("daemon", false, "run every configured channel in ONE process over one shared agent/cerebro (telegram+scheduler+whatsapp+api/desktop)")
	daemonChannels := flag.String("daemon-channels", "", "daemon channels, comma-separated: telegram,scheduler,whatsapp,api,desktop (default: all configured; or CHASE_DAEMON_CHANNELS)")
	usageDays := flag.Int("usage-days", 0, "print the real savings measurement for the last N days (14 = standard) and exit; 0 tokens")
	usageJSON := flag.Bool("usage-json", false, "with -usage-days, print the measurement as JSON instead of text")
	graphJSON := flag.Bool("graph-json", false, "print cerebro knowledge graph as JSON and exit; 0 tokens")
	usageLang := flag.String("usage-lang", "", "language of the usage report: es or en (default: CHASE_LANG, Spanish unless configured otherwise)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage of %s:\n", os.Args[0])
		flag.VisitAll(func(f *flag.Flag) {
			if f.Name == "whatsapp" {
				return
			}
			fmt.Fprintf(flag.CommandLine.Output(), "  -%s", f.Name)
			name, usage := flag.UnquoteUsage(f)
			if name != "" {
				fmt.Fprintf(flag.CommandLine.Output(), " %s", name)
			}
			fmt.Fprintf(flag.CommandLine.Output(), "\n    \t%s", strings.ReplaceAll(usage, "\n", "\n    \t"))
			if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
				fmt.Fprintf(flag.CommandLine.Output(), " (default %q)", f.DefValue)
			}
			fmt.Fprintln(flag.CommandLine.Output())
		})
	}
	flag.Parse()
	if *version {
		fmt.Println("Chase", buildinfo.Version)
		return
	}
	if *graphJSON {
		g, err := graph.Build(*cerebro)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_ = json.NewEncoder(os.Stdout).Encode(g)
		return
	}
	if setupMode || *setupFlag {
		if _, err := setup.Run(setup.Config{
			Lang: *setupLang, OutPath: *setupOut, Force: *setupForce,
			ReadSecret: readSecret,
		}); err != nil {
			if errors.Is(err, setup.ErrAborted) {
				return // already explained once, on screen
			}
			fmt.Fprintln(os.Stderr, "setup:", err)
			os.Exit(1)
		}
		return
	}
	if *ledgerPath == "" {
		*ledgerPath = filepath.Join(*cerebro, ".ledger.jsonl")
	}
	// Access management from the server shell: the owner approves
	// pairing codes/IDs without Muse and without restarting the bot
	// (it reloads the access file on every message).
	if *tgApprove != "" || *tgDeny != "" || *tgRevoke != 0 || *tgOwner != 0 || *tgUsers {
		offset := filepath.Join(filepath.Dir(*ledgerPath), ".telegram-offset")
		store := &telegram.AccessStore{Path: telegram.DefaultStorePath(offset)}
		var err error
		switch {
		case *tgApprove != "":
			var uid int64
			uid, _, err = store.Approve(*tgApprove)
			if err == nil {
				fmt.Printf("aprobado ID %d\n", uid)
			}
		case *tgDeny != "":
			var uid int64
			uid, _, err = store.Deny(*tgDeny)
			if err == nil {
				fmt.Printf("negado ID %d\n", uid)
			}
		case *tgRevoke != 0:
			err = store.Revoke(*tgRevoke)
			if err == nil {
				fmt.Printf("revocado ID %d\n", *tgRevoke)
			}
		case *tgOwner != 0:
			err = store.AddOwner(*tgOwner)
			if err == nil {
				fmt.Printf("dueño enrolado ID %d\n", *tgOwner)
			}
		case *tgUsers:
			var st telegram.AccessState
			st, err = store.Load()
			if err == nil {
				fmt.Printf("dueños: %v\naprobados: %v\npendientes: %d\n", st.Owners, st.Approved, len(st.Pending))
				for _, p := range st.Pending {
					fmt.Printf("  pendiente ID %d vence %s\n", p.UserID, p.ExpiresAt.Format("15:04"))
				}
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "telegram-access:", err)
			os.Exit(1)
		}
		return
	}
	_ = envfile.EnsureCerebro(*cerebro)
	// Modelo local propio: si Chase quedo configurado con su
	// modelo descargado, arranca su motor solo e invisible.
	// cleanup mata el grupo de procesos de TODO motor local vivo
	// (principal, reserva y el que se instale en pleno chat) en
	// cada cierre: retorno, error con os.Exit y señal. Sin esto,
	// cerrar la API o Telegram dejaba llama-server huérfano.
	var stopEngines []func()
	cleanupEngines := func() {
		for i := len(stopEngines) - 1; i >= 0; i-- {
			stopEngines[i]()
		}
		localmodel.StopAllEngines()
	}
	defer cleanupEngines()
	exit := func(code int) {
		cleanupEngines()
		os.Exit(code)
	}
	// Motor local perezoso (0.38): por defecto NO arranca al
	// nacer el proceso; arranca en la primera llamada real al
	// modelo (gancho EnsureLocal del cliente, cableado en
	// agent.New) y una sola vez por proceso, así un daemon o
	// scheduler que nunca conversa no mantiene llama-server
	// residente. CHASE_LOCAL_ENGINE_EAGER=1 restaura el arranque
	// inmediato. La reserva offline (M-315) sigue la misma regla.
	if v := os.Getenv("CHASE_LOCAL_ENGINE_EAGER"); v == "1" || v == "true" {
		if stopEngine, err := localmodel.MaybeStartFromEnv(); err != nil {
			fmt.Fprintln(os.Stderr, "modelo local:", err)
		} else if stopEngine != nil {
			stopEngines = append(stopEngines, stopEngine)
		}
		if stopReserve, err := localmodel.MaybeStartOfflineReserve(); err != nil {
			fmt.Fprintln(os.Stderr, "reserva offline:", err)
		} else if stopReserve != nil {
			stopEngines = append(stopEngines, stopReserve)
		}
	}
	// Modos sin su propio manejo de señal (one-shot, chat, agent
	// JSONL): SIGINT/SIGTERM también mata los motores locales.
	// API/desktop/Telegram/scheduler ya cierran con
	// contexto y vuelven por el defer de arriba.
	if !*tg && !*wa && !*sched && !*daemonFlag && mode != "daemon" && mode != "demonio" && mode != "api" && mode != "desktop" && mode != "escritorio" {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-sigCh
			cleanupEngines()
			os.Exit(130)
		}()
	}
	a, err := agent.New(*cerebro, *ledgerPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(1)
	}
	// Aviso «ya volví» de /restart en terminal/desktop: la marca
	// de otro canal la consume su canal, no este proceso.
	if !*tg && !*wa && mode != "api" {
		if m, ok := reinicio.Pendiente(filepath.Dir(*ledgerPath)); ok &&
			(m.Canal == "terminal" || m.Canal == "desktop" || m.Canal == "sin-sesion" || m.Canal == "local") &&
			!reinicio.YaReiniciado(m) {
			reinicio.Consumir(filepath.Dir(*ledgerPath))
			fmt.Println(m.Aviso(time.Now()))
		}
	}
	// /api del dueño: Chase arranca su API sin que nadie busque
	// el token en el servidor (desktop importa agent, no al revés).
	a.StartAgentAPI = func(token, addr string) (bool, error) {
		if desktop.ProbeAgentAPI(addr, token) {
			return true, nil
		}
		// Proceso desprendido `chase api`: sobrevive a este turno
		// (one-shot, reinicio de Telegram) y el sondeo evita duplicados.
		exe, err := os.Executable()
		if err != nil {
			return desktop.StartAgentAPI(a, token, addr)
		}
		// Desprendido a propósito: debe sobrevivir a este proceso,
		// así que su contexto nunca se cancela (cancelarlo mataría
		// la API que Lucas acaba de pedir). Grupo propio vía
		// detachProcess; el sondeo evita duplicados.
		cmd := exec.CommandContext(context.Background(), exe, "api", "-cerebro", *cerebro, "-ledger", *ledgerPath)
		cmd.Env = append(os.Environ(),
			"CHASE_AGENT_API_TOKEN="+token, "CHASE_API_ADDR="+addr)
		detachProcess(cmd)
		if err := cmd.Start(); err != nil {
			return desktop.StartAgentAPI(a, token, addr)
		}
		for i := 0; i < 50; i++ {
			if desktop.ProbeAgentAPI(addr, token) {
				return false, nil
			}
			time.Sleep(100 * time.Millisecond)
		}
		return false, fmt.Errorf("la API no respondió tras arrancar en %s", addr)
	}
	if *usageDays > 0 {
		rep, err := a.Ledger.Report(*usageDays, time.Now(), budget.BaselineFromEnv())
		if err != nil {
			fmt.Fprintln(os.Stderr, "usage:", err)
			exit(1)
		}
		if *usageJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rep); err != nil {
				fmt.Fprintln(os.Stderr, "usage:", err)
				exit(1)
			}
			return
		}
		ulang := *usageLang
		if ulang == "" {
			ulang = "es"
			if langpkg.FromEnv() != "es" {
				ulang = "en"
			}
		}
		fmt.Println(agent.FormatUsageReport(rep, ulang))
		return
	}
	if mode == "daemon" || mode == "demonio" || *daemonFlag {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := runDaemon(ctx, a, *ledgerPath, *daemonChannels); err != nil {
			fmt.Fprintln(os.Stderr, "daemon:", err)
			exit(2)
		}
		return
	}
	if *sched {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		go a.WatchIdle(ctx)
		_ = runScheduler(ctx, a)
		return
	}
	if *wa {
		ch := whatsapp.New(whatsapp.FromEnv(), a)
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		go a.WatchIdle(ctx)
		if err := ch.Run(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "whatsapp:", err)
			exit(2)
		}
		return
	}
	if *tg {
		offset := filepath.Join(filepath.Dir(*ledgerPath), ".telegram-offset")
		bot := telegram.New(telegram.FromEnv(offset), a)
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		go a.WatchIdle(ctx)
		if err := bot.Run(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "telegram:", err)
			exit(2)
		}
		return
	}
	if mode == "agent" || mode == "agente" {
		// CLI-agent door: JSON Lines stdin/stdout, multi-turn.
		out := bufio.NewWriter(os.Stdout)
		if err := runAgentJSONL(a, *strong, os.Stdin, out); err != nil {
			fmt.Fprintln(os.Stderr, "agent:", err)
			exit(1)
		}
		return
	}
	if mode == "api" {
		// OpenAI-compatible API server (CHASE_API_ADDR,
		// CHASE_AGENT_API_TOKEN). No browser, no desktop UI open.
		ctx, cancel := context.WithCancel(context.Background())
		go a.WatchIdle(ctx)
		err := desktop.New(a).RunAPIContext(ctx, "")
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "api:", err)
			exit(1)
		}
		return
	}
	if mode == "desktop" || mode == "escritorio" {
		ctx, cancel := context.WithCancel(context.Background())
		go a.WatchIdle(ctx)
		err := desktop.New(a).RunContext(ctx, os.Getenv("CHASE_DESKTOP_NO_OPEN") == "")
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "desktop:", err)
			exit(1)
		}
		return
	}
	msg := strings.Join(flag.Args(), " ")
	if msg == "" && mode != "chat" {
		// Piped stdin is ONE whole prompt, however long:
		// `chase < prompt.txt` eats it complete, no line cuts.
		if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
			// Techo declarado de entrada (0.38): stdin ya no se
			// lee sin cota; el corte se declara al dueño y al modelo.
			if data, truncated, err := ramguard.ReadCapped(os.Stdin, ramguard.InputCapBytes(nil)); err == nil {
				msg = strings.TrimSpace(string(data))
				if truncated {
					fmt.Fprintln(os.Stderr, "chase: entrada recortada por techo de memoria declarado (CHASE_MAX_INPUT_MIB)")
					msg += "\n\n[entrada recortada por techo de memoria declarado: falta el final]"
				}
			}
		}
	}
	if msg == "" || mode == "chat" {
		// `chase` alone opens the terminal chat, like Hermes.
		// No Telegram and no bot required.
		runTerminalChat(a, *strong)
		return
	}
	if *dry {
		prompt, est, n := a.Dry(msg)
		fmt.Println(prompt)
		fmt.Fprintf(os.Stderr, "[dry · ~%d tokens de entrada · %d fragmentos]\n", est, n)
		return
	}
	rep, err := a.AnswerInSession("terminal:local", msg, *strong)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		exit(1)
	}
	fmt.Println(rep.Text)
	fmt.Fprintf(os.Stderr, "[ruta %s · %d+%d tokens]\n", rep.Route, rep.Input, rep.Output)
}

// runTerminalChat is the interactive terminal chat: natural
// language, short thread, route+tokens per answer.
func runTerminalChat(a *agent.Agent, strong bool) {
	fmt.Println(ui.Banner(langpkg.TerminalHint(langpkg.FromEnv())))
	if langpkg.FromEnv() == "es" {
		fmt.Println("   Salir: salir · Escritorio: chase desktop · Actualizar: /update · Lo frecuente cuesta 0 tokens.")
	} else {
		fmt.Println("   Exit: exit · Desktop: chase desktop · Update: /update · Frequent asks cost 0 tokens.")
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64*1024), int(ramguard.InputCapBytes(nil))) // techo declarado CHASE_MAX_INPUT_MIB (defecto 16 MiB)
	for {
		fmt.Print("\ntú> ")
		if !sc.Scan() {
			fmt.Println()
			return
		}
		msg := strings.TrimSpace(sc.Text())
		if msg == "" {
			continue
		}
		switch strings.ToLower(msg) {
		case "salir", "exit", "quit", "/salir":
			fmt.Println("🐶 Hasta luego, Lucas.")
			return
		}
		rep, err := a.AnswerInSession("terminal:local", msg, strong)
		if err != nil {
			fmt.Println("Chase:", err)
			continue
		}
		fmt.Println("\nChase:", rep.Text)
		fmt.Fprintf(os.Stderr, "[ruta %s · %d+%d tokens]\n", rep.Route, rep.Input, rep.Output)
	}
}

// runConnectors is the explicit terminal surface for the registry:
// chase connectors [mcp|cli] · chase mcp <id> [tool {json}] ·
// chase cli <id> <args...>. Typing it here is the confirmation.
func runConnectors(mode string, args []string) error {
	switch mode {
	case "connectors", "conectores":
		filter := ""
		if len(args) > 0 {
			filter = strings.ToLower(args[0])
		}
		fmt.Println(connectors.List(filter))
		return nil
	case "mcp":
		if len(args) == 0 {
			fmt.Println(connectors.List("mcp"))
			return nil
		}
		entry, ok := connectors.Find(args[0])
		if !ok {
			return fmt.Errorf("MCP no catalogado: %s", args[0])
		}
		allow := ""
		if len(args) > 1 {
			allow = args[1] // explicit terminal call = owner confirmation
		}
		client, err := connectors.MCP(entry, allow)
		if err != nil {
			return err
		}
		ctx := context.Background()
		if len(args) == 1 {
			tools, err := client.ListTools(ctx)
			if err != nil {
				return err
			}
			for _, t := range tools {
				fmt.Println("-", t)
			}
			return nil
		}
		margs := map[string]any{}
		if len(args) > 2 {
			if err := json.Unmarshal([]byte(strings.Join(args[2:], " ")), &margs); err != nil {
				return fmt.Errorf("argumentos JSON inválidos: %w", err)
			}
		}
		out, err := client.CallTool(ctx, args[1], margs)
		fmt.Println(out)
		return err
	case "cli":
		if len(args) == 0 {
			fmt.Println(connectors.List("cli"))
			return nil
		}
		out, err := connectors.RunCLI(args[0], args[1:])
		fmt.Println(out)
		return err
	}
	return nil
}

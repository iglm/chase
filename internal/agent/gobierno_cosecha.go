package agent

// Cosecha jcode + OpenCode (Lucas, 2026-12-19): lo que la auditoría
// de la 0.24 demostró que NO había entrado. Comportamiento
// reimplementado en Go, sin copiar código: jcode (1jehuang/jcode,
// MIT) aporta recorte adaptativo de búsqueda por lo ya visto,
// prefijo estable del prompt con aviso de pérdida de caché y techo
// de contexto por sesión con medidor honesto. OpenCode
// (anomalyco/opencode, MIT) aporta gobierno: modos Plan/Build
// impuestos en código, matriz de permisos allow/ask/deny por
// herramienta y recurso, guarda anti-bucle de tres repeticiones y
// AGENTS.md corto por proyecto cargado por referencia.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/iglm/chase/internal/budget"
)

// --- Modos por autoridad (OpenCode Plan/Build) ---------------------

type modoAgente string

const (
	modoBuild modoAgente = "build" // escribe y ejecuta (defecto histórico)
	modoPlan  modoAgente = "plan"  // solo lectura: analiza y propone
)

// detectarModo lee la autoridad pedida por el dueño en su mensaje.
// Sin pedido explícito, Build: el comportamiento histórico no cambia.
func detectarModo(msg string) modoAgente {
	low := normLow(msg)
	for _, s := range []string{"modo plan", "solo plan", "solo analiza", "sin tocar archivos",
		"sin modificar", "no modifiques", "no toques archivos", "plan primero sin ejecutar"} {
		if strings.Contains(low, s) {
			return modoPlan
		}
	}
	return modoBuild
}

// herramientasEscritura mutan estado: en Plan quedan denegadas en
// código, no por ruego en el prompt.
var herramientasEscritura = map[string]bool{
	"anotar_nota": true, "programar_recordatorio": true,
	"guardar_skill": true, "olvidar_chase": true,
	"manos_locales": true, "delegar_encargo": true,
	"comandante_chase": true, "enjambre_chase": true, "crear_excel": true, "crear_pdf": true, "crear_word": true, "crear_pptx": true, "herramienta_gestion": true,
	"analizar_tabla": true, "geo_finca": true, "graficar_datos": true,
}

// --- Matriz de permisos allow/ask/deny (OpenCode) ------------------

type permiso string

const (
	permisoAllow permiso = "allow"
	permisoAsk   permiso = "ask"
	permisoDeny  permiso = "deny"
)

// recursoSecreto: denegación por defecto de secretos y directorios
// externos sensibles, en cualquier modo.
func recursoSecreto(recurso string) bool {
	low := strings.ToLower(recurso)
	for _, s := range []string{".env", "id_rsa", "id_ed25519", ".ssh", "credentials",
		"credenciales", ".aws", ".gnupg", "/etc/shadow", "api_key", "apikey",
		"token=", "password=", "contrasena=", "secret"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return false
}

// permisoHerramienta evalúa herramienta+recurso contra el modo.
// Última regla ganadora, como OpenCode: secreto deniega siempre;
// Plan deniega escritura; lo consecuente pregunta; el resto permite.
func permisoHerramienta(tool, recurso string, modo modoAgente) permiso {
	if recursoSecreto(recurso) {
		return permisoDeny
	}
	if tool == "flujo_evidencia" && strings.HasPrefix(strings.TrimSpace(recurso), "excel:") {
		if modo == modoPlan {
			return permisoDeny // excel: escribe un archivo
		}
		return permisoAllow
	}
	if modo == modoPlan && herramientasEscritura[tool] {
		return permisoDeny
	}
	// Ask solo ante lo destructivo o irreversible: leer una
	// carpeta, desplegar subagentes o consultar el proyecto que
	// el dueño pidió no se frena con otro sí.
	low := strings.ToLower(recurso)
	destructivo := false
	for _, v := range []string{"borra", "elimina", "mueve", "renombra", "formatea", "olvida"} {
		if strings.Contains(low, v) {
			destructivo = true
		}
	}
	if tool == "olvidar_chase" || (tool == "manos_locales" && destructivo) {
		return permisoAsk
	}
	return permisoAllow
}

// confirmadoPorDueno: la confirmación viaja en el mensaje del dueño
// del turno, nunca en la llamada que inventa el modelo.
func confirmadoPorDueno(msg string) bool {
	low := normLow(msg)
	// La orden directa del dueño ya es su confirmación: pedirle
	// otro sí por cada mano sería devolverle trabajo. Solo una
	// pregunta informativa, donde el modelo se ofrece solo a una
	// acción consecuente, queda en ask.
	for _, s := range []string{"confirmo", "confirmado", "si, hazlo", "sí, hazlo",
		"hazlo", "aprobado", "autorizo", "dale", "haz ", "crea", "abre", "lista",
		"muestra", "muéstrame", "olvida", "borra", "elimina", "ejecuta", "revisa",
		"busca", "anota", "programa", "guarda", "descarga", "actualiza", "arregla",
		"incluye", "mete", "pon", "dime", "explícame", "explicame", "calcula",
		"resuelve", "prepara", "genera", "escribe", "analiza", "compara"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return false
}

// --- Guarda anti-bucle (OpenCode): tres repeticiones y pausa -------

type guardaAntiBucle struct{ conteo map[string]int }

// registrar cuenta intentos de la misma llamada (herramienta+args).
// Devuelve el número de intento: 1 ejecuta, 2 se bloquea con aviso,
// 3 pausa el bucle y exige síntesis/recuperación sin más herramientas.
func (g *guardaAntiBucle) registrar(hash string) int {
	if g.conteo == nil {
		g.conteo = map[string]int{}
	}
	g.conteo[hash]++
	return g.conteo[hash]
}

const antiBucleMaxIntentos = 3

// --- Recorte adaptativo de búsqueda (jcode) ------------------------

// recortarYaVisto quita de la observación las líneas que el modelo
// ya recibió en este turno y deja constancia de cuántas omitió.
// Devuelve el texto recortado y las runas ahorradas.
func recortarYaVisto(obs string, vistas map[string]bool) (string, int) {
	lineas := strings.Split(obs, "\n")
	quedan := make([]string, 0, len(lineas))
	omitidas, ahorradas := 0, 0
	for _, l := range lineas {
		clave := strings.TrimSpace(l)
		if clave != "" && vistas[clave] {
			omitidas++
			ahorradas += len([]rune(l)) + 1
			continue
		}
		if clave != "" {
			vistas[clave] = true
		}
		quedan = append(quedan, l)
	}
	out := strings.Join(quedan, "\n")
	if omitidas > 0 {
		out += fmt.Sprintf("\n[recorte jcode: %d líneas ya vistas en este turno omitidas]", omitidas)
	}
	return out, ahorradas
}

// --- Prefijo estable y aviso de pérdida de caché (jcode) -----------

type prefijoHolder struct {
	mu   sync.Mutex
	hash string
}

// prefijoEstableHash identifica la parte estable del prompt (la que
// el proveedor puede cachear): identidad conversacional, catálogo y
// referencia AGENTS.md. Lo dinámico va después, nunca antes.
func prefijoEstableHash(estable string) string {
	sum := sha256.Sum256([]byte(estable))
	return hex.EncodeToString(sum[:8])
}

// registrarPrefijo compara con el turno anterior y avisa si la
// caché del prefijo se perdió (el prefijo cambió entre turnos).
func (a *Agent) registrarPrefijo(estable string) string {
	if a.prefijoCache == nil {
		a.prefijoCache = &prefijoHolder{}
	}
	h := prefijoEstableHash(estable)
	a.prefijoCache.mu.Lock()
	defer a.prefijoCache.mu.Unlock()
	prev := a.prefijoCache.hash
	a.prefijoCache.hash = h
	switch {
	case prev == "":
		return "prefijo_cache=primera_vez"
	case prev == h:
		return "prefijo_cache=estable"
	default:
		return "prefijo_cache=perdido_aviso: el prefijo estable cambió entre turnos y el proveedor pagará de nuevo esa parte"
	}
}

// --- Techo de contexto por sesión con medidor (jcode) --------------

// techoContextoSesion: presupuesto efectivo del turno, no la ventana
// completa del modelo. Turno corto, techo corto (4000), como ya
// hacía el empaquetado; aquí queda nombrado y medido.
func techoContextoSesion(lim budget.Limits, msg string, strong bool) int {
	techo := lim.MaxInputPerTurn
	if len([]rune(msg)) <= 280 && !strong && techo > 4000 {
		techo = 4000
	}
	return techo
}

// aplicarTechoContexto compacta contra el techo: si sistema+usuario
// lo supera, recorta el centro del prompt de usuario conservando
// cabeza y cola. Devuelve prompts y tokens estimados ahorrados.
func aplicarTechoContexto(system, user string, techo int) (string, string, int) {
	if techo <= 0 {
		return system, user, 0
	}
	antes := budget.EstimateTokens(system + user)
	if antes <= techo {
		return system, user, 0
	}
	// Runas que sobran, con margen para el aviso de recorte.
	sobran := (antes-techo)*7/2 + 80
	r := []rune(user)
	if sobran >= len(r) {
		// Ni recortando todo el usuario cabe: se conserva el final
		// (el último mensaje manda) y se declara en el propio texto.
		cola := r
		if len(r) > 600 {
			cola = r[len(r)-600:]
		}
		user = "[contexto compactado contra el techo de sesión]\n" + string(cola)
		return system, user, antes - budget.EstimateTokens(system+user)
	}
	cabeza := (len(r) - sobran) / 2
	cola := len(r) - sobran - cabeza
	user = string(r[:cabeza]) + "\n[contexto compactado contra el techo de sesión]\n" + string(r[len(r)-cola:])
	return system, user, antes - budget.EstimateTokens(system+user)
}

// medidorContexto deja el techo y el uso visibles en la traza.
func medidorContexto(techo, usados int) string {
	if techo <= 0 {
		return fmt.Sprintf("techo_contexto=sin_tope usados~%d", usados)
	}
	return fmt.Sprintf("techo_contexto=%d usados~%d (%d%%)", techo, usados, usados*100/techo)
}

// --- AGENTS.md por referencia (OpenCode) ---------------------------

// referenciaAgentsMD carga las reglas del proyecto por referencia:
// ruta, huella corta, tamaño y encabezados. Nunca el cuerpo entero
// como mamotreto en cada turno.
func referenciaAgentsMD(cerebro string) string {
	candidatos := []string{}
	if cerebro != "" {
		candidatos = append(candidatos, filepath.Join(cerebro, "AGENTS.md"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidatos = append(candidatos, filepath.Join(wd, "AGENTS.md"))
	}
	for _, ruta := range candidatos {
		data, err := os.ReadFile(ruta)
		if err != nil || len(data) == 0 {
			continue
		}
		sum := sha256.Sum256(data)
		encabezados := []string{}
		for _, linea := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(linea, "#") {
				h := strings.TrimSpace(strings.TrimLeft(linea, "# "))
				if len([]rune(h)) > 60 {
					h = string([]rune(h)[:60])
				}
				if h != "" {
					encabezados = append(encabezados, h)
				}
				if len(encabezados) >= 5 {
					break
				}
			}
		}
		return fmt.Sprintf("\nReglas del proyecto por referencia (AGENTS.md en %s, %d bytes, huella %s; encabezados: %s). Respeta esas reglas; si necesitas el cuerpo, pídelo con buscar_en_archivos.",
			ruta, len(data), hex.EncodeToString(sum[:6]), strings.Join(encabezados, "; "))
	}
	return ""
}

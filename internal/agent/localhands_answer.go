package agent

import (
	"os"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/localhands"
)

// Local hands: Chase uses the device where it is installed —
// computer or phone — with safe permissions, 0 tokens for the
// deterministic part. Read/list/search inside the owner's folders
// runs directly; write/open/run asks first ("confirma: ..."),
// unless CHASE_PERMISSIONS says local-write:allow etc. Delete is
// trash-only, secrets are never touched, no shell ever.

var (
	localDescribeRe   = regexp.MustCompile(`(?i)^(puedes|podes|podés|sabes) (usar|manejar|controlar) (mi|el|este) (computador|computadora|pc|celular|telefono|teléfono|equipo|maquina|máquina)|^(manos locales|que puedes hacer en mi (computador|pc|celular|equipo)|qué puedes hacer en mi (computador|pc|celular|equipo))`)
	localListRe       = regexp.MustCompile(`(?i)^(lista|listar|listá|muestra|mostrar|mostrame|muéstrame|muestrame|enséñame|ensenamé|dime que hay|dime qué hay|que archivos hay|qué archivos hay|que hay|qué hay|quiero ver|puedes listar|me listas|revisa|mira|ver|list|show)(me)? (que hay |qué hay )?(los |las |el |la |the )?(archivos|arhivos|archibos|carpetas|contenido|files|folders)? ?(en|de|del|in)? ?(.+)$`)
	localBareFolderRe = regexp.MustCompile(`(?i)^en (mi |la |el )?(carpeta )?(de |del )?(.+)$`)
	localReadRe       = regexp.MustCompile(`(?i)^(lee|leer|abre y lee|muestra el archivo|ver el archivo) (el archivo |la nota )?(.+)$`)
	localSearchRe     = regexp.MustCompile(`(?i)^busca (archivos? )?(llamados? |con nombre |que contengan? )?(.+?) en (.+)$`)
	localMkdirRe      = regexp.MustCompile(`(?i)^crea (la |una )?carpeta (.+)$`)
	localWriteRe      = regexp.MustCompile(`(?is)^escribe en ([A-Za-z]:\\[^:]+|[^:]+?):\s*(.+)$`)
	localCopyRe       = regexp.MustCompile(`(?i)^copia (.+?) a (.+)$`)
	localMoveRe       = regexp.MustCompile(`(?i)^mueve (.+?) a (.+)$`)
	localTrashRe      = regexp.MustCompile(`(?i)^(manda|mueve|tira|envia|envía) (.+?) a la papelera$|^(borra|elimina) (el archivo |la carpeta )?(.+)$`)
	localOpenRe       = regexp.MustCompile(`(?i)^abre (la |el |una |un )?(.+)$`)
	localRunRe        = regexp.MustCompile(`(?i)^(ejecuta|corre|run) (el comando )?(.+)$`)
)

func (a *Agent) hands() *localhands.Hands {
	if a.LocalHands != nil {
		return a.LocalHands
	}
	return localhands.FromEnv()
}

// askFirst enforces confirmation for acting hands, honouring
// CHASE_PERMISSIONS=local-write:allow|ask|deny (same for
// local-exec / local-open). The existing "confirma:" flow sets
// confirmedOnce for exactly one re-entry.
func (a *Agent) askFirst(action, msg string) (Reply, bool) {
	// Acting on the device asks by default; only an explicit
	// CHASE_PERMISSIONS=<action>:allow skips the question.
	perm := "ask"
	for _, part := range strings.Split(os.Getenv("CHASE_PERMISSIONS"), ",") {
		if k, v, ok := strings.Cut(strings.TrimSpace(part), ":"); ok &&
			strings.EqualFold(k, action) {
			perm = strings.ToLower(strings.TrimSpace(v))
		}
	}
	switch perm {
	case "deny":
		return Reply{Text: "⛔ Acción «" + action + "» denegada por CHASE_PERMISSIONS. El dueño puede cambiarla en el entorno.", Route: "permission"}, true
	case "allow":
		return Reply{}, false
	default: // ask
		if a.confirmedOnce {
			return Reply{}, false
		}
		id := a.confirmID
		if id.canal == "" {
			id = identidadConfirmacion(a.currentSession)
		}
		a.registerPendingConfirmPersistido(id, msg)
		return Reply{Text: "✋ Eso actúa en tu equipo y quiero tu sí primero. Repite con «confirma: " + msg + "» y lo hago de una.", Route: "permission"}, true
	}
}

func (a *Agent) localHandsAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	h := a.hands()
	if h == nil {
		if localDescribeRe.MatchString(trimmed) {
			return Reply{Text: "Mis manos locales están apagadas en este equipo (CHASE_LOCAL_HANDS=off). Quita esa variable y puedo leer tus carpetas, crear archivos y abrir programas con tu confirmación.", Route: "tool"}, true
		}
		return Reply{}, false
	}
	det := func(text string, err error) (Reply, bool) {
		if err != nil {
			return Reply{Text: "🐶 No pude: " + err.Error(), Route: "tool"}, true
		}
		return Reply{Text: text, Route: "tool"}, true
	}
	if localDescribeRe.MatchString(trimmed) {
		return Reply{Text: h.Describe(), Route: "tool"}, true
	}
	if m := localSearchRe.FindStringSubmatch(trimmed); m != nil {
		// "busca X en Documentos/Descargas/<ruta>": local search.
		// Web/memory phrasing keeps its own routes.
		if _, known := h.KnownFolder(m[4]); known || strings.ContainsAny(m[4], `/\`) || strings.HasPrefix(m[4], "~") {
			return det(h.Search(strings.TrimSpace(m[4]), strings.TrimSpace(m[3])))
		}
	}
	if m := localListRe.FindStringSubmatch(trimmed); m != nil {
		target := strings.TrimSpace(m[7])
		target = strings.Trim(target, " ¿¡?!.\"'")
		if normLow(target) == "mi carpeta" || normLow(target) == "carpeta" {
			if remembered := a.rememberedFolder(); remembered != "" {
				return det(h.List(remembered))
			}
			return det(h.List("inicio"))
		}
		target = strings.TrimPrefix(target, "mi carpeta ")
		target = strings.TrimPrefix(target, "la carpeta ")
		if _, known := h.KnownFolder(target); known || strings.ContainsAny(target, `/\`) || strings.HasPrefix(target, "~") {
			if abs, err := h.Resolve(target); err == nil {
				if _, err := os.Stat(abs); err == nil {
					return det(h.List(target))
				}
			}
		}
		if normLow(trimmed) == "que hay en mi carpeta" || normLow(trimmed) == "qué hay en mi carpeta" {
			return det(h.List("inicio"))
		}
	}
	if normLow(trimmed) == "en mi carpeta" || normLow(trimmed) == "mi carpeta" {
		if remembered := a.rememberedFolder(); remembered != "" {
			return det(h.List(remembered))
		}
		return det(h.List("inicio"))
	}
	if m := localBareFolderRe.FindStringSubmatch(trimmed); m != nil {
		// Continuation: "en mi carpeta de descargas" / "en descargas"
		// after a list request means list that system folder — never
		// onboarding and never a shopping list.
		target := strings.TrimSpace(m[4])
		if _, known := h.KnownFolder(target); known {
			return det(h.List(target))
		}
	}
	if m := localReadRe.FindStringSubmatch(trimmed); m != nil {
		target := strings.TrimSpace(m[3])
		// Only claim a plain existing path; "lee X busca Y" and
		// office/data phrasing keep their own routes.
		if !strings.Contains(target, " ") && strings.ContainsAny(target, `/\.`) &&
			!strings.HasPrefix(normLow(target), "http") {
			if abs, err := h.Resolve(target); err == nil {
				if _, err := os.Stat(abs); err == nil {
					return det(h.Read(target))
				}
			}
		}
	}
	if m := localMkdirRe.FindStringSubmatch(trimmed); m != nil {
		if rep, stop := a.askFirst("local-write", trimmed); stop {
			return rep, true
		}
		return det(h.Mkdir(strings.TrimSpace(m[2])))
	}
	if m := localWriteRe.FindStringSubmatch(trimmed); m != nil {
		if rep, stop := a.askFirst("local-write", trimmed); stop {
			return rep, true
		}
		return det(h.Write(strings.TrimSpace(m[1]), m[2]))
	}
	if m := localCopyRe.FindStringSubmatch(trimmed); m != nil {
		if rep, stop := a.askFirst("local-write", trimmed); stop {
			return rep, true
		}
		return det(h.Copy(strings.TrimSpace(m[1]), strings.TrimSpace(m[2])))
	}
	if m := localMoveRe.FindStringSubmatch(trimmed); m != nil && !strings.Contains(normLow(trimmed), "papelera") {
		if rep, stop := a.askFirst("local-write", trimmed); stop {
			return rep, true
		}
		return det(h.Move(strings.TrimSpace(m[1]), strings.TrimSpace(m[2])))
	}
	if m := localTrashRe.FindStringSubmatch(trimmed); m != nil {
		target := m[2]
		if target == "" {
			target = m[5]
		}
		target = strings.TrimSpace(target)
		// Notes/reminders/tasks/projects/documents are Chase records,
		// not files: their own routes handle borrar/elimina.
		if regexp.MustCompile(`(?i)^(la nota|el recordatorio|la tarea|el proyecto|el documento|lo de)\b`).MatchString(target) {
			return Reply{}, false
		}
		if target != "" && normLow(target) != "todo" {
			if rep, stop := a.askFirst("local-write", trimmed); stop {
				return rep, true
			}
			return det(h.Trash(target))
		}
	}
	if m := localRunRe.FindStringSubmatch(trimmed); m != nil {
		cmd := strings.TrimSpace(m[3])
		cwd := ""
		if i := strings.LastIndex(normLow(cmd), " en "); i > 0 {
			maybe := strings.TrimSpace(cmd[i+4:])
			if _, known := h.KnownFolder(maybe); known || strings.ContainsAny(maybe, `/\`) {
				cwd, cmd = maybe, strings.TrimSpace(cmd[:i])
			}
		}
		if rep, stop := a.askFirst("local-exec", trimmed); stop {
			return rep, true
		}
		return det(h.Run(cmd, cwd))
	}
	if m := localOpenRe.FindStringSubmatch(trimmed); m != nil {
		target := strings.TrimSpace(m[2])
		low := normLow(target)
		knownApp := map[string]bool{"calculadora": true, "calculator": true,
			"bloc de notas": true, "notepad": true, "explorador": true,
			"terminal": true, "navegador": true}
		if _, knownFolder := h.KnownFolder(target); knownFolder {
			return det(h.List(target))
		}
		if knownApp[low] || strings.HasPrefix(low, "http") ||
			strings.ContainsAny(target, `/\`) {
			if rep, stop := a.askFirst("local-open", trimmed); stop {
				return rep, true
			}
			return det(h.Open(target))
		}
	}
	return Reply{}, false
}

package agent

// Onboarding de 2 minutos sin comandos, tipo "primera carpeta".
//
// Lucas no aprende comandos: la primera experiencia útil es decir
// una frase normal —«mi primera carpeta es ~/Libros»— y después
// preguntar normal —«busca abonado en mi carpeta»—. Este archivo es
// esa puerta: guía determinista (0 tokens) cuando no hay carpeta,
// indexado local con ficha y preguntas de ejemplo sacadas de los
// documentos reales cuando sí la hay, y memoria de "mi carpeta"
// para no repetir la ruta en cada pregunta. Nada de slash, nada de
// prefijos, nada sube a internet: el índice vive en la carpeta.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/library"
)

var (
	folderPathRe  = regexp.MustCompile(`(?i)(?:carpeta|folder|libros|books)(?:\s+es|\s+esta\s+en|\s+está\s+en|\s+is|:)?\s+((?:/|~/|\./)[\w./~-]+|[A-Za-z]:\\[\w\\.\- ]+)`)
	quotedPathRe  = regexp.MustCompile(`["'«]((?:/|~/|\./)[^"'»]+|[A-Za-z]:\\[^"'»]+)["'»]`)
	barePathRe    = regexp.MustCompile(`((?:/|~/|\./)[\w./~-]+)`)
	onboardingRes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(primera carpeta|first folder|mi carpeta de libros|carpeta de libros)\b`),
		regexp.MustCompile(`(?i)\b(quiero empezar|como empiezo|cómo empiezo|por donde empiezo|por dónde empiezo|ensename a usar|enséñame a usar|no se comandos|no sé comandos|sin comandos|how do i start|where do i start|teach me to use|no commands)\b`),
		regexp.MustCompile(`(?i)\b(empezar|comenzar|start|begin)\b.*\b(carpeta|libros|folder|books|chase)\b`),
		regexp.MustCompile(`(?i)\b(carpeta|libros|folder|books)\b.*\b(empezar|comenzar|primera|first)\b`),
	}
)

// lastFolderFallback remembers "mi carpeta" in-process when the
// agent has no cerebro dir wired (tests, one-shot CLI).
var (
	lastFolderMu sync.Mutex
	lastFolder   string
)

func isOnboardingIntent(msg string) bool {
	low := normLow(strings.Trim(strings.TrimSpace(msg), " ¿¡?!."))
	// Exact short forms are onboarding; generic "quiero empezar a
	// cultivar cafe" is a farm question, never the 2-minute guide.
	switch low {
	case "quiero empezar", "como empiezo", "por donde empiezo", "no se comandos", "sin comandos", "how do i start", "where do i start", "no commands":
		return true
	}
	ctx := strings.Contains(low, "chase") || strings.Contains(low, "carpeta") || strings.Contains(low, "comandos") || strings.Contains(low, "folder") || strings.Contains(low, "commands")
	for i, re := range onboardingRes {
		if re.MatchString(msg) {
			if i == 1 && !ctx {
				continue
			}
			return true
		}
	}
	return false
}

func wantsFolder(msg string) bool {
	low := normLow(msg)
	return strings.Contains(low, "carpeta") || strings.Contains(low, "folder") ||
		strings.Contains(low, "mis libros") || strings.Contains(low, "my books") ||
		strings.Contains(low, "mi biblioteca") || strings.Contains(low, "my library")
}

// folderPathIn extracts a folder path said in plain words:
// «mi primera carpeta es ~/Libros», «lee la carpeta /ruta»,
// «carpeta "/ruta con espacios"». Returns raw (as said, for query
// cleaning) and expanded absolute-ish path.
func folderPathIn(msg string) (raw, expanded string, ok bool) {
	if m := quotedPathRe.FindStringSubmatch(msg); m != nil && wantsFolder(msg) {
		raw = strings.TrimSpace(m[1])
	} else if m := folderPathRe.FindStringSubmatch(msg); m != nil {
		raw = strings.TrimRight(strings.TrimSpace(m[1]), ".,;:!?)")
	} else if wantsFolder(msg) {
		if m := barePathRe.FindStringSubmatch(msg); m != nil {
			raw = strings.TrimRight(m[1], ".,;:!?)")
		}
	}
	if raw == "" {
		return "", "", false
	}
	expanded = raw
	if strings.HasPrefix(expanded, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			expanded = filepath.Join(h, expanded[2:])
		}
	}
	if abs, err := filepath.Abs(expanded); err == nil && !strings.Contains(expanded, ":\\") {
		expanded = abs
	}
	return raw, expanded, true
}

// folderQueryIn pulls the search topic out of a folder phrase:
// «busca abonado en mi carpeta», «carpeta ~/Libros busca roya»,
// «qué dice sobre fertilización en mis libros».
func folderQueryIn(msg, rawPath string) string {
	s := msg
	if rawPath != "" {
		s = strings.Replace(s, rawPath, " ", 1)
	}
	low := normLow(s)
	for _, p := range []string{"busca ", "buscar ", "encuentra ", "search ", "find ", "que dice sobre ", "que dice de ", "dime sobre ", "hablame de ", "que hay sobre "} {
		if i := strings.Index(low, p); i >= 0 {
			rest := strings.TrimSpace(s[i+len(p):])
			restLow := normLow(rest)
			for _, tail := range []string{" en mi carpeta", " en la carpeta", " en mis libros", " en mi biblioteca", " in my folder", " in my books"} {
				if strings.HasSuffix(restLow, tail) {
					rest = strings.TrimSpace(rest[:len(rest)-len(tail)])
					restLow = normLow(rest)
				}
			}
			rest = strings.Trim(rest, " ¿?¡!.,;:")
			if r := normLow(rest); r == "carpeta" || r == "libros" || r == "mi carpeta" || r == "" {
				return ""
			}
			return rest
		}
	}
	return ""
}

func (a *Agent) folderMemoryPath() string {
	if a.Cerebro == "" {
		return ""
	}
	return filepath.Join(a.Cerebro, ".chase-mi-carpeta.json")
}

func (a *Agent) rememberFolder(dir string) {
	lastFolderMu.Lock()
	lastFolder = dir
	lastFolderMu.Unlock()
	if p := a.folderMemoryPath(); p != "" {
		_ = os.MkdirAll(filepath.Dir(p), 0o700)
		data, _ := json.Marshal(map[string]string{
			"path": dir, "saved_at": time.Now().UTC().Format(time.RFC3339),
		})
		_ = os.WriteFile(p, data, 0o600)
	}
}

func (a *Agent) rememberedFolder() string {
	if p := a.folderMemoryPath(); p != "" {
		if data, err := os.ReadFile(p); err == nil {
			var v struct {
				Path string `json:"path"`
			}
			if json.Unmarshal(data, &v) == nil && v.Path != "" {
				return v.Path
			}
		}
	}
	lastFolderMu.Lock()
	defer lastFolderMu.Unlock()
	return lastFolder
}

func (a *Agent) forgetFolder() {
	lastFolderMu.Lock()
	lastFolder = ""
	lastFolderMu.Unlock()
	if p := a.folderMemoryPath(); p != "" {
		_ = os.Remove(p)
	}
}

func onboardingGuide(remembered string) string {
	if remembered != "" {
		return fmt.Sprintf("🐶 Ya tienes tu primera carpeta: %s\n"+
			"Sin comandos, pregúntame normal, por ejemplo:\n"+
			"• «qué hay en mi carpeta»\n"+
			"• «busca abonado en mi carpeta» (entiendo sinónimos: abonado encuentra fertilización)\n"+
			"• «mi primera carpeta es ~/Otra» si quieres cambiarla, u «olvida mi carpeta» para borrarla de mi memoria.\n"+
			"Todo se lee local, con citas por página/capítulo y 0 tokens de modelo.\n"+declaredLimitsES, remembered)
	}
	return "🐶 Empezamos en 2 minutos, sin comandos y sin slash:\n\n" +
		"Minuto 1 — dime tu primera carpeta en una frase normal, por ejemplo:\n" +
		"«mi primera carpeta es ~/Libros»\n" +
		"(vale una carpeta de libros o documentos: PDF, EPUB, DOCX, ODT, MD, TXT, CSV, XLSX…; la leo recursiva, local, y nada sube a internet).\n\n" +
		"Minuto 2 — pregúntame normal sobre ella, por ejemplo:\n" +
		"«busca abonado en mi carpeta» o «qué hay en mi carpeta».\n" +
		"Te respondo con citas (archivo y página/capítulo/hoja), entiendo sinónimos comunes (abonado → fertilización) y cuesta 0 tokens.\n\n" +
		"Si un PDF está escaneado te lo declaro (no invento texto ni hago OCR) y si un archivo falla, el resto sí se indexa y te digo cuál falló. " +
		"El índice queda dentro de tu carpeta (.chase-library.json + memoria semántica .chase-library-semantic.bin); si tu carpeta es de solo lectura, lo guardo fuera, en mi carpeta de estado. Así la segunda vez no releo todo.\n\n" + declaredLimitsES
}

func onboardingGuideEN(remembered string) string {
	if remembered != "" {
		return fmt.Sprintf("🐶 Your first folder is already set: %s\n"+
			"No commands — just ask, e.g. «what is in my folder» or «search fertilizer in my folder» "+
			"(I understand common synonyms). Say «my first folder is ~/Other» to change it, or «forget my folder». "+
			"Everything is read locally, with page/chapter citations, at 0 model tokens.\n"+declaredLimitsEN, remembered)
	}
	return "🐶 We start in 2 minutes, no commands and no slashes:\n\n" +
		"Minute 1 — tell me your first folder in a plain sentence, e.g.:\n" +
		"«my first folder is ~/Books»\n" +
		"(PDF, EPUB, DOCX, ODT, MD, TXT, CSV, XLSX…; read recursively and locally, nothing is uploaded).\n\n" +
		"Minute 2 — ask about it in plain words, e.g.:\n" +
		"«search fertilizer in my folder» or «what is in my folder».\n" +
		"I answer with citations (file and page/chapter/sheet), understand common synonyms, at 0 tokens. " +
		"Scanned PDFs are declared, never invented; a broken file never blocks the rest. " +
		"The index lives inside your folder, so the second time is fast.\n\n" + declaredLimitsEN
}

func looksEnglish(msg string) bool {
	low := " " + normLow(msg) + " "
	for _, w := range []string{" folder ", " books ", " start ", " search ", " first ", " my ", " how "} {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

// exampleQuestions builds copyable next questions from real titles,
// so minute 2 never starts from a blank page.
func exampleQuestions(lib *library.Library) []string {
	var out []string
	for _, d := range lib.Documents {
		if len(out) >= 3 {
			break
		}
		if len(d.Chunks) == 0 || strings.TrimSpace(d.Title) == "" {
			continue
		}
		title := strings.TrimSpace(d.Title)
		if r := []rune(title); len(r) > 60 {
			title = string(r[:60])
		}
		out = append(out, fmt.Sprintf("«busca %s en mi carpeta»", title))
	}
	out = append(out, "«qué hay en mi carpeta»")
	return out
}

// folderAnswer is the whole first-folder door: guide, index, hybrid
// search and remembered folder, all deterministic (0 tokens).
func (a *Agent) folderAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if strings.Contains(low, "olvida mi carpeta") || strings.Contains(low, "forget my folder") {
		a.forgetFolder()
		return det("🐶 Listo, olvidé tu carpeta. Tus archivos y su índice no se tocaron; cuando quieras, dime «mi primera carpeta es ~/Libros».", "onboarding")
	}
	// Never index as a side effect of a destructive or generic
	// sentence: "borra la carpeta /x" and "qué es una carpeta" are
	// not onboarding (permission/other routes decide those).
	for _, verb := range []string{"borra", "elimina", "mueve", "renombra", "delete", "remove", "que es una carpeta", "qué es una carpeta", "what is a folder"} {
		if strings.Contains(low, verb) {
			return Reply{}, false
		}
	}
	if regexp.MustCompile(`(?i)\b(descargas|downloads|documentos|documents|escritorio|desktop)\b`).MatchString(low) && !strings.Contains(low, "primera carpeta") {
		return Reply{}, false
	}
	onboarding := isOnboardingIntent(msg)
	raw, dir, hasPath := folderPathIn(msg)
	action := onboarding
	for _, w := range []string{"lee", "leer", "busca", "buscar", "indexa", "revisa", "abre", "carga", "usa ", "que hay", "qué hay", "mi carpeta", "mis libros", "mi biblioteca", "carpeta es", "folder is", "my folder", "my books", "read", "search", "primera", "first"} {
		if strings.Contains(low, w) {
			action = true
			break
		}
	}
	if !action || (!hasPath && !onboarding && !wantsFolder(msg)) {
		return Reply{}, false
	}
	if !hasPath {
		if remembered := a.rememberedFolder(); remembered != "" && wantsFolder(msg) && !onboarding {
			dir, hasPath = remembered, true
		} else {
			remembered := ""
			if onboarding {
				remembered = a.rememberedFolder()
			}
			if looksEnglish(msg) {
				return det(onboardingGuideEN(remembered), "onboarding")
			}
			return det(onboardingGuide(remembered), "onboarding")
		}
	}
	info, err := os.Stat(dir)
	if err != nil {
		return det(fmt.Sprintf("📚 No encontré la carpeta %s. Revisa la ruta y dímela normal, por ejemplo: «mi primera carpeta es ~/Libros». No guardé nada.", dir), "onboarding")
	}
	if !info.IsDir() {
		return det(fmt.Sprintf("📚 %s es un archivo, no una carpeta. Para un libro suelto dime «busca <tema> en %s»; para la biblioteca completa, «mi primera carpeta es <carpeta>».", dir, filepath.Base(dir)), "onboarding")
	}
	previous := a.rememberedFolder()
	lib, rep, err := library.Ensure(dir)
	if err != nil {
		return det("📚 No pude leer la carpeta: "+err.Error(), "library")
	}
	a.rememberFolder(dir)
	query := folderQueryIn(msg, raw)
	firstTime := onboarding || previous != dir || (rep != nil && rep.RebuiltIndex)
	// A follow-up question gets the answer, not the whole ficha
	// again; the ficha is for minute 1 and "qué hay en mi carpeta".
	text := ""
	if query == "" || firstTime {
		text = lib.Ficha()
		if rep != nil && rep.ErrorFiles > 0 {
			text += fmt.Sprintf("\n⚠️ %d archivos con error, el resto sí se leyó.", rep.ErrorFiles)
		}
	}
	if q := query; q != "" {
		hits := lib.SearchHybrid(q, 6, 2)
		if len(hits) == 0 {
			if text != "" {
				text += "\n"
			}
			text += fmt.Sprintf("🔎 No encontré «%s» en tu carpeta (ni por palabra ni por sinónimo). No te invento una respuesta: prueba otra palabra o «qué hay en mi carpeta».", q)
		} else if text == "" {
			text = library.FormatHits(hits)
		} else {
			text += "\n" + library.FormatHits(hits)
		}
		if stats, serr := lib.EnsureSemantic(); serr == nil && stats.Chunks > 0 {
			how := "creada ahora"
			if stats.Reused {
				how = "reutilizada, sin releer la carpeta pesada"
			}
			size := fmt.Sprintf("%d bytes", stats.Bytes)
			if stats.Bytes >= 1024 {
				size = fmt.Sprintf("%d KB", stats.Bytes/1024)
			}
			text += fmt.Sprintf("\n🧠 Memoria semántica local: %d/%d fragmentos, %s, %s, 0 tokens.",
				stats.Indexed, stats.Chunks, how, size)
			if stats.Truncated {
				text += " Ojo: la carpeta supera el tope semántico; el resto sigue buscable por palabra exacta."
			}
		}
	}
	if firstTime {
		text += "\n\n🐶 Ya quedó tu primera carpeta. Sin comandos, sigue así:"
		for _, ex := range exampleQuestions(lib) {
			text += "\n• " + ex
		}
		if rep != nil && rep.IndexFallback {
			text += "\nTu carpeta es de solo lectura, así que el índice quedó fuera de ella, en mi carpeta de estado (" + rep.IndexPath + "), y se reutiliza: la segunda vez no releo todo, y nada sube a internet."
		} else {
			text += "\nEl índice vive dentro de tu carpeta y se reutiliza: la segunda vez no releo todo, y nada sube a internet."
		}
	}
	return det(text, "library")
}

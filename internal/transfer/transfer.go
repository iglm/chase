// Package transfer genera el bloque /context-transfer de Chase:
// transferencia anti-degradación semántica en 6 puntos fijos, a
// 0 tokens, solo biblioteca estándar. El bloque se arma ÚNICAMENTE
// desde estado real (meta, plan, sesión, nota del dueño): lo que no
// consta se marca «pendiente / no verificado», nunca se inventa.
// Rutas, URLs y hashes se conservan literales; los posibles secretos
// se enmascaran antes de renderizar (se nombra el tipo, jamás el
// valor). Salida acotada a MaxRunes con truncamiento declarado.
package transfer

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

// MaxRunes es el tope de entrada/salida en chat que respeta Chase.
const MaxRunes = 8000

// Pendiente es la marca explícita de dato que no consta.
const Pendiente = "pendiente / no verificado"

// Block es el handoff estructurado de 6 puntos.
type Block struct {
	Objetivo    string   // 1) objetivo principal y metas
	Hechas      []string // 2a) tareas hechas (verificadas)
	Pendientes  []string // 2b) tareas pendientes
	Personas    []string // 3) personas / agentes y su rol
	Decisiones  []string // 4) decisiones tomadas y por qué
	Referencias []string // 5) links y archivos (literales)
	Siguiente   string   // 6) siguiente paso exacto
}

// Input es el estado real del que se arma el bloque. Todo campo
// vacío se declara pendiente; nada se rellena por imaginación.
type Input struct {
	Objetivo    string
	Hechas      []string
	Pendientes  []string
	Personas    []string
	Decisiones  []string
	Referencias []string
	Siguiente   string
	Nota        string // nota literal del dueño, va a Decisiones si existe
}

// Build normaliza la entrada sin inventar: recorta espacios, quita
// vacíos y duplicados exactos conservando el orden y el texto literal.
func Build(in Input) Block {
	b := Block{
		Objetivo:    strings.TrimSpace(in.Objetivo),
		Hechas:      cleanList(in.Hechas),
		Pendientes:  cleanList(in.Pendientes),
		Personas:    cleanList(in.Personas),
		Decisiones:  cleanList(in.Decisiones),
		Referencias: cleanList(in.Referencias),
		Siguiente:   strings.TrimSpace(in.Siguiente),
	}
	if n := strings.TrimSpace(in.Nota); n != "" {
		b.Decisiones = cleanList(append(b.Decisiones, "Nota del dueño (literal): "+n))
	}
	return b
}

func cleanList(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it == "" || seen[it] {
			continue
		}
		seen[it] = true
		out = append(out, it)
	}
	return out
}

var (
	// Posibles secretos: se enmascara el valor, se conserva el tipo.
	reSecretKV = regexp.MustCompile(`(?i)\b(api[_-]?key|token|secret|password|passwd|clave|authorization)\b\s*[:=]\s*\S+`)
	reBearer   = regexp.MustCompile(`(?i)\bbearer\s+\S+`)
	reLongHex  = regexp.MustCompile(`\b[0-9a-fA-F]{40,}\b`) // tokens largos, no hashes sha256 de 64 con etiqueta
)

// Redact enmascara posibles secretos sin tocar rutas/URLs/hashes
// etiquetados: una línea «sha256: <64 hex>  ruta» se conserva literal
// porque es evidencia, no credencial.
func Redact(s string) string {
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		if strings.Contains(strings.ToLower(ln), "sha256:") {
			continue
		}
		ln = reBearer.ReplaceAllString(ln, "Bearer [enmascarado]")
		ln = reSecretKV.ReplaceAllString(ln, "$1=[enmascarado]")
		ln = reLongHex.ReplaceAllString(ln, "[enmascarado]")
		lines[i] = ln
	}
	return strings.Join(lines, "\n")
}

// Render produce el bloque listo para pegar en un chat nuevo o en un
// encargo. Siempre trae los 6 puntos; lo que falta va marcado como
// pendiente. Si excede MaxRunes, trunca declarando el recorte y
// conserva el punto 6 (siguiente paso) íntegro al final.
func (b Block) Render() string {
	sec := func(title string, items []string) string {
		var sb strings.Builder
		sb.WriteString(title + "\n")
		if len(items) == 0 {
			sb.WriteString("- " + Pendiente + "\n")
		}
		for _, it := range items {
			sb.WriteString("- " + it + "\n")
		}
		return sb.String()
	}
	objetivo := b.Objetivo
	if objetivo == "" {
		objetivo = Pendiente
	}
	siguiente := b.Siguiente
	if siguiente == "" {
		siguiente = Pendiente + ": definir el siguiente paso exacto antes de ejecutar"
	}
	head := "# /context-transfer — handoff anti-degradación (0 tokens, sin invenciones)\n" +
		"Regla para quien lo recibe: lo marcado «" + Pendiente + "» no consta; no lo rellenes, verifícalo o pregúntalo. Rutas/URLs/hashes van literales.\n\n" +
		"## 1) Objetivo principal y metas\n- " + objetivo + "\n\n" +
		"## 2) Tareas hechas y pendientes\nHechas (verificadas):\n"
	if len(b.Hechas) == 0 {
		head += "- " + Pendiente + "\n"
	}
	for _, h := range b.Hechas {
		head += "- " + h + "\n"
	}
	head += "Pendientes:\n"
	if len(b.Pendientes) == 0 {
		head += "- " + Pendiente + "\n"
	}
	for _, p := range b.Pendientes {
		head += "- " + p + "\n"
	}
	head += "\n" + sec("## 3) Personas / agentes y su rol", b.Personas) + "\n" +
		sec("## 4) Decisiones tomadas y por qué", b.Decisiones) + "\n" +
		sec("## 5) Links y archivos mencionados (literales)", b.Referencias) + "\n"
	tail := "## 6) Siguiente paso exacto\n- " + siguiente + "\n"
	out := Redact(head + tail)
	if utf8.RuneCountInString(out) <= MaxRunes {
		return out
	}
	// Truncamiento seguro: recorta el cuerpo, declara el recorte y
	// conserva íntegro el punto 6.
	tailR := Redact(tail)
	aviso := "\n[truncado a " + fmt.Sprint(MaxRunes) + " runas: el cuerpo excedía el tope de chat; el punto 6 va íntegro]\n\n"
	room := MaxRunes - utf8.RuneCountInString(tailR) - utf8.RuneCountInString(aviso)
	if room < 0 {
		room = 0
	}
	body := []rune(Redact(head))
	if len(body) > room {
		body = body[:room]
	}
	return string(body) + aviso + tailR
}

// ValidatePath exige que path quede dentro de root tras Clean +
// EvalSymlinks (perímetro de rutas de Chase). Sin raíz o con escape
// por «..» o symlink, falla cerrado. Devuelve la ruta resuelta.
func ValidatePath(root, path string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", fmt.Errorf("transfer: sin raíz autorizada, ruta denegada")
	}
	rootAbs, err := filepath.EvalSymlinks(filepath.Clean(root))
	if err != nil {
		return "", fmt.Errorf("transfer: raíz no resoluble: %w", err)
	}
	target := path
	if !filepath.IsAbs(target) {
		target = filepath.Join(rootAbs, target)
	}
	target = filepath.Clean(target)
	if resolved, err := filepath.EvalSymlinks(target); err == nil {
		target = resolved
	} else {
		// Destino aún inexistente: resuelve el padre existente más cercano.
		parent := target
		for {
			p := filepath.Dir(parent)
			if p == parent {
				break
			}
			parent = p
			if resolved, err := filepath.EvalSymlinks(parent); err == nil {
				rel, rerr := filepath.Rel(parent, target)
				if rerr != nil {
					return "", fmt.Errorf("transfer: ruta no resoluble")
				}
				target = filepath.Join(resolved, rel)
				break
			}
		}
	}
	rel, err := filepath.Rel(rootAbs, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("transfer: ruta fuera del perímetro autorizado")
	}
	return target, nil
}

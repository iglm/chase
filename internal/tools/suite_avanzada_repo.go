package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/pdfread"
)

// safePath exige raíz autorizada y resuelve dentro de ella.
func safePath(root, p string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", fmt.Errorf("denegado: no hay carpeta autorizada configurada para leer archivos")
	}
	p = strings.TrimSpace(p)
	if p == "" {
		p = "."
	}
	return ResolveSafePath(root, p)
}

const (
	maxWalkFiles = 5000
	maxScanFiles = 2000
	maxScanBytes = 512 * 1024
)

var skipDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true, "__pycache__": true, ".venv": true}

// walkSafe recorre dir (ya resuelto dentro de la raíz) sin seguir
// enlaces simbólicos a directorios y con tope de archivos.
func walkSafe(dir string, fn func(path string, info os.FileInfo) error) (int, bool, error) {
	count := 0
	truncated := false
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != dir && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil // nunca seguir enlaces: podrían escapar de la raíz
		}
		count++
		if count > maxWalkFiles {
			truncated = true
			return filepath.SkipAll
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		return fn(path, info)
	})
	return count, truncated, err
}

func relTo(base, path string) string {
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return filepath.Base(path)
	}
	return rel
}

// --- PDF ------------------------------------------------------------------

func advDiagnosePDF(payload, root string) (string, error) {
	safe, err := safePath(root, payload)
	if err != nil {
		return "", err
	}
	info, ierr := pdfread.Inspect(safe)
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Diagnóstico PDF «%s»:\n", filepath.Base(safe))
	fmt.Fprintf(&b, "• %s\n", info.Ficha())
	fmt.Fprintf(&b, "• Páginas estimadas: %d · tamaño: %d bytes · texto en sondeo: %d bytes.\n", info.Pages, info.SizeBytes, info.TextBytes)
	fmt.Fprintf(&b, "• Texto extraíble: %s · parece escaneado: %s · cifrado: %s.\n",
		siNo(info.HasText), siNo(info.LooksScanned), siNo(info.Encrypted))
	if ierr != nil {
		fmt.Fprintf(&b, "• Advertencia del lector: %s\n", ierr.Error())
	}
	if info.LooksScanned || !info.HasText {
		b.WriteString("• Sin OCR en esta herramienta: no invento el texto de un escaneado.\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func siNo(v bool) string {
	if v {
		return "sí"
	}
	return "no"
}

func advSearchPDF(payload, root string) (string, error) {
	parts := strings.SplitN(payload, "|", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("formato: buscar-en-pdf: término | ruta.pdf")
	}
	term, path := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	if strings.HasSuffix(strings.ToLower(term), ".pdf") && !strings.HasSuffix(strings.ToLower(path), ".pdf") {
		term, path = path, term
	}
	if term == "" || path == "" {
		return "", fmt.Errorf("faltan término o ruta del PDF")
	}
	safe, err := safePath(root, path)
	if err != nil {
		return "", err
	}
	doc, err := pdfread.Open(safe)
	if err != nil {
		return "", err
	}
	if !doc.Info().HasText {
		return fmt.Sprintf("Resultado — «%s» no tiene texto extraíble (escaneado o cifrado declarado); no invento coincidencias de «%s».",
			filepath.Base(safe), term), nil
	}
	hits := doc.Search(term, 5)
	if len(hits) == 0 {
		return fmt.Sprintf("Resultado — No encontré «%s» en «%s» (%d páginas). No te invento una cita.",
			term, filepath.Base(safe), doc.PageCount()), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — «%s» en «%s»: %d fragmento(s) citado(s).\n", term, filepath.Base(safe), len(hits))
	for _, h := range hits {
		snip := strings.Join(strings.Fields(h.Chunk.Text), " ")
		if r := []rune(snip); len(r) > 280 {
			snip = string(r[:280]) + "…"
		}
		fmt.Fprintf(&b, "• p. %d: %s\n", h.Chunk.Page, snip)
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

var multiSpace = regexp.MustCompile(`\s{2,}|\t|\|`)

func advTablesPDF(payload, root string) (string, error) {
	safe, err := safePath(root, payload)
	if err != nil {
		return "", err
	}
	doc, err := pdfread.Open(safe)
	if err != nil {
		return "", err
	}
	if !doc.Info().HasText {
		return fmt.Sprintf("Resultado — «%s» no tiene texto extraíble; sin OCR no extraigo tablas de un escaneado.", filepath.Base(safe)), nil
	}
	type row struct {
		page  int
		cells []string
	}
	var rows []row
	for p := 1; p <= doc.PageCount(); p++ {
		text, terr := doc.PageText(p)
		if terr != nil {
			continue
		}
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			cells := multiSpace.Split(line, -1)
			if len(cells) < 3 {
				// El texto extraído puede colapsar columnas a un espacio:
				// acepta campos por espacio si casi todo es numérico.
				cells = strings.Fields(line)
			}
			var clean []string
			nums := 0
			for _, c := range cells {
				c = strings.TrimSpace(c)
				if c == "" {
					continue
				}
				clean = append(clean, c)
				if _, err := ParseFlexibleNumber(c); err == nil {
					nums++
				}
			}
			if len(clean) >= 3 && nums >= 2 && nums >= len(clean)-1 {
				rows = append(rows, row{p, clean})
			}
		}
	}
	if len(rows) == 0 {
		return fmt.Sprintf("Resultado — No detecté filas tabulares heurísticas en «%s». La extracción es heurística sobre texto, no maquetación garantizada.", filepath.Base(safe)), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Filas tabulares heurísticas en «%s»: %d (heurística sobre texto extraído; verifica contra el PDF).\n", filepath.Base(safe), len(rows))
	shown := rows
	if len(shown) > 40 {
		shown = shown[:40]
	}
	for _, r := range shown {
		fmt.Fprintf(&b, "• p. %d: %s\n", r.page, strings.Join(r.cells, " | "))
	}
	if len(rows) > len(shown) {
		fmt.Fprintf(&b, "• … y %d filas más.\n", len(rows)-len(shown))
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// --- repos ----------------------------------------------------------------

func advRepoMap(payload, root string) (string, error) {
	safe, err := safePath(root, payload)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(safe)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("la ruta no es un directorio")
	}
	exts := map[string]int{}
	topDirs := map[string]int{}
	var total int64
	keyFiles := []string{"README.md", "README.en.md", "README.es.md", "LICENSE", "go.mod", "package.json", "Cargo.toml", "pyproject.toml", "AGENTS.md", "CONTRIBUTING.md", ".gitignore"}
	present := map[string]bool{}
	for _, k := range keyFiles {
		if _, err := os.Stat(filepath.Join(safe, k)); err == nil {
			present[k] = true
		}
	}
	count, truncated, err := walkSafe(safe, func(path string, fi os.FileInfo) error {
		total += fi.Size()
		ext := strings.ToLower(filepath.Ext(path))
		if ext == "" {
			ext = "(sin extensión)"
		}
		exts[ext]++
		rel := relTo(safe, path)
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) > 1 {
			topDirs[parts[0]]++
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	top := func(m map[string]int, n int) string {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if m[keys[i]] != m[keys[j]] {
				return m[keys[i]] > m[keys[j]]
			}
			return keys[i] < keys[j]
		})
		var out []string
		for _, k := range capList(keys, n) {
			if strings.HasPrefix(k, "…") {
				out = append(out, k)
			} else {
				out = append(out, fmt.Sprintf("%s: %d", k, m[k]))
			}
		}
		return joinOrNone(out)
	}
	var presentList []string
	for _, k := range keyFiles {
		if present[k] {
			presentList = append(presentList, k)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Mapa de repo «%s»: %d archivos, %d bytes", filepath.Base(safe), count, total)
	if truncated {
		fmt.Fprintf(&b, " (recorrido acotado a %d archivos; hay más)", maxWalkFiles)
	}
	b.WriteString(".\n")
	fmt.Fprintf(&b, "• Extensiones principales: %s\n", top(exts, 12))
	fmt.Fprintf(&b, "• Carpetas principales: %s\n", top(topDirs, 12))
	fmt.Fprintf(&b, "• Archivos clave presentes: %s\n", joinOrNone(presentList))
	return strings.TrimRight(b.String(), "\n"), nil
}

var ruleKeywords = []string{"debe", "nunca", "siempre", "prohibid", "obligatori", "must", "never", "always", "do not", "don't"}

func advRepoRules(payload, root string) (string, error) {
	safe, err := safePath(root, payload)
	if err != nil {
		return "", err
	}
	var rules []string
	seen := map[string]bool{}
	scanned := 0
	_, _, err = walkSafe(safe, func(path string, fi os.FileInfo) error {
		if scanned >= maxScanFiles || len(rules) >= 40 {
			return nil
		}
		base := filepath.Base(path)
		rel := relTo(safe, path)
		isDoc := strings.HasSuffix(strings.ToLower(base), ".md") &&
			(base == "AGENTS.md" || base == "README.md" || base == "README.en.md" || base == "README.es.md" ||
				base == "CONTRIBUTING.md" || strings.HasPrefix(rel, "docs"+string(filepath.Separator)))
		if !isDoc || fi.Size() > maxScanBytes {
			return nil
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		scanned++
		for i, line := range strings.Split(string(data), "\n") {
			l := strings.TrimSpace(strings.TrimLeft(line, "-*•0123456789. "))
			if len([]rune(l)) < 12 || len([]rune(l)) > 300 {
				continue
			}
			fl := fold(l)
			for _, kw := range ruleKeywords {
				if strings.Contains(fl, kw) {
					key := fold(l)
					if !seen[key] {
						seen[key] = true
						rules = append(rules, fmt.Sprintf("%s:%d — %s", rel, i+1, l))
					}
					break
				}
			}
			if len(rules) >= 40 {
				break
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(rules) == 0 {
		return fmt.Sprintf("Resultado — No encontré reglas declaradas (debe/nunca/siempre/prohibido/must/never) en %d documento(s) revisados. No invento reglas.", scanned), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Reglas declaradas del repo: %d en %d documento(s) revisados.\n", len(rules), scanned)
	for _, r := range rules {
		fmt.Fprintf(&b, "• %s\n", r)
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func advIdeaPlan(idea string) string {
	idea = strings.TrimSpace(idea)
	if idea == "" {
		return "Error en `idea-a-plan-repo`: describe la idea en una frase."
	}
	f := fold(idea)
	size, steps := "S", []string{
		"Confirmar alcance y criterio de cierre verificable.",
		"Implementar el cambio mínimo en el paquete dueño, sin dependencias nuevas sin puerta de licencia.",
		"Agregar pruebas unitarias y de borde; correr go vet y go test ./...",
		"Actualizar documentación bilingüe ES/EN en el mismo cambio.",
		"Commit único con evidencia; desplegar solo por versión estable si toca binario.",
	}
	areas := []string{"paquete dueño en internal/"}
	risks := []string{"colisión de router/intención", "romper compatibilidad de datos guardados"}
	if strings.ContainsAny(f, " ") && (strings.Contains(f, "excel") || strings.Contains(f, "tabla") || strings.Contains(f, "csv") || strings.Contains(f, "pdf") || strings.Contains(f, "documento")) {
		size = "M"
		areas = append(areas, "internal/tools", "internal/office o internal/pdfread según formato")
		risks = append(risks, "formatos numéricos ambiguos 1.234 vs 1,234", "archivos grandes: límites duros antes de leer")
	}
	if strings.Contains(f, "android") || strings.Contains(f, "apk") || strings.Contains(f, "whatsapp") || strings.Contains(f, "telegram") || strings.Contains(f, "servidor") || strings.Contains(f, "migra") {
		size = "L"
		areas = append(areas, "canal/plataforma afectada y su despliegue")
		risks = append(risks, "prueba en dispositivo/entorno real pendiente", "actualización de clientes por /update")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Plan determinista (tamaño %s) para: %s\n", size, idea)
	b.WriteString("• Objetivo verificable: la idea funciona con pruebas verdes y evidencia, sin quemar tokens en lo local.\n")
	for i, s := range steps {
		fmt.Fprintf(&b, "%d. %s\n", i+1, s)
	}
	fmt.Fprintf(&b, "• Áreas probables: %s.\n", strings.Join(areas, "; "))
	fmt.Fprintf(&b, "• Riesgos a vigilar: %s.\n", strings.Join(risks, "; "))
	b.WriteString("• Cierre: productor ≠ verificador; nada se anuncia hecho sin salida real de pruebas.")
	return b.String()
}

func advImpact(payload string) string {
	var files []string
	for _, l := range strings.Split(payload, "\n") {
		if l = strings.TrimSpace(strings.TrimLeft(l, "-* ")); l != "" {
			files = append(files, l)
		}
	}
	if len(files) == 0 {
		return "Error en `impacto-aplicacion`: lista los archivos cambiados, uno por línea."
	}
	areas := map[string]int{}
	risk := "bajo"
	var tests []string
	addTest := func(t string) {
		for _, x := range tests {
			if x == t {
				return
			}
		}
		tests = append(tests, t)
	}
	for _, file := range files {
		f := fold(file)
		switch {
		case strings.HasPrefix(f, "docs/") || strings.HasSuffix(f, ".md"):
			areas["documentación"]++
			addTest("verificar par bilingüe ES/EN y enlaces")
		case strings.HasPrefix(f, "android/"):
			areas["Android/APK"]++
			risk = "alto"
			addTest("CI Android + prueba en teléfono real antes de anunciar")
		case strings.Contains(f, "internal/agent") || strings.Contains(f, "internal/router"):
			areas["núcleo/router"]++
			risk = "alto"
			addTest("go test ./... completo + batería de no-secuestro conversacional")
		case strings.Contains(f, "internal/tools"):
			areas["herramientas locales"]++
			if risk == "bajo" {
				risk = "medio"
			}
			addTest("go test ./internal/tools/ + casos de borde y formato colombiano")
		case strings.Contains(f, "_test.go"):
			areas["pruebas"]++
			addTest("go test del paquete tocado")
		case strings.Contains(f, "go.mod") || strings.Contains(f, "go.sum"):
			areas["dependencias"]++
			risk = "alto"
			addTest("puerta de licencia de la dependencia nueva")
		default:
			areas["otros"]++
			addTest("go vet ./... y go test ./...")
		}
	}
	keys := make([]string, 0, len(areas))
	for k := range areas {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s: %d", k, areas[k]))
	}
	return fmt.Sprintf("Resultado — Impacto de aplicación: %d archivo(s), riesgo %s.\n• Áreas: %s.\n• Pruebas sugeridas: %s.",
		len(files), risk, strings.Join(parts, "; "), strings.Join(tests, "; "))
}

var secretPatterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"clave privada PEM", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"token GitHub", regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b|github_pat_[A-Za-z0-9_]{20,}`)},
	{"clave AWS", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"token tipo sk-", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`)},
	{"token Slack", regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`)},
	{"asignación de secreto", regexp.MustCompile(`(?i)\b(api[_-]?key|secret|password|passwd|token)\b\s*[:=]\s*['"][^'"]{8,}['"]`)},
}

func advReadmeSecrets(payload, root string) (string, error) {
	safe, err := safePath(root, payload)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(safe)
	if err != nil {
		return "", err
	}
	dir := safe
	if !info.IsDir() {
		dir = filepath.Dir(safe)
	}
	var b strings.Builder
	b.WriteString("Resultado — Auditoría README y secretos (valores nunca mostrados):\n")
	readme := filepath.Join(dir, "README.md")
	data, rerr := os.ReadFile(readme)
	if rerr != nil {
		b.WriteString("• README.md: no encontrado.\n")
	} else {
		text := string(data)
		_, enErr := os.Stat(filepath.Join(dir, "README.en.md"))
		_, esErr := os.Stat(filepath.Join(dir, "README.es.md"))
		fmt.Fprintf(&b, "• README.md: %d bytes · par bilingüe: %s.\n", len(data),
			siNo(enErr == nil || esErr == nil))
		for _, sec := range []struct{ name, needle string }{
			{"instalación", "instal"}, {"uso/ejemplos", "uso"}, {"licencia", "licencia"},
		} {
			found := strings.Contains(fold(text), sec.needle) || (sec.name == "licencia" && strings.Contains(fold(text), "license"))
			fmt.Fprintf(&b, "• Sección %s en README: %s.\n", sec.name, siNo(found))
		}
	}
	var findings []string
	scanned := 0
	_, _, err = walkSafe(dir, func(path string, fi os.FileInfo) error {
		if scanned >= maxScanFiles || fi.Size() > maxScanBytes {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif", ".pdf", ".zip", ".apk", ".so", ".bin", ".ico", ".woff", ".woff2":
			return nil
		}
		content, rerr := os.ReadFile(path)
		if rerr != nil || strings.ContainsRune(string(content), '\x00') {
			return nil
		}
		scanned++
		for i, line := range strings.Split(string(content), "\n") {
			for _, sp := range secretPatterns {
				if sp.re.MatchString(line) {
					findings = append(findings, fmt.Sprintf("%s:%d — %s (valor oculto)", relTo(dir, path), i+1, sp.kind))
					break
				}
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&b, "• Archivos de texto escaneados: %d · posibles secretos: %d.\n", scanned, len(findings))
	for _, f := range capList(findings, 30) {
		fmt.Fprintf(&b, "  - %s\n", f)
	}
	if len(findings) > 0 {
		b.WriteString("• Acción: rotar lo expuesto y sacarlo del repo; esta auditoría no muestra valores.\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func advBrainsSync(payload, root string) (string, error) {
	safe, err := safePath(root, payload)
	if err != nil {
		return "", err
	}
	md := map[string]bool{}
	var total int64
	var newest time.Time
	count := 0
	_, truncated, err := walkSafe(safe, func(path string, fi os.FileInfo) error {
		if !strings.HasSuffix(strings.ToLower(path), ".md") {
			return nil
		}
		count++
		total += fi.Size()
		if fi.ModTime().After(newest) {
			newest = fi.ModTime()
		}
		md[relTo(safe, path)] = true
		return nil
	})
	if err != nil {
		return "", err
	}
	var orphans []string
	pairs := 0
	for rel := range md {
		switch {
		case strings.HasSuffix(rel, ".en.md"):
			base := strings.TrimSuffix(rel, ".en.md") + ".md"
			if md[base] {
				pairs++
			} else {
				orphans = append(orphans, rel+" (sin base ES)")
			}
		case strings.HasSuffix(rel, ".es.md"):
			base := strings.TrimSuffix(rel, ".es.md") + ".md"
			if !md[base] {
				orphans = append(orphans, rel+" (sin base)")
			}
		default:
			en := strings.TrimSuffix(rel, ".md") + ".en.md"
			es := strings.TrimSuffix(rel, ".md") + ".es.md"
			if !md[en] && !md[es] {
				orphans = append(orphans, rel+" (sin par EN)")
			}
		}
	}
	sort.Strings(orphans)
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Sincronía documental (solo metadatos, sin leer contenido): %d Markdown, %d bytes, %d pares ES/EN completos",
		count, total, pairs)
	if truncated {
		b.WriteString(", recorrido acotado")
	}
	b.WriteString(".\n")
	if !newest.IsZero() {
		fmt.Fprintf(&b, "• Modificación más reciente: %s.\n", newest.Format("2006-01-02 15:04"))
	}
	fmt.Fprintf(&b, "• Huérfanos sin par (%d): %s\n", len(orphans), joinOrNone(capList(orphans, 20)))
	return strings.TrimRight(b.String(), "\n"), nil
}

func advStack(req string) string {
	f := fold(req)
	type cand struct {
		name  string
		score int
		why   []string
	}
	cands := []*cand{
		{name: "Go", why: []string{"binario único estático, compilación cruzada y biblioteca estándar amplia"}},
		{name: "Rust", why: []string{"máximo rendimiento y seguridad de memoria en piezas críticas"}},
		{name: "Python", why: []string{"datos/ML y prototipado rápido con ecosistema enorme"}},
		{name: "TypeScript/Node", why: []string{"web y APIs con ecosistema npm"}},
		{name: "Bash + herramientas Ubuntu", why: []string{"pegamento del sistema sin compilar nada"}},
	}
	add := func(name string, pts int, why string) {
		for _, c := range cands {
			if c.name == name {
				c.score += pts
				c.why = append(c.why, why)
			}
		}
	}
	if strings.Contains(f, "binario") || strings.Contains(f, "offline") || strings.Contains(f, "android") || strings.Contains(f, "cli") || strings.Contains(f, "agente") {
		add("Go", 3, "encaja con binario/offline/Android/CLI sin intérprete")
	}
	if strings.Contains(f, "kernel") || strings.Contains(f, "rendimiento extremo") || strings.Contains(f, "memoria") {
		add("Rust", 3, "pieza crítica de rendimiento/memoria")
	}
	if strings.Contains(f, "datos") || strings.Contains(f, "machine learning") || strings.Contains(f, " ml") || strings.Contains(f, "pandas") || strings.Contains(f, "ciencia") {
		add("Python", 3, "ecosistema de datos/ciencia")
	}
	if strings.Contains(f, "web") || strings.Contains(f, "frontend") || strings.Contains(f, "api rest") {
		add("TypeScript/Node", 2, "web/API con tipado")
		add("Go", 1, "también sirve API en binario único")
	}
	if strings.Contains(f, "script") || strings.Contains(f, "automatizar ubuntu") || strings.Contains(f, "cron") {
		add("Bash + herramientas Ubuntu", 2, "automatización del sistema")
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].name < cands[j].name
	})
	var b strings.Builder
	b.WriteString("Resultado — Selector de stack Ubuntu (determinista):\n")
	for i, c := range cands {
		fmt.Fprintf(&b, "%d. %s (%d pts): %s.\n", i+1, c.name, c.score, strings.Join(c.why, "; "))
	}
	fmt.Fprintf(&b, "• Recomendación: %s para lo pedido; otra pieza solo si un requisito concreto la exige.", cands[0].name)
	return b.String()
}

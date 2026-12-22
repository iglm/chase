// Package compresion es la cosecha de rendimiento de Chase
// (no confundir con internal/utilidades/compresion, que es
// ZIP/TAR/GZIP de archivos: esto comprime salidas para el
// contexto del modelo, no archivos).
// (Lucas, 2026-12-22), ideas propias en Go con solo biblioteca
// estándar, contrastadas contra lo que Chase ya tenía (techo de
// salida de herramienta, poda de observaciones, compactación y
// TOON) para no duplicar:
//
//   - RTK (rtk-ai/rtk, compresor Apache-2.0; su proxy BUSL-1.1 no
//     se adopta): compresión determinista de salida de comandos
//     por familia (tests, git, logs, builds) antes de pasarla al
//     modelo. Su propio README advierte que menos salida no es
//     proporcionalmente menos costo y estima tokens como
//     bytes/4; aquí se mide en bytes y la estimación se declara.
//   - Headroom (headroomlabs-ai): compresión de salidas de
//     herramientas, JSON y logs con pérdida declarada y original
//     recuperable por puntero.
//   - Context Mode (mksglu/context-mode): salidas grandes se
//     procesan fuera del contexto y solo entra un resumen con
//     evidencia y puntero al original guardado.
//   - Caveman (JuliusBrussee): concisión solo interna y entre
//     agentes. Regla de Lucas: cero comunicación telegráfica con
//     el usuario; la respuesta a Lucas va en oraciones completas
//     y naturales, siempre.
//
// Ningún porcentaje de esos proyectos se afirma como propio: el
// tablero «gain» suma solo mediciones reales de esta casa.
// Garantías: nunca se entrega más grande que el original, el
// código de salida viaja intacto en el encabezado, lo omitido se
// declara con conteo y el original completo queda recuperable.
package compresion

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/toon"
)

// InstruccionConcisionInterna es la adaptación de Caveman: rige
// solo el razonamiento interno y los mensajes entre agentes,
// nunca la respuesta al usuario.
const InstruccionConcisionInterna = "Concisión interna: razona y pide herramientas con frases cortas y sin relleno; eso es solo interno y entre agentes. La respuesta final para el usuario va siempre en oraciones completas y naturales, nunca telegráfica."

// Resultado de una compresión medida.
type Resultado struct {
	Texto         string  `json:"texto"`
	Familia       string  `json:"familia"`
	BytesAntes    int     `json:"bytes_antes"`
	BytesDespues  int     `json:"bytes_despues"`
	AhorroPct     float64 `json:"ahorro_pct"`
	LineasAntes   int     `json:"lineas_antes"`
	LineasDespues int     `json:"lineas_despues"`
	Perdida       bool    `json:"perdida"` // hubo omisión declarada
	CodigoSalida  int     `json:"codigo_salida"`
	Puntero       string  `json:"puntero,omitempty"` // id del original guardado
}

// DetectarFamilia clasifica una salida por su forma.
func DetectarFamilia(texto string) string {
	low := strings.ToLower(texto)
	switch {
	case strings.Contains(low, "--- fail") || strings.Contains(low, "=== run") ||
		strings.Contains(low, "test result:") || strings.Contains(low, "failures:") ||
		regexp.MustCompile(`(?m)^(ok|FAIL|---)\s+\S+\s+[\d.]+s`).MatchString(texto):
		return "tests"
	case strings.Contains(low, "diff --git") || strings.Contains(low, "on branch ") ||
		strings.Contains(low, "changes not staged") || strings.Contains(low, "untracked files"):
		return "git"
	case strings.Contains(low, "error:") && (strings.Contains(low, ".go:") ||
		strings.Contains(low, ".rs:") || strings.Contains(low, "undefined:") ||
		strings.Contains(low, "cannot find") || strings.Contains(low, "build failed")):
		return "build"
	case esJSON(texto):
		return "json"
	case contarMarcasLog(low) >= 3:
		return "logs"
	default:
		return "generico"
	}
}

func esJSON(texto string) bool {
	t := strings.TrimSpace(texto)
	if !strings.HasPrefix(t, "{") && !strings.HasPrefix(t, "[") {
		return false
	}
	var v any
	return json.Unmarshal([]byte(t), &v) == nil
}

func contarMarcasLog(low string) int {
	n := 0
	for _, marca := range []string{" error", " warn", " info", " debug", " fatal", "[error]", "[warn]"} {
		n += strings.Count(low, marca)
	}
	return n
}

var (
	reFalloTest  = regexp.MustCompile(`(?i)(--- FAIL|FAIL[:\s]|panic:|FAILURE|✗|× )`)
	reResumen    = regexp.MustCompile(`(?i)^(ok|FAIL|PASS|test result:|tests? (passed|failed)|passed|failed|BUILD|error)`)
	reArchivoLin = regexp.MustCompile(`[\w./-]+\.(go|rs|py|js|ts|java|c|cpp|h):\d+`)
	reErrorLog   = regexp.MustCompile(`(?i)\b(error|fatal|panic|exception|failed|failure)\b`)
	reWarnLog    = regexp.MustCompile(`(?i)\b(warn|warning)\b`)
	reANSI       = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

// Comprimir reduce una salida según su familia ("" = detectar).
// codigoSalida viaja intacto; bypass devuelve el original tal
// cual. Nunca devuelve algo más grande que el original.
func Comprimir(texto, familia string, codigoSalida int, bypass bool) Resultado {
	if familia == "" {
		familia = DetectarFamilia(texto)
	}
	res := Resultado{
		Familia:      familia,
		BytesAntes:   len(texto),
		LineasAntes:  contarLineas(texto),
		CodigoSalida: codigoSalida,
	}
	if bypass || (len(texto) < 400 && familia != "json") {
		res.Texto = texto
		res.BytesDespues = len(texto)
		res.LineasDespues = res.LineasAntes
		return res
	}
	var cuerpo string
	var omitidas int
	switch familia {
	case "tests":
		cuerpo, omitidas = comprimirTests(texto)
	case "git":
		cuerpo, omitidas = comprimirGit(texto)
	case "build":
		cuerpo, omitidas = comprimirBuild(texto)
	case "json":
		cuerpo, omitidas = comprimirJSON(texto)
	case "logs":
		cuerpo, omitidas = comprimirLogs(texto)
	default:
		cuerpo, omitidas = comprimirGenerico(texto)
	}
	if omitidas == 0 || len(cuerpo) >= len(texto) {
		res.Texto = texto
		res.BytesDespues = len(texto)
		res.LineasDespues = res.LineasAntes
		return res
	}
	// JSON -> TOON es transformación sin pérdida: sin encabezado
	// ni puntero, el original se reconstruye idéntico.
	comprimido := cuerpo
	if familia != "json" {
		encabezado := fmt.Sprintf("[salida comprimida familia=%s codigo_salida=%d lineas %d->%d omitidas=%d; original recuperable con el puntero si se guardó]\n",
			familia, codigoSalida, res.LineasAntes, contarLineas(cuerpo), omitidas)
		comprimido = encabezado + cuerpo
	}
	if len(comprimido) >= len(texto) {
		res.Texto = texto
		res.BytesDespues = len(texto)
		res.LineasDespues = res.LineasAntes
		return res
	}
	res.Texto = comprimido
	res.BytesDespues = len(comprimido)
	res.LineasDespues = contarLineas(comprimido)
	res.Perdida = familia != "json"
	res.AhorroPct = float64(res.BytesAntes-res.BytesDespues) * 100 / float64(res.BytesAntes)
	return res
}

func contarLineas(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1
}

func lineasDe(texto string) []string {
	texto = reANSI.ReplaceAllString(texto, "")
	return strings.Split(strings.TrimSuffix(texto, "\n"), "\n")
}

// comprimirTests conserva fallos con su contexto de archivo:línea
// y el resumen final; descarta el ruido de tests que pasan.
func comprimirTests(texto string) (string, int) {
	lineas := lineasDe(texto)
	var out []string
	omitidas := 0
	enFallo := 0
	for _, l := range lineas {
		switch {
		case reFalloTest.MatchString(l):
			out = append(out, l)
			enFallo = 6 // contexto tras el fallo
		case enFallo > 0 && (reArchivoLin.MatchString(l) || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")):
			out = append(out, l)
			enFallo--
		case reResumen.MatchString(strings.TrimSpace(l)):
			out = append(out, l)
			enFallo = 0
		default:
			omitidas++
			if enFallo > 0 {
				enFallo--
			}
		}
	}
	return strings.Join(out, "\n"), omitidas
}

// comprimirGit conserva encabezados, archivos cambiados y conteos
// de diff; colapsa el cuerpo del diff a sus cabeceras @@ y a las
// primeras líneas +/- de cada archivo.
func comprimirGit(texto string) (string, int) {
	lineas := lineasDe(texto)
	var out []string
	omitidas := 0
	enArchivo := 0
	for _, l := range lineas {
		switch {
		case strings.HasPrefix(l, "diff --git"), strings.HasPrefix(l, "On branch"),
			strings.HasPrefix(l, "Changes"), strings.HasPrefix(l, "Untracked"),
			strings.HasPrefix(l, "modified:"), strings.HasPrefix(l, "new file:"),
			strings.HasPrefix(l, "deleted:"), strings.HasPrefix(l, "renamed:"),
			strings.HasPrefix(l, "@@"), strings.HasPrefix(l, "+++"), strings.HasPrefix(l, "--- "),
			strings.Contains(l, "files changed"), strings.Contains(l, "insertions"), strings.Contains(l, "deletions"):
			out = append(out, l)
			if strings.HasPrefix(l, "diff --git") {
				enArchivo = 4
			}
		case (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")) && enArchivo > 0:
			out = append(out, l)
			enArchivo--
		case strings.TrimSpace(l) == "":
			omitidas++
		default:
			// Líneas de estado con sangría (archivos) se conservan
			// si son cortas; el resto se omite declarado.
			if strings.HasPrefix(l, "\t") && len(l) < 120 {
				out = append(out, l)
			} else {
				omitidas++
			}
		}
	}
	return strings.Join(out, "\n"), omitidas
}

// comprimirBuild conserva errores y advertencias con archivo:línea
// y el veredicto final; descarta el progreso.
func comprimirBuild(texto string) (string, int) {
	lineas := lineasDe(texto)
	var out []string
	omitidas := 0
	for _, l := range lineas {
		low := strings.ToLower(l)
		if strings.Contains(low, "error") || strings.Contains(low, "warning") ||
			reArchivoLin.MatchString(l) || strings.Contains(low, "build failed") ||
			strings.Contains(low, "build succeeded") || strings.Contains(low, "undefined:") {
			out = append(out, l)
		} else {
			omitidas++
		}
	}
	return strings.Join(out, "\n"), omitidas
}

// comprimirJSON pasa por TOON si mide menos; si no, minifica. Sin
// pérdida: el JSON se reconstruye idéntico desde TOON.
func comprimirJSON(texto string) (string, int) {
	v, err := toon.DesdeJSON([]byte(strings.TrimSpace(texto)))
	if err != nil {
		return texto, 0
	}
	salida, usoTOON, err := toon.ParaPrompt(v)
	if err != nil {
		return texto, 0
	}
	if usoTOON {
		return salida, 1 // marca de transformación, no de omisión
	}
	if len(salida) < len(texto) {
		return salida, 1
	}
	return texto, 0
}

// comprimirLogs deduplica líneas repetidas con conteo y conserva
// errores/advertencias íntegros; el resto se resume por conteo.
func comprimirLogs(texto string) (string, int) {
	lineas := lineasDe(texto)
	conteo := map[string]int{}
	var orden []string
	var importantes []string
	resto := 0
	for _, l := range lineas {
		if reErrorLog.MatchString(l) || reWarnLog.MatchString(l) {
			importantes = append(importantes, l)
			continue
		}
		clave := normalizarLineaLog(l)
		if conteo[clave] == 0 {
			orden = append(orden, clave)
		}
		conteo[clave]++
		resto++
	}
	var out []string
	out = append(out, importantes...)
	omitidas := 0
	for _, clave := range orden {
		if conteo[clave] > 1 {
			out = append(out, fmt.Sprintf("%s (×%d)", clave, conteo[clave]))
			omitidas += conteo[clave] - 1
		} else if len(out) < 80 {
			out = append(out, clave)
		} else {
			omitidas++
		}
	}
	if resto > 0 && omitidas == 0 {
		omitidas = 0
	}
	return strings.Join(out, "\n"), omitidas
}

var reNumerosLog = regexp.MustCompile(`\d+`)

// normalizarLineaLog quita marcas de tiempo y números variables
// para deduplicar la misma línea de log repetida.
func normalizarLineaLog(l string) string {
	l = strings.TrimSpace(l)
	// Recorta prefijos de fecha/hora comunes.
	if len(l) > 20 && l[4] == '-' && l[7] == '-' {
		if i := strings.Index(l[10:], " "); i >= 0 {
			l = strings.TrimSpace(l[10+i:])
		}
	}
	return reNumerosLog.ReplaceAllString(l, "#")
}

// comprimirGenerico deduplica y conserva cabeza, cola y líneas
// con marcas de error.
func comprimirGenerico(texto string) (string, int) {
	lineas := lineasDe(texto)
	vistas := map[string]int{}
	var unicas []string
	for _, l := range lineas {
		if vistas[l] == 0 {
			unicas = append(unicas, l)
		}
		vistas[l]++
	}
	const cabeza, cola = 30, 20
	if len(unicas) <= cabeza+cola {
		var out []string
		omitidas := 0
		for _, l := range unicas {
			if vistas[l] > 1 {
				out = append(out, fmt.Sprintf("%s (×%d)", l, vistas[l]))
				omitidas += vistas[l] - 1
			} else {
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n"), omitidas
	}
	var out []string
	out = append(out, unicas[:cabeza]...)
	medio := unicas[cabeza : len(unicas)-cola]
	errores := 0
	for _, l := range medio {
		if reErrorLog.MatchString(l) && errores < 20 {
			out = append(out, l)
			errores++
		}
	}
	out = append(out, unicas[len(unicas)-cola:]...)
	return strings.Join(out, "\n"), len(lineas) - len(out)
}

// --- Original recuperable y tablero de ahorro (gain) ---

// GuardarOriginal guarda el texto completo bajo dir con id por
// hash de contenido y devuelve el puntero. Idempotente.
func GuardarOriginal(dir, texto string) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("compresion: sin directorio para el original")
	}
	sum := sha256.Sum256([]byte(texto))
	id := hex.EncodeToString(sum[:])[:16]
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, id+".txt")
	if _, err := os.Stat(ruta); err == nil {
		return id, nil
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, []byte(texto), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, ruta); err != nil {
		return "", err
	}
	return id, nil
}

// LeerOriginal recupera el original por su puntero.
func LeerOriginal(dir, id string) (string, error) {
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(id) {
		return "", fmt.Errorf("compresion: puntero inválido")
	}
	data, err := os.ReadFile(filepath.Join(dir, id+".txt"))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

type registroGain struct {
	Fecha        string `json:"fecha"`
	Familia      string `json:"familia"`
	BytesAntes   int    `json:"bytes_antes"`
	BytesDespues int    `json:"bytes_despues"`
}

// RegistrarGain asienta una medición real en el tablero.
func RegistrarGain(dir string, r Resultado) error {
	if dir == "" || !r.Perdida {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	reg := registroGain{
		Fecha:        time.Now().Format(time.RFC3339),
		Familia:      r.Familia,
		BytesAntes:   r.BytesAntes,
		BytesDespues: r.BytesDespues,
	}
	data, _ := json.Marshal(reg)
	f, err := os.OpenFile(filepath.Join(dir, "gain.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

// ResumenGain suma el tablero: solo mediciones propias.
func ResumenGain(dir string) string {
	if dir == "" {
		return "Tablero de ahorro (gain): sin directorio de estado en este proceso, no hay mediciones que sumar; no afirmo ningún porcentaje ajeno."
	}
	data, err := os.ReadFile(filepath.Join(dir, "gain.jsonl"))
	if err != nil || len(data) == 0 {
		return "Tablero de ahorro (gain): todavía sin mediciones propias registradas; no afirmo ningún porcentaje ajeno."
	}
	porFamilia := map[string][3]int{} // conteo, antes, despues
	total := [3]int{}
	for _, linea := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var reg registroGain
		if json.Unmarshal([]byte(linea), &reg) != nil {
			continue
		}
		f := porFamilia[reg.Familia]
		f[0]++
		f[1] += reg.BytesAntes
		f[2] += reg.BytesDespues
		porFamilia[reg.Familia] = f
		total[0]++
		total[1] += reg.BytesAntes
		total[2] += reg.BytesDespues
	}
	if total[0] == 0 || total[1] == 0 {
		return "Tablero de ahorro (gain): todavía sin mediciones propias registradas; no afirmo ningún porcentaje ajeno."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Tablero de ahorro (gain), solo mediciones propias de Chase: %d compresiones, %d -> %d bytes, ahorro %d bytes (%.1f%% medido; tokens estimados bytes/4: ~%d -> ~%d).\n",
		total[0], total[1], total[2], total[1]-total[2],
		float64(total[1]-total[2])*100/float64(total[1]), (total[1]+3)/4, (total[2]+3)/4)
	familias := make([]string, 0, len(porFamilia))
	for f := range porFamilia {
		familias = append(familias, f)
	}
	sort.Strings(familias)
	for _, f := range familias {
		v := porFamilia[f]
		fmt.Fprintf(&b, "• %s: %d veces, %d -> %d bytes (%.1f%%)\n", f, v[0], v[1], v[2],
			float64(v[1]-v[2])*100/float64(v[1]))
	}
	b.WriteString("Menos salida no es proporcionalmente menos costo: el ahorro real depende de cuánto contexto se reenvía.")
	return b.String()
}

// --- Contexto aislado (Context Mode) ---

// ResumenAislado procesa una salida grande fuera del contexto y
// devuelve solo el resumen con evidencia: conteos, líneas de
// error, coincidencias con la consulta y cabeza/cola. El
// original queda guardado y se devuelve su puntero.
func ResumenAislado(dir, texto, consulta string) (string, string, error) {
	puntero, err := GuardarOriginal(dir, texto)
	if err != nil {
		return "", "", err
	}
	lineas := lineasDe(texto)
	familia := DetectarFamilia(texto)
	var errores, coincidencias []string
	terminos := strings.Fields(strings.ToLower(consulta))
	for _, l := range lineas {
		if reErrorLog.MatchString(l) && len(errores) < 15 {
			errores = append(errores, l)
		}
		if len(terminos) > 0 && len(coincidencias) < 15 {
			low := strings.ToLower(l)
			for _, t := range terminos {
				if len(t) > 2 && strings.Contains(low, t) {
					coincidencias = append(coincidencias, l)
					break
				}
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "[contexto aislado familia=%s bytes=%d lineas=%d puntero=%s; el original completo quedó guardado fuera del contexto y se recupera con «recuperar %s»]\n",
		familia, len(texto), len(lineas), puntero, puntero)
	if len(errores) > 0 {
		b.WriteString("Líneas de error (evidencia):\n")
		for _, l := range errores {
			b.WriteString("• " + l + "\n")
		}
	}
	if len(coincidencias) > 0 {
		b.WriteString("Coincidencias con la consulta:\n")
		for _, l := range coincidencias {
			b.WriteString("• " + l + "\n")
		}
	}
	cabeza := lineas
	if len(cabeza) > 5 {
		cabeza = cabeza[:5]
	}
	b.WriteString("Cabeza:\n" + strings.Join(cabeza, "\n") + "\n")
	if len(lineas) > 10 {
		b.WriteString("Cola:\n" + strings.Join(lineas[len(lineas)-5:], "\n"))
	}
	resumen := b.String()
	if len(resumen) >= len(texto) {
		// Nunca más grande que el original: se devuelve el
		// original con el puntero declarado.
		return texto, puntero, nil
	}
	RegistrarGain(dir, Resultado{
		Familia: "contexto-" + familia, BytesAntes: len(texto),
		BytesDespues: len(resumen), Perdida: true,
	})
	return resumen, puntero, nil
}

// ComprimirYGuardar comprime, guarda el original si hubo pérdida
// y asienta la medición en el tablero. Es el camino del bucle de
// herramientas.
func ComprimirYGuardar(dir, texto, familia string, codigoSalida int) Resultado {
	r := Comprimir(texto, familia, codigoSalida, false)
	if r.Perdida && dir != "" {
		if id, err := GuardarOriginal(dir, texto); err == nil {
			r.Puntero = id
			r.Texto = strings.Replace(r.Texto,
				"original recuperable con el puntero si se guardó",
				"original completo recuperable con «recuperar "+id+"»", 1)
			r.BytesDespues = len(r.Texto)
			if r.BytesAntes > 0 {
				r.AhorroPct = float64(r.BytesAntes-r.BytesDespues) * 100 / float64(r.BytesAntes)
			}
		}
	}
	if dir != "" && r.BytesDespues < r.BytesAntes {
		// El tablero suma también la transformación JSON->TOON
		// sin pérdida: es ahorro medido igual.
		registro := r
		registro.Perdida = true
		RegistrarGain(dir, registro)
	}
	return r
}

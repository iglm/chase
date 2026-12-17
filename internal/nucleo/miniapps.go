package nucleo

// D17 mini-apps, D31 navegador citable, D34 diff, D36 difuminado,
// D37 permisos finos, D39 simulación previa. Núcleos, sin cablear UI real.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	"net/url"
	"sort"
	"strings"
	"time"
)

// --- D17: mini-apps reutilizables en panel ---
type MiniApp struct {
	ID       string   `json:"id"`
	Nombre   string   `json:"nombre"`
	Version  string   `json:"version"`
	Permisos []string `json:"permisos"` // subconjunto de PermisosSkill
	Entrada  string   `json:"entrada"`  // ruta relativa dentro de su carpeta
}

func (m MiniApp) Validar() []string {
	var errs []string
	if m.ID == "" || m.Nombre == "" {
		errs = append(errs, "sin id o nombre")
	}
	if _, err := ResolverDentro("/miniapp", m.Entrada); err != nil {
		errs = append(errs, "entrada fuera de su carpeta")
	}
	for _, p := range m.Permisos {
		if !PermisosSkill[p] || RiesgoAlto[p] {
			errs = append(errs, "permiso no apto para mini-app: "+p)
		}
	}
	return errs
}

// IframeSandbox: atributos mínimos; sin allow-same-origin por defecto.
func (m MiniApp) IframeSandbox() string {
	return fmt.Sprintf(`<iframe title="%s" sandbox="allow-scripts" referrerpolicy="no-referrer" loading="lazy"></iframe>`,
		html.EscapeString(m.Nombre))
}

// Ejemplo real de mini-app: dosis de fertilizante (cálculo puro, verificable).
func MiniAppFertilizante(kgPorHa, hectareas float64) (float64, error) {
	if kgPorHa < 0 || hectareas <= 0 {
		return 0, errors.New("dosis o área inválida")
	}
	return kgPorHa * hectareas, nil
}

// --- D31: navegador citable (captura de cita, sin descargar nada) ---
type CitaWeb struct {
	URL       string    `json:"url"`
	Titulo    string    `json:"titulo"`
	Seleccion string    `json:"seleccion"` // texto exacto citado
	Acceso    time.Time `json:"acceso"`
	SHA256    string    `json:"sha256"` // huella de url+selección
}

func NuevaCitaWeb(rawURL, titulo, seleccion string, acceso time.Time) (CitaWeb, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return CitaWeb{}, errors.New("URL no citable (solo http/https con host)")
	}
	if strings.TrimSpace(seleccion) == "" {
		return CitaWeb{}, errors.New("cita sin texto seleccionado no es verificable")
	}
	h := sha256.Sum256([]byte(rawURL + "\n" + seleccion))
	return CitaWeb{rawURL, titulo, seleccion, acceso, hex.EncodeToString(h[:])}, nil
}

func (c CitaWeb) Formatear() string {
	return fmt.Sprintf("«%s» — %s (%s, acceso %s, sha256:%s…)",
		c.Seleccion, c.Titulo, c.URL, c.Acceso.Format("2006-01-02"), c.SHA256[:12])
}
func (c CitaWeb) Verificar() bool {
	h := sha256.Sum256([]byte(c.URL + "\n" + c.Seleccion))
	return hex.EncodeToString(h[:]) == c.SHA256
}

// --- D34: diff línea a línea (LCS) + reversión comprobada ---
type LineaDiff struct {
	Tipo  string `json:"tipo"` // igual | quita | agrega
	Texto string `json:"texto"`
}

func DiffLineas(antes, despues string) []LineaDiff {
	a := strings.Split(antes, "\n")
	b := strings.Split(despues, "\n")
	// LCS clásico O(n·m); suficiente para documentos del panel.
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var out []LineaDiff
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			out = append(out, LineaDiff{"igual", a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, LineaDiff{"quita", a[i]})
			i++
		default:
			out = append(out, LineaDiff{"agrega", b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		out = append(out, LineaDiff{"quita", a[i]})
	}
	for ; j < len(b); j++ {
		out = append(out, LineaDiff{"agrega", b[j]})
	}
	return out
}

// AplicarDiff reconstruye el destino; RevertirDiff el origen (D34 reversión).
func AplicarDiff(d []LineaDiff) string { return reconstruir(d, "quita") }
func RevertirDiff(d []LineaDiff) string { return reconstruir(d, "agrega") }
func reconstruir(d []LineaDiff, omitir string) string {
	var lineas []string
	for _, l := range d {
		if l.Tipo != omitir {
			lineas = append(lineas, l.Texto)
		}
	}
	return strings.Join(lineas, "\n")
}

// DiffHTML escapado para la UI (nunca HTML crudo del documento).
func DiffHTML(d []LineaDiff) string {
	var b strings.Builder
	for _, l := range d {
		signo := map[string]string{"igual": " ", "quita": "-", "agrega": "+"}[l.Tipo]
		fmt.Fprintf(&b, `<div class="diff-%s">%s %s</div>`, l.Tipo, signo, html.EscapeString(l.Texto))
	}
	return b.String()
}

// --- D36: captura con difuminado (box blur sobre rectángulos) ---
// Difuminar devuelve copia; fuera de los rectángulos no toca un píxel.
func Difuminar(src *image.RGBA, rects []image.Rectangle, radio int) *image.RGBA {
	if radio < 1 {
		radio = 4
	}
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.SetRGBA(x, y, src.RGBAAt(x, y))
		}
	}
	for _, r := range rects {
		r = r.Intersect(bounds)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				var sr, sg, sb, n int
				for dy := -radio; dy <= radio; dy++ {
					for dx := -radio; dx <= radio; dx++ {
						px, py := x+dx, y+dy
						if px < bounds.Min.X || py < bounds.Min.Y || px >= bounds.Max.X || py >= bounds.Max.Y {
							continue
						}
						c := src.RGBAAt(px, py)
						sr += int(c.R)
						sg += int(c.G)
						sb += int(c.B)
						n++
					}
				}
				dst.SetRGBA(x, y, color.RGBA{uint8(sr / n), uint8(sg / n), uint8(sb / n), 255})
			}
		}
	}
	return dst
}

// --- D37: permisos finos por app/carpeta/sitio ---
type ReglaPermiso struct {
	Ambito  string    `json:"ambito"` // app | carpeta | sitio
	Objetivo string   `json:"objetivo"` // nombre, ruta o host
	Accion  string    `json:"accion"` // leer | escribir | enviar | borrar
	Permitir bool     `json:"permitir"`
	Vence   time.Time `json:"vence,omitempty"`
}

// DecidirPermiso: gana la regla más específica (objetivo más largo);
// empate => denegar; sin regla => denegar (fail-closed).
func DecidirPermiso(reglas []ReglaPermiso, ambito, objetivo, accion string, ahora time.Time) bool {
	mejor := -1
	decision := false
	for _, r := range reglas {
		if r.Ambito != ambito || r.Accion != accion {
			continue
		}
		if !r.Vence.IsZero() && ahora.After(r.Vence) {
			continue
		}
		coincide := objetivo == r.Objetivo ||
			(ambito == "carpeta" && strings.HasPrefix(objetivo, strings.TrimSuffix(r.Objetivo, "/")+"/")) ||
			(ambito == "sitio" && strings.HasSuffix(objetivo, "."+r.Objetivo))
		if !coincide {
			continue
		}
		if len(r.Objetivo) > mejor || (len(r.Objetivo) == mejor && !r.Permitir) {
			mejor = len(r.Objetivo)
			decision = r.Permitir
		}
	}
	return decision
}

// --- D39: simulación previa (correo/calendario/nube) sin ejecutar ---
type AccionSimulable struct {
	Tipo    string            `json:"tipo"` // correo | calendario | nube
	Resumen string            `json:"resumen"`
	Efectos []string          `json:"efectos"` // qué pasaría, declarado
	Cambios map[string]string `json:"cambios"` // clave -> valor nuevo
}
type ResultadoSimulacion struct {
	Ejecutado bool              `json:"ejecutado"` // siempre false
	Efectos   []string          `json:"efectos"`
	Antes     map[string]string `json:"antes"`
	Despues   map[string]string `json:"despues"`
	Bloqueos  []string          `json:"bloqueos"`
}

// Simular aplica los cambios sobre una copia; el estado real no se toca
// y nada se envía. Bloquea tipos desconocidos y efectos sin declarar.
func Simular(estado map[string]string, a AccionSimulable) ResultadoSimulacion {
	res := ResultadoSimulacion{Ejecutado: false, Efectos: a.Efectos,
		Antes: map[string]string{}, Despues: map[string]string{}}
	if a.Tipo != "correo" && a.Tipo != "calendario" && a.Tipo != "nube" {
		res.Bloqueos = append(res.Bloqueos, "tipo no simulable: "+a.Tipo)
	}
	if len(a.Efectos) == 0 {
		res.Bloqueos = append(res.Bloqueos, "efectos sin declarar: no se simula a ciegas")
	}
	claves := make([]string, 0, len(a.Cambios))
	for k := range a.Cambios {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		res.Antes[k] = estado[k]
		res.Despues[k] = a.Cambios[k]
	}
	return res
}

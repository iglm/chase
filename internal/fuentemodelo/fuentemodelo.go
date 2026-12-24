// Package fuentemodelo es la elección explícita de fuente de
// modelo (Lucas, 2026-12-23, M-386): el usuario escoge de dónde
// sale su modelo —Hugging Face, Ollama, llama.cpp, API remota
// pegando su clave o modo determinista— o deja que Chase decida
// en modo automático mirando el equipo real (RAM, núcleos,
// arquitectura y GPU si se puede detectar) y explicando en
// español por qué recomienda esa ruta. Hugging Face es una
// biblioteca, no un motor: de ahí se descarga el archivo GGUF
// (sin token obligatorio, con la licencia mostrada antes de
// descargar y verificación de tamaño y huella SHA-256 cuando la
// fuente los declara), y quien lo corre es un runtime local
// opcional detectado (el motor propio de Chase basado en
// llama.cpp, u Ollama si ya está en el equipo). Nada se precarga
// ni se embebe: el motor arranca perezoso en la primera llamada
// real al modelo, como ya hacía Chase.
package fuentemodelo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/httpx"
	"github.com/iglm/chase/internal/localmodel"
)

// Fuente es una ruta de modelo que el usuario puede escoger.
type Fuente struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	SinInternet bool   `json:"sin_internet"`
	Necesita    string `json:"necesita"`
	Comando     string `json:"comando"`
}

// Fuentes es el catálogo de elección, en orden para el público:
// automático primero, luego las fuentes concretas.
var Fuentes = []Fuente{
	{ID: "automatico", Nombre: "Automático (recomendado)",
		Descripcion: "Chase mira tu equipo (RAM, núcleos, arquitectura y GPU si se detecta), revisa si ya hay un motor local corriendo y escoge la mejor ruta explicándote el porqué en español antes de tocar nada.",
		SinInternet: true, Necesita: "nada; tú confirmas la recomendación",
		Comando: "chase modelo automatico"},
	{ID: "huggingface", Nombre: "Hugging Face (descargar GGUF)",
		Descripcion: "La gran biblioteca pública de modelos abiertos. Chase descarga el archivo GGUF que escojas (o el probado para tu RAM), te muestra la licencia del modelo antes de descargar, verifica tamaño y huella SHA-256 cuando la fuente los declara, y lo corre con su motor local propio sin que instales nada más.",
		SinInternet: true, Necesita: "internet solo para descargar una vez; sin token obligatorio (HF_TOKEN solo si el repo es privado o con acceso restringido)",
		Comando: "chase modelo huggingface <usuario/repo> [archivo.gguf]"},
	{ID: "ollama", Nombre: "Ollama (si ya lo tienes)",
		Descripcion: "Si Ollama ya corre en tu equipo, Chase lo detecta y lo usa sin descargar nada más. Si no está, Chase no te obliga a instalarlo: te guía a su página oficial o te ofrece Hugging Face o API.",
		SinInternet: true, Necesita: "Ollama instalado y corriendo en este equipo",
		Comando: "chase modelo ollama"},
	{ID: "llamacpp", Nombre: "llama.cpp (motor liviano)",
		Descripcion: "El motor más liviano para GGUF. Chase ya trae el suyo propio y lo descarga verificado una sola vez; si tú ya corres llama-server, también lo detecta y lo usa.",
		SinInternet: true, Necesita: "nada si usas el motor propio de Chase; o tu llama-server corriendo",
		Comando: "chase modelo llamacpp"},
	{ID: "api", Nombre: "API remota (pegar tu clave)",
		Descripcion: "Un proveedor en la nube con tu propia clave: modelos más grandes sin cargar tu equipo, a cambio de internet y costo por uso. Pegar la clave se hace en el asistente guiado, nunca queda en registros.",
		SinInternet: false, Necesita: "una clave API de tu proveedor e internet",
		Comando: "chase modelo api"},
	{ID: "determinista", Nombre: "Sin modelo (determinista)",
		Descripcion: "Chase trabaja solo con sus herramientas locales en Go a cero tokens: memoria, cálculos, archivos y comandos cerrados. Sin descargas, sin clave y sin internet.",
		SinInternet: true, Necesita: "nada",
		Comando: "chase modelo determinista"},
}

// FuentePorID busca una fuente por su identificador o alias.
func FuentePorID(id string) (Fuente, bool) {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "automatico", "automático", "auto", "automatica", "automática":
		id = "automatico"
	case "huggingface", "hugging-face", "hf":
		id = "huggingface"
	case "llama.cpp", "llama-cpp", "llama":
		id = "llamacpp"
	case "sin-modelo", "ninguno", "local-determinista":
		id = "determinista"
	}
	for _, f := range Fuentes {
		if f.ID == id {
			return f, true
		}
	}
	return Fuente{}, false
}

// TextoFuentes explica las fuentes en español completo, para la
// terminal, el chat y el asistente de Chase Desktop/ChaseOS.
func TextoFuentes() string {
	var b strings.Builder
	b.WriteString("Fuentes de modelo de Chase: tú escoges de dónde sale tu modelo, o dejas que Chase decida mirando tu equipo. Ninguna ruta te obliga a instalar programas a mano ni a pegar tokens en registros.\n")
	for i, f := range Fuentes {
		offline := "necesita internet"
		if f.SinInternet {
			offline = "trabaja sin internet una vez listo"
		}
		fmt.Fprintf(&b, "%d) %s [%s] — %s (%s; necesita: %s). Comando: %s\n",
			i+1, f.Nombre, f.ID, f.Descripcion, offline, f.Necesita, f.Comando)
	}
	b.WriteString("En el chat también vale decirlo en palabras normales: «fuentes de modelo», «modelo automático», «descarga de Hugging Face usuario/repo archivo.gguf», «usa Ollama» o «quiero pegar mi clave API». En Chase Desktop la misma elección vive en Avanzado: proveedor y modelo, y ChaseOS la lee con chase doctor --json.")
	return b.String()
}

// Equipo es la foto del equipo que usa el modo automático.
type Equipo struct {
	RAMGB        float64 `json:"ram_gb"`
	RAMLibreGB   float64 `json:"ram_libre_gb,omitempty"`
	Nucleos      int     `json:"nucleos"`
	Sistema      string  `json:"sistema"`
	Arquitectura string  `json:"arquitectura"`
	GPU          string  `json:"gpu,omitempty"`
	VRAMGB       float64 `json:"vram_gb,omitempty"`
	MemoriaUnida bool    `json:"memoria_unificada,omitempty"`
	DiscoLibreGB float64 `json:"disco_libre_gb,omitempty"`
}

// EquipoDesde convierte la detección existente de localmodel.
func EquipoDesde(h localmodel.Hardware) Equipo {
	return Equipo{RAMGB: h.RAMGB, RAMLibreGB: h.FreeRAMGB, Nucleos: h.CPUs,
		Sistema: h.OS, Arquitectura: h.Arch, GPU: h.GPUName, VRAMGB: h.GPUVRAMGB,
		MemoriaUnida: h.UnifiedMemory, DiscoLibreGB: h.DiskFreeGB}
}

// Decision es la recomendación del modo automático, con la
// explicación en español que se le muestra al usuario antes de
// ejecutar nada.
type Decision struct {
	Fuente      string `json:"fuente"`
	MotorID     string `json:"motor_id,omitempty"`
	ModeloID    string `json:"modelo_id,omitempty"`
	Modelo      string `json:"modelo,omitempty"`
	Licencia    string `json:"licencia,omitempty"`
	Explicacion string `json:"explicacion"`
	Siguiente   string `json:"siguiente"`
}

// PlanAutomatico decide la ruta según el equipo y lo que ya
// corre, sin descargar ni cambiar nada: quien llama muestra la
// explicación y pide confirmación. Orden honesto: primero un
// motor que ya corre (cero descarga), luego el modelo probado
// de Hugging Face que cabe en la RAM con el motor propio
// perezoso, y si el equipo no alcanza, la API con clave o el
// modo determinista, declarado sin disfraz.
func PlanAutomatico(h localmodel.Hardware, corriendo []localmodel.Engine, apiConfigurada bool) Decision {
	eq := EquipoDesde(h)
	equipoTxt := fmt.Sprintf("tu equipo: %.1f GB de RAM, %d núcleos, arquitectura %s/%s%s",
		eq.RAMGB, eq.Nucleos, eq.Sistema, eq.Arquitectura, gpuTexto(eq))
	if eq.RAMGB <= 0 {
		equipoTxt = fmt.Sprintf("tu equipo sin RAM detectada (%d núcleos, arquitectura %s/%s%s)",
			eq.Nucleos, eq.Sistema, eq.Arquitectura, gpuTexto(eq))
	}
	for _, e := range corriendo {
		if e.Kind == "motor" {
			return Decision{
				Fuente: e.ID, MotorID: e.ID, ModeloID: e.DefaultModel,
				Explicacion: fmt.Sprintf("En modo automático revisé %s y encontré que %s ya está corriendo en este equipo, así que la mejor ruta es usar ese motor tal cual: no descargo nada, no ocupo disco extra y el modelo que ya tienes queda trabajando sin internet. Si prefieres otra fuente, escógela tú con «chase modelo fuentes».", equipoTxt, e.Name),
				Siguiente:   "Confirmar y Chase apunta a " + e.Name + " en " + e.BaseURL + " sin descargar nada.",
			}
		}
	}
	if m, ok := localmodel.Recommend(h); ok {
		return Decision{
			Fuente: "huggingface", MotorID: "llamacpp", ModeloID: m.ID,
			Modelo: m.Name, Licencia: m.License,
			Explicacion: fmt.Sprintf("En modo automático revisé %s y ningún motor local está corriendo todavía, así que te recomiendo descargar de Hugging Face el modelo probado %s (archivo GGUF de %.0f MB, licencia %s, huella SHA-256 verificada antes de usarlo) y correrlo con el motor local propio de Chase, que arranca solo y perezoso en la primera llamada real sin precargar nada al abrir. Ese modelo cabe en tu RAM con margen para el sistema, trabaja sin internet y no cuesta por uso; si prefieres Ollama o una API con tu clave, escoge esa fuente tú mismo.", equipoTxt, m.Name, float64(m.SizeBytes)/1e6, m.License),
			Siguiente:   "Confirmar y Chase descarga el modelo y su motor una sola vez, los prueba y queda trabajando local.",
		}
	}
	if apiConfigurada {
		return Decision{
			Fuente:      "api",
			Explicacion: fmt.Sprintf("En modo automático revisé %s y, siendo honesto, no alcanza para un modelo local que responda bien sin ahogar el equipo, así que la ruta sensata es seguir con tu API remota ya configurada y dejar las herramientas locales de Chase a cero tokens para lo frecuente. Si un día amplías la RAM, el modo automático te ofrecerá el modelo local de Hugging Face.", equipoTxt),
			Siguiente:   "Seguir con tu API actual; nada que descargar ni cambiar.",
		}
	}
	return Decision{
		Fuente:      "api",
		Explicacion: fmt.Sprintf("En modo automático revisé %s y no alcanza para un modelo local honesto ni hay una API configurada todavía, así que te recomiendo pegar una clave API en el asistente guiado para los modelos grandes, mientras Chase sigue resolviendo lo frecuente con sus herramientas locales deterministas a cero tokens y sin internet. Forzarte un modelo local que no cabe sería venderte humo.", equipoTxt),
		Siguiente:   "Ejecutar «chase modelo api» (o «chase setup») y pegar tu clave; o seguir en modo determinista sin modelo.",
	}
}

func gpuTexto(eq Equipo) string {
	if eq.MemoriaUnida {
		return ", con memoria unificada tipo Apple Silicon"
	}
	if eq.GPU != "" && eq.VRAMGB > 0 {
		return fmt.Sprintf(", con GPU %s de %.1f GB de VRAM", eq.GPU, eq.VRAMGB)
	}
	if eq.GPU != "" {
		return ", con GPU " + eq.GPU
	}
	return ", sin GPU dedicada detectada"
}

// Runtime es un motor local opcional detectado en el equipo.
type Runtime struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Corriendo bool   `json:"corriendo"`
	Binario   string `json:"binario,omitempty"`
	BaseURL   string `json:"base_url,omitempty"`
	Detalle   string `json:"detalle"`
	Guia      string `json:"guia"`
}

// DetectarRuntimes mira, sin instalar ni arrancar nada, si
// Ollama o llama.cpp ya existen o corren en este equipo. El
// motor propio de Chase no se precarga: se descarga verificado
// solo cuando el usuario escoge la ruta local y arranca
// perezoso en la primera llamada real.
func DetectarRuntimes(ctx context.Context) []Runtime {
	corriendo := map[string]localmodel.Engine{}
	for _, e := range localmodel.Probe(ctx, nil) {
		corriendo[e.ID] = e
	}
	defs := []struct{ id, nombre, binario, guia string }{
		{"ollama", "Ollama", "ollama",
			"Si quieres Ollama, su instalador oficial vive en https://ollama.com/download y luego basta «ollama pull qwen2.5:1.5b»; Chase no lo instala por ti ni lo exige, porque la ruta Hugging Face con motor propio ya trabaja sin él."},
		{"llamacpp", "llama.cpp (llama-server)", "llama-server",
			"No necesitas instalar llama.cpp a mano: Chase descarga su propio motor verificado una sola vez cuando escoges la ruta local. Si prefieres el tuyo, las versiones oficiales están en https://github.com/ggml-org/llama.cpp/releases y Chase detecta tu llama-server corriendo."},
	}
	var out []Runtime
	for _, d := range defs {
		r := Runtime{ID: d.id, Nombre: d.nombre, Guia: d.guia}
		if e, ok := corriendo[d.id]; ok {
			r.Corriendo, r.BaseURL = true, e.BaseURL
			r.Detalle = "corriendo ahora mismo en " + e.BaseURL + "; Chase puede usarlo sin descargar nada"
		} else if ruta, err := exec.LookPath(d.binario); err == nil {
			r.Binario = ruta
			r.Detalle = "instalado en " + ruta + " pero no está corriendo ahora; ábrelo y Chase lo detecta, o usa la ruta Hugging Face con motor propio"
		} else {
			r.Detalle = "no detectado en este equipo; es opcional y Chase no lo instala solo"
		}
		out = append(out, r)
	}
	return out
}

// TextoRuntimes explica los runtimes detectados y la guía
// verificada cuando no hay ninguno.
func TextoRuntimes(rs []Runtime) string {
	var b strings.Builder
	b.WriteString("Motores locales (runtimes) en este equipo: Chase no embebe un motor pesado ni precarga ningún modelo al abrir; detecta lo que ya tienes y, si escoges la ruta local, descarga su motor propio verificado una sola vez y lo arranca perezoso en la primera llamada real.\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "• %s: %s. %s\n", r.Nombre, r.Detalle, r.Guia)
	}
	b.WriteString("Si no quieres instalar nada, la salida sigue siendo la misma: «chase modelo automatico» te recomienda según tu equipo, «chase modelo huggingface» baja el GGUF con su licencia a la vista, y «chase modelo api» te deja pegar tu clave.")
	return b.String()
}

// ---- Hugging Face: metadatos, licencia y descarga verificada ----

// BaseHF es la raíz de Hugging Face; CHASE_HF_BASE_URL solo la
// cambia para pruebas locales o espejos que el usuario declare.
func BaseHF() string {
	if v := strings.TrimRight(strings.TrimSpace(os.Getenv("CHASE_HF_BASE_URL")), "/"); v != "" {
		return v
	}
	return "https://huggingface.co"
}

var repoHFRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ArchivoHF es un archivo GGUF publicado en un repo.
type ArchivoHF struct {
	Nombre string `json:"nombre"`
	Bytes  int64  `json:"bytes,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
}

// ModeloHF son los metadatos que Hugging Face declara de un
// repo y, si se escogió archivo, de ese archivo concreto.
type ModeloHF struct {
	Repo        string      `json:"repo"`
	Licencia    string      `json:"licencia"`
	Restringido bool        `json:"restringido,omitempty"`
	Privado     bool        `json:"privado,omitempty"`
	Archivos    []ArchivoHF `json:"archivos_gguf"`
	Escogido    *ArchivoHF  `json:"escogido,omitempty"`
	URLDescarga string      `json:"url_descarga,omitempty"`
}

// ClaseLicencia clasifica la licencia declarada en lenguaje
// claro, sin inventar: comercial clara, restringida o
// desconocida. La elección explícita del usuario manda tras
// verla; el modo automático solo recomienda licencias claras.
func ClaseLicencia(lic string) string {
	switch strings.ToLower(strings.TrimSpace(lic)) {
	case "apache-2.0", "mit", "bsd-2-clause", "bsd-3-clause", "isc", "cc0-1.0", "unlicense":
		return "comercial clara"
	case "":
		return "no declarada por la fuente"
	default:
		return "restringida o propia del autor; revísala antes de usarla comercialmente"
	}
}

// TextoLicencia es lo que se muestra ANTES de descargar.
func (m ModeloHF) TextoLicencia() string {
	lic := m.Licencia
	if lic == "" {
		lic = "(la fuente no declara licencia en los metadatos)"
	}
	s := fmt.Sprintf("Licencia del modelo %s según Hugging Face: %s (%s).", m.Repo, lic, ClaseLicencia(m.Licencia))
	if m.Restringido || m.Privado {
		s += " El repo está marcado como restringido o privado, así que puede pedir aceptar condiciones o un token HF_TOKEN tuyo; Chase nunca exige token para repos públicos."
	} else {
		s += " Es un repo público: no necesitas token de Hugging Face para descargarlo."
	}
	if m.Escogido != nil {
		s += fmt.Sprintf(" Archivo escogido: %s", m.Escogido.Nombre)
		if m.Escogido.Bytes > 0 {
			s += fmt.Sprintf(", %.0f MB declarados", float64(m.Escogido.Bytes)/1e6)
		}
		if m.Escogido.SHA256 != "" {
			s += ", con huella SHA-256 declarada que Chase verifica antes de usarlo"
		} else {
			s += ", sin huella SHA-256 declarada: Chase no lo descarga ni lo usa hasta que la fuente publique la huella (falla cerrado)"
		}
		s += "."
	}
	return s
}

type hfRespuesta struct {
	ID       string `json:"id"`
	Private  bool   `json:"private"`
	Gated    any    `json:"gated"`
	CardData struct {
		License any `json:"license"`
	} `json:"cardData"`
	Siblings []struct {
		RFilename string `json:"rfilename"`
		Size      int64  `json:"size"`
		LFS       *struct {
			OID  string `json:"oid"`
			Size int64  `json:"size"`
		} `json:"lfs"`
	} `json:"siblings"`
}

// ConsultarHF lee los metadatos públicos del repo (licencia y
// archivos GGUF con tamaño y huella cuando existen). Sin token
// obligatorio: HF_TOKEN solo viaja si el usuario ya lo puso en
// su entorno, y nunca se registra.
func ConsultarHF(ctx context.Context, cliente *http.Client, base, repo, archivo string) (ModeloHF, error) {
	repo = strings.TrimSpace(repo)
	if !repoHFRe.MatchString(repo) {
		return ModeloHF{}, fmt.Errorf("repo de Hugging Face no válido %q: se espera usuario/repo, por ejemplo Qwen/Qwen2.5-1.5B-Instruct-GGUF", repo)
	}
	if archivo != "" {
		if err := validarArchivoGGUF(archivo); err != nil {
			return ModeloHF{}, err
		}
	}
	if base == "" {
		base = BaseHF()
	}
	base = strings.TrimRight(base, "/")
	if err := validarBaseHF(base); err != nil {
		return ModeloHF{}, err
	}
	u := base + "/api/models/" + repo + "?blobs=true"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return ModeloHF{}, err
	}
	req.Header.Set("User-Agent", "chase-fuentemodelo")
	if tok := os.Getenv("HF_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if cliente == nil {
		cliente = httpx.Client(30 * time.Second)
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return ModeloHF{}, fmt.Errorf("no pude consultar Hugging Face para %s: %w", repo, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ModeloHF{}, fmt.Errorf("Hugging Face no encontró el repo %s; revisa usuario/repo tal como aparece en su página", repo)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return ModeloHF{}, fmt.Errorf("Hugging Face pide acceso para %s (HTTP %d): acepta sus condiciones en la página del repo y, si hace falta, pon tu HF_TOKEN en el entorno; para repos públicos Chase no exige token", repo, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return ModeloHF{}, fmt.Errorf("Hugging Face respondió HTTP %d al consultar %s", resp.StatusCode, repo)
	}
	var raw hfRespuesta
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&raw); err != nil {
		return ModeloHF{}, fmt.Errorf("metadatos de Hugging Face ilegibles para %s: %w", repo, err)
	}
	m := ModeloHF{Repo: repo, Privado: raw.Private}
	switch v := raw.CardData.License.(type) {
	case string:
		m.Licencia = v
	case []any:
		var partes []string
		for _, p := range v {
			if s, ok := p.(string); ok {
				partes = append(partes, s)
			}
		}
		m.Licencia = strings.Join(partes, ", ")
	}
	if g, ok := raw.Gated.(string); ok && g != "" && g != "false" {
		m.Restringido = true
	}
	if g, ok := raw.Gated.(bool); ok && g {
		m.Restringido = true
	}
	for _, s := range raw.Siblings {
		if !strings.HasSuffix(strings.ToLower(s.RFilename), ".gguf") {
			continue
		}
		a := ArchivoHF{Nombre: s.RFilename, Bytes: s.Size}
		if s.LFS != nil {
			if s.LFS.Size > 0 {
				a.Bytes = s.LFS.Size
			}
			a.SHA256 = strings.ToLower(strings.TrimSpace(s.LFS.OID))
		}
		m.Archivos = append(m.Archivos, a)
	}
	sort.Slice(m.Archivos, func(i, j int) bool { return m.Archivos[i].Bytes < m.Archivos[j].Bytes })
	if archivo != "" {
		for i := range m.Archivos {
			// M2: comparación insensible a mayúsculas y URL con el
			// nombre canónico publicado, no con el tecleado.
			if strings.EqualFold(m.Archivos[i].Nombre, archivo) {
				esc := m.Archivos[i]
				m.Escogido = &esc
				m.URLDescarga = base + "/" + repo + "/resolve/main/" + esc.Nombre
				return m, nil
			}
		}
		return m, fmt.Errorf("el repo %s no publica el archivo GGUF %q; escoge uno de los %d archivos GGUF que sí publica", repo, archivo, len(m.Archivos))
	}
	return m, nil
}

func validarBaseHF(base string) error {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return fmt.Errorf("base de Hugging Face no válida: %s", base)
	}
	loopback := u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1"
	if loopback {
		return nil // pruebas locales y espejos del propio equipo
	}
	if u.Scheme != "https" || u.Host != "huggingface.co" {
		return fmt.Errorf("fuente no conocida o no segura: %s (solo https://huggingface.co o un espejo local declarado)", base)
	}
	return nil
}

func validarArchivoGGUF(archivo string) error {
	if !strings.HasSuffix(strings.ToLower(archivo), ".gguf") {
		return fmt.Errorf("el archivo debe ser GGUF para el motor local, no %q", archivo)
	}
	if strings.Contains(archivo, "..") || strings.HasPrefix(archivo, "/") || strings.Contains(archivo, "\\") {
		return fmt.Errorf("ruta de archivo no segura: %q", archivo)
	}
	return nil
}

// DescargarHF baja el GGUF escogido de forma reanudable y
// atómica: escribe a .part, reanuda con Range si se corta,
// verifica tamaño y SHA-256 —la huella es obligatoria: sin ella
// no se descarga ni se usa el modelo, falla cerrado (M-398)— y
// solo renombra al destino final cuando todo cuadra. Un archivo
// ya presente y verificado se reutiliza sin red.
func DescargarHF(ctx context.Context, cliente *http.Client, m ModeloHF, dir string, progreso func(hecho, total int64)) (string, error) {
	if m.Escogido == nil || m.URLDescarga == "" {
		return "", fmt.Errorf("primero escoge un archivo GGUF concreto de %s; sin archivo no hay descarga", m.Repo)
	}
	if !huellaValida(m.Escogido.SHA256) {
		return "", fmt.Errorf("la fuente no declara una huella SHA-256 válida para %s; sin huella verificable Chase no descarga ni usa el modelo (falla cerrado), escoge un archivo GGUF publicado con huella", m.Escogido.Nombre)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(m.Escogido.Nombre))
	if verificarArchivo(dst, *m.Escogido) == nil {
		return dst, nil
	}
	part := dst + ".part"
	var ultimo error
	for intento := 1; intento <= 4; intento++ {
		hecho, err := intentoDescarga(ctx, cliente, m, part, progreso)
		if err == nil {
			if verr := verificarArchivo(part, *m.Escogido); verr != nil {
				if m.Escogido.Bytes > 0 && hecho >= m.Escogido.Bytes {
					_ = os.Remove(part)
				}
				return "", fmt.Errorf("el modelo descargado no verificó (%v) y no se usa; vuelve a pedirlo para bajarlo limpio", verr)
			}
			if err := os.Rename(part, dst); err != nil {
				return "", err
			}
			return dst, nil
		}
		ultimo = err
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if intento < 4 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Duration(intento) * 2 * time.Second):
			}
		}
	}
	return "", fmt.Errorf("no pude descargar %s de Hugging Face; revisa tu conexión y vuelve a pedirlo, porque Chase reanuda lo ya bajado. Detalle: %w", m.Escogido.Nombre, ultimo)
}

// huellaValida: SHA-256 hexadecimal completo de 64 caracteres.
func huellaValida(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func verificarArchivo(path string, a ArchivoHF) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.Size() == 0 {
		return fmt.Errorf("archivo vacío")
	}
	if a.Bytes > 0 && st.Size() != a.Bytes {
		return fmt.Errorf("tamaño %d, esperado %d según la fuente", st.Size(), a.Bytes)
	}
	if !huellaValida(a.SHA256) {
		return fmt.Errorf("sin huella SHA-256 válida declarada por la fuente; el archivo no se usa (falla cerrado)")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, a.SHA256) {
		return fmt.Errorf("huella SHA-256 %s, esperada %s según la fuente", got, a.SHA256)
	}
	return nil
}

func intentoDescarga(ctx context.Context, cliente *http.Client, m ModeloHF, part string, progreso func(hecho, total int64)) (int64, error) {
	var offset int64
	if st, err := os.Stat(part); err == nil {
		offset = st.Size()
		if m.Escogido.Bytes > 0 && offset > m.Escogido.Bytes {
			_ = os.Remove(part)
			offset = 0
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URLDescarga, nil)
	if err != nil {
		return offset, err
	}
	req.Header.Set("User-Agent", "chase-fuentemodelo")
	if tok := os.Getenv("HF_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	if cliente == nil {
		cliente = httpx.Client(0)
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return offset, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && m.Escogido.Bytes > 0 && offset == m.Escogido.Bytes {
		return offset, nil
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return offset, fmt.Errorf("HTTP %d al descargar de Hugging Face", resp.StatusCode)
	}
	if offset > 0 && resp.StatusCode == http.StatusOK {
		offset = 0 // el servidor ignoró Range: empezar limpio
	}
	flags := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(part, flags, 0o644)
	if err != nil {
		return offset, err
	}
	hecho := offset
	buf := make([]byte, 1<<20)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return hecho, werr
			}
			hecho += int64(n)
			if progreso != nil {
				progreso(hecho, m.Escogido.Bytes)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return hecho, rerr
		}
	}
	if err := f.Close(); err != nil {
		return hecho, err
	}
	if m.Escogido.Bytes > 0 && hecho != m.Escogido.Bytes {
		return hecho, fmt.Errorf("descarga incompleta: %d de %d bytes", hecho, m.Escogido.Bytes)
	}
	return hecho, nil
}

// EnvLinesHF son las líneas de chase.env para un GGUF bajado de
// Hugging Face y corrido con el motor local propio.
func EnvLinesHF(m ModeloHF, rutaArchivo string) []string {
	id := m.Repo
	if m.Escogido != nil {
		id = m.Repo + "/" + m.Escogido.Nombre
	}
	return []string{
		"CHASE_MODEL_SOURCE=huggingface",
		"CHASE_PROVIDER=llamacpp",
		"CHASE_MODEL_CHEAP=" + id,
		"CHASE_LOCAL_MODEL_FILE=" + rutaArchivo,
		"CHASE_MODEL_TEXT=" + id,
		"CHASE_MODEL_DECISION=" + id,
		"CHASE_MODEL_EMBEDDINGS=" + id,
	}
}

// ResumenDoctor es el bloque de capacidades de fuente/modelo
// que chase doctor --json refleja para ChaseOS y el asistente.
func ResumenDoctor(ctx context.Context) map[string]any {
	h := localmodel.Detect()
	corriendo := localmodel.Probe(ctx, nil)
	dec := PlanAutomatico(h, corriendo, os.Getenv("CHASE_API_KEY") != "" || os.Getenv("OPENROUTER_API_KEY") != "")
	fuentes := make([]string, 0, len(Fuentes))
	for _, f := range Fuentes {
		fuentes = append(fuentes, f.ID)
	}
	catalogo := make([]map[string]any, 0, len(localmodel.Catalog))
	for _, m := range localmodel.Catalog {
		catalogo = append(catalogo, map[string]any{
			"id": m.ID, "nombre": m.Name, "licencia": m.License,
			"bytes": m.SizeBytes, "sha256_verificado": m.SHA256 != "",
			"ram_minima_gb": m.MinRAMGB, "fuente": "huggingface",
		})
	}
	runtimes := DetectarRuntimes(ctx)
	return map[string]any{
		"fuentes":              fuentes,
		"fuente_configurada":   os.Getenv("CHASE_MODEL_SOURCE"),
		"equipo":               EquipoDesde(h),
		"automatico":           dec,
		"runtimes":             runtimes,
		"catalogo_probado":     catalogo,
		"capa_agentica":        "modelos sin tool-calling proponen texto y Chase ejecuta en Go con planificador determinista, lista blanca, aprobación, goroutines con cancelación y límites, scripts autorizados en alcance, verificación posterior y reintento acotado",
		"contrato_asistente":   "ChaseOS y Chase Desktop leen fuentes, equipo, decisión automática y runtimes de este bloque; la elección se hace con chase modelo <fuente> o POST /api/modelo/fuente, y la licencia de Hugging Face se muestra antes de descargar",
		"sin_precarga":         true,
		"token_hf_obligatorio": false,
	}
}

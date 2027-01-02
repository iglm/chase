// Chase: agente liviano en Go, solo biblioteca estándar, sin Rust ni Blood.
// Núcleo terminal cableado al repo oficial iglm/chase: según la misión
// revisa el manifiesto, decide si necesita una herramienta, pide permiso,
// la instala verificando huella SHA-256 y la usa desde caché local.
package chase

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const Ayuda = `Chase — agente liviano en Go de Lucas Mateo Tabares Franco
Solo terminal. Sin Rust, sin Blood, sin dependencias.

Uso:
  chase ayuda
  chase mision [--si] <misión en lenguaje natural>
      Ejemplos:
        chase mision suma 2 + 3
        chase mision cuenta las palabras de visita Morroazul hoy
        chase mision salúdame para el campo
        chase mision explícame la fertilización del café   (usa tu API si está puesta)
      Chase revisa el manifiesto del repo oficial iglm/chase, decide si
      necesita descargar una herramienta, te pide permiso, verifica la
      huella SHA-256, la instala en caché y la usa. Con --si aceptas
      de una la descarga de esa misión.
  chase herramientas              lista herramientas del repo oficial
  chase instalar <herramienta>    descarga y verifica huella
  chase usar <herramienta> [datos]
  chase recordar <texto>          guarda en memoria local
  chase memoria
  chase hora
  chase eco <texto>
  chase api                       estado de tu API (sin mostrar la clave)
  chase api probar                prueba tu API con un saludo corto
  chase preguntar <texto>         pregunta a tu modelo configurado

Tu API (clave solo en tu equipo, nunca en chat ni en GitHub):
  CHASE_API=gemini|openrouter|7api
  CHASE_API_KEY=tu-clave        (o CHASE_GEMINI_KEY / CHASE_OPENROUTER_KEY / CHASE_7API_KEY)
  CHASE_MODELO=nombre-del-modelo
  CHASE_API_BASE=url            (obligatoria en 7api; opcional en las demás; debe ser HTTPS)
`

const repoBaseDefecto = "https://raw.githubusercontent.com/iglm/chase/main/herramientas"

type Chase struct {
	Dir      string
	RepoBase string // solo para pruebas con servidor falso
	HTTP     *http.Client
	Ahora    func() time.Time
}

func Nuevo() *Chase {
	dir := os.Getenv("CHASE_DIR")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".chase")
	}
	base := os.Getenv("CHASE_REPO_BASE")
	if base == "" {
		base = repoBaseDefecto
	}
	return &Chase{Dir: dir, RepoBase: strings.TrimRight(base, "/"),
		HTTP: &http.Client{Timeout: 30 * time.Second}, Ahora: time.Now}
}

func (c *Chase) ahora() time.Time {
	if c.Ahora != nil {
		return c.Ahora()
	}
	return time.Now()
}

func (c *Chase) Hora() string {
	return c.ahora().Format("2006-01-02 15:04:05 -0700")
}

type memoria struct {
	Notas []string `json:"notas"`
}

func (c *Chase) Recordar(texto string) error {
	if strings.TrimSpace(texto) == "" {
		return fmt.Errorf("nada que recordar")
	}
	m, _ := c.leerMemoria()
	m.Notas = append(m.Notas, c.ahora().Format("2006-01-02 15:04")+" "+texto)
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(filepath.Join(c.Dir, "memoria.json"), b, 0o600)
}

func (c *Chase) leerMemoria() (memoria, error) {
	var m memoria
	b, err := os.ReadFile(filepath.Join(c.Dir, "memoria.json"))
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

func (c *Chase) Memoria() (string, error) {
	m, err := c.leerMemoria()
	if err != nil || len(m.Notas) == 0 {
		return "Memoria vacía.\n", nil
	}
	return strings.Join(m.Notas, "\n") + "\n", nil
}

// --- Herramientas del repo oficial ---

type EntradaManifiesto struct {
	Nombre      string   `json:"nombre"`
	Archivo     string   `json:"archivo"`
	SHA256      string   `json:"sha256"`
	Descripcion string   `json:"descripcion"`
	Permisos    []string `json:"permisos"`
}

type Manifiesto struct {
	Version      int                 `json:"version"`
	Repo         string              `json:"repo"`
	Herramientas []EntradaManifiesto `json:"herramientas"`
}

type Herramienta struct {
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Tipo        string   `json:"tipo"`
	Permisos    []string `json:"permisos"`
	Plantilla   string   `json:"plantilla"`
}

var tiposPermitidos = map[string]bool{"calculadora": true, "contar": true, "plantilla": true}

// Formato simple de nombre y archivo: sin barras, sin puntos de escape,
// sin mayúsculas. Es la primera puerta contra rutas que salen de la caché.
var (
	reNombreHerramienta  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	reArchivoHerramienta = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.json$`)
	reHuellaSHA256       = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

func validarNombreHerramienta(nombre string) error {
	if !reNombreHerramienta.MatchString(nombre) {
		return fmt.Errorf("nombre de herramienta no válido %q: solo letras minúsculas, dígitos y guiones", nombre)
	}
	return nil
}

func esHostLocal(host string) bool {
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

func fuentePermitida(u string) bool {
	parsed, err := url.Parse(u)
	if err != nil || parsed.User != nil {
		return false
	}
	// Lista blanca: repo oficial por HTTPS; en pruebas, servidor falso local.
	esOficial := parsed.Scheme == "https" && parsed.Host == "raw.githubusercontent.com" &&
		strings.HasPrefix(parsed.Path, "/iglm/chase/")
	esLocalPrueba := esHostLocal(parsed.Hostname())
	return esOficial || esLocalPrueba
}

func (c *Chase) descargar(nombre string) ([]byte, error) {
	if !reArchivoHerramienta.MatchString(nombre) {
		return nil, fmt.Errorf("archivo de herramienta no válido %q", nombre)
	}
	u := c.RepoBase + "/" + nombre
	if !fuentePermitida(u) {
		return nil, fmt.Errorf("fuente no permitida: %s", u)
	}
	cliente := c.HTTP
	if cliente == nil {
		cliente = &http.Client{Timeout: 30 * time.Second}
	}
	// Cada redirección se revalida contra la misma lista blanca.
	clon := *cliente
	clon.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("demasiadas redirecciones")
		}
		if !fuentePermitida(req.URL.String()) {
			return fmt.Errorf("redirección a fuente no permitida: %s", req.URL)
		}
		return nil
	}
	resp, err := clon.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("descarga %s: HTTP %d", nombre, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

func (c *Chase) Manifiesto() (Manifiesto, error) {
	var man Manifiesto
	b, err := c.descargar("manifiesto.json")
	if err != nil {
		return man, err
	}
	if err := json.Unmarshal(b, &man); err != nil {
		return man, fmt.Errorf("manifiesto ilegible: %w", err)
	}
	nombres := map[string]bool{}
	archivos := map[string]bool{}
	for _, h := range man.Herramientas {
		if err := validarNombreHerramienta(h.Nombre); err != nil {
			return man, fmt.Errorf("manifiesto inválido: %w", err)
		}
		if !reArchivoHerramienta.MatchString(h.Archivo) {
			return man, fmt.Errorf("manifiesto inválido: archivo no válido %q", h.Archivo)
		}
		if !reHuellaSHA256.MatchString(h.SHA256) {
			return man, fmt.Errorf("manifiesto inválido: huella SHA-256 mal formada para %s", h.Nombre)
		}
		if h.Descripcion == "" {
			return man, fmt.Errorf("herramienta huérfana en manifiesto: %s sin descripción", h.Nombre)
		}
		if nombres[h.Nombre] || archivos[h.Archivo] {
			return man, fmt.Errorf("manifiesto inválido: herramienta duplicada %s", h.Nombre)
		}
		nombres[h.Nombre] = true
		archivos[h.Archivo] = true
	}
	return man, nil
}

func (c *Chase) ListarHerramientas(w io.Writer) error {
	man, err := c.Manifiesto()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Herramientas del repo oficial %s:\n", man.Repo)
	for _, h := range man.Herramientas {
		estado := "no instalada"
		if _, err := c.cargarCache(h.Nombre); err == nil {
			estado = "instalada en caché"
		}
		fmt.Fprintf(w, "- %s: %s [%s]\n", h.Nombre, h.Descripcion, estado)
	}
	return nil
}

func (c *Chase) rutaCache(nombre string) string {
	return filepath.Join(c.Dir, "herramientas", nombre+".json")
}

// rutaCacheSegura valida el nombre y comprueba que la ruta resuelta
// quede dentro de la carpeta de caché de herramientas.
func (c *Chase) rutaCacheSegura(nombre string) (string, error) {
	if err := validarNombreHerramienta(nombre); err != nil {
		return "", err
	}
	base := filepath.Join(c.Dir, "herramientas")
	ruta := filepath.Join(base, nombre+".json")
	rel, err := filepath.Rel(base, ruta)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("ruta de caché fuera de la carpeta de herramientas: %q", nombre)
	}
	return ruta, nil
}

func (c *Chase) Instalar(nombre string, w io.Writer) error {
	if err := validarNombreHerramienta(nombre); err != nil {
		return err
	}
	man, err := c.Manifiesto()
	if err != nil {
		return err
	}
	var entrada *EntradaManifiesto
	for i := range man.Herramientas {
		if man.Herramientas[i].Nombre == nombre {
			entrada = &man.Herramientas[i]
		}
	}
	if entrada == nil {
		return fmt.Errorf("%q no está en la lista blanca del repo oficial", nombre)
	}
	b, err := c.descargar(entrada.Archivo)
	if err != nil {
		return err
	}
	suma := sha256.Sum256(b)
	if hex.EncodeToString(suma[:]) != strings.ToLower(entrada.SHA256) {
		return fmt.Errorf("huella SHA-256 no coincide para %s; no se instala", nombre)
	}
	var h Herramienta
	if err := json.Unmarshal(b, &h); err != nil || !tiposPermitidos[h.Tipo] || h.Nombre != nombre {
		return fmt.Errorf("herramienta %s inválida o tipo no permitido", nombre)
	}
	if err := os.MkdirAll(filepath.Join(c.Dir, "herramientas"), 0o700); err != nil {
		return err
	}
	ruta, err := c.rutaCacheSegura(nombre)
	if err != nil {
		return err
	}
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		return err
	}
	// Guarda la huella esperada junto a la caché para verificar al usar.
	// Sin este archivo la caché no se usa: si no se puede escribir, falla.
	if err := os.WriteFile(ruta+".sha256", []byte(strings.ToLower(entrada.SHA256)), 0o600); err != nil {
		return fmt.Errorf("no pude guardar la huella de %s; no queda instalada: %w", nombre, err)
	}
	fmt.Fprintf(w, "Instalada %s (huella verificada) en caché local.\n", nombre)
	return nil
}

func (c *Chase) cargarCache(nombre string) (Herramienta, error) {
	var h Herramienta
	ruta, err := c.rutaCacheSegura(nombre)
	if err != nil {
		return h, err
	}
	b, err := os.ReadFile(ruta)
	if err != nil {
		return h, fmt.Errorf("%s no está instalada; primero: chase instalar %s", nombre, nombre)
	}
	// La huella acompañante es obligatoria: caché sin huella no se ejecuta.
	esperada, err := os.ReadFile(ruta + ".sha256")
	if err != nil {
		return h, fmt.Errorf("caché de %s sin huella de verificación; no se usa, reinstala: chase instalar %s", nombre, nombre)
	}
	huella := strings.ToLower(strings.TrimSpace(string(esperada)))
	if !reHuellaSHA256.MatchString(huella) {
		return h, fmt.Errorf("huella de caché mal formada para %s; reinstala: chase instalar %s", nombre, nombre)
	}
	suma := sha256.Sum256(b)
	if hex.EncodeToString(suma[:]) != huella {
		return h, fmt.Errorf("huella de caché alterada para %s; reinstala: chase instalar %s", nombre, nombre)
	}
	if err := json.Unmarshal(b, &h); err != nil || !tiposPermitidos[h.Tipo] {
		return h, fmt.Errorf("herramienta en caché inválida: %s", nombre)
	}
	if h.Nombre != nombre {
		return h, fmt.Errorf("la ficha en caché dice llamarse %q y pediste %q; no se usa, reinstala", h.Nombre, nombre)
	}
	return h, nil
}

func (c *Chase) Usar(nombre string, datos []string) (string, error) {
	h, err := c.cargarCache(nombre)
	if err != nil {
		return "", err
	}
	return ejecutar(h, datos)
}

func ejecutar(h Herramienta, datos []string) (string, error) {
	switch h.Tipo {
	case "calculadora":
		return calculadora(strings.Join(datos, " "))
	case "contar":
		texto := strings.Join(datos, " ")
		return fmt.Sprintf("%d palabras, %d letras", len(strings.Fields(texto)), len([]rune(strings.ReplaceAll(texto, " ", "")))), nil
	case "plantilla":
		nombre := strings.Join(datos, " ")
		if nombre == "" {
			nombre = "Lucas"
		}
		salida := strings.ReplaceAll(h.Plantilla, "{nombre}", nombre)
		return strings.ReplaceAll(salida, "{args}", nombre), nil
	}
	return "", fmt.Errorf("tipo no permitido %q", h.Tipo)
}

var reCalc = regexp.MustCompile(`^\s*(-?\d+(?:[.,]\d+)?)\s*([+\-*/xX])\s*(-?\d+(?:[.,]\d+)?)\s*$`)

func calculadora(expr string) (string, error) {
	m := reCalc.FindStringSubmatch(expr)
	if m == nil {
		return "", fmt.Errorf("calculadora espera: 2 + 3")
	}
	a, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
	b, _ := strconv.ParseFloat(strings.ReplaceAll(m[3], ",", "."), 64)
	var r float64
	switch m[2] {
	case "+":
		r = a + b
	case "-":
		r = a - b
	case "*", "x", "X":
		r = a * b
	case "/":
		if b == 0 {
			return "", fmt.Errorf("no se divide entre cero")
		}
		r = a / b
	}
	return strconv.FormatFloat(r, 'f', -1, 64), nil
}

// --- Misión en lenguaje natural ---

// DecidirHerramienta mira la misión y el manifiesto y elige herramienta y datos.
func DecidirHerramienta(mision string, man Manifiesto) (nombre string, datos []string, ok bool) {
	low := strings.ToLower(mision)
	tiene := func(n string) bool {
		for _, h := range man.Herramientas {
			if h.Nombre == n {
				return true
			}
		}
		return false
	}
	if m := reCalc.FindStringSubmatch(strings.TrimSpace(mision)); m != nil && tiene("calculadora") {
		return "calculadora", []string{m[1], m[2], m[3]}, true
	}
	if (strings.Contains(low, "suma") || strings.Contains(low, "calcula") ||
		strings.Contains(low, "resta") || strings.Contains(low, "multiplica") ||
		strings.Contains(low, "divide") || strings.Contains(low, "cuánto es") ||
		strings.Contains(low, "cuanto es")) && tiene("calculadora") {
		if m := regexp.MustCompile(`(-?\d+(?:[.,]\d+)?)\s*([+\-*/xX])\s*(-?\d+(?:[.,]\d+)?)`).FindStringSubmatch(mision); m != nil {
			return "calculadora", []string{m[1], m[2], m[3]}, true
		}
	}
	if (strings.Contains(low, "cuenta") || strings.Contains(low, "contar") ||
		strings.Contains(low, "cuántas palabras") || strings.Contains(low, "cuantas palabras")) && tiene("contar") {
		texto := mision
		for _, pref := range []string{"cuenta las palabras de", "cuenta palabras de", "cuenta", "contar"} {
			if i := strings.Index(low, pref); i >= 0 {
				texto = strings.TrimSpace(mision[i+len(pref):])
				break
			}
		}
		return "contar", strings.Fields(texto), true
	}
	if (strings.Contains(low, "saluda") || strings.Contains(low, "saludo") ||
		strings.Contains(low, "salúdame") || strings.Contains(low, "saludame")) && tiene("saludo-campo") {
		return "saludo-campo", []string{"Lucas"}, true
	}
	return "", nil, false
}

// Mision: revisa manifiesto oficial, decide herramienta, pide permiso si
// falta instalar, instala verificando huella y usa. Sin herramienta que
// aplique, pregunta a la API configurada; sin API, lo dice honesto.
func (c *Chase) Mision(mision string, preguntar func(string) bool, w io.Writer) (string, error) {
	man, err := c.Manifiesto()
	if err != nil {
		// Sin red: intenta con caché según palabras clave básicas.
		man = Manifiesto{Repo: "iglm/chase", Herramientas: []EntradaManifiesto{
			{Nombre: "calculadora"}, {Nombre: "contar"}, {Nombre: "saludo-campo"}}}
		fmt.Fprintln(w, "Sin conexión con el repo oficial; reviso caché local.")
	}
	nombre, datos, ok := DecidirHerramienta(mision, man)
	if !ok {
		if c.apiConfigurada() {
			fmt.Fprintln(w, "Ninguna herramienta del repo oficial aplica; pregunto a tu API.")
			return c.PreguntarModelo(mision)
		}
		return "", fmt.Errorf("ninguna herramienta del repo oficial aplica a esa misión y no tienes API puesta; pon CHASE_API y tu clave local, o pide una herramienta nueva para el repo")
	}
	fmt.Fprintf(w, "Misión: necesito la herramienta %q del repo oficial.\n", nombre)
	if _, err := c.cargarCache(nombre); err != nil {
		if ruta, rerr := c.rutaCacheSegura(nombre); rerr == nil {
			if _, serr := os.Stat(ruta); serr == nil {
				// Hay caché pero no pasa la verificación: no se usa ni se
				// descarga en silencio; Lucas decide reinstalar.
				return "", err
			}
		}
		if preguntar == nil || !preguntar(fmt.Sprintf("¿Descargo e instalo %q desde iglm/chase verificando su huella?", nombre)) {
			return "", fmt.Errorf("no descargué %q porque no diste permiso; cuando quieras: chase instalar %s", nombre, nombre)
		}
		if err := c.Instalar(nombre, w); err != nil {
			return "", err
		}
	} else {
		fmt.Fprintf(w, "Ya está en caché local; la uso sin descargar.\n")
	}
	return c.Usar(nombre, datos)
}

// --- API del usuario: Gemini, OpenRouter, 7API ---

type configAPI struct {
	Proveedor, Clave, Modelo, Base string
}

func (c *Chase) configAPI() configAPI {
	prov := strings.ToLower(os.Getenv("CHASE_API"))
	clave := os.Getenv("CHASE_API_KEY")
	switch prov {
	case "gemini", "google":
		prov = "gemini"
		if clave == "" {
			clave = os.Getenv("CHASE_GEMINI_KEY")
		}
		if clave == "" {
			clave = os.Getenv("GEMINI_API_KEY")
		}
	case "openrouter":
		if clave == "" {
			clave = os.Getenv("CHASE_OPENROUTER_KEY")
		}
		if clave == "" {
			clave = os.Getenv("OPENROUTER_API_KEY")
		}
	case "7api":
		if clave == "" {
			clave = os.Getenv("CHASE_7API_KEY")
		}
	}
	modelo := os.Getenv("CHASE_MODELO")
	if modelo == "" {
		switch prov {
		case "gemini":
			modelo = "gemini-2.5-flash"
		case "openrouter":
			modelo = "openai/gpt-4o-mini"
		}
	}
	base := strings.TrimRight(os.Getenv("CHASE_API_BASE"), "/")
	if base == "" {
		switch prov {
		case "gemini":
			base = "https://generativelanguage.googleapis.com/v1beta"
		case "openrouter":
			base = "https://openrouter.ai/api/v1"
		}
	}
	return configAPI{prov, clave, modelo, base}
}

// validarBaseAPI exige HTTPS para que la clave nunca viaje sin cifrar a
// un servidor remoto. HTTP solo se acepta contra el equipo local, para
// el servidor falso de pruebas.
func validarBaseAPI(base string) error {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("CHASE_API_BASE no es una dirección válida: %q", base)
	}
	if parsed.User != nil {
		return fmt.Errorf("CHASE_API_BASE no debe llevar usuario ni contraseña en la dirección")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("CHASE_API_BASE no debe llevar consulta ni fragmento")
	}
	if parsed.Scheme == "https" {
		return nil
	}
	if parsed.Scheme == "http" && esHostLocal(parsed.Hostname()) {
		return nil
	}
	return fmt.Errorf("CHASE_API_BASE debe ser HTTPS para no enviar tu clave sin cifrar: %q", base)
}

func (c *Chase) apiConfigurada() bool {
	cfg := c.configAPI()
	return cfg.Proveedor != "" && cfg.Clave != "" && cfg.Base != "" && cfg.Modelo != "" &&
		validarBaseAPI(cfg.Base) == nil
}

func (c *Chase) EstadoAPI() string {
	cfg := c.configAPI()
	if cfg.Proveedor == "" {
		return "Sin API puesta. Pon CHASE_API=gemini, openrouter o 7api, tu clave en CHASE_API_KEY (solo en tu equipo) y CHASE_MODELO. En 7api también CHASE_API_BASE con la dirección que te dio el proveedor."
	}
	clave := "no puesta"
	if cfg.Clave != "" {
		clave = "puesta (no se muestra)"
	}
	estado := fmt.Sprintf("API: %s\nModelo: %s\nBase: %s\nClave: %s", cfg.Proveedor, cfg.Modelo, cfg.Base, clave)
	if cfg.Base != "" {
		if err := validarBaseAPI(cfg.Base); err != nil {
			estado += "\nAviso: " + err.Error()
		}
	}
	return estado
}

func (c *Chase) ProbarAPI() (string, error) {
	return c.PreguntarModelo("Responde solo: Chase conectado.")
}

func (c *Chase) PreguntarModelo(texto string) (string, error) {
	cfg := c.configAPI()
	if cfg.Proveedor == "" || cfg.Clave == "" {
		return "", fmt.Errorf("sin API o sin clave local; revisa chase api")
	}
	if cfg.Base == "" {
		return "", fmt.Errorf("falta CHASE_API_BASE (en 7api pon la dirección que te dio el proveedor)")
	}
	if cfg.Modelo == "" {
		return "", fmt.Errorf("falta CHASE_MODELO")
	}
	if err := validarBaseAPI(cfg.Base); err != nil {
		return "", err
	}
	if cfg.Proveedor == "gemini" {
		return c.preguntarGemini(cfg, texto)
	}
	return c.preguntarCompatibleOpenAI(cfg, texto)
}

func (c *Chase) preguntarGemini(cfg configAPI, texto string) (string, error) {
	cuerpo, _ := json.Marshal(map[string]any{
		"contents": []any{map[string]any{"parts": []any{map[string]any{"text": texto}}}},
	})
	u := cfg.Base + "/models/" + url.PathEscape(cfg.Modelo) + ":generateContent"
	req, err := http.NewRequest("POST", u, bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", cfg.Clave)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Gemini HTTP %d: %s", resp.StatusCode, recortar(string(b), 300))
	}
	var r struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Candidates) == 0 || len(r.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("respuesta Gemini ilegible")
	}
	return strings.TrimSpace(r.Candidates[0].Content.Parts[0].Text), nil
}

func (c *Chase) preguntarCompatibleOpenAI(cfg configAPI, texto string) (string, error) {
	cuerpo, _ := json.Marshal(map[string]any{
		"model":    cfg.Modelo,
		"messages": []any{map[string]any{"role": "user", "content": texto}},
	})
	req, err := http.NewRequest("POST", cfg.Base+"/chat/completions", bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.Clave)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("%s HTTP %d: %s", cfg.Proveedor, resp.StatusCode, recortar(string(b), 300))
	}
	var r struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Choices) == 0 {
		return "", fmt.Errorf("respuesta %s ilegible", cfg.Proveedor)
	}
	return strings.TrimSpace(r.Choices[0].Message.Content), nil
}

func recortar(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
